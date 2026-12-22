import 'dart:convert';
import 'package:firebase_core/firebase_core.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:omi_pixel/models/backend_access_status.dart';
import 'package:omi_pixel/models/segment.dart';
import 'package:omi_pixel/models/session.dart';
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/gemini_live_service.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/home_screen.dart';
import 'package:omi_pixel/ui/live_screen.dart';
import 'package:omi_pixel/ui/login_screen.dart';
import 'package:omi_pixel/ui/session_detail_screen.dart';
import 'package:omi_pixel/ui/settings_screen.dart';
import 'package:omi_pixel/ui/setup_wizard_screen.dart';
import 'package:omi_pixel/ui/widgets/accessible_audio_scrubber.dart';
import 'package:omi_pixel/ui/widgets/accessible_status_banner.dart';
import 'package:omi_pixel/ui/widgets/selectable_option_card.dart';
import 'package:omi_pixel/ui/widgets/semantic_section_heading.dart';
import 'package:omi_pixel/ui/widgets/step_progress_pill.dart';
import 'package:omi_pixel/ui/widgets/transcript_segment_tile.dart';

Widget _wrapWithApp(Widget child) {
  return MaterialApp(
    theme: LustrousTheme.light(),
    home: Scaffold(body: Center(child: child)),
  );
}

