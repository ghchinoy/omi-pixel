import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:firebase_core/firebase_core.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import 'package:omi_pixel/models/backend_access_status.dart';
import 'package:omi_pixel/models/segment.dart';
import 'package:omi_pixel/models/session.dart';
import 'package:omi_pixel/services/api_client.dart';
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/gemini_live_service.dart';
import 'package:omi_pixel/services/session_cache_store.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/home_screen.dart';
import 'package:omi_pixel/ui/live_screen.dart';
import 'package:omi_pixel/ui/setup_wizard_screen.dart';

Session _sampleSession(String id, {String title = 'Test Session'}) {
  final now = DateTime.utc(2026, 12, 20, 12, 0, 0);
  return Session(
    id: id,
    deviceId: 'omi_1',
    title: title,
    status: SessionStatus.completed,
    startedAt: now,
    createdAt: now,
  );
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

Future<http.Response> Function(Uri uri) _mockBootstrapHttp({
  required Map<String, dynamic> clientConfig,
  String version = '0.5.2',
}) {
  return (Uri uri) async {
    if (uri.path.endsWith('/api/health')) {
      return http.Response(
        jsonEncode({'status': 'ok', 'service': 'omi-pixel', 'version': version}),
        200,
      );
    }
    if (uri.path.endsWith('/api/client-config')) {
      return http.Response(jsonEncode(clientConfig), 200);
    }
    return http.Response('not found', 404);
  };
}

class _AuthTestWebSocketSink implements WebSocketSink {
  final Completer<void> _done = Completer<void>();

  @override
  void add(dynamic data) {}

  @override
  void addError(Object error, [StackTrace? stackTrace]) {}

  @override
  Future addStream(Stream stream) async {}

  @override
  Future close([int? closeCode, String? closeReason]) async {
    if (!_done.isCompleted) _done.complete();
  }

  @override
  Future get done => _done.future;
}

class _AuthTestWebSocketChannel implements WebSocketChannel {
  final StreamController<dynamic> _incoming = StreamController<dynamic>.broadcast();
  final _AuthTestWebSocketSink _sink = _AuthTestWebSocketSink();
  final Object? readyError;

  _AuthTestWebSocketChannel({this.readyError});

  void serverSend(dynamic data) {
    if (!_incoming.isClosed) _incoming.add(data);
  }

  @override
  Stream<dynamic> get stream => _incoming.stream;

  @override
  WebSocketSink get sink => _sink;

  @override
  Future<void> get ready =>
      readyError != null ? Future<void>.error(readyError!) : Future<void>.value();

  @override
  int? get closeCode => null;

  @override
  String? get closeReason => null;

  @override
  String? get protocol => null;

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

void main() {
  late Directory cacheTempDir;
  late SessionCacheStore cacheStore;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    await SettingsService.instance.init();
    AuthService.instance.resetForTesting();
    cacheTempDir = await Directory.systemTemp.createTemp('omi_auth_cache_test_');
    cacheStore = SessionCacheStore(baseDirProvider: () async => cacheTempDir);
    SessionManager.instance.setCacheStoreForTesting(cacheStore);
    await SessionManager.instance.clearCachedSessions();
    SessionManager.instance.setBackendAccessStatusForTesting(
      const BackendAccessStatus.unknown(),
    );
    SessionManager.instance.setLiveTranscriptionStateForTesting(
      LiveTranscriptionState.disabled,
    );
  });

  tearDown(() async {
    await SessionManager.instance.flushCacheWritesForTesting();
    SessionManager.instance.setCacheStoreForTesting(SessionCacheStore());
    if (await cacheTempDir.exists()) {
      await cacheTempDir.delete(recursive: true);
    }
  });

  group('ApiClient HTTP 401 single-retry and typed auth results', () {
    test('createSessionDetailed retries once with forceRefresh=true on HTTP 401 and returns typed 401/403', () async {
      final session = _sampleSession('sess_create_1');
      final refreshFlags = <bool>[];
      int attempts = 0;

      // 1. 401 -> refresh -> 201 succeeds
      final recovered = await ApiClient.instance.createSessionDetailed(
        session,
        baseUrlOverride: 'https://omi.example.run.app',
        emailOverride: 'dev@example.com',
        tokenProvider: ({bool forceRefresh = false}) async {
          refreshFlags.add(forceRefresh);
          return forceRefresh ? 'fresh-token' : 'stale-token';
        },
        httpPost: (url, {headers, body}) async {
          attempts++;
          if (attempts == 1) {
            expect(headers?['Authorization'], 'Bearer stale-token');
            return http.Response('{"error":"Unauthorized: token expired"}', 401);
          }
          expect(headers?['Authorization'], 'Bearer fresh-token');
          return http.Response(jsonEncode(session.toJson()), 201);
        },
      );

      expect(recovered.isSuccess, isTrue);
      expect(recovered.data?.id, 'sess_create_1');
      expect(recovered.accessStatus.isAuthorized, isTrue);
      expect(refreshFlags, [false, true]);
      expect(attempts, 2);

      // 2. Repeated 401 surfaces typed unauthenticated
      attempts = 0;
      refreshFlags.clear();
      final unauth = await ApiClient.instance.createSessionDetailed(
        session,
        baseUrlOverride: 'https://omi.example.run.app',
        emailOverride: 'dev@example.com',
        tokenProvider: ({bool forceRefresh = false}) async {
          refreshFlags.add(forceRefresh);
          return 'bad-token';
        },
        httpPost: (url, {headers, body}) async {
          attempts++;
          return http.Response('{"error":"Unauthorized: invalid token"}', 401);
        },
      );

      expect(unauth.isSuccess, isFalse);
      expect(unauth.data, isNull);
      expect(unauth.accessStatus.state, BackendAccessState.unauthenticated);
      expect(unauth.accessStatus.statusCode, 401);
      expect(refreshFlags, [false, true]);
      expect(attempts, 2);

      // 3. HTTP 403 surfaces typed forbidden without extra retry
      attempts = 0;
      final forbidden = await ApiClient.instance.createSessionDetailed(
        session,
        baseUrlOverride: 'https://omi.example.run.app',
        tokenProvider: ({bool forceRefresh = false}) async => 'valid-token',
        httpPost: (url, {headers, body}) async {
          attempts++;
          return http.Response(
            '{"error":"Forbidden: account \\"newuser@example.com\\" is not on the authorized users allowlist"}',
            403,
          );
        },
      );

      expect(forbidden.isSuccess, isFalse);
      expect(forbidden.accessStatus.state, BackendAccessState.forbidden);
      expect(forbidden.accessStatus.statusCode, 403);
      expect(forbidden.accessStatus.email, 'newuser@example.com');
      expect(forbidden.accessStatus.authorizeCommand, 'make authorize EMAIL=newuser@example.com');
      expect(attempts, 1);
    });

    test('listSessionsDetailed retries once with forceRefresh=true on HTTP 401 and surfaces 401/403', () async {
      final refreshFlags = <bool>[];
      int attempts = 0;

      final recovered = await ApiClient.instance.listSessionsDetailed(
        baseUrlOverride: 'https://omi.example.run.app',
        tokenProvider: ({bool forceRefresh = false}) async {
          refreshFlags.add(forceRefresh);
          return forceRefresh ? 'fresh-tok' : 'expired-tok';
        },
        httpGet: (url, {headers}) async {
          attempts++;
          if (attempts == 1) {
            return http.Response('{"error":"Unauthorized"}', 401);
          }
          return http.Response(jsonEncode([_sampleSession('sess_list_1').toJson()]), 200);
        },
      );

      expect(recovered.isSuccess, isTrue);
      expect(recovered.data, hasLength(1));
      expect(refreshFlags, [false, true]);

      final forbidden = await ApiClient.instance.listSessionsDetailed(
        baseUrlOverride: 'https://omi.example.run.app',
        emailOverride: 'blocked@example.com',
        tokenProvider: ({bool forceRefresh = false}) async => 'tok',
        httpGet: (url, {headers}) async => http.Response(
          '{"error":"Forbidden: account \\"blocked@example.com\\" is not on the authorized users allowlist"}',
          403,
        ),
      );
      expect(forbidden.accessStatus.isForbidden, isTrue);
      expect(forbidden.accessStatus.statusCode, 403);
      expect(forbidden.accessStatus.email, 'blocked@example.com');
    });

    test('getSessionDetailed retries once with forceRefresh=true on HTTP 401 and surfaces 401/403', () async {
      final refreshFlags = <bool>[];
      int attempts = 0;

      final recovered = await ApiClient.instance.getSessionDetailed(
        'sess_get_1',
        baseUrlOverride: 'https://omi.example.run.app',
        tokenProvider: ({bool forceRefresh = false}) async {
          refreshFlags.add(forceRefresh);
          return forceRefresh ? 'fresh-tok' : 'expired-tok';
        },
        httpGet: (url, {headers}) async {
          attempts++;
          if (attempts == 1) {
            return http.Response('{"error":"Unauthorized"}', 401);
          }
          return http.Response(jsonEncode(_sampleSession('sess_get_1').toJson()), 200);
        },
      );

      expect(recovered.isSuccess, isTrue);
      expect(recovered.data?.id, 'sess_get_1');
      expect(refreshFlags, [false, true]);

      final rejected401 = await ApiClient.instance.getSessionDetailed(
        'sess_get_1',
        baseUrlOverride: 'https://omi.example.run.app',
        tokenProvider: ({bool forceRefresh = false}) async => 'bad',
        httpGet: (url, {headers}) async =>
            http.Response('{"error":"Unauthorized"}', 401),
      );
      expect(rejected401.accessStatus.isUnauthenticated, isTrue);
      expect(rejected401.accessStatus.statusCode, 401);
    });

    test('saveSegmentsDetailed retries once with forceRefresh=true on HTTP 401 and surfaces 401/403', () async {
      final refreshFlags = <bool>[];
      int attempts = 0;
      final segments = [
        Segment(
          speaker: 'Speaker 1',
          speakerId: 0,
          text: 'Hello world',
          start: 0.0,
          end: 2.0,
        ),
      ];

      final recovered = await ApiClient.instance.saveSegmentsDetailed(
        'sess_seg_1',
        segments,
        title: 'Demo',
        baseUrlOverride: 'https://omi.example.run.app',
        tokenProvider: ({bool forceRefresh = false}) async {
          refreshFlags.add(forceRefresh);
          return forceRefresh ? 'fresh-tok' : 'expired-tok';
        },
        httpPost: (url, {headers, body}) async {
          attempts++;
          if (attempts == 1) {
            return http.Response('{"error":"Unauthorized"}', 401);
          }
          return http.Response('{}', 200);
        },
      );

      expect(recovered.isSuccess, isTrue);
      expect(recovered.data, isTrue);
      expect(refreshFlags, [false, true]);

      final forbidden = await ApiClient.instance.saveSegmentsDetailed(
        'sess_seg_1',
        segments,
        baseUrlOverride: 'https://omi.example.run.app',
        tokenProvider: ({bool forceRefresh = false}) async => 'tok',
        httpPost: (url, {headers, body}) async => http.Response(
          '{"error":"Forbidden: account \\"deny@example.com\\" is not on the authorized users allowlist"}',
          403,
        ),
      );
      expect(forbidden.isSuccess, isFalse);
      expect(forbidden.data, isFalse);
      expect(forbidden.accessStatus.isForbidden, isTrue);
      expect(forbidden.accessStatus.email, 'deny@example.com');
    });
  });

  group('SessionManager auth status stream and cache clearing', () {
    test('refreshSessions emits typed transitions, replaces cache on HTTP 200 empty list, and does not mask 401/403', () async {
      final sm = SessionManager.instance;
      final emittedStatuses = <BackendAccessStatus>[];
      final sub = sm.backendAccessStatusStream.listen(emittedStatuses.add);
      addTearDown(sub.cancel);

      // Seed cache with a prior session
      sm.updateCachedSession(_sampleSession('sess_old', title: 'Old Cached'));
      expect(sm.cachedSessions, hasLength(1));

      // 1. HTTP 403 emits forbidden without masking as empty list
      final status403 = await sm.refreshSessions(
        isApiConfigured: true,
        listSessionsDetailed: () async => const ApiResult<List<Session>>(
          accessStatus: BackendAccessStatus.forbidden(
            statusCode: 403,
            email: 'alice@example.com',
            message: 'Forbidden',
          ),
        ),
      );
      expect(status403.isForbidden, isTrue);
      expect(sm.backendAccessStatus.isForbidden, isTrue);
      expect(sm.backendAccessStatus.email, 'alice@example.com');

      // 2. HTTP 401 emits unauthenticated
      final status401 = await sm.refreshSessions(
        isApiConfigured: true,
        listSessionsDetailed: () async => const ApiResult<List<Session>>(
          accessStatus: BackendAccessStatus.unauthenticated(
            statusCode: 401,
            message: 'Unauthorized',
          ),
        ),
      );
      expect(status401.isUnauthenticated, isTrue);
      expect(status401.statusCode, 401);

      // 3. HTTP 200 with empty list accurately replaces _cachedSessions & persisted index
      final status200Empty = await sm.refreshSessions(
        isApiConfigured: true,
        listSessionsDetailed: () async => const ApiResult<List<Session>>(
          data: [],
          accessStatus: BackendAccessStatus.authorized(statusCode: 200),
        ),
      );
      expect(status200Empty.isAuthorized, isTrue);
      expect(sm.cachedSessions, isEmpty);
      expect(await cacheStore.loadIndex(), isEmpty);
      expect(await cacheStore.loadDetail('sess_old'), isNull);

      expect(
        emittedStatuses.map((s) => s.state).toList(),
        [
          BackendAccessState.forbidden,
          BackendAccessState.unauthenticated,
          BackendAccessState.authorized,
        ],
      );
    });

    test('sign-out, backend switch, and clearRuntimeConfig clear _cachedSessions and persisted cache', () async {
      final sm = SessionManager.instance;
      final prefs = await SharedPreferences.getInstance();

      // 1. Sign out clears cached sessions
      sm.updateCachedSession(_sampleSession('sess_a'));
      await sm.flushCacheWritesForTesting();
      expect(sm.cachedSessions, hasLength(1));
      expect(await cacheStore.loadIndex(), hasLength(1));
      expect(await cacheStore.loadDetail('sess_a'), isNotNull);

      await AuthService.instance.signOut();
      expect(sm.cachedSessions, isEmpty);
      expect(await cacheStore.loadIndex(), isEmpty);
      expect(await cacheStore.loadDetail('sess_a'), isNull);
      expect(prefs.getString('local_sessions_cache'), isNull);

      // 2. Switching backend from Project A to Project B clears cached sessions
      await AuthService.instance.bootstrapFromBackend(
        'https://proj-a.run.app',
        httpGet: _mockBootstrapHttp(clientConfig: _firebaseConfigPayload('proj-a')),
        initializeFirebase: (FirebaseOptions opts) async {},
        signOutFn: () async {},
      );
      sm.updateCachedSession(_sampleSession('sess_proj_a'));
      await sm.flushCacheWritesForTesting();
      expect(sm.cachedSessions, hasLength(1));
      expect(await cacheStore.loadDetail('sess_proj_a'), isNotNull);

      await AuthService.instance.bootstrapFromBackend(
        'https://proj-b.run.app',
        httpGet: _mockBootstrapHttp(clientConfig: _firebaseConfigPayload('proj-b')),
        initializeFirebase: (FirebaseOptions opts) async {},
        signOutFn: () async {},
      );
      expect(sm.cachedSessions, isEmpty);
      expect(await cacheStore.loadIndex(), isEmpty);
      expect(await cacheStore.loadDetail('sess_proj_a'), isNull);
      expect(prefs.getString('local_sessions_cache'), isNull);

      // 3. clearRuntimeConfig clears cached sessions
      sm.updateCachedSession(_sampleSession('sess_proj_b'));
      await sm.flushCacheWritesForTesting();
      expect(sm.cachedSessions, hasLength(1));

      await AuthService.instance.clearRuntimeConfig(signOutFn: () async {});
      expect(sm.cachedSessions, isEmpty);
      expect(await cacheStore.loadIndex(), isEmpty);
      expect(await cacheStore.loadDetail('sess_proj_b'), isNull);
      expect(prefs.getString('local_sessions_cache'), isNull);

      // 4. Switching Firebase -> localNoAuth clears cache AFTER updating authMode
      // and never transiently emits unauthenticated.
      await AuthService.instance.bootstrapFromBackend(
        'https://proj-c.run.app',
        httpGet: _mockBootstrapHttp(clientConfig: _firebaseConfigPayload('proj-c')),
        initializeFirebase: (FirebaseOptions opts) async {},
        signOutFn: () async {},
      );
      sm.updateCachedSession(_sampleSession('sess_proj_c'));
      await sm.flushCacheWritesForTesting();

      final emittedDuringSwitch = <BackendAccessState>[];
      final switchSub = sm.backendAccessStatusStream.listen((s) => emittedDuringSwitch.add(s.state));
      addTearDown(switchSub.cancel);

      await AuthService.instance.bootstrapFromBackend(
        'http://localhost:8080',
        httpGet: _mockBootstrapHttp(clientConfig: {'auth_disabled': true}),
        signOutFn: () async {},
      );
      await sm.flushCacheWritesForTesting();

      expect(AuthService.instance.authMode, BackendAuthMode.localNoAuth);
      expect(sm.cachedSessions, isEmpty);
      expect(await cacheStore.loadIndex(), isEmpty);
      expect(await cacheStore.loadDetail('sess_proj_c'), isNull);
      expect(prefs.getString('local_sessions_cache'), isNull);
      expect(emittedDuringSwitch, isNot(contains(BackendAccessState.unauthenticated)));
      expect(sm.backendAccessStatus.state, BackendAccessState.unknown);
    });
  });

  group('GeminiLiveService HTTP 401/403 WebSocket auth handling', () {
    test('retries once with forceRefresh=true on HTTP 401 and connects when refreshed token succeeds', () async {
      final refreshCalls = <bool>[];
      int connectAttempts = 0;
      _AuthTestWebSocketChannel? successChannel;

      final live = GeminiLiveService(
        reconnectDelays: const [Duration(milliseconds: 10)],
        tokenProvider: ({bool forceRefresh = false}) async {
          refreshCalls.add(forceRefresh);
          return forceRefresh ? 'fresh-ws-token' : 'expired-ws-token';
        },
        channelFactory: (uri, headers) {
          connectAttempts++;
          if (connectAttempts == 1) {
            expect(headers?['Authorization'], 'Bearer expired-ws-token');
            return _AuthTestWebSocketChannel(
              readyError: WebSocketChannelException.from(
                const WebSocketException(
                  "Connection to 'https://omi.example.com/api/live' was not upgraded to websocket, HTTP status code: 401",
                ),
              ),
            );
          }
          expect(headers?['Authorization'], 'Bearer fresh-ws-token');
          successChannel = _AuthTestWebSocketChannel();
          return successChannel!;
        },
      );
      addTearDown(live.disconnect);

      final connected = await live.connect(
        cloudRunUrl: 'https://omi.example.com',
        sessionId: 'sess_ws_401_recover',
      );
      expect(connected, isTrue);
      expect(connectAttempts, 2);
      expect(refreshCalls, [false, true]);

      successChannel!.serverSend(jsonEncode({'type': 'ready', 'sessionId': 'v1'}));
      await Future<void>.delayed(const Duration(milliseconds: 10));
      expect(live.state, LiveTranscriptionState.connected);
      expect(live.authErrorStatus, isNull);
    });

    test('stops reconnecting on repeated HTTP 401 and emits authError state', () async {
      int connectAttempts = 0;
      final refreshCalls = <bool>[];

      final live = GeminiLiveService(
        reconnectDelays: const [Duration(milliseconds: 10)],
        tokenProvider: ({bool forceRefresh = false}) async {
          refreshCalls.add(forceRefresh);
          return 'still-bad-token';
        },
        channelFactory: (uri, headers) {
          connectAttempts++;
          return _AuthTestWebSocketChannel(
            readyError: WebSocketChannelException.from(
              const WebSocketException(
                "Connection to 'https://omi.example.com/api/live' was not upgraded to websocket, HTTP status code: 401",
              ),
            ),
          );
        },
      );
      addTearDown(live.disconnect);

      final ok = await live.connect(
        cloudRunUrl: 'https://omi.example.com',
        sessionId: 'sess_ws_401_fail',
      );
      expect(ok, isFalse);
      expect(connectAttempts, 2);
      expect(refreshCalls, [false, true]);
      expect(live.state, LiveTranscriptionState.authError);
      expect(live.authErrorStatus?.isUnauthenticated, isTrue);
      expect(live.authErrorStatus?.statusCode, 401);

      // Ensure no further background reconnects fire
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(connectAttempts, 2);
    });

    test('stops reconnecting immediately on HTTP 403 without retry and emits authError state', () async {
      int connectAttempts = 0;

      final live = GeminiLiveService(
        reconnectDelays: const [Duration(milliseconds: 10)],
        tokenProvider: ({bool forceRefresh = false}) async => 'valid-token',
        channelFactory: (uri, headers) {
          connectAttempts++;
          return _AuthTestWebSocketChannel(
            readyError: WebSocketChannelException.from(
              const WebSocketException(
                "Connection to 'https://omi.example.com/api/live' was not upgraded to websocket, HTTP status code: 403",
              ),
            ),
          );
        },
      );
      addTearDown(live.disconnect);

      final ok = await live.connect(
        cloudRunUrl: 'https://omi.example.com',
        sessionId: 'sess_ws_403',
      );
      expect(ok, isFalse);
      expect(connectAttempts, 1);
      expect(live.state, LiveTranscriptionState.authError);
      expect(live.authErrorStatus?.isForbidden, isTrue);
      expect(live.authErrorStatus?.statusCode, 403);

      // Ensure no further background reconnects fire
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(connectAttempts, 1);
    });

    test('extractHttpAuthStatusCode matches explicit HTTP auth patterns and ignores 401/403 in URLs, ports, session IDs, or errnos', () {
      // Positive explicit HTTP status patterns
      expect(
        GeminiLiveService.extractHttpAuthStatusCode(
          const WebSocketException(
            "Connection to 'https://omi.example.com/api/live' was not upgraded to websocket, HTTP status code: 401",
          ),
        ),
        401,
      );
      expect(
        GeminiLiveService.extractHttpAuthStatusCode('HTTP/1.1 403 Forbidden'),
        403,
      );
      expect(
        GeminiLiveService.extractHttpAuthStatusCode('HTTP/2 401'),
        401,
      );
      expect(
        GeminiLiveService.extractHttpAuthStatusCode('Unexpected status code: 401'),
        401,
      );
      expect(
        GeminiLiveService.extractHttpAuthStatusCode('401 Unauthorized'),
        401,
      );
      expect(
        GeminiLiveService.extractHttpAuthStatusCode('403 Forbidden'),
        403,
      );

      // Negative cases that must NOT be misclassified as HTTP 401/403
      expect(
        GeminiLiveService.extractHttpAuthStatusCode(
          const SocketException(
            "Failed host lookup: 'omi-403-uc.a.run.app'",
          ),
        ),
        isNull,
      );
      expect(
        GeminiLiveService.extractHttpAuthStatusCode(
          "Connection to 'https://omi-403-uc.a.run.app/api/live?session=sess-401' timed out",
        ),
        isNull,
      );
      expect(
        GeminiLiveService.extractHttpAuthStatusCode(
          'SocketException: Connection refused (OS Error: Connection refused, errno = 401), address = 127.0.0.1, port = 403',
        ),
        isNull,
      );
      expect(
        GeminiLiveService.extractHttpAuthStatusCode(
          const WebSocketException(
            "Connection to 'https://omi-403-uc.a.run.app/api/live' was not upgraded to websocket, HTTP status code: 503",
          ),
        ),
        isNull,
      );
    });

    test('transient socket error on URL containing 403 does not trigger authError and keeps reconnecting', () async {
      int connectAttempts = 0;

      final live = GeminiLiveService(
        reconnectDelays: const [Duration(milliseconds: 10)],
        tokenProvider: ({bool forceRefresh = false}) async => 'valid-token',
        channelFactory: (uri, headers) {
          connectAttempts++;
          return _AuthTestWebSocketChannel(
            readyError: WebSocketChannelException.from(
              const SocketException(
                "Connection failed to https://omi-403-uc.a.run.app/api/live",
              ),
            ),
          );
        },
      );
      addTearDown(live.disconnect);

      final ok = await live.connect(
        cloudRunUrl: 'https://omi-403-uc.a.run.app',
        sessionId: 'sess-401',
      );
      expect(ok, isFalse);
      expect(live.state, LiveTranscriptionState.reconnecting);
      expect(live.authErrorStatus, isNull);

      await Future<void>.delayed(const Duration(milliseconds: 35));
      expect(connectAttempts, greaterThan(1));
      expect(live.state, isNot(LiveTranscriptionState.authError));
    });
  });

  group('SetupWizardScreen Step 2 verification widget tests', () {
    testWidgets('stays on Step 2 and displays make authorize EMAIL=... on HTTP 403, then advances on Retry', (tester) async {
      var allowAuthorized = false;
      int signOutCalls = 0;

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SetupWizardScreen(
            httpGet: _mockBootstrapHttp(clientConfig: _firebaseConfigPayload('selfhost-proj')),
            initializeFirebase: (opts) async {},
            signInWithGoogle: () async => null,
            currentUserEmail: () => 'selfhoster@example.com',
            signOut: () async => signOutCalls++,
            verifyAccess: () async {
              if (!allowAuthorized) {
                return const BackendAccessStatus.forbidden(
                  statusCode: 403,
                  email: 'selfhoster@example.com',
                  message:
                      'Forbidden: account "selfhoster@example.com" is not on the authorized users allowlist',
                );
              }
              return const BackendAccessStatus.authorized(
                statusCode: 200,
                email: 'selfhoster@example.com',
              );
            },
          ),
        ),
      );
      await tester.pump();

      // Step 1 -> Connect backend -> Step 2
      await tester.enterText(find.byType(TextField), 'https://selfhost.run.app');
      await tester.tap(find.text('Connect & Continue'));
      await tester.pumpAndSettle();

      expect(find.text('Sign In with Google'), findsOneWidget);

      // Tap Sign in with Google -> verifyAccess returns HTTP 403 -> stay on Step 2
      await tester.tap(find.text('Sign in with Google'));
      await tester.pumpAndSettle();

      expect(find.byType(HomeScreen), findsNothing);
      expect(find.text('Access Denied'), findsOneWidget);
      expect(find.textContaining('selfhoster@example.com'), findsWidgets);
      expect(find.text('make authorize EMAIL=selfhoster@example.com'), findsOneWidget);
      expect(find.text('Retry Verification'), findsOneWidget);
      expect(find.text('Sign Out'), findsOneWidget);

      // Now simulate user running make authorize and tapping Retry Verification
      allowAuthorized = true;
      await tester.tap(find.text('Retry Verification'));
      await tester.pumpAndSettle();

      expect(find.byType(HomeScreen), findsOneWidget);
      expect(signOutCalls, 0);
    });
  });

  group('HomeScreen auth & allowlist banner widget tests', () {
    testWidgets('shows Sign In Required, Re-sign In Required (401), and Access Denied (403) banners in Firebase mode', (tester) async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'https://my-omi.run.app',
      });
      await SettingsService.instance.init();
      AuthService.instance.resetForTesting(
        mode: BackendAuthMode.firebaseConfigured,
        isAvailable: true,
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const HomeScreen(autoRefreshOnInit: false),
        ),
      );
      await tester.pump();

      // 1. Signed-out state
      expect(find.text('Sign In Required'), findsOneWidget);
      expect(find.text('Sign In'), findsOneWidget);
      expect(find.text('Settings'), findsOneWidget);
      expect(find.text('No conversations recorded yet.'), findsNothing);
      expect(find.text('Sign in to load your conversations.'), findsOneWidget);

      // 2. HTTP 401 state
      SessionManager.instance.setBackendAccessStatusForTesting(
        const BackendAccessStatus.unauthenticated(
          statusCode: 401,
          message: 'Unauthorized: token expired',
        ),
      );
      await tester.pump();
      await tester.pump();

      expect(find.text('Re-sign In Required'), findsOneWidget);
      expect(find.text('Sign In'), findsOneWidget);
      expect(find.text('Retry'), findsOneWidget);

      // 3. HTTP 403 state
      SessionManager.instance.setBackendAccessStatusForTesting(
        const BackendAccessStatus.forbidden(
          statusCode: 403,
          email: 'alice@example.com',
          message:
              'Forbidden: account "alice@example.com" is not on the authorized users allowlist',
        ),
      );
      await tester.pump();
      await tester.pump();

      expect(find.text('Access Denied — Not Allowlisted'), findsOneWidget);
      expect(find.text('make authorize EMAIL=alice@example.com'), findsOneWidget);
      expect(find.text('Copy Command'), findsOneWidget);
      expect(find.text('Retry'), findsOneWidget);
    });

    testWidgets('hides auth and allowlist banners in Local No-Auth Mode', (tester) async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'http://localhost:8080',
      });
      await SettingsService.instance.init();
      AuthService.instance.resetForTesting(
        mode: BackendAuthMode.localNoAuth,
        isAvailable: false,
      );
      SessionManager.instance.setBackendAccessStatusForTesting(
        const BackendAccessStatus.unauthenticated(statusCode: 401),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const HomeScreen(autoRefreshOnInit: false),
        ),
      );
      await tester.pump();

      expect(find.text('Sign In Required'), findsNothing);
      expect(find.text('Re-sign In Required'), findsNothing);
      expect(find.text('Access Denied — Not Allowlisted'), findsNothing);
      expect(find.text('No conversations recorded yet.'), findsOneWidget);
    });

    testWidgets('empty-state copy reacts when authModeNotifier switches from Firebase to Local No-Auth', (tester) async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'https://my-omi.run.app',
      });
      await SettingsService.instance.init();
      AuthService.instance.resetForTesting(
        mode: BackendAuthMode.firebaseConfigured,
        isAvailable: true,
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const HomeScreen(autoRefreshOnInit: false),
        ),
      );
      await tester.pump();

      expect(find.text('Sign in to load your conversations.'), findsOneWidget);
      expect(find.text('No conversations recorded yet.'), findsNothing);

      // Switch authModeNotifier to localNoAuth without recreating HomeScreen
      AuthService.instance.resetForTesting(
        mode: BackendAuthMode.localNoAuth,
        isAvailable: false,
      );
      await tester.pump();

      expect(find.text('Sign in to load your conversations.'), findsNothing);
      expect(find.text('No conversations recorded yet.'), findsOneWidget);
    });
  });

  group('LiveScreen auth-blocked banner widget tests', () {
    testWidgets('shows auth-blocked banner on LiveTranscriptionState.authError while BLE recording stays active', (tester) async {
      final sm = SessionManager.instance;
      sm.setRecordingStateForTesting(true, elapsedSeconds: 12);
      sm.setLiveTranscriptionStateForTesting(
        LiveTranscriptionState.authError,
        authError: const BackendAccessStatus.forbidden(
          statusCode: 403,
          email: 'bob@example.com',
        ),
      );
      addTearDown(() {
        sm.setRecordingStateForTesting(false);
        sm.setLiveTranscriptionStateForTesting(LiveTranscriptionState.disabled);
      });

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const LiveScreen(),
        ),
      );
      await tester.pump();

      expect(find.text('Live preview blocked (auth required)'), findsOneWidget);
      expect(
        find.textContaining('make authorize EMAIL=bob@example.com'),
        findsOneWidget,
      );
      expect(
        find.textContaining('Audio is still saved locally'),
        findsOneWidget,
      );

      // Switch to HTTP 401 auth error
      sm.setLiveTranscriptionStateForTesting(
        LiveTranscriptionState.authError,
        authError: const BackendAccessStatus.unauthenticated(statusCode: 401),
      );
      await tester.pump();

      expect(
        find.textContaining('Live transcription blocked (sign-in required)'),
        findsOneWidget,
      );
    });
  });
}
