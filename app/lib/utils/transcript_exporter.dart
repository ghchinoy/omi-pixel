import 'package:intl/intl.dart';

import '../models/segment.dart';
import '../models/session.dart';

/// Pure Dart formatter for exporting a [Session] transcript and summary
/// as Markdown or clean plain text.
class TranscriptExporter {
  TranscriptExporter._();

  static final DateFormat _dateFormat = DateFormat('yyyy-MM-dd HH:mm');

  /// Returns true when [session] has a summary, smart transcript, or diarized
  /// speaker segments available to export or share.
  static bool hasExportableContent(Session session) {
    return session.summary.trim().isNotEmpty ||
        session.smartTranscript.trim().isNotEmpty ||
        session.segments.isNotEmpty;
  }

  /// Formats a session duration in seconds into a human-readable string
  /// (e.g., `45s`, `2m 15s`, `1h 2m 5s`).
  static String formatDuration(double seconds) {
    final total =
        seconds.isFinite && seconds > 0 ? seconds.round() : 0;
    final hours = total ~/ 3600;
    final mins = (total % 3600) ~/ 60;
    final secs = total % 60;
    if (hours > 0) {
      return '${hours}h ${mins}m ${secs}s';
    }
    if (mins > 0) {
      return '${mins}m ${secs}s';
    }
    return '${secs}s';
  }

  /// Formats a segment timestamp in seconds as `m:ss` (or `h:mm:ss` for
  /// recordings lasting an hour or longer).
  static String formatTimestamp(double seconds) {
    final total =
        seconds.isFinite && seconds > 0 ? seconds.floor() : 0;
    final hours = total ~/ 3600;
    final mins = (total % 3600) ~/ 60;
    final secs = total % 60;
    if (hours > 0) {
      return '$hours:${mins.toString().padLeft(2, '0')}:${secs.toString().padLeft(2, '0')}';
    }
    return '$mins:${secs.toString().padLeft(2, '0')}';
  }

  static String _resolvedTitle(Session session) {
    final trimmed = session.title.trim();
    return trimmed.isNotEmpty ? trimmed : 'Untitled Conversation';
  }

  static double _resolvedDurationSeconds(Session session) {
    if (session.durationSeconds.isFinite && session.durationSeconds > 0) {
      return session.durationSeconds;
    }
    double maxEnd = 0.0;
    for (final seg in session.segments) {
      if (seg.end.isFinite && seg.end > maxEnd) {
        maxEnd = seg.end;
      }
    }
    return maxEnd;
  }

  static String _resolvedMode(Session session) {
    return session.isSmartMode ? 'Smart' : 'Verbatim';
  }

  static String _resolvedLanguage(Session session) {
    final trimmed = session.language.trim();
    return trimmed.isNotEmpty ? trimmed : 'en';
  }

  static String _resolvedSpeaker(Segment segment) {
    final trimmed = segment.speaker.trim();
    if (trimmed.isNotEmpty) return trimmed;
    return 'Speaker ${segment.speakerId + 1}';
  }

  /// Formats [session] as structured Markdown suitable for sharing or pasting
  /// into notes apps, docs, and wikis.
  static String toMarkdown(Session session) {
    final buffer = StringBuffer();
    final title = _resolvedTitle(session);
    final date = _dateFormat.format(session.startedAt.toLocal());
    final duration = formatDuration(_resolvedDurationSeconds(session));
    final mode = _resolvedMode(session);
    final language = _resolvedLanguage(session);

    buffer.writeln('# $title');
    buffer.writeln();
    buffer.writeln('- **Date:** $date');
    buffer.writeln('- **Duration:** $duration');
    buffer.writeln('- **Mode:** $mode');
    buffer.writeln('- **Language:** $language');

    final summary = session.summary.trim();
    if (summary.isNotEmpty) {
      buffer.writeln();
      buffer.writeln('## Summary');
      buffer.writeln();
      buffer.writeln(summary);
    }

    final smartTranscript = session.smartTranscript.trim();
    if (smartTranscript.isNotEmpty) {
      buffer.writeln();
      buffer.writeln('## Smart Transcript');
      buffer.writeln();
      buffer.writeln(smartTranscript);
    }

    if (session.segments.isNotEmpty) {
      buffer.writeln();
      buffer.writeln('## Transcript');
      for (final seg in session.segments) {
        final speaker = _resolvedSpeaker(seg);
        final start = formatTimestamp(seg.start);
        final end = formatTimestamp(seg.end);
        final text = seg.text.trim();
        buffer.writeln();
        buffer.writeln('**$speaker** _($start – $end)_: $text');
      }
    }

    return buffer.toString().trimRight();
  }

  /// Formats [session] as clean plain text without Markdown syntax.
  static String toPlainText(Session session) {
    final buffer = StringBuffer();
    final title = _resolvedTitle(session);
    final date = _dateFormat.format(session.startedAt.toLocal());
    final duration = formatDuration(_resolvedDurationSeconds(session));
    final mode = _resolvedMode(session);
    final language = _resolvedLanguage(session);

    buffer.writeln(title);
    buffer.writeln('Date: $date');
    buffer.writeln('Duration: $duration');
    buffer.writeln('Mode: $mode');
    buffer.writeln('Language: $language');

    final summary = session.summary.trim();
    if (summary.isNotEmpty) {
      buffer.writeln();
      buffer.writeln('Summary:');
      buffer.writeln(summary);
    }

    final smartTranscript = session.smartTranscript.trim();
    if (smartTranscript.isNotEmpty) {
      buffer.writeln();
      buffer.writeln('Smart Transcript:');
      buffer.writeln(smartTranscript);
    }

    if (session.segments.isNotEmpty) {
      buffer.writeln();
      buffer.writeln('Transcript:');
      for (final seg in session.segments) {
        final speaker = _resolvedSpeaker(seg);
        final start = formatTimestamp(seg.start);
        final end = formatTimestamp(seg.end);
        final text = seg.text.trim();
        buffer.writeln('[$start - $end] $speaker: $text');
      }
    }

    return buffer.toString().trimRight();
  }
}
