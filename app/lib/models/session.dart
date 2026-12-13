import 'segment.dart';

enum SessionStatus {
  recording,
  processing,
  completed,
  failed,
}

class Session {
  final String id;
  final String deviceId;
  final String title;
  final String summary;
  final String audioUrl;
  final bool hasAudio;
  final SessionStatus status;
  final String language;
  final String transcriptionMode;
  final String smartTranscript;
  final bool hasSmartTranscript;
  final double durationSeconds;
  final DateTime startedAt;
  final DateTime? finishedAt;
  final DateTime createdAt;
  final List<Segment> segments;

  Session({
    required this.id,
    required this.deviceId,
    required this.title,
    this.summary = '',
    this.audioUrl = '',
    this.hasAudio = false,
    this.status = SessionStatus.recording,
    this.language = 'en',
    this.transcriptionMode = 'verbatim',
    this.smartTranscript = '',
    this.hasSmartTranscript = false,
    this.durationSeconds = 0.0,
    required this.startedAt,
    this.finishedAt,
    required this.createdAt,
    this.segments = const [],
  });

  bool get isSmartMode =>
      transcriptionMode.toLowerCase() == 'smart' ||
      hasSmartTranscript ||
      smartTranscript.trim().isNotEmpty;

  factory Session.fromJson(Map<String, dynamic> json) {
    var rawSegments = json['segments'] as List<dynamic>? ?? [];
    List<Segment> segs = rawSegments
        .map((s) => Segment.fromJson(s as Map<String, dynamic>))
        .toList();

    final audioUrl = json['audio_url'] as String? ?? '';
    final hasAudio = json['has_audio'] as bool? ?? (audioUrl.isNotEmpty);
    final smartTranscript = json['smart_transcript'] as String? ?? '';
    final hasSmartTranscript =
        json['has_smart_transcript'] as bool? ?? smartTranscript.trim().isNotEmpty;

    return Session(
      id: json['id'] as String? ?? '',
      deviceId: json['device_id'] as String? ?? '',
      title: json['title'] as String? ?? 'Untitled Conversation',
      summary: json['summary'] as String? ?? '',
      audioUrl: audioUrl,
      hasAudio: hasAudio,
      status: _parseStatus(json['status'] as String?),
      language: json['language'] as String? ?? 'en',
      transcriptionMode: json['transcription_mode'] as String? ?? 'verbatim',
      smartTranscript: smartTranscript,
      hasSmartTranscript: hasSmartTranscript,
      durationSeconds: (json['duration_seconds'] as num?)?.toDouble() ?? 0.0,
      startedAt: _parseLocalDateTime(json['started_at'] as String?) ?? DateTime.now(),
      finishedAt: _parseLocalDateTime(json['finished_at'] as String?),
      createdAt: _parseLocalDateTime(json['created_at'] as String?) ?? DateTime.now(),
      segments: segs,
    );
  }

  static DateTime? _parseLocalDateTime(String? raw) {
    if (raw == null || raw.isEmpty) return null;
    return DateTime.tryParse(raw)?.toLocal();
  }

  static SessionStatus _parseStatus(String? status) {
    switch (status) {
      case 'processing':
        return SessionStatus.processing;
      case 'completed':
        return SessionStatus.completed;
      case 'failed':
        return SessionStatus.failed;
      default:
        return SessionStatus.recording;
    }
  }

  Map<String, dynamic> toJson() => {
    'id': id,
    'device_id': deviceId,
    'title': title,
    'summary': summary,
    'audio_url': audioUrl,
    'has_audio': hasAudio,
    'status': status.name,
    'language': language,
    'transcription_mode': transcriptionMode,
    'has_smart_transcript': hasSmartTranscript || smartTranscript.trim().isNotEmpty,
    if (smartTranscript.isNotEmpty) 'smart_transcript': smartTranscript,
    'duration_seconds': durationSeconds,
    'started_at': startedAt.toUtc().toIso8601String(),
    'finished_at': finishedAt?.toUtc().toIso8601String(),
    'created_at': createdAt.toUtc().toIso8601String(),
    'segments': segments.map((s) => s.toJson()).toList(),
  };

  Session copyWith({
    String? title,
    String? summary,
    String? audioUrl,
    bool? hasAudio,
    SessionStatus? status,
    String? transcriptionMode,
    String? smartTranscript,
    bool? hasSmartTranscript,
    double? durationSeconds,
    DateTime? finishedAt,
    List<Segment>? segments,
  }) {
    return Session(
      id: id,
      deviceId: deviceId,
      title: title ?? this.title,
      summary: summary ?? this.summary,
      audioUrl: audioUrl ?? this.audioUrl,
      hasAudio: hasAudio ?? this.hasAudio,
      status: status ?? this.status,
      language: language,
      transcriptionMode: transcriptionMode ?? this.transcriptionMode,
      smartTranscript: smartTranscript ?? this.smartTranscript,
      hasSmartTranscript: hasSmartTranscript ?? this.hasSmartTranscript,
      durationSeconds: durationSeconds ?? this.durationSeconds,
      startedAt: startedAt,
      finishedAt: finishedAt ?? this.finishedAt,
      createdAt: createdAt,
      segments: segments ?? this.segments,
    );
  }
}
