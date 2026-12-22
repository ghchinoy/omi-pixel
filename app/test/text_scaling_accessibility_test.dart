import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:omi_pixel/models/backend_access_status.dart';
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/home_screen.dart';
import 'package:omi_pixel/ui/live_screen.dart';
import 'package:omi_pixel/ui/login_screen.dart';
import 'package:omi_pixel/ui/setup_wizard_screen.dart';
import 'package:omi_pixel/ui/widgets/lustrous_action_button.dart';

Future<http.Response> Function(Uri uri) _mockBootstrapHttp({
  required Map<String, dynamic> clientConfig,
}) {
  return (Uri uri) async {
    if (uri.path.endsWith('/api/health')) {
      return http.Response(
        jsonEncode({'status': 'ok', 'service': 'omi-pixel', 'version': '0.5.1'}),
        200,
      );
    }
    if (uri.path.endsWith('/api/client-config')) {
      return http.Response(jsonEncode(clientConfig), 200);
    }
    return http.Response('not found', 404);
  };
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

Widget _wrapWithScale({
  required Widget child,
  double textScale = 2.0,
  ThemeData? theme,
}) {
  return MaterialApp(
    theme: theme ?? LustrousTheme.light(),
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

void _setViewport(WidgetTester tester, Size size) {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

void main() {
  setUp(() async {
    SharedPreferences.setMockInitialValues({
      'cloud_run_url': 'https://omi.example.run.app',
    });
    await SettingsService.instance.init();
    AuthService.instance.resetForTesting();
    SessionManager.instance.setRecordingStateForTesting(false);
  });

  tearDown(() {
    SessionManager.instance.setRecordingStateForTesting(false);
  });

  group('LustrousTheme scalable button defaults', () {
    for (final entry in <String, ThemeData>{
      'light': LustrousTheme.light(),
      'dark': LustrousTheme.dark(),
    }.entries) {
      final mode = entry.key;
      final theme = entry.value;

      test('$mode theme defines filledButtonTheme with >= 48dp minimum height and symmetric vertical padding', () {
        final style = theme.filledButtonTheme.style;
        expect(style, isNotNull);

        final minSize = style!.minimumSize?.resolve(<WidgetState>{});
        expect(minSize, isNotNull);
        expect(minSize!.height, greaterThanOrEqualTo(48));

        final padding = style.padding?.resolve(<WidgetState>{}) as EdgeInsets?;
        expect(padding, isNotNull);
        expect(padding!.top, greaterThanOrEqualTo(10));
        expect(padding.bottom, equals(padding.top));
      });

      testWidgets('$mode destructiveButtonStyle supports optional minimumSize and padding overrides', (tester) async {
        late ButtonStyle customStyle;
        await tester.pumpWidget(
          MaterialApp(
            theme: theme,
            home: Builder(
              builder: (context) {
                customStyle = LustrousTheme.destructiveButtonStyle(
                  context,
                  minimumSize: const Size(0, 56),
                  padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 14),
                );
                return const SizedBox.shrink();
              },
            ),
          ),
        );

        expect(customStyle.minimumSize?.resolve(<WidgetState>{}), const Size(0, 56));
        expect(
          customStyle.padding?.resolve(<WidgetState>{}),
          const EdgeInsets.symmetric(horizontal: 20, vertical: 14),
        );
        expect(customStyle.backgroundColor?.resolve(<WidgetState>{}), theme.colorScheme.error);
        expect(customStyle.foregroundColor?.resolve(<WidgetState>{}), theme.colorScheme.onError);
      });
    }
  });

  group('LustrousActionButton widget behavior', () {
    testWidgets('uses ConstrainedBox with minHeight and unconstrained maxHeight, expanding at 2.0x text scale', (tester) async {
      _setViewport(tester, const Size(360, 800));
      var tapped = false;
      var longPressed = false;

      await tester.pumpWidget(
        _wrapWithScale(
          textScale: 2.0,
          child: Scaffold(
            body: Padding(
              padding: const EdgeInsets.all(24),
              child: LustrousActionButton(
                minHeight: 56,
                destructive: true,
                borderRadius: 16,
                onPressed: () => tapped = true,
                onLongPress: () => longPressed = true,
                icon: const Icon(Icons.stop),
                label: 'Finish Recording & Diarize',
                labelStyle: const TextStyle(fontSize: 16, fontWeight: FontWeight.bold),
              ),
            ),
          ),
        ),
      );

      expect(tester.takeException(), isNull);

      final constrainedBox = tester.widget<ConstrainedBox>(
        find.descendant(
          of: find.byType(LustrousActionButton),
          matching: find.byType(ConstrainedBox),
        ).first,
      );
      expect(constrainedBox.constraints.minWidth, double.infinity);
      expect(constrainedBox.constraints.minHeight, 56);
      expect(constrainedBox.constraints.maxHeight, double.infinity);

      final buttonSize = tester.getSize(find.byType(LustrousActionButton));
      expect(buttonSize.height, greaterThan(56));

      await tester.tap(find.byType(LustrousActionButton));
      expect(tapped, isTrue);

      await tester.longPress(find.byType(LustrousActionButton));
      expect(longPressed, isTrue);
    });

    testWidgets('disables callbacks and shows contrast-safe spinner when loading is true', (tester) async {
      var tapped = false;
      final darkTheme = LustrousTheme.dark();

      await tester.pumpWidget(
        _wrapWithScale(
          textScale: 2.0,
          theme: darkTheme,
          child: Scaffold(
            body: Padding(
              padding: const EdgeInsets.all(24),
              child: LustrousActionButton(
                minHeight: 56,
                destructive: true,
                loading: true,
                spinnerSize: 20,
                onPressed: () => tapped = true,
                icon: const Icon(Icons.stop),
                label: 'Saving Recording...',
              ),
            ),
          ),
        ),
      );

      expect(tester.takeException(), isNull);
      final spinner = tester.widget<CircularProgressIndicator>(
        find.byType(CircularProgressIndicator),
      );
      expect(spinner.color, darkTheme.colorScheme.onError);

      await tester.tap(find.byType(LustrousActionButton));
      expect(tapped, isFalse);
    });
  });

  group('LoginScreen 1.0x centering and 2.0x / landscape scrolling', () {
    testWidgets('stays vertically centered at 1.0x text scale on portrait Pixel viewport', (tester) async {
      _setViewport(tester, const Size(412, 915));

      await tester.pumpWidget(
        _wrapWithScale(
          textScale: 1.0,
          child: const LoginScreen(),
        ),
      );

      expect(tester.takeException(), isNull);
      expect(find.byType(SingleChildScrollView), findsOneWidget);
      expect(find.text('Omi Pixel Authentication'), findsOneWidget);
      expect(find.text('Sign in with Google'), findsOneWidget);

      // Verify content is vertically centered (icon top is well below app bar, button bottom well above bottom)
      final iconRect = tester.getRect(find.byIcon(Icons.lock_person));
      final buttonRect = tester.getRect(find.text('Sign in with Google'));
      final contentMidY = (iconRect.top + buttonRect.bottom) / 2;
      expect(contentMidY, closeTo(915 / 2, 80));
    });

    testWidgets('scrolls smoothly with zero overflow at 2.0x text scale on compact portrait viewport', (tester) async {
      _setViewport(tester, const Size(360, 640));

      await tester.pumpWidget(
        _wrapWithScale(
          textScale: 2.0,
          child: const LoginScreen(),
        ),
      );

      expect(tester.takeException(), isNull);
      expect(find.byType(SingleChildScrollView), findsOneWidget);

      final signInFinder = find.text('Sign in with Google');
      await tester.scrollUntilVisible(
        signInFinder,
        150,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(signInFinder, findsOneWidget);
      expect(tester.getRect(signInFinder).bottom, lessThanOrEqualTo(640));
    });

    testWidgets('scrolls smoothly with zero overflow in landscape orientation at 2.0x text scale', (tester) async {
      _setViewport(tester, const Size(800, 360));

      await tester.pumpWidget(
        _wrapWithScale(
          textScale: 2.0,
          child: const LoginScreen(),
        ),
      );

      expect(tester.takeException(), isNull);
      final signInFinder = find.text('Sign in with Google');
      await tester.scrollUntilVisible(
        signInFinder,
        150,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(signInFinder, findsOneWidget);
      expect(tester.getRect(signInFinder).bottom, lessThanOrEqualTo(360));
    });
  });

  group('SetupWizardScreen 2.0x text scale', () {
    testWidgets('Step 1, Step 2, and Step 2 auth-blocked buttons expand cleanly at 2.0x text scale', (tester) async {
      _setViewport(tester, const Size(360, 800));

      await tester.pumpWidget(
        _wrapWithScale(
          textScale: 2.0,
          child: SetupWizardScreen(
            httpGet: _mockBootstrapHttp(
              clientConfig: _firebaseConfigPayload('scale-proj'),
            ),
            initializeFirebase: (opts) async {},
            signInWithGoogle: () async => null,
            currentUserEmail: () => 'user@example.com',
            verifyAccess: () async => const BackendAccessStatus.forbidden(
              statusCode: 403,
              email: 'user@example.com',
              message: 'Forbidden',
            ),
          ),
        ),
      );

      expect(tester.takeException(), isNull);

      // Step 1: Connect & Continue (>= 50dp)
      final connectButtonFinder = find.ancestor(
        of: find.text('Connect & Continue'),
        matching: find.byType(LustrousActionButton),
      );
      await tester.scrollUntilVisible(
        connectButtonFinder,
        150,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(tester.getSize(connectButtonFinder).height, greaterThanOrEqualTo(50));

      // Advance to Step 2
      await tester.tap(connectButtonFinder);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      // Step 2: Sign in with Google (>= 50dp)
      final signInButtonFinder = find.ancestor(
        of: find.text('Sign in with Google'),
        matching: find.byType(LustrousActionButton),
      );
      await tester.scrollUntilVisible(
        signInButtonFinder,
        150,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(tester.getSize(signInButtonFinder).height, greaterThanOrEqualTo(50));

      // Trigger auth-blocked card (HTTP 403)
      await tester.tap(signInButtonFinder);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      // Step 2 auth-blocked: Retry Verification (>= 48dp Android touch target minimum)
      final retryButtonFinder = find.ancestor(
        of: find.text('Retry Verification'),
        matching: find.byType(LustrousActionButton),
      );
      await tester.scrollUntilVisible(
        retryButtonFinder,
        150,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(tester.getSize(retryButtonFinder).height, greaterThanOrEqualTo(48));
    });
  });

  group('HomeScreen 2.0x text scale', () {
    testWidgets('Start Conversation button expands cleanly at 2.0x text scale and preserves long-press picker', (tester) async {
      _setViewport(tester, const Size(360, 800));

      await tester.pumpWidget(
        _wrapWithScale(
          textScale: 2.0,
          child: const HomeScreen(autoRefreshOnInit: false),
        ),
      );
      await tester.pump();

      expect(tester.takeException(), isNull);

      final startButtonFinder = find.ancestor(
        of: find.text('Start Conversation'),
        matching: find.byType(LustrousActionButton),
      );
      expect(startButtonFinder, findsOneWidget);
      expect(tester.getSize(startButtonFinder).height, greaterThanOrEqualTo(56));

      // Verify onLongPress still opens the Live Transcription Mode picker
      await tester.longPress(startButtonFinder);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(find.text('Live Transcription Mode'), findsOneWidget);
    });

    testWidgets('Return to Live Recording button expands cleanly at 2.0x text scale', (tester) async {
      _setViewport(tester, const Size(360, 800));
      SessionManager.instance.setRecordingStateForTesting(true);

      await tester.pumpWidget(
        _wrapWithScale(
          textScale: 2.0,
          child: const HomeScreen(autoRefreshOnInit: false),
        ),
      );
      await tester.pump();

      expect(tester.takeException(), isNull);

      final returnButtonFinder = find.ancestor(
        of: find.text('Return to Live Recording'),
        matching: find.byType(LustrousActionButton),
      );
      expect(returnButtonFinder, findsOneWidget);
      expect(tester.getSize(returnButtonFinder).height, greaterThanOrEqualTo(48));
    });
  });

  group('LiveScreen 2.0x text scale', () {
    testWidgets('Finish Recording & Diarize button expands cleanly at 2.0x text scale with zero overflow', (tester) async {
      _setViewport(tester, const Size(360, 800));

      await tester.pumpWidget(
        _wrapWithScale(
          textScale: 2.0,
          child: const LiveScreen(),
        ),
      );
      await tester.pump();

      expect(tester.takeException(), isNull);

      final finishButtonFinder = find.ancestor(
        of: find.text('Finish Recording & Diarize'),
        matching: find.byType(LustrousActionButton),
      );
      expect(finishButtonFinder, findsOneWidget);
      expect(tester.getSize(finishButtonFinder).height, greaterThan(56));
    });
  });

  group('Static source guard for fixed-height action buttons', () {
    test('migrated screens do not wrap primary FilledButton.icon controls in fixed-height SizedBox', () {
      const targetFiles = [
        'lib/ui/live_screen.dart',
        'lib/ui/setup_wizard_screen.dart',
        'lib/ui/home_screen.dart',
      ];
      final fixedHeightFilledButtonPattern = RegExp(
        r'SizedBox\s*\([^)]*height\s*:\s*\d+[^)]*child\s*:\s*FilledButton',
        dotAll: true,
      );

      for (final path in targetFiles) {
        final content = File(path).readAsStringSync();
        expect(
          fixedHeightFilledButtonPattern.hasMatch(content),
          isFalse,
          reason: '$path still wraps a FilledButton in a fixed-height SizedBox',
        );
      }
    });
  });
}
