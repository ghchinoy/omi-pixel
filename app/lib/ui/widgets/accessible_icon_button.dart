import 'package:material_ui/material_ui.dart';

/// A thin wrapper around [IconButton] that enforces a non-empty [tooltip] so
/// every icon-only button exposes an accessible name to screen readers
/// (WCAG 2.2 SC 4.1.2).
class AccessibleIconButton extends StatelessWidget {
  final Widget icon;
  final String tooltip;
  final VoidCallback? onPressed;
  final Color? color;
  final VisualDensity? visualDensity;
  final double? iconSize;
  final EdgeInsetsGeometry? padding;
  final ButtonStyle? style;

  AccessibleIconButton({
    super.key,
    required this.icon,
    required this.tooltip,
    required this.onPressed,
    this.color,
    this.visualDensity,
    this.iconSize,
    this.padding,
    this.style,
  }) : assert(
          tooltip.trim().isNotEmpty,
          'AccessibleIconButton requires a non-empty tooltip for accessibility.',
        );

  @override
  Widget build(BuildContext context) {
    return IconButton(
      icon: icon,
      tooltip: tooltip,
      onPressed: onPressed,
      color: color,
      visualDensity: visualDensity,
      iconSize: iconSize,
      padding: padding,
      style: style,
    );
  }
}
