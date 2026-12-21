import 'package:material_ui/material_ui.dart';

import 'lustrous_theme.dart';

/// Semantic severity levels for Lustrous SnackBar notifications.
enum LustrousSnackBarSeverity {
  neutral,
  positive,
  warning,
  danger,
}

/// Shows a Material [SnackBar] with explicitly paired background and foreground
/// text colors from [LustrousColors] / [ColorScheme] to prevent WCAG 2.2
/// Failure F24 (unpaired foreground/background contrast regressions).
ScaffoldFeatureController<SnackBar, SnackBarClosedReason> showLustrousSnackBar(
  BuildContext context, {
  required String message,
  LustrousSnackBarSeverity severity = LustrousSnackBarSeverity.neutral,
  Duration duration = const Duration(seconds: 4),
  SnackBarAction? action,
  bool clearExisting = false,
  bool? persist,
}) {
  final colorScheme = Theme.of(context).colorScheme;
  final lustrous = LustrousColors.of(context);

  final Color backgroundColor;
  final Color foregroundColor;
  switch (severity) {
    case LustrousSnackBarSeverity.warning:
      backgroundColor = lustrous.warningContainer;
      foregroundColor = lustrous.onWarningContainer;
      break;
    case LustrousSnackBarSeverity.danger:
      backgroundColor = lustrous.dangerContainer;
      foregroundColor = lustrous.onDangerContainer;
      break;
    case LustrousSnackBarSeverity.positive:
      backgroundColor = lustrous.positiveContainer;
      foregroundColor = lustrous.onPositiveContainer;
      break;
    case LustrousSnackBarSeverity.neutral:
      backgroundColor = colorScheme.inverseSurface;
      foregroundColor = colorScheme.onInverseSurface;
      break;
  }

  final messenger = ScaffoldMessenger.of(context);
  if (clearExisting) {
    messenger.clearSnackBars();
  }

  final SnackBarAction? resolvedAction =
      action != null &&
          action.textColor == null &&
          severity != LustrousSnackBarSeverity.neutral
      ? SnackBarAction(
          key: action.key,
          label: action.label,
          onPressed: action.onPressed,
          textColor: foregroundColor,
          disabledTextColor: action.disabledTextColor,
          backgroundColor: action.backgroundColor,
          disabledBackgroundColor: action.disabledBackgroundColor,
        )
      : action;

  return messenger.showSnackBar(
    SnackBar(
      persist: persist,
      backgroundColor: backgroundColor,
      closeIconColor: foregroundColor,
      duration: duration,
      action: resolvedAction,
      content: Text(
        message,
        style: TextStyle(color: foregroundColor),
      ),
    ),
  );
}
