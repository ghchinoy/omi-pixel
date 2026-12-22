import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:intl/intl.dart';
import 'package:just_audio/just_audio.dart';

import '../models/segment.dart';
import '../models/session.dart';
import '../services/api_client.dart';
import '../services/auth_service.dart';
import '../services/backend_url_validator.dart';
import '../services/diagnostic_log_service.dart';
import '../services/recording_file_store.dart';
import '../services/session_manager.dart';
import '../services/settings_service.dart';
import '../theme/lustrous_theme.dart';
import 'widgets/accessible_audio_scrubber.dart';
import 'widgets/transcript_segment_tile.dart';

class SessionDetailScreen extends StatefulWidget {
  final Session session;

  @visibleForTesting
  final Stream<PlayerState>? playerStateStreamForTesting;

  @visibleForTesting
  final Stream<Duration>? positionStreamForTesting;

  @visibleForTesting
  final VoidCallback? onHeaderBuild;

  @visibleForTesting
  final VoidCallback? onScrubberBuild;

  @visibleForTesting
  final ValueChanged<int>? onSegmentBuild;

  @visibleForTesting
  final Future<void> Function(String audioUrl, {Map<String, String>? headers})? audioLoader;

  @visibleForTesting
  final Future<String?> Function({bool forceRefresh})? tokenProvider;

  @visibleForTesting
  final String? baseUrlOverride;

  @visibleForTesting
  final Future<Session?> Function(String sessionId)? sessionDetailFetcher;

  const SessionDetailScreen({
    super.key,
    required this.session,
    this.playerStateStreamForTesting,
    this.positionStreamForTesting,
    this.onHeaderBuild,
    this.onScrubberBuild,
    this.onSegmentBuild,
    this.audioLoader,
    this.tokenProvider,
    this.baseUrlOverride,
    this.sessionDetailFetcher,
  });

  @override
  State<SessionDetailScreen> createState() => _SessionDetailScreenState();
}

class _SessionDetailScreenState extends State<SessionDetailScreen> {
  static final DateFormat _headerDateFormat = DateFormat('MMM dd, yyyy • HH:mm');
  static final DateFormat _copyDateFormat = DateFormat('yyyy-MM-dd HH:mm');

  late Session _session;
  final AudioPlayer _audioPlayer = AudioPlayer();
  bool _audioAvailable = false;
  bool _audioLoading = false;
  String? _audioError;
  bool _detailLoading = false;
  bool _fetchedFromRemote = false;
  bool _retryingUpload = false;
  final ValueNotifier<double> _positionSecNotifier = ValueNotifier<double>(0.0);
  final ValueNotifier<Set<int>> _activeSegmentIndicesNotifier =
      ValueNotifier<Set<int>>(const <int>{});
  String _transcriptView = 'diarized';

  StreamSubscription<Duration>? _posSub;
  StreamSubscription<List<Session>>? _sessionsSub;
  Timer? _processingPollTimer;

  Set<int> _computeActiveSegmentIndices(double posSec) {
    if (!_audioAvailable) return const <int>{};
    final active = <int>{};
    final segments = _session.segments;
    for (int i = 0; i < segments.length; i++) {
      final seg = segments[i];
      if (posSec >= seg.start && posSec <= seg.end) {
        active.add(i);
      }
    }
    return active;
  }

  void _syncActiveSegmentIndices([double? posSec]) {
    final next = _computeActiveSegmentIndices(posSec ?? _positionSecNotifier.value);
    final current = _activeSegmentIndicesNotifier.value;
    if (next.length != current.length || !current.containsAll(next)) {
      _activeSegmentIndicesNotifier.value = Set<int>.unmodifiable(next);
    }
  }

  void _subscribePositionStream(Stream<Duration> stream) {
    _posSub?.cancel();
    _posSub = stream.listen((pos) {
      if (!mounted) return;
      final posSec = pos.inMilliseconds / 1000.0;
      _positionSecNotifier.value = posSec;
      _syncActiveSegmentIndices(posSec);
    });
  }

