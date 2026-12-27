import 'dart:convert';
import 'package:firebase_core/firebase_core.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:omi_pixel/main.dart';
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/home_screen.dart';
import 'package:omi_pixel/ui/login_screen.dart';
import 'package:omi_pixel/ui/settings_screen.dart';
import 'package:omi_pixel/ui/setup_wizard_screen.dart';

class _FakeFirebaseApp extends Fake implements FirebaseApp {
  @override
  final String name;
  @override
  final FirebaseOptions options;
  bool deleted = false;

  _FakeFirebaseApp({required this.name, required this.options});

  @override
  Future<void> delete() async {
    deleted = true;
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

Future<http.Response> Function(Uri uri) _mockBackendHttp({
  String version = '0.5.1',
  required Map<String, dynamic> clientConfig,
  int healthStatus = 200,
  int configStatus = 200,
  List<String>? requestedUrls,
}) {
  return (Uri uri) async {
    requestedUrls?.add(uri.toString());
    if (uri.path.endsWith('/api/health')) {
      return http.Response(
        jsonEncode({'status': 'ok', 'service': 'omi-pixel', 'version': version}),
        healthStatus,
      );
    }
    if (uri.path.endsWith('/api/client-config')) {
      return http.Response(jsonEncode(clientConfig), configStatus);
    }
    return http.Response('not found', 404);
  };
}

void main() {
  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    await SettingsService.instance.init();
    AuthService.instance.resetForTesting();
  });