void main() {
  group('AccessibleAudioScrubber semantics', () {
    test('formatDuration and formatSemanticValue produce spoken MM:SS timestamps', () {
      expect(AccessibleAudioScrubber.formatDuration(-5), '00:00');
      expect(AccessibleAudioScrubber.formatDuration(0), '00:00');
      expect(AccessibleAudioScrubber.formatDuration(80), '01:20');
      expect(AccessibleAudioScrubber.formatDuration(300), '05:00');
      expect(AccessibleAudioScrubber.formatSemanticValue(80, 300), '01:20 of 05:00');
      expect(AccessibleAudioScrubber.formatSemanticValue(0, 0), '00:00 of 00:00');
    });

    testWidgets('exposes Playback position label and formatted duration value', (WidgetTester tester) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      double? scrubbedValue;
      await tester.pumpWidget(
        _wrapWithApp(
          AccessibleAudioScrubber(
            value: 80.0,
            max: 300.0,
            onChanged: (v) => scrubbedValue = v,
          ),
        ),
      );

      final slider = tester.widget<Slider>(find.byType(Slider));
      expect(slider.semanticFormatterCallback, isNotNull);
      expect(slider.semanticFormatterCallback!(80.0), '01:20 of 05:00');
      expect(slider.semanticFormatterCallback!(300.0), '05:00 of 05:00');

      final SemanticsNode scrubberNode = tester.getSemantics(find.byType(AccessibleAudioScrubber));
      expect(
        scrubberNode,
        matchesSemantics(
          label: 'Playback position',
          value: '01:20 of 05:00',
          isSlider: true,
          hasIncreaseAction: true,
          hasDecreaseAction: true,
          hasFocusAction: true,
          isFocusable: true,
          hasEnabledState: true,
          isEnabled: true,
          increasedValue: '01:35 of 05:00',
          decreasedValue: '01:05 of 05:00',
        ),
      );

      // Trigger semantic increase action to confirm onChanged callback fires.
      tester.semantics.increase(find.semantics.byLabel('Playback position'));
      await tester.pump();
      expect(scrubbedValue, isNotNull);
      expect(scrubbedValue!, greaterThan(80.0));

      handle.dispose();
    });

    testWidgets('clamps safely when max is 0', (WidgetTester tester) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      await tester.pumpWidget(
        _wrapWithApp(
          AccessibleAudioScrubber(
            value: 10.0,
            max: 0.0,
            onChanged: (_) {},
          ),
        ),
      );

      final slider = tester.widget<Slider>(find.byType(Slider));
      expect(slider.max, 1.0);
      expect(slider.value, 0.0);
      expect(slider.semanticFormatterCallback!(slider.value), '00:00 of 00:00');
      expect(
        tester.getSemantics(find.byType(AccessibleAudioScrubber)),
        matchesSemantics(
          label: 'Playback position',
          value: '00:00 of 00:00',
          isSlider: true,
          hasIncreaseAction: true,
          hasDecreaseAction: true,
          hasFocusAction: true,
          isFocusable: true,
          hasEnabledState: true,
          isEnabled: true,
          increasedValue: '00:00 of 00:00',
          decreasedValue: '00:00 of 00:00',
        ),
      );

      handle.dispose();
    });
  });

  group('SelectableOptionCard semantics', () {
    testWidgets('exposes mutually exclusive button and selected states with decorative icons excluded', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      var tappedCount = 0;
      await tester.pumpWidget(
        _wrapWithApp(
          Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              SelectableOptionCard(
                selected: true,
                icon: Icons.record_voice_over,
                title: 'Verbatim',
                subtitle: 'Exact word-for-word live transcription.',
                onTap: () => tappedCount++,
              ),
              SelectableOptionCard(
                selected: false,
                icon: Icons.auto_fix_high,
                title: 'Smart',
                subtitle: 'Applies verbal self-corrections inline.',
                onTap: () => tappedCount++,
              ),
            ],
          ),
        ),
      );

      final cards = find.byType(SelectableOptionCard);
      expect(cards, findsNWidgets(2));

      expect(
        tester.getSemantics(cards.at(0)),
        matchesSemantics(
          label: 'Verbatim\nExact word-for-word live transcription.',
          isButton: true,
          hasSelectedState: true,
          isSelected: true,
          isInMutuallyExclusiveGroup: true,
          hasTapAction: true,
          hasFocusAction: true,
          isFocusable: true,
          hasEnabledState: true,
          isEnabled: true,
        ),
      );

      expect(
        tester.getSemantics(cards.at(1)),
        matchesSemantics(
          label: 'Smart\nApplies verbal self-corrections inline.',
          isButton: true,
          hasSelectedState: true,
          isSelected: false,
          isInMutuallyExclusiveGroup: true,
          hasTapAction: true,
          hasFocusAction: true,
          isFocusable: true,
          hasEnabledState: true,
          isEnabled: true,
        ),
      );

      // Decorative leading icon and selected checkmark must be wrapped in ExcludeSemantics.
      expect(
        find.ancestor(
          of: find.byIcon(Icons.check_circle),
          matching: find.byType(ExcludeSemantics),
        ),
        findsOneWidget,
      );
      expect(
        find.ancestor(
          of: find.byIcon(Icons.record_voice_over),
          matching: find.byType(ExcludeSemantics),
        ),
        findsOneWidget,
      );

      await tester.tap(cards.at(1));
      await tester.pump();
      expect(tappedCount, 1);

      handle.dispose();
    });

    testWidgets('HomeScreen live transcription mode bottom sheet uses SelectableOptionCard', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      SessionManager.instance.setRecordingStateForTesting(false);

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const HomeScreen(),
        ),
      );
      await tester.pump();

      await tester.longPress(find.text('Start Conversation'));
      await tester.pumpAndSettle();

      final cards = find.byType(SelectableOptionCard);
      expect(cards, findsNWidgets(2));

      expect(
        tester.getSemantics(cards.at(0)),
        matchesSemantics(
          label: 'Verbatim\nExact word-for-word live transcription including filler words.',
          isButton: true,
          hasSelectedState: true,
          isSelected: true,
          isInMutuallyExclusiveGroup: true,
          hasTapAction: true,
          hasFocusAction: true,
          isFocusable: true,
          hasEnabledState: true,
          isEnabled: true,
        ),
      );
      expect(
        tester.getSemantics(cards.at(1)),
        matchesSemantics(
          label: 'Smart (Inline Self-Corrections)\n'
              'Removes disfluencies and applies verbal self-corrections inline during live speech.',
          isButton: true,
          hasSelectedState: true,
          isSelected: false,
          isInMutuallyExclusiveGroup: true,
          hasTapAction: true,
          hasFocusAction: true,
          isFocusable: true,
          hasEnabledState: true,
          isEnabled: true,
        ),
      );

      handle.dispose();
    });
  });

  group('TranscriptSegmentTile semantics', () {
    final sampleSegment = Segment(
      speaker: 'Speaker 1',
      speakerId: 0,
      text: 'Let us deploy the Go service on Cloud Run.',
      start: 5.0,
      end: 12.0,
    );

    testWidgets('disables InkWell.onTap and omits button semantics when audioAvailable is false', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      var tapped = false;
      await tester.pumpWidget(
        _wrapWithApp(
          TranscriptSegmentTile(
            segment: sampleSegment,
            audioAvailable: false,
            isPlaying: false,
            onTap: () => tapped = true,
          ),
        ),
      );

      final inkWell = tester.widget<InkWell>(find.byType(InkWell));
      expect(inkWell.onTap, isNull);

      expect(
        tester.getSemantics(find.byType(TranscriptSegmentTile)),
        matchesSemantics(
          label: 'Speaker 1, 00:05 to 00:12. Let us deploy the Go service on Cloud Run.',
          isButton: false,
          hasEnabledState: false,
          isEnabled: false,
          hasSelectedState: false,
          isSelected: false,
          hasTapAction: false,
        ),
      );

      await tester.tap(find.byType(TranscriptSegmentTile));
      await tester.pump();
      expect(tapped, isFalse);

      handle.dispose();
    });

    testWidgets('exposes button, enabled, and onTapHint when playable and not currently playing', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      var tapped = false;
      await tester.pumpWidget(
        _wrapWithApp(
          TranscriptSegmentTile(
            segment: sampleSegment,
            audioAvailable: true,
            isPlaying: false,
            onTap: () => tapped = true,
          ),
        ),
      );

      final inkWell = tester.widget<InkWell>(find.byType(InkWell));
      expect(inkWell.onTap, isNotNull);

      final semantics = tester.getSemantics(find.byType(TranscriptSegmentTile));
      expect(
        semantics,
        matchesSemantics(
          label: 'Speaker 1, 00:05 to 00:12. Let us deploy the Go service on Cloud Run.',
          isButton: true,
          hasEnabledState: true,
          isEnabled: true,
          hasSelectedState: true,
          isSelected: false,
          hasTapAction: true,
          hasFocusAction: true,
          isFocusable: true,
        ),
      );
      expect(
        find.ancestor(
          of: find.byIcon(Icons.play_arrow),
          matching: find.byType(ExcludeSemantics),
        ),
        findsOneWidget,
      );

      final semanticsWidget = tester.widget<Semantics>(
        find.descendant(
          of: find.byType(TranscriptSegmentTile),
          matching: find.byWidgetPredicate(
            (w) => w is Semantics && w.properties.hintOverrides?.onTapHint != null,
          ),
        ),
      );
      expect(semanticsWidget.properties.hintOverrides?.onTapHint, 'Play from 00:05');

      await tester.tap(find.byType(TranscriptSegmentTile));
      await tester.pump();
      expect(tapped, isTrue);

      handle.dispose();
    });

    testWidgets('announces Currently playing and selected when active', (WidgetTester tester) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      await tester.pumpWidget(
        _wrapWithApp(
          TranscriptSegmentTile(
            segment: sampleSegment,
            audioAvailable: true,
            isPlaying: true,
            onTap: () {},
          ),
        ),
      );

      expect(
        tester.getSemantics(find.byType(TranscriptSegmentTile)),
        matchesSemantics(
          label: 'Speaker 1, 00:05 to 00:12, Currently playing. Let us deploy the Go service on Cloud Run.',
          isButton: true,
          hasEnabledState: true,
          isEnabled: true,
          hasSelectedState: true,
          isSelected: true,
          hasTapAction: true,
          hasFocusAction: true,
          isFocusable: true,
        ),
      );

      handle.dispose();
    });

    testWidgets('SessionDetailScreen renders TranscriptSegmentTile with null onTap when audio is unavailable', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      final session = Session(
        id: 'sess_no_audio',
        deviceId: 'omi_dev',
        title: 'No Audio Session',
        status: SessionStatus.completed,
        durationSeconds: 12.0,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
        segments: [sampleSegment],
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(session: session),
        ),
      );
      await tester.pump();

      final tileFinder = find.byType(TranscriptSegmentTile);
      expect(tileFinder, findsOneWidget);

      final tileInkWell = tester.widget<InkWell>(
        find.descendant(of: tileFinder, matching: find.byType(InkWell)),
      );
      expect(tileInkWell.onTap, isNull);

      expect(
        tester.getSemantics(tileFinder),
        matchesSemantics(
          label: 'Speaker 1, 00:05 to 00:12. Let us deploy the Go service on Cloud Run.',
          isButton: false,
          hasEnabledState: false,
          isEnabled: false,
          hasSelectedState: false,
          isSelected: false,
          hasTapAction: false,
        ),
      );

      handle.dispose();
    });
  });

  group('StepProgressPill semantics', () {
    testWidgets('announces current, completed, and upcoming step states as single semantic nodes', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      await tester.pumpWidget(
        _wrapWithApp(
          const Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              StepProgressPill(
                stepNumber: 1,
                totalSteps: 2,
                label: 'Backend',
                active: false,
                completed: true,
              ),
              StepProgressPill(
                stepNumber: 2,
                totalSteps: 2,
                label: 'Sign In',
                active: true,
                completed: false,
              ),
              StepProgressPill(
                stepNumber: 3,
                totalSteps: 3,
                label: 'Finish',
                active: false,
                completed: false,
              ),
            ],
          ),
        ),
      );

      final pills = find.byType(StepProgressPill);
      expect(pills, findsNWidgets(3));

      expect(
        tester.getSemantics(pills.at(0)),
        matchesSemantics(
          label: 'Step 1 of 2: Backend, completed',
          hasSelectedState: true,
          isSelected: false,
        ),
      );
      expect(
        tester.getSemantics(pills.at(1)),
        matchesSemantics(
          label: 'Step 2 of 2: Sign In, current',
          hasSelectedState: true,
          isSelected: true,
        ),
      );
      expect(
        tester.getSemantics(pills.at(2)),
        matchesSemantics(
          label: 'Step 3 of 3: Finish, upcoming',
          hasSelectedState: true,
          isSelected: false,
        ),
      );

      // Decorative check icon and inner row must be excluded from semantics.
      expect(
        find.ancestor(
          of: find.byIcon(Icons.check_circle),
          matching: find.byType(ExcludeSemantics),
        ),
        findsOneWidget,
      );

      handle.dispose();
    });

    testWidgets('SetupWizardScreen updates StepProgressPill semantics across steps 1 and 2', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      AuthService.instance.resetForTesting();

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SetupWizardScreen(
            httpGet: (Uri uri) async {
              if (uri.path.endsWith('/api/health')) {
                return http.Response(
                  jsonEncode({'status': 'ok', 'service': 'omi-pixel', 'version': '0.5.2'}),
                  200,
                );
              }
              if (uri.path.endsWith('/api/client-config')) {
                return http.Response(
                  jsonEncode({
                    'project_id': 'proj-test',
                    'api_key': 'key-test',
                    'app_id': '1:123:web:proj-test',
                    'messaging_sender_id': '123',
                    'auth_domain': 'proj-test.firebaseapp.com',
                    'storage_bucket': 'proj-test.firebasestorage.app',
                    'auth_disabled': false,
                  }),
                  200,
                );
              }
              return http.Response('not found', 404);
            },
            initializeFirebase: (FirebaseOptions _) async {},
          ),
        ),
      );
      await tester.pump();

      final pills = find.byType(StepProgressPill);
      expect(pills, findsNWidgets(2));

      // Step 1 active, Step 2 upcoming
      expect(
        tester.getSemantics(pills.at(0)),
        matchesSemantics(
          label: 'Step 1 of 2: Backend, current',
          hasSelectedState: true,
          isSelected: true,
        ),
      );
      expect(
        tester.getSemantics(pills.at(1)),
        matchesSemantics(
          label: 'Step 2 of 2: Sign In, upcoming',
          hasSelectedState: true,
          isSelected: false,
        ),
      );

      // Connect to backend to advance to Step 2
      await tester.enterText(find.byType(TextField), 'https://example.run.app');
      await tester.tap(find.text('Connect & Continue'));
      await tester.pumpAndSettle();

      // Step 1 completed, Step 2 current
      expect(
        tester.getSemantics(pills.at(0)),
        matchesSemantics(
          label: 'Step 1 of 2: Backend, completed',
          hasSelectedState: true,
          isSelected: false,
        ),
      );
      expect(
        tester.getSemantics(pills.at(1)),
        matchesSemantics(
          label: 'Step 2 of 2: Sign In, current',
          hasSelectedState: true,
          isSelected: true,
        ),
      );

      handle.dispose();
    });
  });

  group('AccessibleStatusBanner semantics', () {
    testWidgets('exposes isLiveRegion on all tone variants with decorative icon excluded', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();
      try {
        for (final tone in AccessibleStatusTone.values) {
          await tester.pumpWidget(
            _wrapWithApp(
              AccessibleStatusBanner(
                key: ValueKey(tone),
                tone: tone,
                message: 'Status message for ${tone.name}',
              ),
            ),
          );

          final node = tester.getSemantics(find.byType(AccessibleStatusBanner));
          expect(
            node,
            matchesSemantics(
              label: 'Status message for ${tone.name}',
              isLiveRegion: true,
            ),
            reason: 'Expected AccessibleStatusBanner(${tone.name}) to expose liveRegion',
          );

          expect(
            find.ancestor(
              of: find.descendant(
                of: find.byType(AccessibleStatusBanner),
                matching: find.byType(Icon),
              ),
              matching: find.byType(ExcludeSemantics),
            ),
            findsOneWidget,
          );
        }
      } finally {
        handle.dispose();
      }
    });

    testWidgets('keeps interactive actions and trailing buttons focusable outside the live-region summary', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();
      try {
        var actionTapped = 0;
        var trailingTapped = 0;

        await tester.pumpWidget(
          _wrapWithApp(
            AccessibleStatusBanner(
              tone: AccessibleStatusTone.danger,
              title: 'Access Denied',
              message: 'Your account is not allowlisted.',
              trailing: TextButton(
                onPressed: () => trailingTapped++,
                child: const Text('Help'),
              ),
              actions: [
                FilledButton(
                  onPressed: () => actionTapped++,
                  child: const Text('Retry'),
                ),
              ],
            ),
          ),
        );

        final liveSummaryFinder = find.descendant(
          of: find.byType(AccessibleStatusBanner),
          matching: find.byWidgetPredicate(
            (w) => w is Semantics && w.properties.liveRegion == true,
          ),
        );
        expect(liveSummaryFinder, findsOneWidget);

        final summaryNode = tester.getSemantics(liveSummaryFinder);
        expect(
          summaryNode,
          matchesSemantics(
            label: 'Access Denied\nYour account is not allowlisted.',
            isLiveRegion: true,
          ),
        );

        final retryNode = tester.getSemantics(find.widgetWithText(FilledButton, 'Retry'));
        expect(retryNode.getSemanticsData().flagsCollection.isLiveRegion, isFalse);

        final helpNode = tester.getSemantics(find.widgetWithText(TextButton, 'Help'));
        expect(helpNode.getSemanticsData().flagsCollection.isLiveRegion, isFalse);

        await tester.tap(find.text('Retry'));
        await tester.tap(find.text('Help'));
        await tester.pump();
        expect(actionTapped, 1);
        expect(trailingTapped, 1);
      } finally {
        handle.dispose();
      }
    });
  });

  group('URL InputDecoration.errorText and screen live-region semantics', () {
    testWidgets('SetupWizardScreen binds URL validation errors to InputDecoration.errorText and uses liveRegion for backend errors', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();
      try {
        SharedPreferences.setMockInitialValues({});
        await SettingsService.instance.init();
        AuthService.instance.resetForTesting();

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SetupWizardScreen(
              httpGet: (_) async => throw Exception('Connection refused'),
            ),
          ),
        );
        await tester.pump();

        // 1. Empty URL -> InputDecoration.errorText (not detached banner)
        await tester.tap(find.text('Connect & Continue'));
        await tester.pumpAndSettle();

        var field = tester.widget<TextField>(find.byType(TextField));
        expect(field.decoration?.errorText, isNotNull);
        expect(field.decoration?.errorText, contains('Please enter'));
        expect(field.decoration?.errorMaxLines, 3);
        expect(find.byType(AccessibleStatusBanner), findsNothing);

        // 2. Non-HTTPS URL -> InputDecoration.errorText
        await tester.enterText(find.byType(TextField), 'http://backend.example.invalid');
        await tester.pump();
        // Editing clears prior errorText
        field = tester.widget<TextField>(find.byType(TextField));
        expect(field.decoration?.errorText, isNull);

        await tester.tap(find.text('Connect & Continue'));
        await tester.pumpAndSettle();

        field = tester.widget<TextField>(find.byType(TextField));
        expect(field.decoration?.errorText, contains('https://'));
        expect(find.byType(AccessibleStatusBanner), findsNothing);

        // 3. Valid HTTPS URL that fails network check -> AccessibleStatusBanner with liveRegion
        await tester.enterText(find.byType(TextField), 'https://unreachable.run.app');
        await tester.tap(find.text('Connect & Continue'));
        await tester.pumpAndSettle();

        field = tester.widget<TextField>(find.byType(TextField));
        expect(field.decoration?.errorText, isNull);
        expect(find.byType(AccessibleStatusBanner), findsOneWidget);
        expect(
          tester.getSemantics(find.byType(AccessibleStatusBanner))
              .getSemanticsData()
              .flagsCollection
              .isLiveRegion,
          isTrue,
        );
      } finally {
        handle.dispose();
      }
    });

    testWidgets('SettingsScreen separates URL InputDecoration.errorText from async AccessibleStatusBanner', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();
      try {
        SharedPreferences.setMockInitialValues({});
        await SettingsService.instance.init();
        AuthService.instance.resetForTesting();

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SettingsScreen(
              httpGet: (Uri uri) async {
                if (uri.path.endsWith('/api/health')) {
                  return http.Response(
                    jsonEncode({'status': 'ok', 'service': 'omi-pixel', 'version': '0.5.5'}),
                    200,
                  );
                }
                if (uri.path.endsWith('/api/client-config')) {
                  return http.Response(jsonEncode({'auth_disabled': true}), 200);
                }
                return http.Response('not found', 404);
              },
            ),
          ),
        );
        await tester.pump();

        // 1. Empty URL on Test Connection -> InputDecoration.errorText
        await tester.tap(find.text('Test Connection'));
        await tester.pumpAndSettle();

        var field = tester.widget<TextField>(find.byType(TextField));
        expect(field.decoration?.errorText, 'Please enter a Cloud Run URL');
        expect(field.decoration?.errorMaxLines, 3);
        expect(find.byType(AccessibleStatusBanner), findsNothing);

        // 2. Invalid http:// URL -> InputDecoration.errorText
        await tester.enterText(find.byType(TextField), 'http://backend.example.invalid');
        await tester.tap(find.text('Test Connection'));
        await tester.pumpAndSettle();

        field = tester.widget<TextField>(find.byType(TextField));
        expect(field.decoration?.errorText, contains('https://'));
        expect(find.byType(AccessibleStatusBanner), findsNothing);

        // 3. Valid HTTPS URL -> async result rendered in AccessibleStatusBanner with liveRegion
        await tester.enterText(find.byType(TextField), 'https://example.run.app');
        await tester.tap(find.text('Test Connection'));
        await tester.pumpAndSettle();

        field = tester.widget<TextField>(find.byType(TextField));
        expect(field.decoration?.errorText, isNull);
        final bannerFinder = find.byType(AccessibleStatusBanner);
        expect(bannerFinder, findsOneWidget);
        expect(
          tester.widget<AccessibleStatusBanner>(bannerFinder).tone,
          AccessibleStatusTone.positive,
        );
        expect(
          tester.getSemantics(bannerFinder)
              .getSemanticsData()
              .flagsCollection
              .isLiveRegion,
          isTrue,
        );
      } finally {
        handle.dispose();
      }
    });

    testWidgets('LiveScreen uses liveRegion for reconnect banner while keeping 1Hz timer and transcript non-live-region', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();
      try {
        SharedPreferences.setMockInitialValues({});
        await SettingsService.instance.init();
        SessionManager.instance.setRecordingStateForTesting(true);
        SessionManager.instance.setLiveTranscriptionStateForTesting(
          LiveTranscriptionState.reconnecting,
        );
        SessionManager.instance.resetLiveTranscriptForTesting();
        SessionManager.instance.ingestTranscriptEventForTesting(
          LiveTranscriptEvent(
            text: 'Testing interim transcript chunk',
            isTurnComplete: false,
            timestamp: 1.0,
          ),
        );

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: const LiveScreen(),
          ),
        );
        await tester.pump();

        // Reconnect banner exposes liveRegion
        final bannerFinder = find.byType(AccessibleStatusBanner);
        expect(bannerFinder, findsOneWidget);
        expect(
          tester.getSemantics(bannerFinder)
              .getSemanticsData()
              .flagsCollection
              .isLiveRegion,
          isTrue,
        );

        // 1Hz timer must NOT be a live region
        final timerNode = tester.getSemantics(find.text('00:00'));
        expect(timerNode.getSemanticsData().flagsCollection.isLiveRegion, isFalse);

        // Interim live transcript chunk in ListView.builder must NOT be a live region
        final transcriptNode = tester.getSemantics(
          find.text('Testing interim transcript chunk'),
        );
        expect(transcriptNode.getSemanticsData().flagsCollection.isLiveRegion, isFalse);
      } finally {
        SessionManager.instance.setRecordingStateForTesting(false);
        SessionManager.instance.setLiveTranscriptionStateForTesting(
          LiveTranscriptionState.disabled,
        );
        handle.dispose();
      }
    });

    testWidgets('HomeScreen HTTP 403 auth banner exposes liveRegion while keeping action buttons focusable', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();
      try {
        SharedPreferences.setMockInitialValues({
          'cloud_run_url': 'https://example.run.app',
          'onboarding_skipped': true,
        });
        await SettingsService.instance.init();
        AuthService.instance.resetForTesting(
          mode: BackendAuthMode.firebaseConfigured,
          isAvailable: true,
        );
        SessionManager.instance.setRecordingStateForTesting(false);
        SessionManager.instance.setBackendAccessStatusForTesting(
          const BackendAccessStatus.forbidden(email: 'user@example.com'),
        );

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: const HomeScreen(autoRefreshOnInit: false),
          ),
        );
        await tester.pump();

        final bannerFinder = find.byType(AccessibleStatusBanner);
        expect(bannerFinder, findsOneWidget);

        final liveSummaryFinder = find.descendant(
          of: bannerFinder,
          matching: find.byWidgetPredicate(
            (w) => w is Semantics && w.properties.liveRegion == true,
          ),
        );
        expect(liveSummaryFinder, findsOneWidget);
        expect(
          tester.getSemantics(liveSummaryFinder)
              .getSemanticsData()
              .flagsCollection
              .isLiveRegion,
          isTrue,
        );

        // Action buttons remain outside the live-region summary and are focusable
        final copyNode = tester.getSemantics(find.text('Copy Command'));
        expect(copyNode.getSemanticsData().flagsCollection.isLiveRegion, isFalse);
        final retryNode = tester.getSemantics(find.text('Retry'));
        expect(retryNode.getSemanticsData().flagsCollection.isLiveRegion, isFalse);
      } finally {
        SessionManager.instance.setBackendAccessStatusForTesting(
          const BackendAccessStatus.unknown(),
        );
        handle.dispose();
      }
    });
  });

  group('SemanticSectionHeading semantics', () {
    testWidgets('exposes isHeader and applies LustrousTheme typography presets in Light and Dark themes', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      for (final theme in [LustrousTheme.light(), LustrousTheme.dark()]) {
        await tester.pumpWidget(
          MaterialApp(
            theme: theme,
            home: Scaffold(
              body: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const SemanticSectionHeading.headlineSmall(
                    'Step Heading',
                    textAlign: TextAlign.center,
                  ),
                  const SemanticSectionHeading.titleLarge(
                    'Sheet Heading',
                    overflow: TextOverflow.ellipsis,
                    maxLines: 1,
                  ),
                  SemanticSectionHeading.titleMedium(
                    'Section Heading',
                    color: theme.colorScheme.primary,
                  ),
                  SemanticSectionHeading.titleSmall(
                    'Card Heading',
                    color: theme.colorScheme.primary,
                  ),
                ],
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        final headings = find.byType(SemanticSectionHeading);
        expect(headings, findsNWidgets(4));

        expect(
          tester.getSemantics(headings.at(0)),
          matchesSemantics(isHeader: true, label: 'Step Heading'),
        );
        expect(
          tester.getSemantics(headings.at(1)),
          matchesSemantics(isHeader: true, label: 'Sheet Heading'),
        );
        expect(
          tester.getSemantics(headings.at(2)),
          matchesSemantics(isHeader: true, label: 'Section Heading'),
        );
        expect(
          tester.getSemantics(headings.at(3)),
          matchesSemantics(isHeader: true, label: 'Card Heading'),
        );

        final resolvedTheme = Theme.of(tester.element(find.byType(Scaffold)));

        final headlineText = tester.widget<Text>(find.text('Step Heading'));
        expect(headlineText.style?.fontSize, resolvedTheme.textTheme.headlineSmall?.fontSize);
        expect(headlineText.style?.fontWeight, FontWeight.bold);
        expect(headlineText.textAlign, TextAlign.center);

        final sheetText = tester.widget<Text>(find.text('Sheet Heading'));
        expect(sheetText.style?.fontSize, resolvedTheme.textTheme.titleLarge?.fontSize);
        expect(sheetText.overflow, TextOverflow.ellipsis);
        expect(sheetText.maxLines, 1);

        final sectionText = tester.widget<Text>(find.text('Section Heading'));
        expect(sectionText.style?.fontSize, resolvedTheme.textTheme.titleMedium?.fontSize);
        expect(sectionText.style?.color, resolvedTheme.colorScheme.primary);

        final cardText = tester.widget<Text>(find.text('Card Heading'));
        expect(cardText.style?.fontSize, resolvedTheme.textTheme.titleSmall?.fontSize);
        expect(cardText.style?.color, resolvedTheme.colorScheme.primary);
      }

      handle.dispose();
    });

    testWidgets('LoginScreen exposes isHeader on authentication heading in both auth modes', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      AuthService.instance.resetForTesting();
      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const LoginScreen(),
        ),
      );
      await tester.pump();

      expect(
        tester.getSemantics(find.byType(SemanticSectionHeading)),
        matchesSemantics(isHeader: true, label: 'Omi Pixel Authentication'),
      );

      AuthService.instance.authModeNotifier.value = BackendAuthMode.localNoAuth;
      await tester.pump();

      expect(
        tester.getSemantics(find.byType(SemanticSectionHeading)),
        matchesSemantics(isHeader: true, label: 'Local No-Auth Mode'),
      );

      AuthService.instance.resetForTesting();
      handle.dispose();
    });

    testWidgets('SetupWizardScreen exposes isHeader on step 1 and step 2 headings', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      AuthService.instance.resetForTesting();

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SetupWizardScreen(
            httpGet: (Uri uri) async {
              if (uri.path.endsWith('/api/health')) {
                return http.Response(
                  jsonEncode({'status': 'ok', 'service': 'omi-pixel', 'version': '0.5.5'}),
                  200,
                );
              }
              if (uri.path.endsWith('/api/client-config')) {
                return http.Response(
                  jsonEncode({
                    'project_id': 'proj-test',
                    'api_key': 'key-test',
                    'app_id': '1:123:web:proj-test',
                    'messaging_sender_id': '123',
                    'auth_domain': 'proj-test.firebaseapp.com',
                    'storage_bucket': 'proj-test.firebasestorage.app',
                    'auth_disabled': false,
                  }),
                  200,
                );
              }
              return http.Response('not found', 404);
            },
            initializeFirebase: (FirebaseOptions _) async {},
          ),
        ),
      );
      await tester.pump();

      expect(
        tester.getSemantics(find.byType(SemanticSectionHeading)),
        matchesSemantics(isHeader: true, label: 'Connect Your Backend'),
      );

      await tester.enterText(find.byType(TextField), 'https://example.run.app');
      await tester.tap(find.text('Connect & Continue'));
      await tester.pumpAndSettle();

      expect(
        tester.getSemantics(find.byType(SemanticSectionHeading)),
        matchesSemantics(isHeader: true, label: 'Sign In with Google'),
      );

      handle.dispose();
    });

    testWidgets('HomeScreen exposes isHeader on Recent Conversations and Live Transcription Mode without merging refresh button', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      SessionManager.instance.setRecordingStateForTesting(false);

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const HomeScreen(autoRefreshOnInit: false),
        ),
      );
      await tester.pump();

      final recentHeading = find.byWidgetPredicate(
        (w) => w is SemanticSectionHeading && w.text == 'Recent Conversations',
      );
      expect(recentHeading, findsOneWidget);
      expect(
        tester.getSemantics(recentHeading),
        matchesSemantics(isHeader: true, label: 'Recent Conversations'),
      );

      // Adjacent refresh IconButton must remain outside the header semantic node.
      expect(
        find.descendant(of: recentHeading, matching: find.byType(IconButton)),
        findsNothing,
      );

      await tester.longPress(find.text('Start Conversation'));
      await tester.pumpAndSettle();

      final sheetHeading = find.byWidgetPredicate(
        (w) => w is SemanticSectionHeading && w.text == 'Live Transcription Mode',
      );
      expect(sheetHeading, findsOneWidget);
      expect(
        tester.getSemantics(sheetHeading),
        matchesSemantics(isHeader: true, label: 'Live Transcription Mode'),
      );

      handle.dispose();
    });

    testWidgets('SessionDetailScreen exposes isHeader on session title, AI Summary, and Diarized Turns', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      final session = Session(
        id: 'sess_headings',
        deviceId: 'omi_dev',
        title: 'Architecture Sync',
        summary: 'Agreed to standardize heading semantics across Flutter screens.',
        status: SessionStatus.completed,
        durationSeconds: 30.0,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
        segments: [
          Segment(
            speaker: 'Speaker 1',
            speakerId: 0,
            text: 'Let us add SemanticSectionHeading.',
            start: 0.0,
            end: 4.0,
          ),
        ],
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(session: session),
        ),
      );
      await tester.pump();

      final titleHeading = find.byWidgetPredicate(
        (w) => w is SemanticSectionHeading && w.text == 'Architecture Sync',
      );
      final summaryHeading = find.byWidgetPredicate(
        (w) => w is SemanticSectionHeading && w.text == 'AI Summary',
      );
      final turnsHeading = find.byWidgetPredicate(
        (w) => w is SemanticSectionHeading && w.text == 'Diarized Turns (1)',
      );

      expect(titleHeading, findsOneWidget);
      expect(summaryHeading, findsOneWidget);
      expect(turnsHeading, findsOneWidget);

      expect(
        tester.getSemantics(titleHeading),
        matchesSemantics(isHeader: true, label: 'Architecture Sync'),
      );
      expect(
        tester.getSemantics(summaryHeading),
        matchesSemantics(isHeader: true, label: 'AI Summary'),
      );
      expect(
        tester.getSemantics(turnsHeading),
        matchesSemantics(isHeader: true, label: 'Diarized Turns (1)'),
      );

      // Decorative sparkle icon next to AI Summary must be excluded from semantics.
      expect(
        find.ancestor(
          of: find.byIcon(Icons.auto_awesome),
          matching: find.byType(ExcludeSemantics),
        ),
        findsOneWidget,
      );

      handle.dispose();
    });

    testWidgets('SettingsScreen exposes isHeader on all rendered section headings', (
      WidgetTester tester,
    ) async {
      final SemanticsHandle handle = tester.ensureSemantics();

      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      AuthService.instance.resetForTesting();

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const SettingsScreen(),
        ),
      );
      await tester.pump();

      const expectedHeadings = [
        'Cloud Run Backend Service',
        'Google Account & Authentication',
        'Google Gemini Models (Vertex AI)',
        'Appearance & Preferences',
        'Omi Hardware Button Control',
        'Diagnostics & Logs',
      ];

      for (final title in expectedHeadings) {
        final headingFinder = find.byWidgetPredicate(
          (w) => w is SemanticSectionHeading && w.text == title,
        );
        await tester.scrollUntilVisible(
          headingFinder,
          300.0,
          scrollable: find.byType(Scrollable).first,
        );
        expect(headingFinder, findsOneWidget);
        expect(
          tester.getSemantics(headingFinder),
          matchesSemantics(isHeader: true, label: title),
        );
      }

      handle.dispose();
    });
  });
}
