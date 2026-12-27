import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import 'package:omi_pixel/models/device.dart';
import 'package:omi_pixel/models/segment.dart';
import 'package:omi_pixel/models/session.dart';
import 'package:omi_pixel/services/api_client.dart';
import 'package:omi_pixel/services/app_http_client.dart';
import 'package:omi_pixel/services/audio_decoder.dart';
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/ble_service.dart';
import 'package:omi_pixel/services/gemini_live_service.dart';
import 'package:omi_pixel/services/recording_file_store.dart';
import 'package:omi_pixel/services/session_cache_store.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/home_screen.dart';
import 'package:omi_pixel/ui/settings_screen.dart';
import 'package:omi_pixel/ui/widgets/accessible_status_banner.dart';

class _ControlledWebSocketSink implements WebSocketSink {
  final List<dynamic> sentMessages = [];
  bool closed = false;
  final Completer<void> _done = Completer<void>();

  @override
  void add(dynamic data) {
    sentMessages.add(data);
  }

  @override
  void addError(Object error, [StackTrace? stackTrace]) {}

  @override
  Future addStream(Stream stream) async {
    await for (final item in stream) {
      sentMessages.add(item);
    }
  }

  @override
  Future close([int? closeCode, String? closeReason]) async {
    closed = true;
    if (!_done.isCompleted) {
      _done.complete();
    }
  }

  @override
  Future get done => _done.future;
}

class _ControlledWebSocketChannel implements WebSocketChannel {
  final StreamController<dynamic> _incoming = StreamController<dynamic>.broadcast();
  final _ControlledWebSocketSink _sink = _ControlledWebSocketSink();
  final Completer<void>? readyCompleter;

  _ControlledWebSocketChannel({this.readyCompleter});

  List<dynamic> get sentMessages => _sink.sentMessages;
  bool get isClosed => _sink.closed;

  void serverSend(dynamic data) {
    if (!_incoming.isClosed) {
      _incoming.add(data);
    }
  }

  @override
  Stream<dynamic> get stream => _incoming.stream;

  @override
  WebSocketSink get sink => _sink;

  @override
  Future<void> get ready =>
      readyCompleter != null ? readyCompleter!.future : Future<void>.value();

  @override
  int? get closeCode => null;

  @override
  String? get closeReason => null;

  @override
  String? get protocol => null;

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _RecordingHttpClient extends http.BaseClient {
  final List<http.BaseRequest> requests = [];
  final http.Response Function(http.BaseRequest request) responder;
  int closeCalls = 0;

  _RecordingHttpClient(this.responder);

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    requests.add(request);
    final resp = responder(request);
    return http.StreamedResponse(
      Stream<List<int>>.value(resp.bodyBytes),
      resp.statusCode,
      headers: resp.headers,
      request: request,
    );
  }

  @override
  void close() {
    closeCalls++;
    super.close();
  }
}

Map<String, dynamic> _firebaseConfigPayload(String projectId) => {
      'project_id': projectId,
      'api_key': 'key-$projectId',
      'app_id': '1:123:web:$projectId',
      'messaging_sender_id': '123',
      'auth_domain': '$projectId.firebaseapp.com',
      'storage_bucket': '$projectId.firebasestorage.app',
      'auth_disabled': false,
    };

Session _makeSession(String id, {String? title, SessionStatus status = SessionStatus.completed}) {
  final now = DateTime.utc(2026, 12, 26, 12, 0, 0);
  return Session(
    id: id,
    deviceId: 'omi_1',
    title: title ?? 'Conversation $id',
    status: status,
    startedAt: now,
    createdAt: now,
  );
}

Widget _wrapWithScale({
  required Widget child,
  double textScale = 1.0,
}) {
  return MaterialApp(
    theme: LustrousTheme.light(),
    builder: (context, appChild) {
      final mq = MediaQuery.of(context);
      return MediaQuery(
        data: mq.copyWith(textScaler: TextScaler.linear(textScale)),
        child: appChild!,
      );
    },
    home: child,
  );
}

