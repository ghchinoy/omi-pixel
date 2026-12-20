import 'package:material_ui/material_ui.dart';

import '../../models/segment.dart';
import '../../theme/lustrous_theme.dart';
import 'accessible_audio_scrubber.dart';

/// A speaker transcript turn tile that exposes play-to-seek button semantics
/// only when audio is available and announces active playback status.
///
/// Satisfies WCAG 2.2 SC 4.1.2 (Name, Role, Value) and SC 1.3.1 (Info and Relationships).
class TranscriptSegmentTile extends StatelessWidget {
  final Segment segment;
  final bool audioAvailable;
  final bool isPlaying;
  final VoidCallback? onTap;
  final LustrousCategoryColor? speakerPalette;

  const TranscriptSegmentTile({
    super.key,
    required this.segment,
    required this.audioAvailable,
    required this.isPlaying,
    this.onTap,
    this.speakerPalette,
  });

  /// Builds the single consolidated semantic label for this transcript segment.
  static String buildSemanticLabel({
    required String speaker,
    required double startSeconds,
    required double endSeconds,
    required String text,
    required bool isPlaying,
  }) {
    final startLabel = AccessibleAudioScrubber.formatDuration(startSeconds);
    final endLabel = AccessibleAudioScrubber.formatDuration(endSeconds);
    final playingSuffix = isPlaying ? ', Currently playing' : '';
    return '$speaker, $startLabel to $endLabel$playingSuffix. $text';
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final palette = speakerPalette ?? LustrousColors.of(context).speakerColorFor(segment.speakerId);
    final startFormatted = AccessibleAudioScrubber.formatDuration(segment.start);
    final endFormatted = AccessibleAudioScrubber.formatDuration(segment.end);
    final semanticLabel = buildSemanticLabel(
      speaker: segment.speaker,
      startSeconds: segment.start,
      endSeconds: segment.end,
      text: segment.text,
      isPlaying: isPlaying,
    );

    return Semantics(
      container: true,
      button: audioAvailable,
      enabled: audioAvailable,
      selected: isPlaying,
      label: semanticLabel,
      onTapHint: audioAvailable ? 'Play from $startFormatted' : null,
      child: InkWell(
        onTap: audioAvailable ? onTap : null,
        borderRadius: BorderRadius.circular(12.0),
        child: ExcludeSemantics(
          child: Container(
            margin: const EdgeInsets.only(bottom: 12.0),
            padding: const EdgeInsets.all(14.0),
            decoration: BoxDecoration(
              color: isPlaying
                  ? palette.container.withValues(alpha: 0.55)
                  : theme.colorScheme.surfaceContainer,
              borderRadius: BorderRadius.circular(12.0),
              border: Border.all(
                color: isPlaying ? palette.onContainer : theme.colorScheme.outlineVariant,
                width: isPlaying ? 1.5 : 1.0,
              ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
                      decoration: BoxDecoration(
                        color: palette.container,
                        borderRadius: BorderRadius.circular(999),
                      ),
                      child: Text(
                        segment.speaker,
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.bold,
                          color: palette.onContainer,
                        ),
                      ),
                    ),
                    Row(
                      children: [
                        if (audioAvailable) ...[
                          ExcludeSemantics(
                            child: Icon(
                              Icons.play_arrow,
                              size: 14,
                              color: theme.colorScheme.onSurfaceVariant,
                            ),
                          ),
                          const SizedBox(width: 2),
                        ],
                        Text(
                          '$startFormatted - $endFormatted',
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: theme.colorScheme.onSurfaceVariant,
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                Text(
                  segment.text,
                  style: theme.textTheme.bodyMedium?.copyWith(
                    height: 1.5,
                    fontSize: 15,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
