import 'package:material_ui/material_ui.dart';

import '../../theme/lustrous_theme.dart';

/// A step indicator pill for multi-step setup flows that announces the step
/// number, total steps, label, and status (completed, current, or upcoming) as
/// a single semantic node.
///
/// Satisfies WCAG 2.2 SC 1.3.1 (Info and Relationships).
class StepProgressPill extends StatelessWidget {
  final int stepNumber;
  final int totalSteps;
  final String label;
  final bool active;
  final bool completed;

  const StepProgressPill({
    super.key,
    required this.stepNumber,
    required this.totalSteps,
    required this.label,
    required this.active,
    required this.completed,
  });

  /// Builds the spoken semantic label for this step pill.
  static String buildSemanticLabel({
    required int stepNumber,
    required int totalSteps,
    required String label,
    required bool active,
    required bool completed,
  }) {
    final status = completed ? 'completed' : (active ? 'current' : 'upcoming');
    return 'Step $stepNumber of $totalSteps: $label, $status';
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);

    final bg = completed
        ? lustrous.positiveContainer
        : (active ? theme.colorScheme.primaryContainer : theme.colorScheme.surfaceContainerHigh);
    final fg = completed
        ? lustrous.onPositiveContainer
        : (active ? theme.colorScheme.onPrimaryContainer : theme.colorScheme.onSurfaceVariant);

    final semanticLabel = buildSemanticLabel(
      stepNumber: stepNumber,
      totalSteps: totalSteps,
      label: label,
      active: active,
      completed: completed,
    );

    return Semantics(
      container: true,
      selected: active,
      label: semanticLabel,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
        decoration: BoxDecoration(
          color: bg,
          borderRadius: BorderRadius.circular(999),
        ),
        child: ExcludeSemantics(
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (completed)
                Icon(Icons.check_circle, size: 16, color: fg)
              else
                Text(
                  '$stepNumber',
                  style: TextStyle(fontWeight: FontWeight.bold, fontSize: 12, color: fg),
                ),
              const SizedBox(width: 6),
              Text(
                label,
                style: TextStyle(fontWeight: FontWeight.w600, fontSize: 13, color: fg),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