void main() {
  late Directory tempDir;
  late RecordingFileStore fileStore;
  late SessionCacheStore cacheStore;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    await SettingsService.instance.init();
    AuthService.instance.resetForTesting();
    AppHttpClient.resetForTesting();

    tempDir = await Directory.systemTemp.createTemp('omi_track2_test_');
    fileStore = RecordingFileStore(baseDirProvider: () async => tempDir);
    cacheStore = SessionCacheStore();

    SessionManager.instance.setFileStoreForTesting(fileStore);
    SessionManager.instance.setCacheStoreForTesting(cacheStore);
    SessionManager.instance.resetGeminiLiveForTesting();
    SessionManager.instance.setRecordingStateForTesting(false);
    await SessionManager.instance.clearCachedSessions();
    BleService.instance.setCurrentDeviceForTesting(null);
  });

  tearDown(() async {
    if (SessionManager.instance.isRecording) {
      await SessionManager.instance.stopRecording();
    }
    SessionManager.instance.resetGeminiLiveForTesting();
    await SessionManager.instance.flushCacheWritesForTesting();
    SessionManager.instance.setFileStoreForTesting(RecordingFileStore());
    SessionManager.instance.setCacheStoreForTesting(SessionCacheStore());
    BleService.instance.setCurrentDeviceForTesting(null);
    AppHttpClient.resetForTesting();
    if (await tempDir.exists()) {
      await tempDir.delete(recursive: true);
    }
  });

  group('Task 1: Non-blocking startRecording & bounded pre-connect PCM ring buffer', () {
    test('startRecording returns immediately while token/WebSocket handshake is pending, buffers PCM, and flushes on ready', () async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'https://omi.example.run.app',
      });
      await SettingsService.instance.init();

      final tokenCompleter = Completer<String?>();
      final readyCompleter = Completer<void>();
      final channels = <_ControlledWebSocketChannel>[];
      final pcmController = StreamController<List<int>>();
      addTearDown(pcmController.close);

      final live = GeminiLiveService(
        tokenProvider: ({bool forceRefresh = false}) => tokenCompleter.future,
        channelFactory: (uri, headers) {
          final ch = _ControlledWebSocketChannel(readyCompleter: readyCompleter);
          channels.add(ch);
          return ch;
        },
      );
      SessionManager.instance.setGeminiLiveForTesting(live);

      BleService.instance.setCurrentDeviceForTesting(
        OmiDeviceInfo(
          id: 'omi_dev_1',
          name: 'Omi DevKit',
          isConnected: true,
        ),
      );

      // startRecording must return immediately without awaiting tokenCompleter or readyCompleter
      final started = await SessionManager.instance
          .startRecording(
            pcmAudioStreamProvider: () => pcmController.stream,
            createSessionFn: (_) async => null,
            startForegroundServiceFn: () async => true,
          )
          .timeout(const Duration(milliseconds: 500));

      expect(started, isTrue);
      expect(SessionManager.instance.isRecording, isTrue);
      expect(live.state, LiveTranscriptionState.connecting);
      expect(channels, isEmpty, reason: 'WebSocket should not be opened before token resolves');

      // Feed 2 PCM chunks while token fetch is still blocked
      final chunkA = Uint8List.fromList(List<int>.generate(1600, (i) => i % 251));
      final chunkB = Uint8List.fromList(List<int>.generate(1600, (i) => (i + 7) % 251));
      pcmController.add(chunkA);
      pcmController.add(chunkB);
      await Future<void>.delayed(const Duration(milliseconds: 20));

      expect(live.preConnectBufferedBytes, 3200);
      expect(SessionManager.instance.currentAudioHealth.bytesReceived, greaterThanOrEqualTo(1600));

      // Complete token fetch and WebSocket ready handshake
      tokenCompleter.complete('test-token');
      await Future<void>.delayed(const Duration(milliseconds: 20));
      expect(channels, hasLength(1));

      readyCompleter.complete();
      await Future<void>.delayed(const Duration(milliseconds: 20));
      expect(channels[0].sentMessages, isEmpty, reason: 'Must wait for proxy ready event before flushing');

      // Server sends proxy ready -> buffered PCM flushes in exact FIFO order
      channels[0].serverSend(jsonEncode({'type': 'ready', 'sessionId': 'live-1'}));
      await Future<void>.delayed(const Duration(milliseconds: 20));

      expect(live.isConnected, isTrue);
      expect(live.preConnectBufferedBytes, 0);
      expect(channels[0].sentMessages, hasLength(1));

      final payload = jsonDecode(channels[0].sentMessages.first as String) as Map<String, dynamic>;
      expect(payload['mimeType'], 'audio/pcm;rate=16000');
      final decodedPcm = base64Decode(payload['audio'] as String);
      expect(decodedPcm, Uint8List.fromList([...chunkA, ...chunkB]));

      // Clean stop (stub shared HTTP client so background WAV upload stays offline/fast)
      AppHttpClient.setClientForTesting(
        _RecordingHttpClient((_) => http.Response('offline', 503)),
      );
      await SessionManager.instance.stopRecording();
      expect(SessionManager.instance.isRecording, isFalse);
      expect(channels[0].isClosed, isTrue);
    });

    test('pre-connect PCM ring buffer enforces byte cap, drops oldest chunks, and flushes newest audio on ready', () async {
      expect(GeminiLiveService.defaultMaxPreConnectBufferBytes, 320000);

      final readyCompleter = Completer<void>();
      late _ControlledWebSocketChannel channel;
      final live = GeminiLiveService(
        maxPreConnectBufferBytes: 1000,
        tokenProvider: ({bool forceRefresh = false}) async => 'tok',
        channelFactory: (uri, headers) {
          channel = _ControlledWebSocketChannel(readyCompleter: readyCompleter);
          return channel;
        },
      );
      addTearDown(live.disconnect);

      unawaited(live.connect(
        cloudRunUrl: 'https://omi.example.run.app',
        sessionId: 'sess_ring_cap',
      ));

      // State transitions to connecting synchronously so chunks buffer immediately
      expect(live.state, LiveTranscriptionState.connecting);

      // Push 4 chunks of 400 bytes each (1600B total > 1000B cap)
      // Chunks 1 (0x01) and 2 (0x02) must be dropped; chunks 3 (0x03) and 4 (0x04) kept (800B)
      live.sendPcmChunk(Uint8List(400)..fillRange(0, 400, 1));
      live.sendPcmChunk(Uint8List(400)..fillRange(0, 400, 2));
      live.sendPcmChunk(Uint8List(400)..fillRange(0, 400, 3));
      live.sendPcmChunk(Uint8List(400)..fillRange(0, 400, 4));

      expect(live.preConnectBufferedBytes, 800);
      expect(live.preConnectDroppedBytes, 800);

      readyCompleter.complete();
      await Future<void>.delayed(const Duration(milliseconds: 20));
      channel.serverSend(jsonEncode({'type': 'ready', 'sessionId': 'live-cap'}));
      await Future<void>.delayed(const Duration(milliseconds: 20));

      expect(live.preConnectBufferedBytes, 0);
      expect(channel.sentMessages, hasLength(1));
      final frame = jsonDecode(channel.sentMessages.first as String) as Map<String, dynamic>;
      final flushed = base64Decode(frame['audio'] as String);
      expect(flushed.length, 800);
      expect(flushed.sublist(0, 400).every((b) => b == 3), isTrue);
      expect(flushed.sublist(400, 800).every((b) => b == 4), isTrue);
    });

    test('stopRecording while WebSocket handshake is still in-flight cancels cleanly without leaking sockets or reconnecting', () async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'https://omi.example.run.app',
      });
      await SettingsService.instance.init();

      final readyCompleter = Completer<void>();
      final channels = <_ControlledWebSocketChannel>[];
      final pcmController = StreamController<List<int>>();
      addTearDown(pcmController.close);

      final live = GeminiLiveService(
        reconnectDelays: const [Duration(milliseconds: 10)],
        tokenProvider: ({bool forceRefresh = false}) async => 'tok',
        channelFactory: (uri, headers) {
          final ch = _ControlledWebSocketChannel(readyCompleter: readyCompleter);
          channels.add(ch);
          return ch;
        },
      );
      SessionManager.instance.setGeminiLiveForTesting(live);

      BleService.instance.setCurrentDeviceForTesting(
        OmiDeviceInfo(
          id: 'omi_dev_2',
          name: 'Omi CV1',
          isConnected: true,
        ),
      );

      final started = await SessionManager.instance.startRecording(
        pcmAudioStreamProvider: () => pcmController.stream,
        createSessionFn: (_) async => null,
        startForegroundServiceFn: () async => true,
      );
      expect(started, isTrue);

      // Wait for channelFactory to be invoked while channel.ready is still hanging
      await Future<void>.delayed(const Duration(milliseconds: 20));
      expect(channels, hasLength(1));
      pcmController.add(Uint8List(800));
      await Future<void>.delayed(const Duration(milliseconds: 10));
      expect(live.preConnectBufferedBytes, 800);

      // User stops recording BEFORE channel.ready resolves
      AppHttpClient.setClientForTesting(
        _RecordingHttpClient((_) => http.Response('offline', 503)),
      );
      await SessionManager.instance.stopRecording();
      expect(SessionManager.instance.isRecording, isFalse);
      expect(live.state, LiveTranscriptionState.disabled);
      expect(live.preConnectBufferedBytes, 0);

      // Now complete the stale channel.ready — it must close immediately and NOT reconnect or flush
      readyCompleter.complete();
      await Future<void>.delayed(const Duration(milliseconds: 50));

      expect(channels, hasLength(1), reason: 'Must not open any reconnect socket after stopRecording');
      expect(channels[0].isClosed, isTrue);
      expect(channels[0].sentMessages, isEmpty);
      expect(live.state, LiveTranscriptionState.disabled);
    });
  });

  group('Task 2: Pooled persistent http.Client across Flutter services', () {
    test('ApiClient, AuthService, and SettingsScreen route all HTTP calls (including MultipartRequest) through AppHttpClient', () async {
      final sampleSession = _makeSession('sess_pool_1');
      final recordingClient = _RecordingHttpClient((req) {
        final path = req.url.path;
        if (path.endsWith('/api/health')) {
          return http.Response(
            jsonEncode({'status': 'ok', 'version': '0.5.7'}),
            200,
          );
        }
        if (path.endsWith('/api/client-config')) {
          return http.Response(jsonEncode({'auth_disabled': true}), 200);
        }
        if (path == '/api/sessions' && req.method == 'GET') {
          return http.Response(jsonEncode([sampleSession.toJson()]), 200);
        }
        if (path == '/api/sessions' && req.method == 'POST') {
          return http.Response(jsonEncode(sampleSession.toJson()), 201);
        }
        if (path.endsWith('/audio') && req.method == 'POST') {
          return http.Response(jsonEncode(sampleSession.toJson()), 200);
        }
        if (path.endsWith('/segments') && req.method == 'POST') {
          return http.Response('{}', 200);
        }
        if (path.endsWith('/reprocess') && req.method == 'POST') {
          return http.Response(jsonEncode(sampleSession.toJson()), 200);
        }
        if (path == '/api/sessions/sess_pool_1' && req.method == 'GET') {
          return http.Response(jsonEncode(sampleSession.toJson()), 200);
        }
        if (path == '/api/sessions/sess_pool_1' && req.method == 'DELETE') {
          return http.Response('{}', 200);
        }
        return http.Response('not found', 404);
      });

      AppHttpClient.setClientForTesting(recordingClient);
      expect(ApiClient.instance.httpClient, same(recordingClient));

      const baseUrl = 'https://pooled.example.run.app';
      const tokenFn = _fakeTokenProvider;

      // Exercise every ApiClient method WITHOUT overriding httpGet/httpPost/httpDelete/sendRequest
      final created = await ApiClient.instance.createSessionDetailed(
        sampleSession,
        baseUrlOverride: baseUrl,
        tokenProvider: tokenFn,
      );
      expect(created.isSuccess, isTrue);

      final listed = await ApiClient.instance.listSessionsDetailed(
        baseUrlOverride: baseUrl,
        tokenProvider: tokenFn,
      );
      expect(listed.isSuccess, isTrue);

      final fetched = await ApiClient.instance.getSessionDetailed(
        sampleSession.id,
        baseUrlOverride: baseUrl,
        tokenProvider: tokenFn,
      );
      expect(fetched.isSuccess, isTrue);

      final saved = await ApiClient.instance.saveSegmentsDetailed(
        sampleSession.id,
        [Segment(speaker: 'Speaker 1', speakerId: 0, text: 'Hi', start: 0, end: 1)],
        baseUrlOverride: baseUrl,
        tokenProvider: tokenFn,
      );
      expect(saved.data, isTrue);

      final uploaded = await ApiClient.instance.uploadAudioDetailed(
        sampleSession.id,
        wavBytes: AudioDecoder.createWav(Uint8List(3200)),
        baseUrlOverride: baseUrl,
        tokenProvider: tokenFn,
      );
      expect(uploaded.isSuccess, isTrue);

      final reprocessed = await ApiClient.instance.reprocessSession(
        sampleSession.id,
        baseUrlOverride: baseUrl,
        tokenProvider: tokenFn,
      );
      expect(reprocessed.isSuccess, isTrue);

      final deleted = await ApiClient.instance.deleteSession(
        sampleSession.id,
        baseUrlOverride: baseUrl,
        tokenProvider: tokenFn,
      );
      expect(deleted, isTrue);

      // Exercise AuthService read-only probe, bootstrap, and configureFromBackend
      final probe = await AuthService.instance.probeBackend(baseUrl);
      expect(probe.isReady, isTrue);
      final boot = await AuthService.instance.bootstrapFromBackend(baseUrl);
      expect(boot.isReady, isTrue);
      final cfg = await AuthService.instance.configureFromBackend(baseUrl);
      expect(cfg, isTrue);

      // Verify MultipartRequest went through the shared client (not req.send())
      expect(
        recordingClient.requests.whereType<http.MultipartRequest>(),
        hasLength(1),
      );
      // 7 ApiClient calls + 2 probe + 2 bootstrap + 1 configureFromBackend = 12 requests
      expect(recordingClient.requests, hasLength(12));
      expect(recordingClient.closeCalls, 0, reason: 'Shared client must stay open for pooling');
    });

    test('lib/ has no top-level http.get/post/patch/delete or req.send() calls', () {
      final libDir = Directory('lib');
      final dartFiles = libDir
          .listSync(recursive: true)
          .whereType<File>()
          .where((f) => f.path.endsWith('.dart'));

      final disallowed = RegExp(r'\bhttp\.(get|post|patch|delete)\s*\(|\breq\.send\s*\(');
      final violations = <String>[];
      for (final file in dartFiles) {
        final content = file.readAsStringSync();
        if (disallowed.hasMatch(content)) {
          violations.add(file.path);
        }
      }
      expect(
        violations,
        isEmpty,
        reason: 'All HTTP calls in lib/ must use AppHttpClient.instance: $violations',
      );
    });
  });

  group('Task 3: SettingsScreen Test Connection read-only non-mutation', () {
    testWidgets('Test Connection probes another backend without signing out, mutating AuthService/SharedPreferences, clearing sessions, or changing cloudRunUrl', (tester) async {
      final initializedProjects = <String>[];
      int signOutCalls = 0;

      // Bootstrap and save Backend A (Firebase Project A)
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'https://proj-a.run.app',
      });
      await SettingsService.instance.init();
      await AuthService.instance.bootstrapFromBackend(
        'https://proj-a.run.app',
        httpGet: (uri) async {
          if (uri.path.endsWith('/api/health')) {
            return http.Response(jsonEncode({'status': 'ok', 'version': '0.5.6'}), 200);
          }
          return http.Response(jsonEncode(_firebaseConfigPayload('proj-a')), 200);
        },
        initializeFirebase: (opts) async => initializedProjects.add(opts.projectId),
        signOutFn: () async => signOutCalls++,
      );
      SessionManager.instance.updateCachedSession(_makeSession('sess_keep_me'));

      final prefs = await SharedPreferences.getInstance();
      final persistedBefore = prefs.getString('runtime_firebase_config');
      expect(persistedBefore, contains('proj-a'));
      expect(AuthService.instance.activeProjectId, 'proj-a');
      expect(SessionManager.instance.cachedSessions, hasLength(1));

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SettingsScreen(
            httpGet: (uri) async {
              if (uri.host == 'proj-b.run.app') {
                if (uri.path.endsWith('/api/health')) {
                  return http.Response(jsonEncode({'status': 'ok', 'version': '0.6.0'}), 200);
                }
                return http.Response(jsonEncode(_firebaseConfigPayload('proj-b')), 200);
              }
              if (uri.host == 'localhost') {
                if (uri.path.endsWith('/api/health')) {
                  return http.Response(jsonEncode({'status': 'ok', 'version': '0.6.0-dev'}), 200);
                }
                return http.Response(jsonEncode({'auth_disabled': true}), 200);
              }
              return http.Response(jsonEncode({'status': 'ok', 'version': '0.5.6'}), 200);
            },
            initializeFirebase: (opts) async => initializedProjects.add(opts.projectId),
          ),
        ),
      );
      await tester.pumpAndSettle();

      // 1. Test Connection against Backend B (different Firebase project)
      await tester.enterText(find.byType(TextField), 'https://proj-b.run.app');
      await tester.tap(find.text('Test Connection'));
      await tester.pumpAndSettle();

      // Status banner reports Backend B version + detected Firebase project
      expect(find.textContaining('0.6.0'), findsOneWidget);
      expect(find.textContaining('Firebase detected (proj-b)'), findsOneWidget);
      expect(find.textContaining('Tap Save Settings to apply'), findsOneWidget);

      // Saved state, active auth, persisted config, and cached sessions are UNTOUCHED
      expect(SettingsService.instance.cloudRunUrl, 'https://proj-a.run.app');
      expect(AuthService.instance.authMode, BackendAuthMode.firebaseConfigured);
      expect(AuthService.instance.activeProjectId, 'proj-a');
      expect(prefs.getString('runtime_firebase_config'), persistedBefore);
      expect(initializedProjects, ['proj-a']);
      expect(signOutCalls, 0);
      expect(SessionManager.instance.cachedSessions, hasLength(1));

      // 2. Test Connection against Local No-Auth backend
      await tester.enterText(find.byType(TextField), 'http://localhost:8080');
      await tester.tap(find.text('Test Connection'));
      await tester.pumpAndSettle();

      expect(find.textContaining('0.6.0-dev'), findsOneWidget);
      expect(find.textContaining('Local No-Auth Mode detected'), findsOneWidget);
      expect(SettingsService.instance.cloudRunUrl, 'https://proj-a.run.app');
      expect(AuthService.instance.authMode, BackendAuthMode.firebaseConfigured);
      expect(AuthService.instance.activeProjectId, 'proj-a');
      expect(prefs.getString('runtime_firebase_config'), persistedBefore);
      expect(SessionManager.instance.cachedSessions, hasLength(1));
    });
  });

  group('Task 4: HomeScreen SliverList virtualization & O(1) pending-upload lookup', () {
    testWidgets('HomeScreen uses CustomScrollView + SliverList to lazily build 100 conversation cards and show pending upload badges', (tester) async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'https://omi.example.run.app',
        'onboarding_skipped': true,
      });
      await SettingsService.instance.init();
      AuthService.instance.resetForTesting(mode: BackendAuthMode.localNoAuth);

      tester.view.physicalSize = const Size(400, 800);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      // Seed 100 sessions (most recent first: Session 0 .. Session 99)
      for (int i = 99; i >= 0; i--) {
        SessionManager.instance.updateCachedSession(
          _makeSession('sess_$i', title: 'Virtual Session #$i'),
        );
      }

      // Enqueue a pending WAV upload for sess_0 via finalizeStoppedSession (offline)
      await tester.runAsync(() async {
        final wavPath = '${tempDir.path}/sess_0.wav';
        final wavFile = File(wavPath);
        await wavFile.writeAsBytes(AudioDecoder.createWav(Uint8List(3200)));
        await SessionManager.instance.finalizeStoppedSession(
          session: _makeSession('sess_0', title: 'Virtual Session #0', status: SessionStatus.recording),
          wavFile: wavFile,
          liveTranscript: '',
          finishTime: DateTime.utc(2026, 12, 26, 12, 5, 0),
          durationSec: 10,
          apiConfigured: false,
        );
      });

      await tester.pumpWidget(
        _wrapWithScale(
          child: const HomeScreen(autoRefreshOnInit: false),
        ),
      );
      await tester.pump();

      // Uses CustomScrollView + SliverList (not eager Column)
      expect(find.byType(CustomScrollView), findsOneWidget);
      expect(find.byType(SliverList), findsOneWidget);

      // Top session is built and shows UPLOAD PENDING badge from O(1) map lookup
      expect(find.text('Virtual Session #0'), findsOneWidget);
      expect(find.text('UPLOAD PENDING'), findsOneWidget);

      // Tail session (#95) is NOT built yet because SliverList.builder virtualizes off-screen items
      expect(find.text('Virtual Session #95'), findsNothing);

      // Scrolling down materializes Virtual Session #95 cleanly
      await tester.scrollUntilVisible(
        find.text('Virtual Session #95'),
        500,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pump();
      expect(find.text('Virtual Session #95'), findsOneWidget);
    });
  });

  group('Task 5: Accessible Live Mode switcher & 48dp HomeScreen setup banner targets', () {
    testWidgets('HomeScreen exposes a >= 48dp tap/TalkBack-accessible Live Mode switcher that works at 200% text scaling', (tester) async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'https://omi.example.run.app',
        'onboarding_skipped': true,
      });
      await SettingsService.instance.init();

      tester.view.physicalSize = const Size(360, 800);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      final semantics = tester.ensureSemantics();
      try {
        await tester.pumpWidget(
          _wrapWithScale(
            textScale: 2.0,
            child: const HomeScreen(autoRefreshOnInit: false),
          ),
        );
        await tester.pump();

        expect(tester.takeException(), isNull);

        final switcherFinder = find.byKey(const Key('live_mode_switcher_button'));
        expect(switcherFinder, findsOneWidget);
        expect(find.text('Live Mode: Verbatim • Switch'), findsOneWidget);

        // Minimum 48dp Android touch target height
        final switcherSize = tester.getSize(switcherFinder);
        expect(switcherSize.height, greaterThanOrEqualTo(48));

        // Semantics exposes button role and hint for TalkBack/keyboard
        final semData = tester.getSemantics(switcherFinder).getSemanticsData();
        expect(semData.flagsCollection.isButton, isTrue);
        expect(semData.hint, contains('Verbatim'));

        // Single tap opens the Live Transcription Mode picker and switches to Smart
        await tester.tap(switcherFinder);
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
        expect(find.text('Live Transcription Mode'), findsOneWidget);

        final smartOptionFinder = find.text('Smart (Inline Self-Corrections)');
        await tester.ensureVisible(smartOptionFinder);
        await tester.pumpAndSettle();
        await tester.tap(smartOptionFinder);
        await tester.pumpAndSettle();

        expect(SettingsService.instance.liveTranscriptionMode, 'smart');
        expect(find.text('Live Mode: Smart • Switch'), findsOneWidget);
        expect(tester.takeException(), isNull);
      } finally {
        semantics.dispose();
      }
    });

    testWidgets('HomeScreen setup banner uses AccessibleStatusBanner with >= 48dp Set Up & Dismiss targets and >= 8dp spacing at 1.0x and 2.0x text scale', (tester) async {
      for (final scale in [1.0, 2.0]) {
        SharedPreferences.setMockInitialValues({'onboarding_skipped': true});
        await SettingsService.instance.init();

        tester.view.physicalSize = const Size(360, 800);
        tester.view.devicePixelRatio = 1.0;

        final semantics = tester.ensureSemantics();
        try {
          await tester.pumpWidget(
            _wrapWithScale(
              textScale: scale,
              child: HomeScreen(
                key: ValueKey('setup_banner_home_$scale'),
                autoRefreshOnInit: false,
              ),
            ),
          );
          await tester.pump();

          expect(tester.takeException(), isNull);

          final bannerFinder = find.byType(AccessibleStatusBanner);
          expect(bannerFinder, findsOneWidget);

          // Live region on status summary for TalkBack
          final liveSummaryFinder = find.descendant(
            of: bannerFinder,
            matching: find.byWidgetPredicate(
              (w) => w is Semantics && w.properties.liveRegion == true,
            ),
          );
          expect(liveSummaryFinder, findsOneWidget);

          final setUpFinder = find.ancestor(
            of: find.text('Set Up'),
            matching: find.byType(FilledButton),
          );
          final dismissFinder = find.byTooltip('Dismiss setup banner');

          expect(setUpFinder, findsOneWidget);
          expect(dismissFinder, findsOneWidget);

          final setUpRect = tester.getRect(setUpFinder);
          final dismissRect = tester.getRect(dismissFinder);

          expect(
            setUpRect.height,
            greaterThanOrEqualTo(48),
            reason: 'Set Up button must be >= 48dp tall at ${scale}x text scale',
          );
          expect(
            dismissRect.height,
            greaterThanOrEqualTo(48),
            reason: 'Dismiss button must be >= 48dp tall at ${scale}x text scale',
          );
          expect(
            dismissRect.width,
            greaterThanOrEqualTo(48),
            reason: 'Dismiss IconButton must be >= 48dp wide at ${scale}x text scale',
          );

          // Verify >= 8dp separation (either horizontal on same row or vertical if wrapped)
          final horizontalGap = dismissRect.left - setUpRect.right;
          final verticalGap = dismissRect.top - setUpRect.bottom;
          expect(
            horizontalGap >= 8 || verticalGap >= 8,
            isTrue,
            reason: 'Expected >= 8dp spacing between Set Up and Dismiss at ${scale}x '
                '(hGap=$horizontalGap, vGap=$verticalGap)',
          );

          // Dismiss works cleanly
          await tester.tap(dismissFinder);
          await tester.pump();
          expect(find.text('Backend not configured'), findsNothing);
        } finally {
          semantics.dispose();
          tester.view.resetPhysicalSize();
          tester.view.resetDevicePixelRatio();
        }
      }
    });
  });
}

Future<String?> _fakeTokenProvider({bool forceRefresh = false}) async => 'pooled-token';