  @override
  void initState() {
    super.initState();
    _session = widget.session;
    if (_session.smartTranscript.trim().isNotEmpty) {
      _transcriptView = 'smart';
    }
    _sessionsSub = SessionManager.instance.sessionsStream.listen((sessions) {
      if (!mounted) return;
      for (final s in sessions) {
        if (s.id == _session.id) {
          final hadNoAudio = !_session.hasAudio && _session.audioUrl.isEmpty;
          final hadNoSmart = _session.smartTranscript.trim().isEmpty;
          final preservedSmart = (s.smartTranscript.trim().isEmpty && !hadNoSmart)
              ? _session.smartTranscript
              : s.smartTranscript;
          final preservedSegments = (s.segments.isEmpty && _session.segments.isNotEmpty)
              ? _session.segments
              : s.segments;
          final merged = s.copyWith(
            smartTranscript: preservedSmart,
            hasSmartTranscript: s.hasSmartTranscript || preservedSmart.trim().isNotEmpty,
            segments: preservedSegments,
          );
          setState(() {
            _session = merged;
            if (hadNoSmart && merged.smartTranscript.trim().isNotEmpty) {
              _transcriptView = 'smart';
            }
          });
          _syncActiveSegmentIndices();
          if (hadNoAudio && (s.hasAudio || s.audioUrl.isNotEmpty)) {
            _initAudio();
          }
          if (s.status != SessionStatus.processing) {
            _processingPollTimer?.cancel();
            _processingPollTimer = null;
          }
          break;
        }
      }
    });
    _loadCachedDetailIfNeeded();
    _fetchFullSessionDetail();
    if (widget.playerStateStreamForTesting != null ||
        (widget.positionStreamForTesting != null && widget.audioLoader == null)) {
      _audioAvailable = true;
      _syncActiveSegmentIndices();
      if (widget.positionStreamForTesting != null) {
        _subscribePositionStream(widget.positionStreamForTesting!);
      }
    } else {
      _initAudio();
    }
    _startProcessingPollIfNeeded();
  }

  Future<void> _loadCachedDetailIfNeeded() async {
    if (_session.segments.isNotEmpty || _session.smartTranscript.trim().isNotEmpty) {
      return;
    }
    final cached = await SessionManager.instance.loadCachedSessionDetail(_session.id);
    if (!mounted || cached == null || _fetchedFromRemote) return;
    final hadNoAudio = !_session.hasAudio && _session.audioUrl.isEmpty;
    final hadNoSmart = _session.smartTranscript.trim().isEmpty;
    final merged = _session.copyWith(
      summary: _session.summary.isEmpty && cached.summary.isNotEmpty
          ? cached.summary
          : _session.summary,
      audioUrl: _session.audioUrl.isEmpty && cached.audioUrl.isNotEmpty
          ? cached.audioUrl
          : _session.audioUrl,
      hasAudio: _session.hasAudio || cached.hasAudio,
      smartTranscript: hadNoSmart && cached.smartTranscript.trim().isNotEmpty
          ? cached.smartTranscript
          : _session.smartTranscript,
      hasSmartTranscript: _session.hasSmartTranscript ||
          cached.hasSmartTranscript ||
          cached.smartTranscript.trim().isNotEmpty,
      segments: _session.segments.isEmpty && cached.segments.isNotEmpty
          ? cached.segments
          : _session.segments,
    );
    if (!_session.deepEquals(merged)) {
      setState(() {
        _session = merged;
        if (hadNoSmart && merged.smartTranscript.trim().isNotEmpty) {
          _transcriptView = 'smart';
        }
      });
      _syncActiveSegmentIndices();
      if (hadNoAudio && (merged.hasAudio || merged.audioUrl.isNotEmpty)) {
        _initAudio();
      }
    }
  }

  bool get _canFetchDetail =>
      widget.sessionDetailFetcher != null || ApiClient.instance.isConfigured;