  group('AuthService Explicit Modes & Runtime Switching', () {
    test('parseClientConfig distinguishes localNoAuth, firebaseConfigured, and configurationError', () {
      final localRes = AuthService.parseClientConfig({
        'auth_disabled': true,
        'project_id': '',
        'api_key': '',
        'app_id': '',
      });
      expect(localRes.mode, BackendAuthMode.localNoAuth);
      expect(localRes.firebaseOptions, isNull);

      final fbRes = AuthService.parseClientConfig(_firebaseConfigPayload('proj-a'));
      expect(fbRes.mode, BackendAuthMode.firebaseConfigured);
      expect(fbRes.firebaseOptions?.projectId, 'proj-a');

      final errRes = AuthService.parseClientConfig({
        'auth_disabled': false,
        'project_id': 'proj-missing-keys',
        'api_key': '',
        'app_id': '',
      });
      expect(errRes.mode, BackendAuthMode.configurationError);
      expect(errRes.errorMessage, isNotEmpty);
    });

    test('bootstrapFromBackend switches from Project A to Project B to Local No-Auth with sign-out', () async {
      final initializedProjects = <String>[];
      int signOutCalls = 0;

      // 1. Connect to Cloud Run Project A
      final resA = await AuthService.instance.bootstrapFromBackend(
        'https://project-a.run.app/',
        httpGet: _mockBackendHttp(
          version: '0.5.1',
          clientConfig: _firebaseConfigPayload('project-a'),
        ),
        initializeFirebase: (FirebaseOptions opts) async {
          initializedProjects.add(opts.projectId);
        },
        signOutFn: () async => signOutCalls++,
      );

      expect(resA.reachable, isTrue);
      expect(resA.isReady, isTrue);
      expect(resA.authMode, BackendAuthMode.firebaseConfigured);
      expect(resA.projectId, 'project-a');
      expect(resA.backendVersion, '0.5.1');
      expect(resA.switchedBackend, isFalse);
      expect(initializedProjects, ['project-a']);
      expect(signOutCalls, 0);
      expect(AuthService.instance.authMode, BackendAuthMode.firebaseConfigured);
      expect(AuthService.instance.activeProjectId, 'project-a');

      // 2. Re-testing Project A does not re-initialize or sign out
      final resARepeat = await AuthService.instance.bootstrapFromBackend(
        'https://project-a.run.app',
        httpGet: _mockBackendHttp(clientConfig: _firebaseConfigPayload('project-a')),
        initializeFirebase: (opts) async => initializedProjects.add(opts.projectId),
        signOutFn: () async => signOutCalls++,
      );
      expect(resARepeat.isReady, isTrue);
      expect(resARepeat.switchedBackend, isFalse);
      expect(initializedProjects, ['project-a']);
      expect(signOutCalls, 0);

      // 3. Switch to Cloud Run Project B -> signs out prior account and initializes fresh options
      final resB = await AuthService.instance.bootstrapFromBackend(
        'https://project-b.run.app',
        httpGet: _mockBackendHttp(
          version: '0.5.2',
          clientConfig: _firebaseConfigPayload('project-b'),
        ),
        initializeFirebase: (opts) async => initializedProjects.add(opts.projectId),
        signOutFn: () async => signOutCalls++,
      );
      expect(resB.isReady, isTrue);
      expect(resB.authMode, BackendAuthMode.firebaseConfigured);
      expect(resB.projectId, 'project-b');
      expect(resB.switchedBackend, isTrue);
      expect(initializedProjects, ['project-a', 'project-b']);
      expect(signOutCalls, 1);
      expect(AuthService.instance.activeProjectId, 'project-b');

      // 4. Switch to Local No-Auth backend -> signs out and enters localNoAuth mode
      final resLocal = await AuthService.instance.bootstrapFromBackend(
        'http://localhost:8080',
        httpGet: _mockBackendHttp(
          version: '0.5.2-dev',
          clientConfig: {'auth_disabled': true},
        ),
        initializeFirebase: (opts) async => initializedProjects.add(opts.projectId),
        signOutFn: () async => signOutCalls++,
      );
      expect(resLocal.isReady, isTrue);
      expect(resLocal.authMode, BackendAuthMode.localNoAuth);
      expect(resLocal.switchedBackend, isTrue);
      expect(signOutCalls, 2);
      expect(AuthService.instance.isLocalNoAuth, isTrue);
      expect(AuthService.instance.isAvailable, isFalse);
      expect(AuthService.instance.activeProjectId, isNull);

      // 5. Cold restart restores localNoAuth from persisted preferences
      AuthService.instance.resetForTesting();
      await AuthService.instance.init();
      expect(AuthService.instance.authMode, BackendAuthMode.localNoAuth);
      expect(AuthService.instance.isLocalNoAuth, isTrue);
    });

    test('bootstrapFromBackend preserves authMode when offline and sets configurationError on bad client-config', () async {
      // Configure localNoAuth first
      await AuthService.instance.bootstrapFromBackend(
        'http://localhost:8080',
        httpGet: _mockBackendHttp(clientConfig: {'auth_disabled': true}),
      );
      expect(AuthService.instance.authMode, BackendAuthMode.localNoAuth);

      // Offline / unreachable preserves existing authMode
      final offlineRes = await AuthService.instance.bootstrapFromBackend(
        'http://localhost:8080',
        httpGet: (_) async => throw Exception('SocketException: Network unreachable'),
      );
      expect(offlineRes.reachable, isFalse);
      expect(AuthService.instance.authMode, BackendAuthMode.localNoAuth);

      // Reachable /api/health but incomplete /api/client-config sets configurationError
      final badConfigRes = await AuthService.instance.bootstrapFromBackend(
        'https://broken.run.app',
        httpGet: _mockBackendHttp(clientConfig: {'auth_disabled': false}),
      );
      expect(badConfigRes.reachable, isTrue);
      expect(badConfigRes.isReady, isFalse);
      expect(badConfigRes.authMode, BackendAuthMode.configurationError);
      expect(AuthService.instance.authMode, BackendAuthMode.configurationError);
      expect(AuthService.instance.lastConfigError, isNotEmpty);
    });

    test('baked-in Android DefaultFirebaseOptions is preserved when Web /api/client-config matches projectId', () async {
      const androidOptions = FirebaseOptions(
        apiKey: 'android-api-key-native',
        appId: '1:123:android:abcdef123456',
        messagingSenderId: '123',
        projectId: 'my-native-project',
        storageBucket: 'my-native-project.firebasestorage.app',
      );
      final nativeDefaultApp = _FakeFirebaseApp(
        name: defaultFirebaseAppName,
        options: androidOptions,
      );

      AuthService.instance.resetForTesting(
        mode: BackendAuthMode.firebaseConfigured,
        isAvailable: true,
        usedRuntimeConfig: false,
        activeFirebaseOptions: androidOptions,
        activeApp: nativeDefaultApp,
      );

      final initializedProjects = <String>[];
      int signOutCalls = 0;

      // Backend returns Web appId & apiKey for the same projectId
      final sameProjectRes = await AuthService.instance.bootstrapFromBackend(
        'https://my-native.run.app',
        httpGet: _mockBackendHttp(
          version: '0.5.1',
          clientConfig: _firebaseConfigPayload('my-native-project'),
        ),
        initializeFirebase: (opts) async => initializedProjects.add(opts.projectId),
        signOutFn: () async => signOutCalls++,
      );

      expect(sameProjectRes.reachable, isTrue);
      expect(sameProjectRes.isReady, isTrue);
      expect(sameProjectRes.authMode, BackendAuthMode.firebaseConfigured);
      expect(sameProjectRes.projectId, 'my-native-project');
      expect(sameProjectRes.switchedBackend, isFalse);
      expect(signOutCalls, 0);
      expect(initializedProjects, isEmpty);
      expect(AuthService.instance.usedRuntimeConfig, isFalse);
      expect(AuthService.instance.activeFirebaseOptions?.appId, androidOptions.appId);
      expect(AuthService.instance.activeFirebaseOptions?.apiKey, androidOptions.apiKey);
      expect(AuthService.instance.activeAppForTesting, same(nativeDefaultApp));

      // Web config must NOT be persisted over baked-in native options
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString('runtime_firebase_config'), isNull);

      // Switching to a different projectId DOES sign out and switch to runtime FirebaseApp
      final differentProjectRes = await AuthService.instance.bootstrapFromBackend(
        'https://other-project.run.app',
        httpGet: _mockBackendHttp(
          version: '0.5.2',
          clientConfig: _firebaseConfigPayload('other-project'),
        ),
        initializeFirebase: (opts) async => initializedProjects.add(opts.projectId),
        signOutFn: () async => signOutCalls++,
      );

      expect(differentProjectRes.isReady, isTrue);
      expect(differentProjectRes.switchedBackend, isTrue);
      expect(signOutCalls, 1);
      expect(initializedProjects, ['other-project']);
      expect(AuthService.instance.usedRuntimeConfig, isTrue);
      expect(AuthService.instance.activeProjectId, 'other-project');
      expect(prefs.getString('runtime_firebase_config'), isNotNull);
    });

    test('clearRuntimeConfig resets _activeApp and deletes named runtime app', () async {
      const runtimeOptions = FirebaseOptions(
        apiKey: 'key-runtime',
        appId: '1:123:web:runtime',
        messagingSenderId: '123',
        projectId: 'runtime-proj',
      );
      final runtimeApp = _FakeFirebaseApp(
        name: 'omi_runtime_runtime-proj_1',
        options: runtimeOptions,
      );

      AuthService.instance.resetForTesting(
        mode: BackendAuthMode.firebaseConfigured,
        isAvailable: true,
        usedRuntimeConfig: true,
        activeFirebaseOptions: runtimeOptions,
        activeApp: runtimeApp,
      );

      int signOutCalls = 0;
      await AuthService.instance.clearRuntimeConfig(
        signOutFn: () async => signOutCalls++,
      );

      expect(signOutCalls, 1);
      expect(runtimeApp.deleted, isTrue);
      expect(AuthService.instance.activeAppForTesting, isNull);
      expect(AuthService.instance.usedRuntimeConfig, isFalse);
      expect(AuthService.instance.isAvailable, isFalse);
      expect(AuthService.instance.activeFirebaseOptions, isNull);
      expect(AuthService.instance.authMode, BackendAuthMode.unconfigured);
    });
  });

  group('Startup Routing & HomeScreen Setup Banner', () {
    testWidgets('OmiPixelApp launches SetupWizardScreen when cloudRunUrl is empty and not skipped', (tester) async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      await tester.pumpWidget(const OmiPixelApp());
      await tester.pump();

      expect(find.byType(SetupWizardScreen), findsOneWidget);
      expect(find.byType(HomeScreen), findsNothing);
    });

    testWidgets('OmiPixelApp launches HomeScreen with dismissible setup banner when onboarding was skipped', (tester) async {
      SharedPreferences.setMockInitialValues({'onboarding_skipped': true});
      await SettingsService.instance.init();

      await tester.pumpWidget(const OmiPixelApp());
      await tester.pump();

      expect(find.byType(HomeScreen), findsOneWidget);
      expect(find.text('Backend not configured'), findsOneWidget);
      expect(find.text('Set Up'), findsOneWidget);

      await tester.tap(find.byTooltip('Dismiss setup banner'));
      await tester.pump();
      expect(find.text('Backend not configured'), findsNothing);
    });

    testWidgets('OmiPixelApp launches HomeScreen without setup banner when cloudRunUrl is configured', (tester) async {
      SharedPreferences.setMockInitialValues({'cloud_run_url': 'https://my-omi.run.app'});
      await SettingsService.instance.init();

      await tester.pumpWidget(const OmiPixelApp());
      await tester.pump();

      expect(find.byType(HomeScreen), findsOneWidget);
      expect(find.text('Backend not configured'), findsNothing);
    });
  });

  group('SetupWizardScreen Flows', () {
    testWidgets('Step 1 Cloud Run URL configures Firebase and advances to Step 2 with enabled Google Sign-In', (tester) async {
      final requested = <String>[];
      String? initProject;

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SetupWizardScreen(
            httpGet: _mockBackendHttp(
              version: '0.5.1',
              clientConfig: _firebaseConfigPayload('my-cloud-run-proj'),
              requestedUrls: requested,
            ),
            initializeFirebase: (opts) async {
              initProject = opts.projectId;
            },
          ),
        ),
      );
      await tester.pump();

      expect(find.text('Connect Your Backend'), findsOneWidget);

      await tester.enterText(find.byType(TextField), 'https://omi.example.run.app/');
      await tester.tap(find.text('Connect & Continue'));
      await tester.pumpAndSettle();

      expect(requested, [
        'https://omi.example.run.app/api/health',
        'https://omi.example.run.app/api/client-config',
      ]);
      expect(initProject, 'my-cloud-run-proj');
      expect(SettingsService.instance.cloudRunUrl, 'https://omi.example.run.app');
      expect(AuthService.instance.isFirebaseConfigured, isTrue);

      // Step 2 is now visible with enabled Sign in with Google button
      expect(find.text('Sign In with Google'), findsOneWidget);
      expect(find.text('Backend & Firebase Ready'), findsOneWidget);
      final signInBtn = tester.widget<ButtonStyleButton>(
        find.ancestor(
          of: find.text('Sign in with Google'),
          matching: find.byWidgetPredicate((w) => w is ButtonStyleButton),
        ),
      );
      expect(signInBtn.onPressed, isNotNull);
    });

    testWidgets('Step 1 local AUTH_DISABLED=true skips Step 2 and lands on HomeScreen', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SetupWizardScreen(
            httpGet: _mockBackendHttp(
              version: '0.5.1-local',
              clientConfig: {'auth_disabled': true},
            ),
          ),
        ),
      );
      await tester.pump();

      await tester.enterText(find.byType(TextField), 'http://localhost:8080');
      await tester.tap(find.text('Connect & Continue'));
      await tester.pumpAndSettle();

      expect(SettingsService.instance.cloudRunUrl, 'http://localhost:8080');
      expect(AuthService.instance.isLocalNoAuth, isTrue);
      expect(find.byType(HomeScreen), findsOneWidget);
      expect(find.text('Sign In with Google'), findsNothing);
    });

    testWidgets('Tapping Skip enters HomeScreen with setup banner for offline BLE use', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const SetupWizardScreen(),
        ),
      );
      await tester.pump();

      await tester.tap(find.text('Skip'));
      await tester.pumpAndSettle();

      expect(SettingsService.instance.onboardingSkipped, isTrue);
      expect(find.byType(HomeScreen), findsOneWidget);
      expect(find.text('Backend not configured'), findsOneWidget);
    });
  });

  group('SettingsScreen Ordering, Local No-Auth, & Save-Time Bootstrap', () {
    testWidgets('Cloud Run Backend Service appears above Google Account & Authentication and unconfigured Sign In is disabled', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const SettingsScreen(),
        ),
      );
      await tester.pump();

      final backendY = tester.getTopLeft(find.text('Cloud Run Backend Service')).dy;
      final authY = tester.getTopLeft(find.text('Google Account & Authentication')).dy;
      expect(backendY, lessThan(authY));

      expect(find.text('Firebase Not Configured'), findsOneWidget);
      final signInBtn = tester.widget<FilledButton>(
        find.ancestor(of: find.text('Sign In'), matching: find.byType(FilledButton)),
      );
      expect(signInBtn.onPressed, isNull);
    });

    testWidgets('Local No-Auth Mode renders clearly in SettingsScreen with no Sign In button', (tester) async {
      AuthService.instance.resetForTesting(mode: BackendAuthMode.localNoAuth);

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const SettingsScreen(),
        ),
      );
      await tester.pump();

      expect(find.text('Local No-Auth Mode'), findsOneWidget);
      expect(find.text('Sign In'), findsNothing);
    });

    testWidgets('Saving a new URL automatically runs backend bootstrap and switches auth mode', (tester) async {
      final initializedProjects = <String>[];
      var activeConfig = _firebaseConfigPayload('proj-one');

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SettingsScreen(
            httpGet: (uri) => _mockBackendHttp(clientConfig: activeConfig)(uri),
            initializeFirebase: (opts) async => initializedProjects.add(opts.projectId),
          ),
        ),
      );
      await tester.pump();

      // Enter URL and tap check icon (Save) without tapping Test Connection
      await tester.enterText(find.byType(TextField), 'https://proj-one.run.app');
      await tester.tap(find.byIcon(Icons.check));
      await tester.pumpAndSettle();

      expect(SettingsService.instance.cloudRunUrl, 'https://proj-one.run.app');
      expect(AuthService.instance.authMode, BackendAuthMode.firebaseConfigured);
      expect(initializedProjects, ['proj-one']);
      expect(find.text('Not signed in'), findsOneWidget);
      final enabledSignIn = tester.widget<FilledButton>(
        find.ancestor(of: find.text('Sign In'), matching: find.byType(FilledButton)),
      );
      expect(enabledSignIn.onPressed, isNotNull);

      // Probing a local no-auth backend via Test Connection must be read-only:
      // it reports the detected mode in the status banner WITHOUT mutating
      // saved URL or active AuthService state until the user taps Save.
      activeConfig = {'auth_disabled': true};
      await tester.enterText(find.byType(TextField), 'http://localhost:8080');
      await tester.tap(find.text('Test Connection'));
      await tester.pumpAndSettle();

      expect(SettingsService.instance.cloudRunUrl, 'https://proj-one.run.app');
      expect(AuthService.instance.authMode, BackendAuthMode.firebaseConfigured);
      expect(find.textContaining('Local No-Auth Mode detected'), findsOneWidget);
      expect(find.text('Not signed in'), findsOneWidget);

      // Explicitly saving applies the new URL and switches auth mode to Local No-Auth
      await tester.tap(find.byIcon(Icons.check));
      await tester.pumpAndSettle();

      expect(SettingsService.instance.cloudRunUrl, 'http://localhost:8080');
      expect(AuthService.instance.authMode, BackendAuthMode.localNoAuth);
      expect(find.text('Local No-Auth Mode'), findsOneWidget);
      expect(find.text('Sign In'), findsNothing);
    });

    testWidgets('LoginScreen disables Sign In when unconfigured and shows Local No-Auth notice when auth_disabled', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const LoginScreen(),
        ),
      );
      await tester.pump();

      final disabledBtn = tester.widget<ButtonStyleButton>(
        find.ancestor(
          of: find.text('Sign in with Google'),
          matching: find.byWidgetPredicate((w) => w is ButtonStyleButton),
        ),
      );
      expect(disabledBtn.onPressed, isNull);

      AuthService.instance.resetForTesting(mode: BackendAuthMode.localNoAuth);
      await tester.pump();

      expect(find.text('Local No-Auth Mode'), findsOneWidget);
      expect(find.text('Sign in with Google'), findsNothing);
    });
  });
}
