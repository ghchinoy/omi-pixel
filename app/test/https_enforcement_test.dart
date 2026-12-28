import 'dart:typed_data';

import 'package:firebase_core/firebase_core.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:omi_pixel/models/segment.dart';
import 'package:omi_pixel/models/session.dart';
import 'package:omi_pixel/services/api_client.dart';
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/backend_url_validator.dart';
import 'package:omi_pixel/services/diagnostic_log_service.dart';
import 'package:omi_pixel/services/gemini_live_service.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/home_screen.dart';
import 'package:omi_pixel/ui/session_detail_screen.dart';
import 'package:omi_pixel/ui/settings_screen.dart';
import 'package:omi_pixel/ui/setup_wizard_screen.dart';

void main() {
  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    await SettingsService.instance.init();
    AuthService.instance.resetForTesting();
    await DiagnosticLogService.instance.resetForTesting();
  });

  group('BackendUrlValidator unit tests', () {
    test('accepts valid https:// URLs in both debug and release modes and normalizes trailing slashes', () {
      for (final isDebug in [true, false]) {
        final res = BackendUrlValidator.validate(
          '  https://omi-pixel.example.run.app///  ',
          isDebugMode: isDebug,
        );
        expect(res.isValid, isTrue);
        expect(res.normalizedUrl, 'https://omi-pixel.example.run.app');
        expect(res.uri?.scheme, 'https');
        expect(res.uri?.host, 'omi-pixel.example.run.app');
      }
    });

    test('permits http:// only for loopback hosts in debug mode and rejects all http:// in release mode', () {
      const loopbackUrls = [
        'http://localhost:8080/',
        'http://127.0.0.1:8080',
        'http://[::1]:8080/',
        'http://10.0.2.2:8080',
      ];
      const expectedNormalized = [
        'http://localhost:8080',
        'http://127.0.0.1:8080',
        'http://[::1]:8080',
        'http://10.0.2.2:8080',
      ];

      for (var i = 0; i < loopbackUrls.length; i++) {
        final debugRes = BackendUrlValidator.validate(loopbackUrls[i], isDebugMode: true);
        expect(debugRes.isValid, isTrue, reason: 'Expected ${loopbackUrls[i]} valid in debug');
        expect(debugRes.normalizedUrl, expectedNormalized[i]);

        final releaseRes = BackendUrlValidator.validate(loopbackUrls[i], isDebugMode: false);
        expect(releaseRes.isValid, isFalse, reason: 'Expected ${loopbackUrls[i]} rejected in release');
        expect(releaseRes.errorMessage, contains('https://'));
      }
    });

    test('rejects non-loopback http://, spoofed loopback prefixes, schemeless, ws://, and embedded credentials', () {
      const disallowedUrls = [
        'http://backend.example.invalid',
        'http://192.168.1.10:8080',
        'http://localhost.evil.example',
        'http://127.0.0.1.evil.example',
        'http://10.0.2.2.evil.example',
        'http://localhost@evil.example',
        'https://user:pass@backend.example.com',
        'https://backend.example.com?token=abc',
        'https://backend.example.com#frag',
        'ws://backend.example.invalid',
        'wss://backend.example.invalid',
        'ftp://backend.example.invalid',
        'backend.example.invalid',
        '',
        '   ',
      ];

      for (final raw in disallowedUrls) {
        for (final isDebug in [true, false]) {
          final res = BackendUrlValidator.validate(raw, isDebugMode: isDebug);
          expect(
            res.isValid,
            isFalse,
            reason: 'Expected "$raw" to be rejected (isDebugMode=$isDebug)',
          );
          expect(res.errorMessage, isNotEmpty);
        }
      }
    });

    test('buildWebSocketUri enforces wss:// for remote hosts and throws for disallowed http://', () {
      final remoteWs = BackendUrlValidator.buildWebSocketUri(
        'https://omi.example.run.app/',
        '/api/live',
        queryParameters: {'session': 's1'},
        isDebugMode: false,
      );
      expect(remoteWs.toString(), 'wss://omi.example.run.app/api/live?session=s1');

      final debugLocalWs = BackendUrlValidator.buildWebSocketUri(
        'http://10.0.2.2:8080',
        '/api/live',
        queryParameters: {'session': 's1'},
        isDebugMode: true,
      );
      expect(debugLocalWs.toString(), 'ws://10.0.2.2:8080/api/live?session=s1');

      expect(
        () => BackendUrlValidator.buildWebSocketUri(
          'http://10.0.2.2:8080',
          '/api/live',
          isDebugMode: false,
        ),
        throwsFormatException,
      );

      expect(
        () => BackendUrlValidator.buildWebSocketUri(
          'http://backend.example.invalid',
          '/api/live',
          isDebugMode: true,
        ),
        throwsFormatException,
      );
    });
  });

  group('Offline cleartext canary verification (CWE-319)', () {
    test('zero cleartext findings across SettingsService, AuthService, GeminiLiveService, and ApiClient', () async {
      const cleartextUrl = 'http://backend.example.invalid';
      final findings = <String>[];

      // 1. SettingsService.cloudRunUrl must reject and not persist cleartextUrl
      SettingsService.instance.cloudRunUrl = cleartextUrl;
      final prefs = await SharedPreferences.getInstance();
      if (SettingsService.instance.cloudRunUrl == cleartextUrl ||
          prefs.getString('cloud_run_url') == cleartextUrl) {
        findings.add('SettingsService persisted cleartext URL');
      }
      expect(SettingsService.instance.cloudRunUrl, isEmpty);
      expect(prefs.getString('cloud_run_url'), isNull);

      // 2. AuthService.bootstrapFromBackend must fail before issuing HTTP requests
      bool bootstrapHttpCalled = false;
      bool firebaseInitialized = false;
      final bootstrap = await AuthService.instance.bootstrapFromBackend(
        cleartextUrl,
        httpGet: (Uri uri) async {
          bootstrapHttpCalled = true;
          findings.add('bootstrapFromBackend issued HTTP request to $uri');
          return http.Response('{}', 200);
        },
        initializeFirebase: (FirebaseOptions opts) async {
          firebaseInitialized = true;
          findings.add('bootstrapFromBackend applied FirebaseOptions');
        },
      );
      expect(bootstrap.isReady, isFalse);
      expect(bootstrap.reachable, isFalse);
      expect(bootstrapHttpCalled, isFalse);
      expect(firebaseInitialized, isFalse);

      // 3. AuthService.configureFromBackend must fail before issuing HTTP requests
      bool configureHttpCalled = false;
      final configured = await AuthService.instance.configureFromBackend(
        cleartextUrl,
        httpGet: (Uri uri) async {
          configureHttpCalled = true;
          findings.add('configureFromBackend issued HTTP request to $uri');
          return http.Response('{}', 200);
        },
      );
      expect(configured, isFalse);
      expect(configureHttpCalled, isFalse);

      // 4. GeminiLiveService.buildLiveProxyUri must throw instead of returning ws://
      expect(
        () => GeminiLiveService.buildLiveProxyUri(
          cleartextUrl,
          sessionId: 'canary-session',
        ),
        throwsFormatException,
      );

      // 4b. GeminiLiveService.connect must refuse without fetching token or opening socket
      bool liveTokenCalled = false;
      bool liveSocketOpened = false;
      final live = GeminiLiveService(
        tokenProvider: ({bool forceRefresh = false}) async {
          liveTokenCalled = true;
          findings.add('GeminiLiveService fetched token for cleartext URL');
          return 'canary-bearer-token';
        },
        channelFactory: (uri, headers) {
          liveSocketOpened = true;
          findings.add('GeminiLiveService opened WebSocket to $uri');
          throw StateError('Should not open WebSocket');
        },
      );
      final liveConnected = await live.connect(
        cloudRunUrl: cleartextUrl,
        sessionId: 'canary-session',
      );
      expect(liveConnected, isFalse);
      expect(live.state, LiveTranscriptionState.disabled);
      expect(liveTokenCalled, isFalse);
      expect(liveSocketOpened, isFalse);

      // 5. ApiClient.uploadAudioDetailed must refuse before fetching token or sending request
      bool uploadTokenCalled = false;
      bool uploadSent = false;
      final uploadRes = await ApiClient.instance.uploadAudioDetailed(
        'canary-session',
        wavBytes: Uint8List.fromList([82, 73, 70, 70]),
        baseUrlOverride: cleartextUrl,
        tokenProvider: ({bool forceRefresh = false}) async {
          uploadTokenCalled = true;
          findings.add('uploadAudioDetailed fetched token for cleartext URL');
          return 'canary-bearer-token';
        },
        sendRequest: (req) async {
          uploadSent = true;
          findings.add('uploadAudioDetailed sent request to ${req.url}');
          return http.Response('{}', 200);
        },
      );
      expect(uploadRes.isSuccess, isFalse);
      expect(uploadRes.error, contains('https://'));
      expect(uploadTokenCalled, isFalse);
      expect(uploadSent, isFalse);

      // 6. All other ApiClient REST helpers must refuse before fetching tokens or sending requests
      final sampleSession = Session(
        id: 'canary-session',
        deviceId: 'omi_1',
        title: 'Canary',
        status: SessionStatus.completed,
        startedAt: DateTime.utc(2026, 12, 20),
        createdAt: DateTime.utc(2026, 12, 20),
      );
      Future<String?> forbiddenTokenProvider({bool forceRefresh = false}) async {
        findings.add('ApiClient REST helper fetched token for cleartext URL');
        return 'canary-bearer-token';
      }

      final createRes = await ApiClient.instance.createSessionDetailed(
        sampleSession,
        baseUrlOverride: cleartextUrl,
        tokenProvider: forbiddenTokenProvider,
        httpPost: (u, {headers, body}) async {
          findings.add('createSessionDetailed sent POST to $u');
          return http.Response('{}', 201);
        },
      );
      expect(createRes.isSuccess, isFalse);

      final listRes = await ApiClient.instance.listSessionsDetailed(
        baseUrlOverride: cleartextUrl,
        tokenProvider: forbiddenTokenProvider,
        httpGet: (u, {headers}) async {
          findings.add('listSessionsDetailed sent GET to $u');
          return http.Response('[]', 200);
        },
      );
      expect(listRes.isSuccess, isFalse);

      final getRes = await ApiClient.instance.getSessionDetailed(
        'canary-session',
        baseUrlOverride: cleartextUrl,
        tokenProvider: forbiddenTokenProvider,
        httpGet: (u, {headers}) async {
          findings.add('getSessionDetailed sent GET to $u');
          return http.Response('{}', 200);
        },
      );
      expect(getRes.isSuccess, isFalse);

      final saveSegRes = await ApiClient.instance.saveSegmentsDetailed(
        'canary-session',
        [
          Segment(
            speaker: 'Speaker 1',
            speakerId: 0,
            text: 'hello',
            start: 0,
            end: 1,
          ),
        ],
        baseUrlOverride: cleartextUrl,
        tokenProvider: forbiddenTokenProvider,
        httpPost: (u, {headers, body}) async {
          findings.add('saveSegmentsDetailed sent POST to $u');
          return http.Response('{}', 200);
        },
      );
      expect(saveSegRes.isSuccess, isFalse);

      final reprocessRes = await ApiClient.instance.reprocessSession(
        'canary-session',
        baseUrlOverride: cleartextUrl,
        tokenProvider: forbiddenTokenProvider,
        httpPost: (u, {headers}) async {
          findings.add('reprocessSession sent POST to $u');
          return http.Response('{}', 200);
        },
      );
      expect(reprocessRes.isSuccess, isFalse);

      final deleteOk = await ApiClient.instance.deleteSession(
        'canary-session',
        baseUrlOverride: cleartextUrl,
        tokenProvider: forbiddenTokenProvider,
        httpDelete: (u, {headers}) async {
          findings.add('deleteSession sent DELETE to $u');
          return http.Response('{}', 200);
        },
      );
      expect(deleteOk, isFalse);

      expect(findings, isEmpty);
    });
  });

  group('UI validation and legacy cleartext upgrade tests', () {
    testWidgets('SetupWizardScreen blocks non-loopback http:// URL without calling httpGet or persisting', (tester) async {
      bool httpCalled = false;

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SetupWizardScreen(
            httpGet: (uri) async {
              httpCalled = true;
              return http.Response('{}', 200);
            },
          ),
        ),
      );
      await tester.pump();

      await tester.enterText(find.byType(TextField), 'http://backend.example.invalid');
      await tester.tap(find.text('Connect & Continue'));
      await tester.pumpAndSettle();

      expect(httpCalled, isFalse);
      expect(SettingsService.instance.cloudRunUrl, isEmpty);
      expect(find.textContaining('https://'), findsWidgets);
      expect(find.text('Connect Your Backend'), findsOneWidget);
    });

    testWidgets('SettingsScreen blocks saving and testing non-loopback http:// URL', (tester) async {
      bool httpCalled = false;

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SettingsScreen(
            httpGet: (uri) async {
              httpCalled = true;
              return http.Response('{}', 200);
            },
          ),
        ),
      );
      await tester.pump();

      await tester.enterText(find.byType(TextField), 'http://backend.example.invalid');

      // Test Connection must fail validation without network call
      await tester.tap(find.text('Test Connection'));
      await tester.pumpAndSettle();

      expect(httpCalled, isFalse);
      expect(find.textContaining('Remote backend URLs must use https://'), findsOneWidget);

      // Save must block persistence and show error
      await tester.tap(find.byIcon(Icons.check));
      await tester.pumpAndSettle();

      expect(httpCalled, isFalse);
      expect(SettingsService.instance.cloudRunUrl, isEmpty);
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString('cloud_run_url'), isNull);
      expect(find.textContaining('Remote backend URLs must use https://'), findsWidgets);

      final snackBar = tester.widget<SnackBar>(find.byType(SnackBar));
      expect(snackBar.backgroundColor, LustrousColors.light.danger);
      final snackText = snackBar.content as Text;
      expect(snackText.style?.color, LustrousTheme.light().colorScheme.onError);
    });

    testWidgets('SettingsScreen danger SnackBar uses explicit onError foreground in dark theme', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.dark(),
          home: const SettingsScreen(),
        ),
      );
      await tester.pump();

      await tester.enterText(find.byType(TextField), 'http://backend.example.invalid');
      await tester.tap(find.byIcon(Icons.check));
      await tester.pumpAndSettle();

      final snackBar = tester.widget<SnackBar>(find.byType(SnackBar));
      expect(snackBar.backgroundColor, LustrousColors.dark.danger);
      final snackText = snackBar.content as Text;
      expect(snackText.style?.color, LustrousTheme.dark().colorScheme.onError);
    });

    testWidgets('SetupWizardScreen gates localhost helperText on debug mode', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const SetupWizardScreen(isDebugMode: true),
        ),
      );
      await tester.pump();

      expect(
        find.text('Use http://localhost:8080 for local make run-local-noauth'),
        findsOneWidget,
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const SetupWizardScreen(isDebugMode: false),
        ),
      );
      await tester.pump();

      expect(
        find.text('Use http://localhost:8080 for local make run-local-noauth'),
        findsNothing,
      );
      expect(
        find.text('Use an https:// URL for your Cloud Run backend'),
        findsOneWidget,
      );
    });

    testWidgets('SessionDetailScreen._initAudio refuses to send Bearer token to non-loopback http:// URL', (tester) async {
      bool tokenCalled = false;
      bool audioLoaderCalled = false;

      final session = Session(
        id: 'sess_cleartext_audio',
        deviceId: 'omi_dev',
        title: 'Cleartext Audio Guard',
        status: SessionStatus.completed,
        hasAudio: true,
        audioUrl: '/api/sessions/sess_cleartext_audio/audio',
        startedAt: DateTime.utc(2026, 12, 20),
        createdAt: DateTime.utc(2026, 12, 20),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(
            session: session,
            baseUrlOverride: 'http://backend.example.invalid',
            tokenProvider: ({bool forceRefresh = false}) async {
              tokenCalled = true;
              return 'canary-bearer-token';
            },
            audioLoader: (url, {headers}) async {
              audioLoaderCalled = true;
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Mounting the screen alone must perform zero audio network/token calls
      expect(tokenCalled, isFalse);
      expect(audioLoaderCalled, isFalse);
      expect(find.byIcon(Icons.play_circle_fill), findsOneWidget);

      // Tapping Play triggers on-demand _initAudio, which must refuse cleartext URL
      await tester.tap(find.byIcon(Icons.play_circle_fill));
      await tester.pumpAndSettle();

      expect(tokenCalled, isFalse);
      expect(audioLoaderCalled, isFalse);
      expect(find.textContaining('Remote backend URLs must use https://'), findsOneWidget);
    });

    testWidgets('Legacy persisted non-loopback http:// URL is disabled on read and prompts user on HomeScreen', (tester) async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'http://backend.example.invalid',
        'onboarding_skipped': true,
      });
      await SettingsService.instance.init();

      expect(SettingsService.instance.cloudRunUrl, isEmpty);
      expect(SettingsService.instance.hasInvalidStoredCloudRunUrl, isTrue);
      expect(ApiClient.instance.isConfigured, isFalse);

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const HomeScreen(autoRefreshOnInit: false),
        ),
      );
      await tester.pump();

      expect(find.text('Backend URL requires HTTPS'), findsOneWidget);
      expect(find.textContaining('Update your saved http:// URL to https://'), findsOneWidget);
    });
  });
}