  void _startProcessingPollIfNeeded() {
    if (_session.status != SessionStatus.processing || !_canFetchDetail) {
      _processingPollTimer?.cancel();
      _processingPollTimer = null;
      return;
    }
    _processingPollTimer?.cancel();
    _processingPollTimer = Timer.periodic(const Duration(seconds: 4), (_) async {
      if (!mounted || _session.status != SessionStatus.processing) {
        _processingPollTimer?.cancel();
        _processingPollTimer = null;
        return;
      }
      await _fetchFullSessionDetail(silent: true);
    });
  }

  Future<void> _fetchFullSessionDetail({bool silent = false}) async {
    if (!_canFetchDetail) return;

    // If segments or summary are missing, fetch the full SessionDetail from backend
    if (!silent && (_session.segments.isEmpty || _session.summary.isEmpty || !_session.hasAudio)) {
      setState(() {
        _detailLoading = true;
      });
    }

    try {
      final fetcher = widget.sessionDetailFetcher ?? ApiClient.instance.getSession;
      final detailed = await fetcher(_session.id);
      if (detailed != null && mounted) {
        _fetchedFromRemote = true;
        final changed = !_session.deepEquals(detailed);
        final hadNoAudio = !_session.hasAudio && _session.audioUrl.isEmpty;
        final hadNoSmart = _session.smartTranscript.trim().isEmpty;
        if (changed || _detailLoading) {
          setState(() {
            _session = detailed;
            _detailLoading = false;
            if (hadNoSmart && detailed.smartTranscript.trim().isNotEmpty) {
              _transcriptView = 'smart';
            }
          });
        }
        if (changed) {
          _syncActiveSegmentIndices();
          SessionManager.instance.updateCachedSession(detailed);
        }

        // If audio became available from detail fetch, initialize audio player
        if (hadNoAudio && (detailed.hasAudio || detailed.audioUrl.isNotEmpty)) {
          _initAudio();
        }
        if (detailed.status != SessionStatus.processing) {
          _processingPollTimer?.cancel();
          _processingPollTimer = null;
        }
      } else if (mounted) {
        setState(() {
          _detailLoading = false;
        });
      }
    } catch (_) {
      if (mounted) {
        setState(() {
          _detailLoading = false;
        });
      }
    }
  }

  String _formatAudioError(Object error) {
    var detail = error.toString().trim();
    if (detail.startsWith('Exception: ')) {
      detail = detail.substring('Exception: '.length).trim();
    }
    detail = detail.replaceAll(RegExp(r'\s+'), ' ');
    if (detail.isEmpty) {
      return 'Unable to load session audio.';
    }
    if (detail.length > 140) {
      detail = '${detail.substring(0, 137)}...';
    }
    return 'Unable to load audio: $detail';
  }

  Future<void> _initAudio({bool forceRefreshToken = false}) async {
    if (_audioLoading) return;
    final baseUrl = widget.baseUrlOverride ?? SettingsService.instance.cloudRunUrl;
    if (baseUrl.isEmpty || (!_session.hasAudio && _session.audioUrl.isEmpty)) {
      return;
    }

    final validation = BackendUrlValidator.validate(baseUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      final errMsg = validation.errorMessage ?? 'Backend URL must use https://.';
      DiagnosticLogService.instance.warn(
        'SessionDetail',
        'Blocked audio playback for disallowed backend URL: $errMsg',
      );
      if (mounted) {
        setState(() {
          _audioLoading = false;
          _audioAvailable = false;
          _audioError = errMsg;
        });
        _syncActiveSegmentIndices();
      }
      return;
    }

    setState(() {
      _audioLoading = true;
      _audioError = null;
    });

    final audioUrl = BackendUrlValidator.buildEndpointUri(
      validation.normalizedUrl!,
      '/api/sessions/${_session.id}/audio',
    ).toString();
    try {
      final token = widget.tokenProvider != null
          ? await widget.tokenProvider!(forceRefresh: forceRefreshToken)
          : await AuthService.instance.getIdToken(forceRefresh: forceRefreshToken);
      final headers = (token != null && token.isNotEmpty)
          ? {'Authorization': 'Bearer $token'}
          : <String, String>{};

      if (widget.audioLoader != null) {
        await widget.audioLoader!(audioUrl, headers: headers);
      } else {
        await _audioPlayer.setUrl(audioUrl, headers: headers);
      }
      if (!mounted) return;

      await _posSub?.cancel();
      _posSub = null;
      if (!mounted) return;

      _subscribePositionStream(
        widget.positionStreamForTesting ?? _audioPlayer.positionStream,
      );

      setState(() {
        _audioAvailable = true;
        _audioLoading = false;
        _audioError = null;
      });
      _syncActiveSegmentIndices();
    } catch (e, st) {
      DiagnosticLogService.instance.error(
        'SessionDetail',
        'Failed to load session audio ($audioUrl)',
        e,
        st,
      );
      if (mounted) {
        setState(() {
          _audioLoading = false;
          _audioAvailable = false;
          _audioError = _formatAudioError(e);
        });
        _syncActiveSegmentIndices();
      }
    }
  }

