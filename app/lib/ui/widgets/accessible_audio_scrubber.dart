import 'package:material_ui/material_ui.dart';

/// An accessible audio playback position slider that announces a programmatic
/// label and spoken playback timestamps instead of raw percentages.
///
/// Satisfies WCAG 2.2 SC 4.1.2 (Name, Role, Value).
class AccessibleAudioScrubber extends StatelessWidget {
  final double value;
  final double max;
  final ValueChanged<double>? onChanged;
  final String label;
  final Color? activeColor;

  const AccessibleAudioScrubber({
    super.key,
    required this.value,
    required this.max,
    required this.onChanged,
    this.label = 'Playback position',
    this.activeColor,
  });

  /// Formats [seconds] as `MM:SS` (clamping negative values to zero).
  static String formatDuration(double seconds) {
    final totalSeconds = seconds < 0 ? 0 : seconds.toInt();
    final mins = totalSeconds ~/ 60;
    final secs = totalSeconds % 60;
    return '${mins.toString().padLeft(2, '0')}:${secs.toString().padLeft(2, '0')}';
  }

  /// Formats a scrubber position and total duration as readable spoken text,
  /// e.g. `01:20 of 05:00`.
  static String formatSemanticValue(double currentSeconds, double totalSeconds) {
    return '${formatDuration(currentSeconds)} of ${formatDuration(totalSeconds)}';
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final effectiveMax = max > 0 ? max : 1.0;
    final displayMax = max > 0 ? max : 0.0;
    final clampedValue = max > 0 ? value.clamp(0.0, max) : 0.0;

    return MergeSemantics(
      child: Semantics(
        label: label,
        child: Slider(
          value: clampedValue,
          min: 0.0,
          max: effectiveMax,
          activeColor: activeColor ?? theme.colorScheme.primary,
          semanticFormatterCallback: (val) => formatSemanticValue(val, displayMax),
          onChanged: onChanged,
        ),
      ),
    );
  }
}
