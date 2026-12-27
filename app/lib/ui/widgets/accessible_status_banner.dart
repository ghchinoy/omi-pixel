import 'package:material_ui/material_ui.dart';

import '../../theme/lustrous_theme.dart';

/// Semantic tone variants for [AccessibleStatusBanner], mapped to
/// [LustrousColors] / [ColorScheme] container and foreground token pairs.
enum AccessibleStatusTone {
  danger,
  warning,
  positive,
  info,
}

/// Resolved background, foreground, and accent border colors for an
/// [AccessibleStatusBanner] tone.
@immutable
class AccessibleStatusBannerColors {
  final Color background;
  final Color foreground;
  final Color accent;

  const AccessibleStatusBannerColors({
    required this.background,
    required this.foreground,
    required this.accent,
  });
}

/// A reusable status, warning, error, or auth banner that exposes
/// `Semantics(liveRegion: true, container: true)` on its status summary so
/// Android TalkBack announces appearance and state changes without moving focus.
///
/// Interactive [body], [trailing], and [actions] widgets are placed outside the
/// live-region summary node so TalkBack focus traversal and button activation
/// remain intact.
///
/// Satisfies WCAG 2.2 SC 4.1.3 (Status Messages, Level AA — Techniques ARIA19
/// and ARIA22).
class AccessibleStatusBanner extends StatelessWidget {
  final AccessibleStatusTone tone;
  final String? title;
  final String? message;
  final IconData? icon;
  final Widget? leading;
  final bool showIcon;
  final Widget? body;
  final Widget? trailing;
  final List<Widget>? actions;
  final bool actionsVertical;
  final bool fullWidth;
  final bool centered;
  final EdgeInsetsGeometry? padding;
  final BorderRadiusGeometry? borderRadius;

  const AccessibleStatusBanner({
    super.key,
    required this.tone,
    this.title,
    this.message,
    this.icon,
    this.leading,
    this.showIcon = true,
    this.body,
    this.trailing,
    this.actions,
    this.actionsVertical = false,
    this.fullWidth = false,
    this.centered = false,
    this.padding,
    this.borderRadius,
  }) : assert(
          (title != null && title != '') || (message != null && message != ''),
          'AccessibleStatusBanner requires a non-empty title or message.',
        );

