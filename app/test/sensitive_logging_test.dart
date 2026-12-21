import 'dart:async';
import 'dart:convert';

import 'package:firebase_auth/firebase_auth.dart';
import 'package:firebase_core/firebase_core.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import 'package:omi_pixel/main.dart' as app_main;
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/diagnostic_log_service.dart';
import 'package:omi_pixel/services/gemini_live_service.dart';

class _FakeWebSocketSink implements WebSocketSink {
  final List<dynamic> sentMessages;
  final void Function() onClose;
  final Completer<void> _done = Completer<void>();

  _FakeWebSocketSink(this.sentMessages, this.onClose);

  @override
  void add(dynamic data) {
    sentMessages.add(data);
  }

  @override
  void addError(Object error, [StackTrace? stackTrace]) {}

  @override
  Future addStream(Stream stream) async {
    await for (final item in stream) {
      add(item);
    }
  }

  @override
  Future close([int? closeCode, String? closeReason]) async {
    onClose();
    if (!_done.isCompleted) {
      _done.complete();
    }
  }

  @override
  Future get done => _done.future;
}

class _FakeWebSocketChannel implements WebSocketChannel {
  final StreamController<dynamic> _incoming = StreamController<dynamic>.broadcast();
  final List<dynamic> sentMessages = [];
  late final _FakeWebSocketSink _sink;

  _FakeWebSocketChannel() {
    _sink = _FakeWebSocketSink(sentMessages, () {
      if (!_incoming.isClosed) {
        _incoming.close();
      }
    });
  }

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
  Future<void> get ready => Future<void>.value();

  @override
  int? get closeCode => null;

  @override
  String? get closeReason => null;

  @override
  String? get protocol => null;

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _FakeUser extends Fake implements User {
  @override
  final String uid;

  @override
  final String? email;

  _FakeUser({required this.uid, required this.email});
}

class _FakeUserCredential extends Fake implements UserCredential {
  @override
  final User? user;

  _FakeUserCredential(this.user);
}

class _FakeOAuthCredential extends Fake implements OAuthCredential {}

class _FakeFirebaseAuth extends Fake implements FirebaseAuth {
  final User? _user;

  _FakeFirebaseAuth(this._user);

  @override
  User? get currentUser => _user;

  @override
  Future<UserCredential> signInWithProvider(AuthProvider provider) async {
    return _FakeUserCredential(_user);
  }

  @override
  Future<UserCredential> signInWithCredential(AuthCredential credential) async {
    return _FakeUserCredential(_user);
  }

