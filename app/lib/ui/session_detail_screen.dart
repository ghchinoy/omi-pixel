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
import '../services/share_service.dart';
import '../theme/lustrous_theme.dart';
import '../utils/transcript_exporter.dart';
import 'widgets/accessible_audio_scrubber.dart';
import 'widgets/accessible_status_banner.dart';
import 'widgets/semantic_section_heading.dart';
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

  @visibleForTesting
  final ShareTextCallback? shareHandler;

  @visibleForTesting
  final Future<AudioUploadResult> Function(String sessionId)? reprocessSessionFn;

  @visibleForTesting
  final VoidCallback? onAudioPlayForTesting;

  @visibleForTesting
  final VoidCallback? onAudioPauseForTesting;

  @visibleForTesting
  final ValueChanged<Duration>? onAudioSeekForTesting;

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
    this.shareHandler,
    this.reprocessSessionFn,
    this.onAudioPlayForTesting,
    this.onAudioPauseForTesting,
    this.onAudioSeekForTesting,
  });

  @override
  State<SessionDetailScreen> createState() => _SessionDetailScreenState();
}

class _SessionDetailScreenState extends State<SessionDetailScreen>
    with WidgetsBindingObserver {
  static final DateFormat _headerDateFormat = DateFormat('MMM dd, yyyy • HH:mm');

  late Session _session;
  final AudioPlayer _audioPlayer = AudioPlayer();
  bool _audioLoaded = false;
  bool _audioLoading = false;
  String? _audioError;
  Duration? _pendingSeek;
  bool _pendingAutoPlay = false;
  bool _detailLoading = false;
  bool _isDetailFetchInFlight = false;
  bool _isAppForeground = true;
  bool _fetchedFromRemote = false;
  bool _retryingUpload = false;
  bool _retryingDiarization = false;
  final ValueNotifier<double> _positionSecNotifier = ValueNotifier<double>(0.0);
  final ValueNotifier<Set<int>> _activeSegmentIndicesNotifier =
      ValueNotifier<Set<int>>(const <int>{});
  String _transcriptView = 'diarized';

  StreamSubscription<Duration>? _posSub;
  StreamSubscription<List<Session>>? _sessionsSub;
  Timer? _processingPollTimer;

  bool get _hasTestingAudioStream =>
      widget.playerStateStreamForTesting != null ||
      (widget.positionStreamForTesting != null && widget.audioLoader == null);

  String get _effectiveBaseUrl =>
      (widget.baseUrlOverride ?? SettingsService.instance.cloudRunUrl).trim();

  bool get _canPlayAudio =>
      _hasTestingAudioStream ||
      (_effectiveBaseUrl.isNotEmpty &&
          (_session.hasAudio || _session.audioUrl.isNotEmpty));

  Set<int> _computeActiveSegmentIndices(double posSec) {
    if (!_audioLoaded) return const <int>{};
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
    WidgetsBinding.instance.addObserver(this);
    final initialLifecycle = WidgetsBinding.instance.lifecycleState;
    _isAppForeground =
        initialLifecycle == null || initialLifecycle == AppLifecycleState.resumed;
    _session = widget.session;
    if (_session.smartTranscript.trim().isNotEmpty) {
      _transcriptView = 'smart';
    }
    _sessionsSub = SessionManager.instance.sessionsStream.listen((sessions) {
      if (!mounted) return;
      for (final s in sessions) {
        if (s.id == _session.id) {
          final hadNoSmart = _session.smartTranscript.trim().isEmpty;
          final preservedSmart = (s.smartTranscript.trim().isEmpty && !hadNoSmart)
              ? _session.smartTranscript
              : s.smartTranscript;
          final preservedSegments = (s.segments.isEmpty && _session.segments.isNotEmpty)
              ? _session.segments
              : s.segments;
          final merged = s.copyWith(
            errorMessage: (s.status == SessionStatus.processing ||
                    s.status == SessionStatus.completed)
                ? ''
                : s.errorMessage,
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
          if (merged.status != SessionStatus.processing) {
            _cancelProcessingPoll();
          } else if (_processingPollTimer == null && !_isDetailFetchInFlight) {
            _startProcessingPollIfNeeded();
          }
          break;
        }
      }
    });
    _loadCachedDetailIfNeeded();
    _fetchFullSessionDetail();
    if (_hasTestingAudioStream) {
      _audioLoaded = true;
      _syncActiveSegmentIndices();
      if (widget.positionStreamForTesting != null) {
        _subscribePositionStream(widget.positionStreamForTesting!);
      }
    }
    _startProcessingPollIfNeeded();
  }

  @override
  void didUpdateWidget(covariant SessionDetailScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.session.id != widget.session.id) {
      _cancelProcessingPoll();
      _posSub?.cancel();
      _posSub = null;
      _session = widget.session;
      _transcriptView =
          _session.smartTranscript.trim().isNotEmpty ? 'smart' : 'diarized';
      _audioLoaded = _hasTestingAudioStream;
      _audioLoading = false;
      _audioError = null;
      _pendingSeek = null;
      _pendingAutoPlay = false;
      _fetchedFromRemote = false;
      _positionSecNotifier.value = 0.0;
      _syncActiveSegmentIndices(0.0);
      if (_hasTestingAudioStream && widget.positionStreamForTesting != null) {
        _subscribePositionStream(widget.positionStreamForTesting!);
      }
      _loadCachedDetailIfNeeded();
      _fetchFullSessionDetail();
      _startProcessingPollIfNeeded();
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final nowForeground = state == AppLifecycleState.resumed;
    if (!nowForeground) {
      _isAppForeground = false;
      _cancelProcessingPoll();
      return;
    }
    final wasBackground = !_isAppForeground;
    _isAppForeground = true;
    if (wasBackground && _shouldPollProcessing) {
      _cancelProcessingPoll();
      if (!_isDetailFetchInFlight) {
        unawaited(_pollProcessingSession());
      }
    }
  }

  Future<void> _loadCachedDetailIfNeeded() async {
    if (_session.segments.isNotEmpty || _session.smartTranscript.trim().isNotEmpty) {
      return;
    }
    final cached = await SessionManager.instance.loadCachedSessionDetail(_session.id);
    if (!mounted || cached == null || _fetchedFromRemote) return;
    final hadNoSmart = _session.smartTranscript.trim().isEmpty;
    final merged = _session.copyWith(
      summary: _session.summary.isEmpty && cached.summary.isNotEmpty
          ? cached.summary
          : _session.summary,
      audioUrl: _session.audioUrl.isEmpty && cached.audioUrl.isNotEmpty
          ? cached.audioUrl
          : _session.audioUrl,
      hasAudio: _session.hasAudio || cached.hasAudio,
      errorMessage: _session.status == SessionStatus.failed &&
              _session.errorMessage.isEmpty &&
              cached.errorMessage.isNotEmpty
          ? cached.errorMessage
          : _session.errorMessage,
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
    }
  }

  bool get _canFetchDetail =>
      widget.sessionDetailFetcher != null || ApiClient.instance.isConfigured;

  bool get _shouldPollProcessing =>
      mounted &&
      _isAppForeground &&
      _session.status == SessionStatus.processing &&
      _canFetchDetail;

  void _cancelProcessingPoll() {
    _processingPollTimer?.cancel();
    _processingPollTimer = null;
  }

  void _scheduleNextProcessingPoll() {
    _cancelProcessingPoll();
    if (!_shouldPollProcessing) return;
    _processingPollTimer = Timer(const Duration(seconds: 4), () {
      _processingPollTimer = null;
      if (!_shouldPollProcessing) return;
      unawaited(_pollProcessingSession());
    });
  }

  Future<void> _pollProcessingSession() async {
    if (!_shouldPollProcessing || _isDetailFetchInFlight) return;
    await _fetchFullSessionDetail(silent: true);
  }

  void _startProcessingPollIfNeeded() {
    if (!_shouldPollProcessing) {
      _cancelProcessingPoll();
      return;
    }
    if (_isDetailFetchInFlight) {
      return;
    }
    _scheduleNextProcessingPoll();
  }

  Future<void> _fetchFullSessionDetail({bool silent = false}) async {
    if (!_canFetchDetail || _isDetailFetchInFlight) return;
    _isDetailFetchInFlight = true;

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

        if (detailed.status != SessionStatus.processing) {
          _cancelProcessingPoll();
        }
      } else if (mounted && _detailLoading) {
        setState(() {
          _detailLoading = false;
        });
      }
    } catch (_) {
      if (mounted && _detailLoading) {
        setState(() {
          _detailLoading = false;
        });
      }
    } finally {
      _isDetailFetchInFlight = false;
      if (_shouldPollProcessing && _processingPollTimer == null) {
        _scheduleNextProcessingPoll();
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

  Future<void> _initAudio({
    bool forceRefreshToken = false,
    bool autoPlay = false,
    Duration? initialSeek,
  }) async {
    if (_audioLoading) {
      if (initialSeek != null) {
        _pendingSeek = initialSeek;
      }
      if (autoPlay) {
        _pendingAutoPlay = true;
      }
      return;
    }
    if (_audioLoaded && !forceRefreshToken) {
      if (initialSeek != null) {
        _seekTo(initialSeek.inMilliseconds / 1000.0, autoPlay: autoPlay);
      } else if (autoPlay) {
        _handlePlayPressed();
      }
      return;
    }
    final baseUrl = _effectiveBaseUrl;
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
          _audioLoaded = false;
          _audioError = errMsg;
        });
        _syncActiveSegmentIndices();
      }
      return;
    }

    _pendingSeek = initialSeek;
    _pendingAutoPlay = autoPlay;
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
        await _audioPlayer.setUrl(audioUrl, headers: headers, preload: true);
      }
      if (!mounted) return;

      await _posSub?.cancel();
      _posSub = null;
      if (!mounted) return;

      _subscribePositionStream(
        widget.positionStreamForTesting ?? _audioPlayer.positionStream,
      );

      final effectiveSeek = _pendingSeek;
      final effectiveAutoPlay = _pendingAutoPlay;
      _pendingSeek = null;
      _pendingAutoPlay = false;

      setState(() {
        _audioLoaded = true;
        _audioLoading = false;
        _audioError = null;
      });

      if (effectiveSeek != null) {
        _positionSecNotifier.value = effectiveSeek.inMilliseconds / 1000.0;
        if (widget.audioLoader != null) {
          widget.onAudioSeekForTesting?.call(effectiveSeek);
        } else {
          await _audioPlayer.seek(effectiveSeek);
        }
      }
      _syncActiveSegmentIndices();
      if (effectiveAutoPlay) {
        if (widget.audioLoader != null) {
          widget.onAudioPlayForTesting?.call();
        } else {
          unawaited(_audioPlayer.play());
        }
      }
    } catch (e, st) {
      _pendingSeek = null;
      _pendingAutoPlay = false;
      DiagnosticLogService.instance.error(
        'SessionDetail',
        'Failed to load session audio ($audioUrl)',
        e,
        st,
      );
      if (mounted) {
        setState(() {
          _audioLoading = false;
          _audioLoaded = false;
          _audioError = _formatAudioError(e);
        });
        _syncActiveSegmentIndices();
      }
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _cancelProcessingPoll();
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
    Clipboard.setData(
      ClipboardData(text: TranscriptExporter.toPlainText(_session)),
    );
    showLustrousSnackBar(
      context,
      message: 'Transcript copied to clipboard',
      severity: LustrousSnackBarSeverity.positive,
      clearExisting: true,
    );
  }

  Future<void> _copyMarkdownTranscript() async {
    await Clipboard.setData(
      ClipboardData(text: TranscriptExporter.toMarkdown(_session)),
    );
    if (!mounted) return;
    showLustrousSnackBar(
      context,
      message: 'Markdown transcript copied to clipboard',
      severity: LustrousSnackBarSeverity.positive,
      clearExisting: true,
    );
  }

  Future<void> _copyPlainTextTranscript() async {
    await Clipboard.setData(
      ClipboardData(text: TranscriptExporter.toPlainText(_session)),
    );
    if (!mounted) return;
    showLustrousSnackBar(
      context,
      message: 'Plain-text transcript copied to clipboard',
      severity: LustrousSnackBarSeverity.positive,
      clearExisting: true,
    );
  }

  Future<void> _shareMarkdownTranscript() async {
    final markdown = TranscriptExporter.toMarkdown(_session);
    final subject = _session.title.trim().isNotEmpty
        ? _session.title.trim()
        : 'Untitled Conversation';
    final shareFn = widget.shareHandler ?? ShareService.instance.shareText;
    final outcome = await shareFn(text: markdown, subject: subject);
    if (!mounted) return;
    if (outcome == ShareOutcome.copiedToClipboard) {
      showLustrousSnackBar(
        context,
        message: 'Share sheet unavailable — Markdown copied to clipboard',
        severity: LustrousSnackBarSeverity.positive,
        clearExisting: true,
      );
    }
  }

  void _showExportShareSheet(BuildContext context) {
    final theme = Theme.of(context);
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      showDragHandle: true,
      builder: (sheetContext) {
        return SafeArea(
          top: false,
          child: SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 20),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const SemanticSectionHeading.titleMedium('Export or Share'),
                if (_session.title.trim().isNotEmpty) ...[
                  const SizedBox(height: 4),
                  Text(
                    _session.title.trim(),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                ],
                const SizedBox(height: 12),
                ConstrainedBox(
                  constraints: const BoxConstraints(minHeight: 48),
                  child: ListTile(
                    key: const Key('export_share_markdown_action'),
                    minTileHeight: 56,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                    leading: const ExcludeSemantics(
                      child: Icon(Icons.share_outlined),
                    ),
                    title: const Text('Share as Markdown'),
                    subtitle: const Text('Open share sheet with formatted Markdown'),
                    onTap: () {
                      Navigator.pop(sheetContext);
                      unawaited(_shareMarkdownTranscript());
                    },
                  ),
                ),
                const SizedBox(height: 4),
                ConstrainedBox(
                  constraints: const BoxConstraints(minHeight: 48),
                  child: ListTile(
                    key: const Key('export_copy_markdown_action'),
                    minTileHeight: 56,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                    leading: const ExcludeSemantics(
                      child: Icon(Icons.description_outlined),
                    ),
                    title: const Text('Copy Markdown'),
                    subtitle: const Text('Headings, metadata, summary, and speaker turns'),
                    onTap: () {
                      Navigator.pop(sheetContext);
                      unawaited(_copyMarkdownTranscript());
                    },
                  ),
                ),
                const SizedBox(height: 4),
                ConstrainedBox(
                  constraints: const BoxConstraints(minHeight: 48),
                  child: ListTile(
                    key: const Key('export_copy_plain_text_action'),
                    minTileHeight: 56,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                    leading: const ExcludeSemantics(
                      child: Icon(Icons.notes_outlined),
                    ),
                    title: const Text('Copy Plain Text'),
                    subtitle: const Text('Clean text without Markdown formatting'),
                    onTap: () {
                      Navigator.pop(sheetContext);
                      unawaited(_copyPlainTextTranscript());
                    },
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }

  String _formatRetryDiarizationError(AudioUploadResult result) {
    final raw = result.error?.trim();
    if (raw != null && raw.isNotEmpty) {
      return raw;
    }
    switch (result.statusCode) {
      case 429:
        return 'Too many retry requests (HTTP 429). Please wait a moment and try again.';
      case 401:
        return 'Authentication required (HTTP 401). Please sign in again.';
      case 403:
        return 'Access denied (HTTP 403). Your account is not authorized to retry this session.';
      default:
        return 'Failed to retry diarization. Check your connection and try again.';
    }
  }

  Future<void> _retryDiarization() async {
    if (_retryingDiarization) return;
    setState(() => _retryingDiarization = true);
    try {
      final reprocessFn =
          widget.reprocessSessionFn ?? ApiClient.instance.reprocessSession;
      final result = await reprocessFn(_session.id);
      if (!mounted) return;

      if (result.isSuccess && result.session != null) {
        final returned = result.session!;
        final nextStatus = returned.status == SessionStatus.completed
            ? SessionStatus.completed
            : SessionStatus.processing;
        final updated = nextStatus == SessionStatus.completed
            ? returned.copyWith(errorMessage: '')
            : _session.copyWith(
                status: SessionStatus.processing,
                errorMessage: '',
                hasAudio: returned.hasAudio || _session.hasAudio,
                audioUrl: returned.audioUrl.isNotEmpty
                    ? returned.audioUrl
                    : _session.audioUrl,
              );

        setState(() {
          _session = updated;
          _retryingDiarization = false;
        });
        _syncActiveSegmentIndices();
        SessionManager.instance.updateCachedSession(updated);
        _startProcessingPollIfNeeded();

        showLustrousSnackBar(
          context,
          message: updated.status == SessionStatus.completed
              ? 'Diarization completed.'
              : 'Diarization retry started.',
          severity: LustrousSnackBarSeverity.positive,
          clearExisting: true,
        );
      } else {
        showLustrousSnackBar(
          context,
          message: _formatRetryDiarizationError(result),
          severity: LustrousSnackBarSeverity.danger,
          clearExisting: true,
        );
      }
    } catch (e) {
      if (!mounted) return;
      showLustrousSnackBar(
        context,
        message: 'Failed to retry diarization: $e',
        severity: LustrousSnackBarSeverity.danger,
        clearExisting: true,
      );
    } finally {
      if (mounted && _retryingDiarization) {
        setState(() => _retryingDiarization = false);
      }
    }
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

  void _handlePlayPressed() {
    if (!_audioLoaded) {
      final posSec = _positionSecNotifier.value;
      final seek = posSec > 0
          ? Duration(milliseconds: (posSec * 1000).toInt())
          : null;
      unawaited(_initAudio(autoPlay: true, initialSeek: seek));
      return;
    }
    if (widget.audioLoader != null) {
      widget.onAudioPlayForTesting?.call();
    } else {
      unawaited(_audioPlayer.play());
    }
  }

  void _handlePausePressed() {
    if (!_audioLoaded) return;
    if (widget.audioLoader != null) {
      widget.onAudioPauseForTesting?.call();
    } else {
      unawaited(_audioPlayer.pause());
    }
  }

  void _handleReplayPressed() {
    _seekTo(0.0, autoPlay: true);
  }

  void _seekTo(double startSeconds, {bool autoPlay = true}) {
    if (!_canPlayAudio) return;
    final clampedSeconds = startSeconds < 0 ? 0.0 : startSeconds;
    final target = Duration(milliseconds: (clampedSeconds * 1000).toInt());
    _positionSecNotifier.value = clampedSeconds;
    if (!_audioLoaded) {
      unawaited(_initAudio(autoPlay: autoPlay, initialSeek: target));
      return;
    }
    _syncActiveSegmentIndices(clampedSeconds);
    if (widget.audioLoader != null) {
      widget.onAudioSeekForTesting?.call(target);
      if (autoPlay) {
        widget.onAudioPlayForTesting?.call();
      }
    } else {
      unawaited(_audioPlayer.seek(target));
      if (autoPlay) {
        unawaited(_audioPlayer.play());
      }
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
          if (TranscriptExporter.hasExportableContent(session))
            IconButton(
              key: const Key('export_share_button'),
              icon: const Icon(Icons.share),
              tooltip: 'Export or share transcript',
              constraints: const BoxConstraints(minWidth: 48, minHeight: 48),
              onPressed: () => _showExportShareSheet(context),
            ),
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
                  SemanticSectionHeading.headlineSmall(session.title),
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
                          Flexible(
                            child: Text(
                              _headerDateFormat.format(session.startedAt.toLocal()),
                              style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.onSurfaceVariant),
                            ),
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
                  child: AccessibleStatusBanner(
                    tone: AccessibleStatusTone.info,
                    padding: const EdgeInsets.all(14.0),
                    leading: SizedBox(
                      width: 18,
                      height: 18,
                      child: CircularProgressIndicator(
                        strokeWidth: 2,
                        color: theme.colorScheme.onSurfaceVariant,
                      ),
                    ),
                    title: 'Diarizing in Background…',
                    message:
                        'Gemini Transcribe 1 is separating speakers and summarizing. This view updates automatically.',
                  ),
                );
              }
              return StreamBuilder<List<PendingAudioUpload>>(
                stream: SessionManager.instance.pendingUploadsStream,
                initialData: SessionManager.instance.pendingUploads,
                builder: (context, snapshot) {
                  final pendingItem = SessionManager.instance.pendingUploadFor(session.id);
                  if (session.status == SessionStatus.failed) {
                    final dangerColors = AccessibleStatusBanner.resolveColors(
                      context,
                      AccessibleStatusTone.danger,
                    );
                    final failureMessage = session.errorMessage.trim().isNotEmpty
                        ? session.errorMessage.trim()
                        : 'Server-side audio processing failed. Check your connection or retry.';
                    final actions = <Widget>[
                      if (session.hasAudio)
                        FilledButton.icon(
                          key: const Key('retry_diarization_button'),
                          onPressed: _retryingDiarization ? null : _retryDiarization,
                          icon: _retryingDiarization
                              ? const SizedBox(
                                  width: 16,
                                  height: 16,
                                  child: CircularProgressIndicator(strokeWidth: 2),
                                )
                              : const Icon(Icons.refresh, size: 18),
                          label: Text(
                            _retryingDiarization ? 'Retrying...' : 'Retry Diarization',
                          ),
                        ),
                      if (!session.hasAudio && pendingItem != null)
                        FilledButton.tonalIcon(
                          key: const Key('failed_retry_upload_button'),
                          onPressed: _retryingUpload ? null : _retrySessionUpload,
                          icon: _retryingUpload
                              ? const SizedBox(
                                  width: 14,
                                  height: 14,
                                  child: CircularProgressIndicator(strokeWidth: 2),
                                )
                              : const Icon(Icons.cloud_upload_outlined, size: 16),
                          label: Text(_retryingUpload ? 'Uploading...' : 'Retry Upload'),
                        ),
                    ];

                    return Padding(
                      padding: const EdgeInsets.only(top: 12.0),
                      child: AccessibleStatusBanner(
                        key: const Key('failed_diarization_banner'),
                        tone: AccessibleStatusTone.danger,
                        padding: const EdgeInsets.all(14.0),
                        icon: Icons.error_outline,
                        title: 'Diarization failed',
                        message: failureMessage,
                        body: !session.hasAudio
                            ? Text(
                                pendingItem != null
                                    ? 'No server audio is stored yet. Retry uploading your saved on-device recording below.'
                                    : 'No server audio recording is stored for this conversation, so diarization cannot be retried.',
                                style: theme.textTheme.bodySmall?.copyWith(
                                  color: dangerColors.foreground,
                                ),
                              )
                            : null,
                        actions: actions.isNotEmpty ? actions : null,
                      ),
                    );
                  }
                  if (pendingItem == null) return const SizedBox.shrink();
                  return Padding(
                    padding: const EdgeInsets.only(top: 12.0),
                    child: AccessibleStatusBanner(
                      tone: AccessibleStatusTone.warning,
                      padding: const EdgeInsets.all(14.0),
                      icon: Icons.cloud_upload_outlined,
                      title: 'Audio saved on device — upload pending',
                      message: (pendingItem.lastError != null && pendingItem.lastError!.isNotEmpty)
                          ? pendingItem.lastError!
                          : null,
                      actions: [
                        FilledButton.tonalIcon(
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
                      ],
                    ),
                  );
                },
              );
            },
          ),

          // Audio Playback Player Card
          if (_canPlayAudio || _audioLoading || _audioError != null) ...[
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
                      AccessibleStatusBanner(
                        tone: AccessibleStatusTone.danger,
                        showIcon: false,
                        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                        borderRadius: BorderRadius.circular(8),
                        message: _audioError!,
                        trailing: FilledButton.tonalIcon(
                          onPressed: _audioLoading
                              ? null
                              : () => _initAudio(
                                    forceRefreshToken: true,
                                    autoPlay: true,
                                  ),
                          icon: const Icon(Icons.refresh, size: 16),
                          label: const Text('Retry'),
                        ),
                      ),
                    ],
                    if (_canPlayAudio && _audioError == null) ...[
                      const SizedBox(height: 8),
                      Row(
                        children: [
                          if (_audioLoading)
                            const SizedBox(
                              width: 40,
                              height: 40,
                              child: Padding(
                                padding: EdgeInsets.all(8.0),
                                child: CircularProgressIndicator(strokeWidth: 2),
                              ),
                            )
                          else if (!_audioLoaded)
                            IconButton(
                              icon: const Icon(Icons.play_circle_fill, size: 36),
                              tooltip: 'Play audio',
                              color: theme.colorScheme.primary,
                              onPressed: _handlePlayPressed,
                            )
                          else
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
                                    onPressed: _handlePlayPressed,
                                  );
                                } else if (processingState != ProcessingState.completed) {
                                  return IconButton(
                                    icon: const Icon(Icons.pause_circle_filled, size: 36),
                                    tooltip: 'Pause audio',
                                    color: theme.colorScheme.primary,
                                    onPressed: _handlePausePressed,
                                  );
                                } else {
                                  return IconButton(
                                    icon: const Icon(Icons.replay_circle_filled, size: 36),
                                    tooltip: 'Replay audio',
                                    color: theme.colorScheme.primary,
                                    onPressed: _handleReplayPressed,
                                  );
                                }
                              },
                            ),
                          Expanded(
                            child: StreamBuilder<Duration?>(
                              stream: _audioLoaded ? _audioPlayer.durationStream : null,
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
                                              _seekTo(val, autoPlay: !_audioLoaded);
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
                      ExcludeSemantics(
                        child: Icon(Icons.auto_awesome, size: 18, color: theme.colorScheme.primary),
                      ),
                      const SizedBox(width: 8),
                      Expanded(
                        child: SemanticSectionHeading.titleSmall(
                          'AI Summary',
                          color: theme.colorScheme.primary,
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
            Wrap(
              spacing: 12,
              runSpacing: 4,
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Flexible(
                      child: SemanticSectionHeading.titleMedium(
                        'Diarized Turns (${session.segments.length})',
                      ),
                    ),
                    if (_detailLoading) ...[
                      const SizedBox(width: 8),
                      Semantics(
                        liveRegion: true,
                        label: 'Loading speaker diarization',
                        child: const SizedBox(
                          width: 14,
                          height: 14,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        ),
                      ),
                    ],
                  ],
                ),
                if (_canPlayAudio && _audioError == null)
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
    final canTapToListen = _canPlayAudio && _audioError == null;
    final onTap = canTapToListen ? () => _seekTo(seg.start, autoPlay: true) : null;

    return ValueListenableBuilder<Set<int>>(
      valueListenable: _activeSegmentIndicesNotifier,
      builder: (context, activeIndices, _) {
        final isPlayingThisSegment = _audioLoaded && activeIndices.contains(index);
        widget.onSegmentBuild?.call(index);
        return TranscriptSegmentTile(
          segment: seg,
          speakerPalette: speakerPalette,
          audioAvailable: canTapToListen,
          isPlaying: isPlayingThisSegment,
          onTap: onTap,
        );
      },
    );
  }
}
