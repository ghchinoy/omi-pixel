import 'dart:io';
import 'dart:math' as math;

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/live_screen.dart';
import 'package:omi_pixel/ui/widgets/accessible_status_banner.dart';
import 'package:omi_pixel/ui/widgets/live_status_dot.dart';

double _linearizeChannel(double channel) {
  return channel <= 0.04045
      ? channel / 12.92
      : math.pow((channel + 0.055) / 1.055, 2.4).toDouble();
}

/// Computes W3C WCAG 2.2 relative luminance for an sRGB [Color].
double relativeLuminance(Color color) {
  final r = _linearizeChannel(color.r);
  final g = _linearizeChannel(color.g);
  final b = _linearizeChannel(color.b);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/// Computes W3C WCAG 2.2 contrast ratio between [foreground] and [background].
double contrastRatio(Color foreground, Color background) {
  final effectiveFg = foreground.a < 1.0
      ? Color.alphaBlend(foreground, background)
      : foreground;
  final l1 = relativeLuminance(effectiveFg);
  final l2 = relativeLuminance(background);
  final lighter = math.max(l1, l2);
  final darker = math.min(l1, l2);
  return (lighter + 0.05) / (darker + 0.05);
}

void main() {
  group('LustrousColors subtleText and subtleIcon tokens', () {
    test('exposes expected Light and Dark hex values', () {
      expect(LustrousColors.light.subtleText, const Color(0xFF475569));
      expect(LustrousColors.light.subtleIcon, const Color(0xFF64748B));
      expect(LustrousColors.dark.subtleText, const Color(0xFF94A3B8));
      expect(LustrousColors.dark.subtleIcon, const Color(0xFF8496AE));
    });

    test('copyWith overrides subtleText and subtleIcon while preserving other fields', () {
      const customText = Color(0xFF112233);
      const customIcon = Color(0xFF445566);

      final updated = LustrousColors.light.copyWith(
        subtleText: customText,
        subtleIcon: customIcon,
      );

      expect(updated.subtleText, customText);
      expect(updated.subtleIcon, customIcon);
      expect(updated.positive, LustrousColors.light.positive);
      expect(updated.warning, LustrousColors.light.warning);
      expect(updated.danger, LustrousColors.light.danger);

      final unchanged = LustrousColors.dark.copyWith();
      expect(unchanged.subtleText, LustrousColors.dark.subtleText);
      expect(unchanged.subtleIcon, LustrousColors.dark.subtleIcon);
    });

    test('lerp interpolates subtleText and subtleIcon between Light and Dark', () {
      final atZero = LustrousColors.light.lerp(LustrousColors.dark, 0.0);
      expect(atZero.subtleText, LustrousColors.light.subtleText);
      expect(atZero.subtleIcon, LustrousColors.light.subtleIcon);

      final atMid = LustrousColors.light.lerp(LustrousColors.dark, 0.5);
      expect(
        atMid.subtleText,
        Color.lerp(LustrousColors.light.subtleText, LustrousColors.dark.subtleText, 0.5),
      );
      expect(
        atMid.subtleIcon,
        Color.lerp(LustrousColors.light.subtleIcon, LustrousColors.dark.subtleIcon, 0.5),
      );

      final atOne = LustrousColors.light.lerp(LustrousColors.dark, 1.0);
      expect(atOne.subtleText, LustrousColors.dark.subtleText);
      expect(atOne.subtleIcon, LustrousColors.dark.subtleIcon);
    });
  });

  group('WCAG 2.2 Level AA token contrast checks (Light & Dark)', () {
    for (final entry in <String, ThemeData>{
      'light': LustrousTheme.light(),
      'dark': LustrousTheme.dark(),
    }.entries) {
      final mode = entry.key;
      final theme = entry.value;
      final scheme = theme.colorScheme;
      final lustrous = theme.extension<LustrousColors>()!;

      test('$mode theme meets SC 1.4.3 (>= 4.5:1) for all audited text pairs', () {
        // Destructive button label (onError on error)
        expect(
          contrastRatio(scheme.onError, scheme.error),
          greaterThanOrEqualTo(4.5),
          reason: '$mode destructive button contrast failed SC 1.4.3',
        );

        // Warning SnackBar (onWarningContainer on warningContainer)
        expect(
          contrastRatio(lustrous.onWarningContainer, lustrous.warningContainer),
          greaterThanOrEqualTo(4.5),
          reason: '$mode warning SnackBar contrast failed SC 1.4.3',
        );

        // Danger SnackBar (onDangerContainer on dangerContainer)
        expect(
          contrastRatio(lustrous.onDangerContainer, lustrous.dangerContainer),
          greaterThanOrEqualTo(4.5),
          reason: '$mode danger SnackBar contrast failed SC 1.4.3',
        );

        // Positive SnackBar (onPositiveContainer on positiveContainer)
        expect(
          contrastRatio(lustrous.onPositiveContainer, lustrous.positiveContainer),
          greaterThanOrEqualTo(4.5),
          reason: '$mode positive SnackBar contrast failed SC 1.4.3',
        );

        // Neutral SnackBar (onInverseSurface and default action inversePrimary on inverseSurface)
        expect(
          contrastRatio(scheme.onInverseSurface, scheme.inverseSurface),
          greaterThanOrEqualTo(4.5),
          reason: '$mode neutral SnackBar contrast failed SC 1.4.3',
        );
        expect(
          contrastRatio(scheme.inversePrimary, scheme.inverseSurface),
          greaterThanOrEqualTo(4.5),
          reason: '$mode neutral SnackBar action contrast failed SC 1.4.3',
        );

        // BLE scanner text (subtleText on surfaceContainerLow and surface)
        expect(
          contrastRatio(lustrous.subtleText, scheme.surfaceContainerLow),
          greaterThanOrEqualTo(4.5),
          reason: '$mode subtleText on surfaceContainerLow failed SC 1.4.3',
        );
        expect(
          contrastRatio(lustrous.subtleText, scheme.surface),
          greaterThanOrEqualTo(4.5),
          reason: '$mode subtleText on surface failed SC 1.4.3',
        );

        // Empty-state helper text (subtleText on scaffoldBackgroundColor)
        expect(
          contrastRatio(lustrous.subtleText, theme.scaffoldBackgroundColor),
          greaterThanOrEqualTo(4.5),
          reason: '$mode subtleText on scaffoldBackgroundColor failed SC 1.4.3',
        );

        // LiveScreen audio health pill token pairs (all 5 states)
        final audioPillPairs = <String, (Color, Color)>{
          'disconnected': (lustrous.onDangerContainer, lustrous.dangerContainer),
          'stalled': (lustrous.onWarningContainer, lustrous.warningContainer),
          'quiet': (scheme.onSurfaceVariant, scheme.surfaceContainerHigh),
          'active': (lustrous.onPositiveContainer, lustrous.positiveContainer),
          'waiting': (scheme.onPrimaryContainer, scheme.primaryContainer),
        };
        for (final pair in audioPillPairs.entries) {
          final (fg, bg) = pair.value;
          expect(
            contrastRatio(fg, bg),
            greaterThanOrEqualTo(4.5),
            reason: '$mode LiveScreen audio pill (${pair.key}) contrast failed SC 1.4.3',
          );
        }
      });

      test('$mode theme meets SC 1.4.11 (>= 3.0:1) for all audited icons and status dots', () {
        // LiveStatusDot disconnected (warning on scaffoldBackgroundColor)
        expect(
          contrastRatio(lustrous.warning, theme.scaffoldBackgroundColor),
          greaterThanOrEqualTo(3.0),
          reason: '$mode disconnected LiveStatusDot contrast failed SC 1.4.11',
        );

        // LiveStatusDot recording (danger on scaffoldBackgroundColor)
        expect(
          contrastRatio(lustrous.danger, theme.scaffoldBackgroundColor),
          greaterThanOrEqualTo(3.0),
          reason: '$mode recording LiveStatusDot contrast failed SC 1.4.11',
        );

        // Non-Omi Bluetooth icon (onSurfaceVariant on surfaceContainerHighest)
        expect(
          contrastRatio(scheme.onSurfaceVariant, scheme.surfaceContainerHighest),
          greaterThanOrEqualTo(3.0),
          reason: '$mode non-Omi Bluetooth icon contrast failed SC 1.4.11',
        );

        // Empty-state icons (subtleIcon on scaffoldBackgroundColor and surfaceContainerLow)
        expect(
          contrastRatio(lustrous.subtleIcon, theme.scaffoldBackgroundColor),
          greaterThanOrEqualTo(3.0),
          reason: '$mode subtleIcon on scaffoldBackgroundColor failed SC 1.4.11',
        );
        expect(
          contrastRatio(lustrous.subtleIcon, scheme.surfaceContainerLow),
          greaterThanOrEqualTo(3.0),
          reason: '$mode subtleIcon on surfaceContainerLow failed SC 1.4.11',
        );
      });
    }
  });

  group('Shared accessible helpers widget verification', () {
    for (final entry in <String, ThemeData>{
      'light': LustrousTheme.light(),
      'dark': LustrousTheme.dark(),
    }.entries) {
      final mode = entry.key;
      final theme = entry.value;

      testWidgets('$mode destructiveButtonStyle pairs error and onError in enabled and disabled states', (tester) async {
        await tester.pumpWidget(
          MaterialApp(
            theme: theme,
            home: Scaffold(
              body: Builder(
                builder: (context) => Column(
                  children: [
                    FilledButton(
                      style: LustrousTheme.destructiveButtonStyle(context),
                      onPressed: () {},
                      child: const Text('Delete'),
                    ),
                    FilledButton.icon(
                      style: LustrousTheme.destructiveButtonStyle(context),
                      onPressed: null,
                      icon: CircularProgressIndicator(
                        strokeWidth: 2,
                        color: Theme.of(context).colorScheme.onError,
                      ),
                      label: const Text('Saving Recording...'),
                    ),
                  ],
                ),
              ),
            ),
          ),
        );

        final enabledButton = tester.widget<FilledButton>(
          find.widgetWithText(FilledButton, 'Delete'),
        );
        final bg = enabledButton.style!.backgroundColor!.resolve(<WidgetState>{})!;
        final fg = enabledButton.style!.foregroundColor!.resolve(<WidgetState>{})!;

        expect(bg, theme.colorScheme.error);
        expect(fg, theme.colorScheme.onError);
        expect(contrastRatio(fg, bg), greaterThanOrEqualTo(4.5));

        final disabledStates = <WidgetState>{WidgetState.disabled};
        final disabledBg = enabledButton.style!.backgroundColor!.resolve(disabledStates)!;
        final disabledFg = enabledButton.style!.foregroundColor!.resolve(disabledStates)!;
        final spinner = tester.widget<CircularProgressIndicator>(
          find.byType(CircularProgressIndicator),
        );

        expect(disabledBg, theme.colorScheme.error);
        expect(disabledFg, theme.colorScheme.onError);
        expect(contrastRatio(disabledFg, disabledBg), greaterThanOrEqualTo(4.5));
        expect(contrastRatio(spinner.color!, disabledBg), greaterThanOrEqualTo(4.5));
      });

      testWidgets('$mode showLustrousSnackBar pairs background, text, and action colors across severities', (tester) async {
        final lustrous = theme.extension<LustrousColors>()!;
        const customActionColor = Color(0xFF123456);

        await tester.pumpWidget(
          MaterialApp(
            theme: theme,
            home: Scaffold(
              body: Builder(
                builder: (context) => Column(
                  children: [
                    ElevatedButton(
                      onPressed: () => showLustrousSnackBar(
                        context,
                        message: 'Warning message',
                        severity: LustrousSnackBarSeverity.warning,
                        action: SnackBarAction(label: 'Retry', onPressed: () {}),
                        clearExisting: true,
                      ),
                      child: const Text('Show Warning'),
                    ),
                    ElevatedButton(
                      onPressed: () => showLustrousSnackBar(
                        context,
                        message: 'Danger message',
                        severity: LustrousSnackBarSeverity.danger,
                        action: SnackBarAction(label: 'Dismiss', onPressed: () {}),
                        clearExisting: true,
                      ),
                      child: const Text('Show Danger'),
                    ),
                    ElevatedButton(
                      onPressed: () => showLustrousSnackBar(
                        context,
                        message: 'Positive message',
                        severity: LustrousSnackBarSeverity.positive,
                        action: SnackBarAction(label: 'View', onPressed: () {}),
                        clearExisting: true,
                      ),
                      child: const Text('Show Positive'),
                    ),
                    ElevatedButton(
                      onPressed: () => showLustrousSnackBar(
                        context,
                        message: 'Neutral message',
                        severity: LustrousSnackBarSeverity.neutral,
                        action: SnackBarAction(label: 'Undo', onPressed: () {}),
                        clearExisting: true,
                      ),
                      child: const Text('Show Neutral'),
                    ),
                    ElevatedButton(
                      onPressed: () => showLustrousSnackBar(
                        context,
                        message: 'Custom action color',
                        severity: LustrousSnackBarSeverity.warning,
                        action: SnackBarAction(
                          label: 'Custom',
                          textColor: customActionColor,
                          onPressed: () {},
                        ),
                        clearExisting: true,
                      ),
                      child: const Text('Show Custom'),
                    ),
                  ],
                ),
              ),
            ),
          ),
        );

        await tester.tap(find.text('Show Warning'));
        await tester.pump();
        final warnBar = tester.widget<SnackBar>(find.byType(SnackBar));
        final warnText = tester.widget<Text>(find.text('Warning message'));
        expect(warnBar.backgroundColor, lustrous.warningContainer);
        expect(warnText.style?.color, lustrous.onWarningContainer);
        expect(warnBar.action?.textColor, lustrous.onWarningContainer);
        expect(
          contrastRatio(warnText.style!.color!, warnBar.backgroundColor!),
          greaterThanOrEqualTo(4.5),
        );
        expect(
          contrastRatio(warnBar.action!.textColor!, warnBar.backgroundColor!),
          greaterThanOrEqualTo(4.5),
        );

        await tester.tap(find.text('Show Danger'));
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 500));
        final dangerBar = tester.widget<SnackBar>(find.byType(SnackBar));
        final dangerText = tester.widget<Text>(find.text('Danger message'));
        expect(dangerBar.backgroundColor, lustrous.dangerContainer);
        expect(dangerText.style?.color, lustrous.onDangerContainer);
        expect(dangerBar.action?.textColor, lustrous.onDangerContainer);
        expect(
          contrastRatio(dangerText.style!.color!, dangerBar.backgroundColor!),
          greaterThanOrEqualTo(4.5),
        );
        expect(
          contrastRatio(dangerBar.action!.textColor!, dangerBar.backgroundColor!),
          greaterThanOrEqualTo(4.5),
        );

        await tester.tap(find.text('Show Positive'));
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 500));
        final positiveBar = tester.widget<SnackBar>(find.byType(SnackBar));
        final positiveText = tester.widget<Text>(find.text('Positive message'));
        expect(positiveBar.backgroundColor, lustrous.positiveContainer);
        expect(positiveText.style?.color, lustrous.onPositiveContainer);
        expect(positiveBar.action?.textColor, lustrous.onPositiveContainer);
        expect(
          contrastRatio(positiveText.style!.color!, positiveBar.backgroundColor!),
          greaterThanOrEqualTo(4.5),
        );
        expect(
          contrastRatio(positiveBar.action!.textColor!, positiveBar.backgroundColor!),
          greaterThanOrEqualTo(4.5),
        );

        await tester.tap(find.text('Show Neutral'));
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 500));
        final neutralBar = tester.widget<SnackBar>(find.byType(SnackBar));
        final neutralText = tester.widget<Text>(find.text('Neutral message'));
        expect(neutralBar.backgroundColor, theme.colorScheme.inverseSurface);
        expect(neutralText.style?.color, theme.colorScheme.onInverseSurface);
        expect(neutralBar.action?.textColor, isNull);
        expect(
          contrastRatio(neutralText.style!.color!, neutralBar.backgroundColor!),
          greaterThanOrEqualTo(4.5),
        );
        expect(
          contrastRatio(theme.colorScheme.inversePrimary, neutralBar.backgroundColor!),
          greaterThanOrEqualTo(4.5),
        );

        await tester.tap(find.text('Show Custom'));
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 500));
        final customBar = tester.widget<SnackBar>(find.byType(SnackBar));
        expect(customBar.action?.textColor, customActionColor);
      });

      testWidgets('$mode LiveStatusDot keeps full opacity and pulses via scale', (tester) async {
        final lustrous = theme.extension<LustrousColors>()!;

        for (final isDisconnected in [false, true]) {
          await tester.pumpWidget(
            MaterialApp(
              theme: theme,
              home: Scaffold(
                body: Center(
                  child: LiveStatusDot(
                    key: ValueKey(isDisconnected),
                    isDisconnected: isDisconnected,
                  ),
                ),
              ),
            ),
          );

          final expectedColor = isDisconnected ? lustrous.warning : lustrous.danger;
          final container = tester.widget<Container>(
            find.descendant(
              of: find.byType(LiveStatusDot),
              matching: find.byType(Container),
            ),
          );
          final decoration = container.decoration! as BoxDecoration;
          expect(decoration.color, expectedColor);
          expect(decoration.color!.a, 1.0);
          expect(
            contrastRatio(decoration.color!, theme.scaffoldBackgroundColor),
            greaterThanOrEqualTo(3.0),
          );

          final transformBefore = tester.widget<Transform>(
            find.descendant(
              of: find.byType(LiveStatusDot),
              matching: find.byType(Transform),
            ),
          );
          final scaleBefore = transformBefore.transform.storage[0];
          expect(scaleBefore, closeTo(0.85, 0.01));

          await tester.pump(const Duration(milliseconds: 600));

          final transformAfter = tester.widget<Transform>(
            find.descendant(
              of: find.byType(LiveStatusDot),
              matching: find.byType(Transform),
            ),
          );
          final scaleAfter = transformAfter.transform.storage[0];
          expect(scaleAfter, isNot(closeTo(scaleBefore, 0.01)));
          expect(scaleAfter, greaterThan(scaleBefore));

          // Still full opacity mid-pulse
          final containerMid = tester.widget<Container>(
            find.descendant(
              of: find.byType(LiveStatusDot),
              matching: find.byType(Container),
            ),
          );
          expect((containerMid.decoration! as BoxDecoration).color!.a, 1.0);
        }
      });

      testWidgets('$mode LiveStatusDot stays static when MediaQuery disableAnimations is true', (tester) async {
        await tester.pumpWidget(
          MaterialApp(
            theme: theme,
            home: const MediaQuery(
              data: MediaQueryData(disableAnimations: true),
              child: Scaffold(
                body: Center(
                  child: LiveStatusDot(isDisconnected: false),
                ),
              ),
            ),
          ),
        );

        final transformBefore = tester.widget<Transform>(
          find.descendant(
            of: find.byType(LiveStatusDot),
            matching: find.byType(Transform),
          ),
        );
        expect(transformBefore.transform.storage[0], closeTo(1.0, 0.001));

        await tester.pump(const Duration(milliseconds: 600));

        final transformAfter = tester.widget<Transform>(
          find.descendant(
            of: find.byType(LiveStatusDot),
            matching: find.byType(Transform),
          ),
        );
        expect(transformAfter.transform.storage[0], closeTo(1.0, 0.001));
      });
      testWidgets('$mode AccessibleStatusBanner meets WCAG 2.2 AA contrast for all tones', (tester) async {
        await tester.pumpWidget(
          MaterialApp(
            theme: theme,
            home: Scaffold(
              body: Builder(
                builder: (context) {
                  for (final tone in AccessibleStatusTone.values) {
                    final colors = AccessibleStatusBanner.resolveColors(context, tone);
                    expect(
                      contrastRatio(colors.foreground, colors.background),
                      greaterThanOrEqualTo(4.5),
                      reason: '$mode AccessibleStatusBanner(${tone.name}) foreground contrast failed SC 1.4.3',
                    );
                  }
                  return const SizedBox.shrink();
                },
              ),
            ),
          ),
        );
      });

      testWidgets('$mode LiveScreen audio health pill meets SC 1.4.3 across all 5 states', (tester) async {
        final sm = SessionManager.instance;
        final lustrous = theme.extension<LustrousColors>()!;
        final scheme = theme.colorScheme;
        final t0 = DateTime.utc(2026, 12, 13, 3, 20, 0);

        sm.setRecordingStateForTesting(true, elapsedSeconds: 5);
        sm.resetAudioHealthForTesting(now: t0);
        addTearDown(() {
          sm.setRecordingStateForTesting(false);
          sm.resetAudioHealthForTesting();
        });

        await tester.pumpWidget(
          MaterialApp(
            theme: theme,
            home: const LiveScreen(),
          ),
        );
        await tester.pump();

        void expectPill({
          required String stateName,
          required Finder textFinder,
          required IconData expectedIcon,
          required Color expectedBg,
          required Color expectedFg,
        }) {
          expect(textFinder, findsOneWidget, reason: '$mode $stateName pill text missing');

          final pillText = tester.widget<Text>(textFinder);
          final pillContainer = tester.widget<Container>(
            find.ancestor(of: textFinder, matching: find.byType(Container)).first,
          );
          final pillIcon = tester.widget<Icon>(
            find.descendant(
              of: find.ancestor(of: textFinder, matching: find.byType(Container)).first,
              matching: find.byIcon(expectedIcon),
            ),
          );
          final decoration = pillContainer.decoration! as BoxDecoration;
          final bgColor = decoration.color!;
          final textColor = pillText.style!.color!;
          final border = decoration.border! as Border;

          expect(bgColor, expectedBg, reason: '$mode $stateName pill background mismatch');
          expect(bgColor.a, 1.0, reason: '$mode $stateName pill background must be opaque');
          expect(textColor, expectedFg, reason: '$mode $stateName pill text color mismatch');
          expect(pillIcon.color, expectedFg, reason: '$mode $stateName pill icon color mismatch');
          expect(
            border.top.color,
            expectedFg.withValues(alpha: 0.25),
            reason: '$mode $stateName pill border color mismatch',
          );
          expect(
            contrastRatio(textColor, bgColor),
            greaterThanOrEqualTo(4.5),
            reason: '$mode $stateName pill text contrast failed SC 1.4.3',
          );
        }

        // 1. Waiting state (initial 0 B, connected, not stalled, not quiet)
        expectPill(
          stateName: 'waiting',
          textFinder: find.text('Waiting for Omi audio...'),
          expectedIcon: Icons.graphic_eq,
          expectedBg: scheme.primaryContainer,
          expectedFg: scheme.onPrimaryContainer,
        );

        // 2. Stalled state (zero-byte stall)
        sm.evaluateAudioHealthTickForTesting(
          elapsedSeconds: 5,
          now: t0.add(const Duration(seconds: 5)),
        );
        await tester.pump();
        expectPill(
          stateName: 'stalled',
          textFinder: find.text('No audio received from Omi (0 B)'),
          expectedIcon: Icons.warning_amber_rounded,
          expectedBg: lustrous.warningContainer,
          expectedFg: lustrous.onWarningContainer,
        );

        // 3. Active audio state (packets received)
        ScaffoldMessenger.of(tester.element(find.byType(LiveScreen))).clearSnackBars();
        sm.recordAudioPacketHealthForTesting(1024, now: t0.add(const Duration(seconds: 6)));
        await tester.pump();
        expectPill(
          stateName: 'active',
          textFinder: find.textContaining('Audio active • 1.0 KB'),
          expectedIcon: Icons.graphic_eq,
          expectedBg: lustrous.positiveContainer,
          expectedFg: lustrous.onPositiveContainer,
        );

        // 4. Quiet state (Omi VAD silence after packets received)
        sm.evaluateAudioHealthTickForTesting(
          elapsedSeconds: 12,
          now: t0.add(const Duration(seconds: 12)),
        );
        await tester.pump();
        expectPill(
          stateName: 'quiet',
          textFinder: find.text('Listening (quiet) • 1.0 KB'),
          expectedIcon: Icons.hearing,
          expectedBg: scheme.surfaceContainerHigh,
          expectedFg: scheme.onSurfaceVariant,
        );

        // 5. Disconnected state (BLE link dropped)
        sm.emitAudioHealthForTesting(
          bleConnected: false,
          stalled: true,
          force: true,
          now: t0.add(const Duration(seconds: 13)),
        );
        await tester.pump();
        expectPill(
          stateName: 'disconnected',
          textFinder: find.textContaining('Omi disconnected • 1.0 KB'),
          expectedIcon: Icons.bluetooth_disabled,
          expectedBg: lustrous.dangerContainer,
          expectedFg: lustrous.onDangerContainer,
        );

        // Drain DiagnosticLogService's 3s debounce flush timer before test teardown.
        await tester.pump(const Duration(seconds: 4));
      });
    }
  });

  test('migrated screens contain zero hardcoded Colors.grey/red/orange/amber calls', () {
    const targetFiles = [
      'lib/ui/home_screen.dart',
      'lib/ui/live_screen.dart',
      'lib/ui/session_detail_screen.dart',
      'lib/ui/widgets/accessible_status_banner.dart',
    ];
    final forbiddenPattern = RegExp(r'\bColors\.(grey|red|orange|amber)\b');
    final violations = <String>[];

    for (final path in targetFiles) {
      final file = File(path);
      expect(file.existsSync(), isTrue, reason: 'Expected $path to exist');
      final lines = file.readAsLinesSync();
      for (var i = 0; i < lines.length; i++) {
        if (forbiddenPattern.hasMatch(lines[i])) {
          violations.add('$path:${i + 1}: ${lines[i].trim()}');
        }
      }
    }

    expect(
      violations,
      isEmpty,
      reason: 'Found forbidden hardcoded Material color constants:\n${violations.join('\n')}',
    );
  });
}
