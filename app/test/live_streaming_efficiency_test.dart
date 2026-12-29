import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:omi_pixel/services/gemini_live_service.dart';
import 'package:omi_pixel/services/recording_file_store.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

class _MockLiveChannel implements WebSocketChannel {
  final StreamController<dynamic> _incoming = StreamController<dynamic>.broadcast();
  final List<dynamic> sentMessages = [];
  bool isClosed = false;

  late final _MockSink _sink = _MockSink(this);

  @override
  Future<void> get ready => Future<void>.value();

  @override
  int? get closeCode => isClosed ? 1000 : null;

  @override
  String? get closeReason => isClosed ? 'closed' : null;

  @override
  String? get protocol => null;

  @override
  Stream<dynamic> get stream => _incoming.stream;

  @override
  WebSocketSink get sink => _sink;

  void serverReady() {
    _incoming.add(jsonEncode({'type': 'ready', 'sessionId': 'sess-eff-1'}));
  }

  void _dispose() {
    isClosed = true;
    if (!_incoming.isClosed) {
      unawaited(_incoming.close());
    }
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _MockSink implements WebSocketSink {
  _MockSink(this._owner);
  final _MockLiveChannel _owner;
  final Completer<void> _done = Completer<void>();

  @override
  void add(dynamic data) {
    if (!_owner.isClosed) {
      _owner.sentMessages.add(data);
    }
  }

  @override
  void addError(Object error, [StackTrace? stackTrace]) {}

  @override
  Future<dynamic> addStream(Stream<dynamic> stream) => stream.forEach(add);

  @override
  Future<dynamic> close([int? closeCode, String? closeReason]) async {
    _owner._dispose();
    if (!_done.isCompleted) {
      _done.complete();
    }
  }

  @override
  Future<dynamic> get done => _done.future;
}

Uint8List _constantAmplitudePcm16(int sampleCount, int amplitude) {
  final out = Uint8List(sampleCount * 2);
  final view = ByteData.sublistView(out);
  for (int i = 0; i < sampleCount; i++) {
    // Alternate positive/negative so DC offset is zero while RMS == amplitude.
    final val = (i % 2 == 0) ? amplitude : -amplitude;
    view.setInt16(i * 2, val, Endian.little);
  }
  return out;
}

void main() {
  group('Live streaming power & bandwidth efficiency (omi-pixel-g3u)', () {
    test('computePcm16Rms accurately distinguishes silence, room floor, and speech', () {
      expect(GeminiLiveService.computePcm16Rms(Uint8List(0)), 0.0);
      expect(GeminiLiveService.computePcm16Rms(Uint8List(3200)), 0.0);

      final quietFloor = _constantAmplitudePcm16(1600, 45);
      expect(GeminiLiveService.computePcm16Rms(quietFloor), closeTo(45.0, 0.01));
      expect(
        GeminiLiveService.computePcm16Rms(quietFloor),
        lessThan(GeminiLiveService.defaultSilenceRmsThreshold),
      );

      final speech = _constantAmplitudePcm16(1600, 1200);
      expect(GeminiLiveService.computePcm16Rms(speech), closeTo(1200.0, 0.01));
      expect(
        GeminiLiveService.computePcm16Rms(speech),
        greaterThanOrEqualTo(GeminiLiveService.defaultSilenceRmsThreshold),
      );
    });

    test('default 300ms batching coalesces three 100ms speech chunks into one frame', () async {
      expect(GeminiLiveService.defaultMinBytesToSend, 9600);
      expect(RecordingFileStore.defaultFlushInterval, const Duration(seconds: 5));

      late _MockLiveChannel ch;
      final live = GeminiLiveService(
        channelFactory: (_, __) {
          ch = _MockLiveChannel();
          return ch;
        },
        tokenProvider: ({bool forceRefresh = false}) async => 'tok',
        keepaliveInterval: Duration.zero,
        sessionRotationInterval: Duration.zero,
      );
      addTearDown(live.disconnect);

      await live.connect(cloudRunUrl: 'https://omi.example.run.app', sessionId: 's1');
      ch.serverReady();
      await Future<void>.delayed(const Duration(milliseconds: 10));

      final speech100ms = _constantAmplitudePcm16(1600, 1000); // 3200 B
      live.sendPcmChunk(speech100ms);
      live.sendPcmChunk(speech100ms);
      expect(ch.sentMessages, isEmpty, reason: '6400 B < 9600 B batch threshold');

      live.sendPcmChunk(speech100ms);
      expect(ch.sentMessages, hasLength(1));
      final frame = jsonDecode(ch.sentMessages.single as String) as Map<String, dynamic>;
      expect(frame['mimeType'], 'audio/pcm;rate=16000');
      expect(base64Decode(frame['audio'] as String).length, 9600);
    });

    test('RMS silence gating suppresses quiet TX, preserves pre-roll onset, and respects 2s hangover', () async {
      DateTime fakeNow = DateTime.utc(2026, 12, 28, 18, 0, 0);
      late _MockLiveChannel ch;
      final live = GeminiLiveService(
        channelFactory: (_, __) {
          ch = _MockLiveChannel();
          return ch;
        },
        tokenProvider: ({bool forceRefresh = false}) async => 'tok',
        keepaliveInterval: Duration.zero,
        sessionRotationInterval: Duration.zero,
        clock: () => fakeNow,
      );
      addTearDown(live.disconnect);

      await live.connect(cloudRunUrl: 'https://omi.example.run.app', sessionId: 's2');
      ch.serverReady();
      await Future<void>.delayed(const Duration(milliseconds: 10));

      final silence300msA = _constantAmplitudePcm16(4800, 30); // 9600 B, RMS=30
      final silence300msB = _constantAmplitudePcm16(4800, 50); // 9600 B, RMS=50
      final speech300ms = _constantAmplitudePcm16(4800, 1500); // 9600 B, RMS=1500

      // 1. Quiet room frames are gated (0 WebSocket sends).
      live.sendPcmChunk(silence300msA);
      fakeNow = fakeNow.add(const Duration(milliseconds: 300));
      live.sendPcmChunk(silence300msB);
      expect(ch.sentMessages, isEmpty);
      expect(live.gatedSilenceChunksCount, 2);

      // 2. Speech arrives -> latest quiet frame (silence300msB) prepended as pre-roll!
      fakeNow = fakeNow.add(const Duration(milliseconds: 300));
      live.sendPcmChunk(speech300ms);
      expect(ch.sentMessages, hasLength(1));
      final onsetFrame = jsonDecode(ch.sentMessages.last as String) as Map<String, dynamic>;
      final onsetBytes = base64Decode(onsetFrame['audio'] as String);
      expect(onsetBytes.length, 19200, reason: '300ms pre-roll + 300ms speech merged');
      expect(onsetBytes.sublist(0, 9600), orderedEquals(silence300msB));
      expect(onsetBytes.sublist(9600, 19200), orderedEquals(speech300ms));

      // 3. Trailing silence within 2s hangover (at +500ms) IS forwarded for clean turn-complete.
      fakeNow = fakeNow.add(const Duration(milliseconds: 500));
      live.sendPcmChunk(silence300msA);
      expect(ch.sentMessages, hasLength(2));
      expect(live.gatedSilenceChunksCount, 2);

      // 4. Silence after 2s hangover (at +2100ms since last speech) is gated again.
      fakeNow = fakeNow.add(const Duration(milliseconds: 1600));
      live.sendPcmChunk(silence300msA);
      expect(ch.sentMessages, hasLength(2));
      expect(live.gatedSilenceChunksCount, 3);
    });

    test('enableSilenceGating=false forwards quiet frames without gating', () async {
      late _MockLiveChannel ch;
      final live = GeminiLiveService(
        channelFactory: (_, __) {
          ch = _MockLiveChannel();
          return ch;
        },
        tokenProvider: ({bool forceRefresh = false}) async => 'tok',
        keepaliveInterval: Duration.zero,
        sessionRotationInterval: Duration.zero,
        enableSilenceGating: false,
      );
      addTearDown(live.disconnect);

      await live.connect(cloudRunUrl: 'https://omi.example.run.app', sessionId: 's3');
      ch.serverReady();
      await Future<void>.delayed(const Duration(milliseconds: 10));

      live.sendPcmChunk(_constantAmplitudePcm16(4800, 0));
      expect(ch.sentMessages, hasLength(1));
      expect(live.gatedSilenceChunksCount, 0);
    });
  });
}