  @override
  Future<void> signOut() async {}
}

void main() {
  group('Release debugPrint suppression', () {
    test('configureDebugPrintForMode suppresses debugPrint when isReleaseMode is true', () {
      final originalDebugPrint = debugPrint;
      addTearDown(() => debugPrint = originalDebugPrint);

      final captured = <String>[];
      debugPrint = (String? message, {int? wrapWidth}) {
        if (message != null) captured.add(message);
      };

      // Non-release mode keeps debugPrint active.
      app_main.configureDebugPrintForMode(isReleaseMode: false);
      debugPrint('debug-visible-message');
      expect(captured, contains('debug-visible-message'));

      // Release mode replaces debugPrint with a no-op.
      captured.clear();
      app_main.configureDebugPrintForMode(isReleaseMode: true);
      debugPrint('release-suppressed-message');
      expect(captured, isEmpty);
    });
  });

  group('GeminiLiveService transcript logging privacy', () {
    test('delivers canary transcripts on transcriptStream without leaking text to debugPrint', () async {
      const finalCanary = 'CANARY_LIVE_TRANSCRIPT_9f8a7b';
      const interimCanary = 'CANARY_INTERIM_TRANSCRIPT_1a2b3c';

      final originalDebugPrint = debugPrint;
      final capturedLogs = <String>[];
      debugPrint = (String? message, {int? wrapWidth}) {
        if (message != null) capturedLogs.add(message);
      };
      addTearDown(() => debugPrint = originalDebugPrint);

      await DiagnosticLogService.instance.resetForTesting();

      _FakeWebSocketChannel? channel;
      final live = GeminiLiveService(
        channelFactory: (uri, headers) {
          channel = _FakeWebSocketChannel();
          return channel!;
        },
        tokenProvider: ({bool forceRefresh = false}) async => 'fake-token',
        keepaliveInterval: Duration.zero,
        sessionRotationInterval: Duration.zero,
      );
      addTearDown(live.disconnect);

      final transcripts = <LiveTranscriptEvent>[];
      final sub = live.transcriptStream.listen(transcripts.add);
      addTearDown(sub.cancel);

      final ok = await live.connect(
        cloudRunUrl: 'https://omi.example.com',
        sessionId: 'sess_canary_privacy',
        autoReconnect: false,
      );
      expect(ok, isTrue);
      expect(channel, isNotNull);

      channel!.serverSend(jsonEncode({'type': 'ready', 'sessionId': 'sess_canary_privacy'}));
      channel!.serverSend(jsonEncode({
        'type': 'transcript',
        'text': interimCanary,
        'isFinal': false,
        'timestamp': 0.5,
      }));
      channel!.serverSend(jsonEncode({
        'type': 'transcript',
        'text': finalCanary,
        'isFinal': true,
        'timestamp': 1.0,
      }));

      await Future<void>.delayed(const Duration(milliseconds: 20));

      expect(transcripts, hasLength(2));
      expect(transcripts[0].text, interimCanary);
      expect(transcripts[0].isTurnComplete, isFalse);
      expect(transcripts[1].text, finalCanary);
      expect(transcripts[1].isTurnComplete, isTrue);

      final leakedDebugPrint = capturedLogs
          .where((line) => line.contains(finalCanary) || line.contains(interimCanary))
          .toList();
      expect(leakedDebugPrint, isEmpty);

      final leakedDiagnostic = DiagnosticLogService.instance.entries
          .where((line) => line.contains(finalCanary) || line.contains(interimCanary))
          .toList();
      expect(leakedDiagnostic, isEmpty);

      if (kDebugMode) {
        expect(
          capturedLogs.any((line) => line.contains('[GeminiLive] >>> [Final]') && line.contains('${finalCanary.length} chars')),
          isTrue,
        );
      }
    });
  });

  group('AuthService email logging privacy', () {
    const canaryEmail = 'canary.user.privacy@example.com';

    setUp(() {
      SharedPreferences.setMockInitialValues({});
      AuthService.instance.resetForTesting();
    });

    tearDown(() {
      AuthService.instance.resetForTesting();
    });

    test('AuthService.init never logs signed-in user email address', () async {
      final originalDebugPrint = debugPrint;
      final capturedLogs = <String>[];
      debugPrint = (String? message, {int? wrapWidth}) {
        if (message != null) capturedLogs.add(message);
      };
      addTearDown(() => debugPrint = originalDebugPrint);

      SharedPreferences.setMockInitialValues({
        'runtime_firebase_config': jsonEncode({
          'project_id': 'proj-privacy-test',
          'api_key': 'key-privacy-test',
          'app_id': '1:123:web:privacy',
          'messaging_sender_id': '123',
          'auth_disabled': false,
        }),
      });

      final fakeUser = _FakeUser(uid: 'opaque-uid-1', email: canaryEmail);
      final fakeAuth = _FakeFirebaseAuth(fakeUser);
      AuthService.instance.resetForTesting(authOverride: fakeAuth);

      await AuthService.instance.init(
        initializeFirebase: (FirebaseOptions options) async {},
      );

      expect(AuthService.instance.authMode, BackendAuthMode.firebaseConfigured);
      expect(AuthService.instance.currentUser?.email, canaryEmail);
      expect(
        capturedLogs.where((line) => line.contains(canaryEmail)),
        isEmpty,
      );
    });

    test('AuthService.signInWithGoogle never logs user email in runtime OAuth or native paths', () async {
      final originalDebugPrint = debugPrint;
      final capturedLogs = <String>[];
      debugPrint = (String? message, {int? wrapWidth}) {
        if (message != null) capturedLogs.add(message);
      };
      addTearDown(() => debugPrint = originalDebugPrint);

      final fakeUser = _FakeUser(uid: 'opaque-uid-2', email: canaryEmail);
      final fakeAuth = _FakeFirebaseAuth(fakeUser);

      // 1. Runtime browser OAuth path (_usedRuntimeConfig = true)
      AuthService.instance.resetForTesting(
        mode: BackendAuthMode.firebaseConfigured,
        isAvailable: true,
        usedRuntimeConfig: true,
        authOverride: fakeAuth,
      );

      final oauthCred = await AuthService.instance.signInWithGoogle();
      expect(oauthCred?.user?.email, canaryEmail);
      expect(
        capturedLogs.where((line) => line.contains(canaryEmail)),
        isEmpty,
      );

      // 2. Native GoogleSignIn credential path (_usedRuntimeConfig = false)
      capturedLogs.clear();
      AuthService.instance.resetForTesting(
        mode: BackendAuthMode.firebaseConfigured,
        isAvailable: true,
        usedRuntimeConfig: false,
        authOverride: fakeAuth,
        nativeCredentialProvider: () async => _FakeOAuthCredential(),
      );

      final nativeCred = await AuthService.instance.signInWithGoogle();
      expect(nativeCred?.user?.email, canaryEmail);
      expect(
        capturedLogs.where((line) => line.contains(canaryEmail)),
        isEmpty,
      );
    });
  });
}