  @override
  void dispose() {
    _processingPollTimer?.cancel();
    _sessionsSub?.cancel();
    _posSub?.cancel();
    _positionSecNotifier.dispose();
    _activeSegmentIndicesNotifier.dispose();
    _audioPlayer.dispose();
    super.dispose();
  }

  LustrousCategoryColor _getSpeakerCategory(BuildContext context, int speakerId) {
    return LustrousColors.of(context).speakerColorFor(speakerId);
  }

  String _formatDuration(double seconds) {
    int s = seconds.toInt();
    int mins = s ~/ 60;
    int secs = s % 60;
    return '${mins.toString().padLeft(2, '0')}:${secs.toString().padLeft(2, '0')}';
  }

  void _copyTranscript(BuildContext context) {
    final buffer = StringBuffer();
    buffer.writeln('Title: ${_session.title}');
    buffer.writeln('Date: ${_copyDateFormat.format(_session.startedAt.toLocal())}');
    if (_session.summary.isNotEmpty) {
      buffer.writeln('\nSummary:\n${_session.summary}');
    }
    if (_session.smartTranscript.trim().isNotEmpty) {
      buffer.writeln('\nSmart Corrected Transcript:\n${_session.smartTranscript.trim()}');
    }
    if (_session.segments.isNotEmpty) {
      buffer.writeln('\nDiarized Transcript:');
      for (final seg in _session.segments) {
        buffer.writeln('[${_formatDuration(seg.start)}] ${seg.speaker}: ${seg.text}');
      }
    }

    Clipboard.setData(ClipboardData(text: buffer.toString()));
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('Transcript copied to clipboard')),
    );
  }

  Future<void> _retrySessionUpload() async {
    if (_retryingUpload) return;
    setState(() => _retryingUpload = true);
    try {
      final result = await SessionManager.instance.retryPendingUpload(_session.id);
      if (!mounted) return;
      if (result.isSuccess && result.session != null) {
        setState(() {
          _session = result.session!;
        });
        _syncActiveSegmentIndices();
        _initAudio();
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Audio uploaded and diarized.')),
        );
      } else {
        showLustrousSnackBar(
          context,
          message: result.error ?? 'Upload retry failed.',
          severity: LustrousSnackBarSeverity.warning,
        );
      }
    } finally {
      if (mounted) {
        setState(() => _retryingUpload = false);
      }
    }
  }

  Future<void> _confirmDeleteSession() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Delete Conversation?'),
        content: const Text('This permanently deletes the transcript and stored audio recording.'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            style: LustrousTheme.destructiveButtonStyle(ctx),
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;

    final deleted = await SessionManager.instance.deleteSession(_session.id);
    if (!mounted) return;
    if (deleted) {
      Navigator.pop(context);
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Conversation deleted')),
      );
    } else {
      showLustrousSnackBar(
        context,
        message: 'Failed to delete conversation from server',
        severity: LustrousSnackBarSeverity.danger,
      );
    }
  }

  void _seekTo(double startSeconds) {
    if (_audioAvailable) {
      _audioPlayer.seek(Duration(milliseconds: (startSeconds * 1000).toInt()));
      _audioPlayer.play();
    }
  }

  @override
  Widget build(BuildContext context) {
    widget.onHeaderBuild?.call();
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);
    final session = _session;

    return Scaffold(
      appBar: AppBar(
        title: Text(session.title.isNotEmpty ? session.title : 'Conversation'),
        actions: [
          IconButton(
            icon: const Icon(Icons.copy_all),
            tooltip: 'Copy Transcript',
            onPressed: () => _copyTranscript(context),
          ),
          IconButton(
            icon: const Icon(Icons.delete_outline),
            tooltip: 'Delete Conversation',
            onPressed: _confirmDeleteSession,
          ),
        ],
      ),
      body: CustomScrollView(
        slivers: [
          SliverPadding(
            padding: const EdgeInsets.fromLTRB(16.0, 16.0, 16.0, 0.0),
            sliver: SliverToBoxAdapter(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
          // Header Card
          Card(
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(12),
              side: BorderSide(color: theme.colorScheme.outlineVariant),
            ),
            child: Padding(
              padding: const EdgeInsets.all(16.0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    session.title,
                    style: theme.textTheme.headlineSmall?.copyWith(
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                  const SizedBox(height: 8),
                  Wrap(
                    spacing: 14,
                    runSpacing: 6,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Icon(Icons.calendar_today, size: 14, color: theme.colorScheme.onSurfaceVariant),
                          const SizedBox(width: 4),
                          Text(
                            _headerDateFormat.format(session.startedAt.toLocal()),
                            style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.onSurfaceVariant),
                          ),
                        ],
                      ),
                      if (session.durationSeconds > 0)
                        Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(Icons.timer, size: 14, color: theme.colorScheme.onSurfaceVariant),
                            const SizedBox(width: 4),
                            Text(
                              _formatDuration(session.durationSeconds),
                              style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.onSurfaceVariant),
                            ),
                          ],
                        ),
                      if (session.isSmartMode)
                        Container(
                          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                          decoration: BoxDecoration(
                            color: lustrous.speakerColorFor(0).container,
                            borderRadius: BorderRadius.circular(999),
                          ),
                          child: Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Icon(Icons.auto_fix_high, size: 12, color: lustrous.speakerColorFor(0).onContainer),
                              const SizedBox(width: 4),
                              Text(
                                'SMART',
                                style: TextStyle(
                                  fontSize: 11,
                                  fontWeight: FontWeight.bold,
                                  color: lustrous.speakerColorFor(0).onContainer,
                                ),
                              ),
                            ],
                          ),
                        ),
                    ],
                  ),
                ],
              ),
            ),
          ),

          // Pending Local Upload Banner (only when not actively diarizing right now)
          StreamBuilder<Set<String>>(
            stream: SessionManager.instance.diarizingSessionsStream,
            initialData: SessionManager.instance.activeDiarizingSessions,
            builder: (context, diarizingSnap) {
              final isActivelyDiarizing = (diarizingSnap.data ?? const <String>{}).contains(session.id);
              if (isActivelyDiarizing || session.status == SessionStatus.processing) {
                return Padding(
                  padding: const EdgeInsets.only(top: 12.0),
                  child: Card(
                    color: theme.colorScheme.primaryContainer.withValues(alpha: 0.25),
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                      side: BorderSide(color: theme.colorScheme.primary.withValues(alpha: 0.45)),
                    ),
                    child: Padding(
                      padding: const EdgeInsets.all(14.0),
                      child: Row(
                        children: [
                          SizedBox(
                            width: 18,
                            height: 18,
                            child: CircularProgressIndicator(
                              strokeWidth: 2,
                              color: theme.colorScheme.primary,
                            ),
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  'Diarizing in Background…',
                                  style: theme.textTheme.titleSmall?.copyWith(
                                    color: theme.colorScheme.primary,
                                    fontWeight: FontWeight.bold,
                                  ),
                                ),
                                const SizedBox(height: 2),
                                Text(
                                  'Gemini Transcribe 1 is separating speakers and summarizing. This view updates automatically.',
                                  style: theme.textTheme.bodySmall?.copyWith(
                                    color: theme.colorScheme.onSurfaceVariant,
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                );
              }
              return StreamBuilder<List<PendingAudioUpload>>(
                stream: SessionManager.instance.pendingUploadsStream,
                initialData: SessionManager.instance.pendingUploads,
                builder: (context, snapshot) {
                  final pendingItem = SessionManager.instance.pendingUploadFor(session.id);
                  if (pendingItem == null) return const SizedBox.shrink();
                  return Padding(
                    padding: const EdgeInsets.only(top: 12.0),
                    child: Card(
                      color: lustrous.warningContainer.withValues(alpha: 0.45),
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(12),
                        side: BorderSide(color: lustrous.warning.withValues(alpha: 0.5)),
                      ),
                      child: Padding(
                        padding: const EdgeInsets.all(14.0),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Icon(Icons.cloud_upload_outlined, color: lustrous.warning, size: 18),
                                const SizedBox(width: 8),
                                Expanded(
                                  child: Text(
                                    'Audio saved on device — upload pending',
                                    style: theme.textTheme.titleSmall?.copyWith(
                                      color: lustrous.onWarningContainer,
                                      fontWeight: FontWeight.bold,
                                    ),
                                  ),
                                ),
                              ],
                            ),
                            if (pendingItem.lastError != null && pendingItem.lastError!.isNotEmpty) ...[
                              const SizedBox(height: 6),
                              Text(
                                pendingItem.lastError!,
                                style: theme.textTheme.bodySmall?.copyWith(
                                  color: theme.colorScheme.onSurfaceVariant,
                                ),
                              ),
                            ],
                            const SizedBox(height: 10),
                            Align(
                              alignment: Alignment.centerRight,
                              child: FilledButton.tonalIcon(
                                onPressed: _retryingUpload ? null : _retrySessionUpload,
                                icon: _retryingUpload
                                    ? const SizedBox(
                                        width: 14,
                                        height: 14,
                                        child: CircularProgressIndicator(strokeWidth: 2),
                                      )
                                    : const Icon(Icons.refresh, size: 16),
                                label: Text(_retryingUpload ? 'Uploading...' : 'Retry Upload'),
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  );
                },
              );
            },
          ),

          // Audio Playback Player Card
          if (_audioAvailable || _audioLoading || _audioError != null) ...[
            const SizedBox(height: 12),
            Card(
              color: _audioError != null && !_audioLoading
                  ? lustrous.dangerContainer.withValues(alpha: 0.35)
                  : theme.colorScheme.surfaceContainer,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(12),
                side: BorderSide(
                  color: _audioError != null && !_audioLoading
                      ? lustrous.danger.withValues(alpha: 0.5)
                      : theme.colorScheme.primary.withValues(alpha: 0.35),
                ),
              ),
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 16.0, vertical: 12.0),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Icon(
                          _audioError != null && !_audioLoading
                              ? Icons.error_outline
                              : Icons.audiotrack,
                          size: 20,
                          color: _audioError != null && !_audioLoading
                              ? lustrous.danger
                              : theme.colorScheme.primary,
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            'Session Recording (16kHz WAV)',
                            style: theme.textTheme.titleSmall?.copyWith(
                              fontWeight: FontWeight.bold,
                              color: _audioError != null && !_audioLoading
                                  ? lustrous.onDangerContainer
                                  : theme.colorScheme.primary,
                            ),
                          ),
                        ),
                        if (_audioLoading)
                          const SizedBox(width: 16, height: 16, child: CircularProgressIndicator(strokeWidth: 2)),
                      ],
                    ),
                    if (_audioError != null && !_audioLoading) ...[
                      const SizedBox(height: 8),
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.center,
                        children: [
                          Expanded(
                            child: Text(
                              _audioError!,
                              style: theme.textTheme.bodySmall?.copyWith(
                                color: lustrous.onDangerContainer,
                              ),
                            ),
                          ),
                          const SizedBox(width: 12),
                          FilledButton.tonalIcon(
                            onPressed: _audioLoading
                                ? null
                                : () => _initAudio(forceRefreshToken: true),
                            icon: const Icon(Icons.refresh, size: 16),
                            label: const Text('Retry'),
                          ),
                        ],
                      ),
                    ],
                    if (_audioAvailable) ...[
                      const SizedBox(height: 8),
                      Row(
                        children: [
                          StreamBuilder<PlayerState>(
                            stream: widget.playerStateStreamForTesting ?? _audioPlayer.playerStateStream,
                            builder: (context, snapshot) {
                              final playerState = snapshot.data;
                              final processingState = playerState?.processingState;
                              final playing = playerState?.playing ?? false;

                              if (processingState == ProcessingState.loading ||
                                  processingState == ProcessingState.buffering) {
                                return const SizedBox(
                                  width: 40,
                                  height: 40,
                                  child: CircularProgressIndicator(strokeWidth: 2),
                                );
                              } else if (!playing) {
                                return IconButton(
                                  icon: const Icon(Icons.play_circle_fill, size: 36),
                                  tooltip: 'Play audio',
                                  color: theme.colorScheme.primary,
                                  onPressed: _audioPlayer.play,
                                );
                              } else if (processingState != ProcessingState.completed) {
                                return IconButton(
                                  icon: const Icon(Icons.pause_circle_filled, size: 36),
                                  tooltip: 'Pause audio',
                                  color: theme.colorScheme.primary,
                                  onPressed: _audioPlayer.pause,
                                );
                              } else {
                                return IconButton(
                                  icon: const Icon(Icons.replay_circle_filled, size: 36),
                                  tooltip: 'Replay audio',
                                  color: theme.colorScheme.primary,
                                  onPressed: () => _audioPlayer.seek(Duration.zero),
                                );
                              }
                            },
                          ),
                          Expanded(
                            child: StreamBuilder<Duration?>(
                              stream: _audioPlayer.durationStream,
                              builder: (context, durSnapshot) {
                                final totalDur = durSnapshot.data ??
                                    Duration(seconds: session.durationSeconds.toInt());
                                final maxSec = totalDur.inMilliseconds > 0
                                    ? totalDur.inMilliseconds / 1000.0
                                    : session.durationSeconds;

                                return ValueListenableBuilder<double>(
                                  valueListenable: _positionSecNotifier,
                                  builder: (context, currentPositionSec, _) {
                                    widget.onScrubberBuild?.call();
                                    return Row(
                                      children: [
                                        Expanded(
                                          child: AccessibleAudioScrubber(
                                            value: currentPositionSec,
                                            max: maxSec,
                                            activeColor: theme.colorScheme.primary,
                                            onChanged: (val) {
                                              _audioPlayer.seek(
                                                Duration(milliseconds: (val * 1000).toInt()),
                                              );
                                            },
                                          ),
                                        ),
                                        Text(
                                          _formatDuration(currentPositionSec),
                                          style: theme.textTheme.bodySmall?.copyWith(
                                            color: theme.colorScheme.onSurfaceVariant,
                                          ),
                                        ),
                                      ],
                                    );
                                  },
                                );
                              },
                            ),
                          ),
                        ],
                      ),
                    ],
                  ],
                ),
              ),
            ),
          ],

          // Gemini Summary Card
          if (session.summary.isNotEmpty) ...[
            const SizedBox(height: 16),
            Container(
              decoration: BoxDecoration(
                color: theme.colorScheme.primaryContainer.withValues(alpha: 0.3),
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: theme.colorScheme.primary.withValues(alpha: 0.5)),
              ),
              padding: const EdgeInsets.all(16.0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Icon(Icons.auto_awesome, size: 18, color: theme.colorScheme.primary),
                      const SizedBox(width: 8),
                      Text(
                        'AI Summary',
                        style: theme.textTheme.titleSmall?.copyWith(
                          color: theme.colorScheme.primary,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 8),
                  Text(
                    session.summary,
                    style: theme.textTheme.bodyMedium?.copyWith(
                      height: 1.5,
                    ),
                  ),
                ],
              ),
            ),
          ],

          const SizedBox(height: 24),
          if (session.smartTranscript.trim().isNotEmpty) ...[
            SegmentedButton<String>(
              segments: [
                const ButtonSegment(
                  value: 'smart',
                  label: Text('Smart Transcript'),
                  icon: Icon(Icons.auto_fix_high, size: 16),
                ),
                ButtonSegment(
                  value: 'diarized',
                  label: Text('Diarized (${session.segments.length})'),
                  icon: const Icon(Icons.people_outline, size: 16),
                ),
              ],
              selected: {_transcriptView},
              onSelectionChanged: (selection) {
                if (selection.isNotEmpty) {
                  setState(() => _transcriptView = selection.first);
                }
              },
            ),
            const SizedBox(height: 14),
          ] else ...[
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Row(
                  children: [
                    Text(
                      'Diarized Turns (${session.segments.length})',
                      style: theme.textTheme.titleMedium?.copyWith(
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                    if (_detailLoading) ...[
                      const SizedBox(width: 8),
                      const SizedBox(
                        width: 14,
                        height: 14,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      ),
                    ],
                  ],
                ),
                if (_audioAvailable)
                  Text(
                    'Tap turn to listen',
                    style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.primary),
                  ),
              ],
            ),
            const SizedBox(height: 12),
          ],
                ],
              ),
            ),
          ),

          if (session.smartTranscript.trim().isNotEmpty && _transcriptView == 'smart')
            SliverPadding(
              padding: const EdgeInsets.fromLTRB(16.0, 0.0, 16.0, 16.0),
              sliver: SliverToBoxAdapter(
                child: Card(
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(14),
                    side: BorderSide(color: theme.colorScheme.outlineVariant),
                  ),
                  child: Padding(
                    padding: const EdgeInsets.all(16.0),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Row(
                          children: [
                            Icon(Icons.auto_fix_high, size: 16, color: lustrous.speakerColorFor(0).onContainer),
                            const SizedBox(width: 6),
                            Expanded(
                              child: Text(
                                'Smart Corrected Transcript (self-corrections resolved)',
                                style: theme.textTheme.labelMedium?.copyWith(
                                  color: theme.colorScheme.onSurfaceVariant,
                                  fontWeight: FontWeight.w600,
                                ),
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 12),
                        SelectableText(
                          session.smartTranscript.trim(),
                          style: theme.textTheme.bodyLarge?.copyWith(height: 1.6, fontSize: 15.5),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
            )
          else if (session.segments.isEmpty)
            SliverPadding(
              padding: const EdgeInsets.fromLTRB(16.0, 0.0, 16.0, 16.0),
              sliver: SliverToBoxAdapter(
                child: Card(
                  child: Padding(
                    padding: const EdgeInsets.all(32.0),
                    child: Center(
                      child: _detailLoading
                          ? const Column(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                CircularProgressIndicator(),
                                SizedBox(height: 12),
                                Text('Loading speaker diarization...'),
                              ],
                            )
                          : Text(
                              'No speaker segments available for this session.',
                              style: TextStyle(color: theme.colorScheme.onSurfaceVariant),
                            ),
                    ),
                  ),
                ),
              ),
            )
          else
            SliverPadding(
              padding: const EdgeInsets.fromLTRB(16.0, 0.0, 16.0, 16.0),
              sliver: SliverList.builder(
                itemCount: session.segments.length,
                itemBuilder: (context, index) =>
                    _buildSegmentBubble(context, index, session.segments[index]),
              ),
            ),
        ],
      ),
    );
  }

  Widget _buildSegmentBubble(BuildContext context, int index, Segment seg) {
    final speakerPalette = _getSpeakerCategory(context, seg.speakerId);
    final onTap = _audioAvailable ? () => _seekTo(seg.start) : null;

    return ValueListenableBuilder<Set<int>>(
      valueListenable: _activeSegmentIndicesNotifier,
      builder: (context, activeIndices, _) {
        final isPlayingThisSegment = _audioAvailable && activeIndices.contains(index);
        widget.onSegmentBuild?.call(index);
        return TranscriptSegmentTile(
          segment: seg,
          speakerPalette: speakerPalette,
          audioAvailable: _audioAvailable,
          isPlaying: isPlayingThisSegment,
          onTap: onTap,
        );
      },
    );
  }
}
