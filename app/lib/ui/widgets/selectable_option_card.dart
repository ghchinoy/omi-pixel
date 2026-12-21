import 'package:material_ui/material_ui.dart';

/// A selectable option card for mutually exclusive choices (such as Live
/// Transcription Mode) that exposes button, selected, and radio-group semantics
/// while excluding decorative icons from assistive technologies.
///
/// Satisfies WCAG 2.2 SC 4.1.2 (Name, Role, Value).
class SelectableOptionCard extends StatelessWidget {
  final bool selected;
  final IconData icon;
  final String title;
  final String subtitle;
  final VoidCallback onTap;

  const SelectableOptionCard({
    super.key,
    required this.selected,
    required this.icon,
    required this.title,
    required this.subtitle,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return MergeSemantics(
      child: Semantics(
        container: true,
        button: true,
        enabled: true,
        selected: selected,
        inMutuallyExclusiveGroup: true,
        child: Card(
          semanticContainer: false,
          color: selected ? theme.colorScheme.primaryContainer.withValues(alpha: 0.45) : null,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(14),
            side: BorderSide(
              color: selected ? theme.colorScheme.primary : theme.colorScheme.outlineVariant,
              width: selected ? 1.5 : 1.0,
            ),
          ),
          child: InkWell(
            borderRadius: BorderRadius.circular(14),
            onTap: onTap,
            child: Padding(
              padding: const EdgeInsets.all(14.0),
              child: Row(
                children: [
                  ExcludeSemantics(
                    child: Icon(
                      icon,
                      color: selected ? theme.colorScheme.primary : theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          title,
                          style: theme.textTheme.titleSmall?.copyWith(fontWeight: FontWeight.bold),
                        ),
                        const SizedBox(height: 2),
                        Text(
                          subtitle,
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: theme.colorScheme.onSurfaceVariant,
                          ),
                        ),
                      ],
                    ),
                  ),
                  if (selected)
                    ExcludeSemantics(
                      child: Icon(Icons.check_circle, color: theme.colorScheme.primary),
                    ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
