import 'package:material_ui/material_ui.dart';

import '../../theme/lustrous_theme.dart';

/// Full-width primary action button that enforces a minimum touch target height
/// while allowing unconstrained vertical growth when text scales (e.g. 200%
/// Android system font scale, WCAG 2.2 SC 1.4.4).
class LustrousActionButton extends StatelessWidget {
  final VoidCallback? onPressed;
  final VoidCallback? onLongPress;
  final Widget icon;
  final String label;
  final TextStyle? labelStyle;
  final double minHeight;
  final bool destructive;
  final bool loading;
  final double? borderRadius;
  final double spinnerSize;
  final EdgeInsetsGeometry? padding;

  const LustrousActionButton({
    super.key,
    required this.onPressed,
    this.onLongPress,
    required this.icon,
    required this.label,
    this.labelStyle,
    this.minHeight = 48,
    this.destructive = false,
    this.loading = false,
    this.borderRadius,
    this.spinnerSize = 18,
    this.padding,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final shape = borderRadius != null
        ? RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(borderRadius!),
          )
        : null;

    final effectivePadding = padding ??
        (theme.filledButtonTheme.style?.padding == null
            ? const EdgeInsets.symmetric(horizontal: 16, vertical: 12)
            : null);

    final minimumSize = Size(0, minHeight);
    final ButtonStyle style = destructive
        ? LustrousTheme.destructiveButtonStyle(
            context,
            shape: shape,
            minimumSize: minimumSize,
            padding: effectivePadding,
          )
        : FilledButton.styleFrom(
            shape: shape,
            minimumSize: minimumSize,
            padding: effectivePadding,
          );

    final Widget effectiveIcon = loading
        ? SizedBox(
            width: spinnerSize,
            height: spinnerSize,
            child: CircularProgressIndicator(
              strokeWidth: 2,
              color: destructive ? theme.colorScheme.onError : null,
            ),
          )
        : icon;

    return ConstrainedBox(
      constraints: BoxConstraints(
        minWidth: double.infinity,
        minHeight: minHeight,
      ),
      child: FilledButton.icon(
        style: style,
        onPressed: loading ? null : onPressed,
        onLongPress: loading ? null : onLongPress,
        icon: effectiveIcon,
        label: Text(
          label,
          style: labelStyle,
          textAlign: TextAlign.center,
          softWrap: true,
        ),
      ),
    );
  }
}