  /// Resolves WCAG 2.2 AA paired container, foreground, and accent tokens for
  /// [tone] from [LustrousColors] and [ThemeData.colorScheme].
  static AccessibleStatusBannerColors resolveColors(
    BuildContext context,
    AccessibleStatusTone tone,
  ) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);
    switch (tone) {
      case AccessibleStatusTone.danger:
        return AccessibleStatusBannerColors(
          background: lustrous.dangerContainer,
          foreground: lustrous.onDangerContainer,
          accent: lustrous.danger,
        );
      case AccessibleStatusTone.warning:
        return AccessibleStatusBannerColors(
          background: lustrous.warningContainer,
          foreground: lustrous.onWarningContainer,
          accent: lustrous.warning,
        );
      case AccessibleStatusTone.positive:
        return AccessibleStatusBannerColors(
          background: lustrous.positiveContainer,
          foreground: lustrous.onPositiveContainer,
          accent: lustrous.positive,
        );
      case AccessibleStatusTone.info:
        return AccessibleStatusBannerColors(
          background: theme.colorScheme.surfaceContainerHighest,
          foreground: theme.colorScheme.onSurface,
          accent: theme.colorScheme.onSurfaceVariant,
        );
    }
  }

  static IconData _defaultIconFor(AccessibleStatusTone tone) {
    switch (tone) {
      case AccessibleStatusTone.danger:
        return Icons.error_outline;
      case AccessibleStatusTone.warning:
        return Icons.warning_amber_rounded;
      case AccessibleStatusTone.positive:
        return Icons.check_circle_outline;
      case AccessibleStatusTone.info:
        return Icons.info_outline;
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final colors = resolveColors(context, tone);
    final hasTitle = title != null && title!.isNotEmpty;
    final hasMessage = message != null && message!.isNotEmpty;

    final resolvedPadding = padding ??
        (fullWidth
            ? const EdgeInsets.symmetric(horizontal: 16, vertical: 10)
            : const EdgeInsets.all(12));
    final resolvedRadius =
        borderRadius ?? (fullWidth ? BorderRadius.zero : BorderRadius.circular(12));

    final Widget? leadingWidget = leading != null
        ? ExcludeSemantics(child: leading!)
        : (showIcon
            ? ExcludeSemantics(
                child: Icon(
                  icon ?? _defaultIconFor(tone),
                  size: centered ? 48 : (hasTitle ? 20 : 18),
                  color: colors.foreground,
                ),
              )
            : null);

    final Widget summaryText = Column(
      crossAxisAlignment:
          centered ? CrossAxisAlignment.center : CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (hasTitle)
          Text(
            title!,
            textAlign: centered ? TextAlign.center : TextAlign.start,
            style: (centered
                    ? theme.textTheme.headlineSmall
                    : theme.textTheme.titleSmall)
                ?.copyWith(
              fontWeight: FontWeight.bold,
              color: colors.foreground,
            ),
          ),
        if (hasTitle && hasMessage) SizedBox(height: centered ? 8 : 4),
        if (hasMessage)
          Text(
            message!,
            textAlign: centered ? TextAlign.center : TextAlign.start,
            style: (centered
                    ? theme.textTheme.bodyMedium
                    : theme.textTheme.bodySmall)
                ?.copyWith(
              color: colors.foreground,
              fontWeight: hasTitle ? FontWeight.normal : FontWeight.w500,
            ),
          ),
      ],
    );

    final Widget summaryContent = centered
        ? Column(
            crossAxisAlignment: CrossAxisAlignment.center,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (leadingWidget != null) ...[
                leadingWidget,
                const SizedBox(height: 12),
              ],
              summaryText,
            ],
          )
        : Row(
            crossAxisAlignment: hasTitle
                ? CrossAxisAlignment.start
                : CrossAxisAlignment.center,
            children: [
              if (leadingWidget != null) ...[
                Padding(
                  padding: EdgeInsets.only(top: hasTitle ? 1 : 0),
                  child: leadingWidget,
                ),
                const SizedBox(width: 10),
              ],
              Expanded(child: summaryText),
            ],
          );

    final hasExtras = body != null || (actions != null && actions!.isNotEmpty);
    final hasInteractiveSlots = hasExtras || trailing != null;

    if (!hasInteractiveSlots) {
      return Semantics(
        liveRegion: true,
        container: true,
        child: Container(
          width: double.infinity,
          padding: resolvedPadding,
          decoration: BoxDecoration(
            color: colors.background,
            borderRadius: resolvedRadius,
            border: fullWidth
                ? null
                : Border.all(
                    color: colors.accent.withValues(alpha: 0.55),
                  ),
          ),
          child: summaryContent,
        ),
      );
    }

    final Widget liveSummary = Semantics(
      liveRegion: true,
      container: true,
      child: summaryContent,
    );

    final Widget headerBlock = trailing != null
        ? Row(
            crossAxisAlignment: CrossAxisAlignment.center,
            children: [
              Expanded(child: liveSummary),
              const SizedBox(width: 12),
              trailing!,
            ],
          )
        : liveSummary;

    return Container(
      width: double.infinity,
      padding: resolvedPadding,
      decoration: BoxDecoration(
        color: colors.background,
        borderRadius: resolvedRadius,
        border: fullWidth
            ? null
            : Border.all(
                color: colors.accent.withValues(alpha: 0.55),
              ),
      ),
      child: hasExtras
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              children: [
                headerBlock,
                if (body != null) ...[
                  const SizedBox(height: 10),
                  body!,
                ],
                if (actions != null && actions!.isNotEmpty) ...[
                  SizedBox(height: centered ? 18 : 10),
                  if (actionsVertical)
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        for (var i = 0; i < actions!.length; i++) ...[
                          if (i > 0) const SizedBox(height: 10),
                          actions![i],
                        ],
                      ],
                    )
                  else
                    Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: actions!,
                    ),
                ],
              ],
            )
          : headerBlock,
    );
  }
}
