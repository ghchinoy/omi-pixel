import 'dart:async';
import 'package:flutter/rendering.dart';
import 'package:material_ui/material_ui.dart';

import '../models/backend_access_status.dart';
import '../models/session.dart';
import '../services/gemini_live_service.dart';
import '../services/session_manager.dart';
import '../theme/lustrous_theme.dart';
import 'session_detail_screen.dart';

class LiveScreen extends StatefulWidget {
  static bool isActive = false;

  @visibleForTesting
  final VoidCallback? onTimerBuild;

  @visibleForTesting
  final VoidCallback? onAudioHealthBuild;

  @visibleForTesting
  final ValueChanged<int>? onTranscriptItemBuild;

  const LiveScreen({
    super.key,
    this.onTimerBuild,
    this.onAudioHealthBuild,
    this.onTranscriptItemBuild,
  });

  @override
  State<LiveScreen> createState() => _LiveScreenState();
}

class _LiveScreenState extends State<LiveScreen> with SingleTickerProviderStateMixin {
  static const double _autoScrollBottomThreshold = 80.0;

  final ScrollController _scrollController = ScrollController();
  late AnimationController _pulseController;
  StreamSubscription<LiveTranscriptSnapshot>? _transcriptSub;
  StreamSubscription? _warningSub;
  StreamSubscription<RecordingAudioHealth>? _audioHealthSub;
  bool _scrollScheduled = false;
  bool _forceScroll = false;
  bool _autoScrollEnabled = true;
  bool _userDragging = false;
  bool _isProgrammaticScroll = false;
  int _programmaticScrollToken = 0;
  bool _stopping = false;
  bool _confirmDialogOpen = false;
  String? _foregroundWarning;

  @override
  void initState() {
    super.initState();
    LiveScreen.isActive = true;
    _pulseController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1200),
    )..repeat(reverse: true);

    _foregroundWarning = SessionManager.instance.lastForegroundServiceError;
    _warningSub = SessionManager.instance.warningStream.listen((msg) {
      if (!mounted) return;
      setState(() => _foregroundWarning = msg);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(msg),
          backgroundColor: Colors.orange.shade800,
          duration: const Duration(seconds: 6),
        ),
      );
    });

    _audioHealthSub = SessionManager.instance.audioHealthStream.listen((health) {
      if (!mounted) return;
      // Auto-clear transient audio warnings once BLE audio is healthy again,
      // while leaving any foreground service startup warning intact.
      if (_foregroundWarning != null &&
          _foregroundWarning != SessionManager.instance.lastForegroundServiceError &&
          !health.hasWarning &&
          health.bytesReceived > 0) {
        setState(() => _foregroundWarning = null);
      }
    });

    _transcriptSub = SessionManager.instance.liveTranscriptStream.listen((snapshot) {
      if (snapshot.isNotEmpty) {
        _scrollToBottom();
      }
    });
    if (SessionManager.instance.currentLiveTranscript.isNotEmpty) {
      _scrollToBottom(force: true);
    }
  }

  bool _handleScrollNotification(ScrollNotification notification) {
    if (notification.depth != 0) return false;

    if (notification is ScrollStartNotification) {
      if (notification.dragDetails != null) {
        _userDragging = true;
        _isProgrammaticScroll = false;
        _programmaticScrollToken++;
      }
    } else if (notification is UserScrollNotification) {
      if (notification.direction == ScrollDirection.forward) {
        _autoScrollEnabled = false;
      } else if (notification.direction == ScrollDirection.reverse &&
          notification.metrics.extentAfter < _autoScrollBottomThreshold) {
        _autoScrollEnabled = true;
      }
    } else if (notification is ScrollUpdateNotification) {
      if (notification.dragDetails != null) {
        final delta = notification.scrollDelta ?? 0.0;
        if (delta < 0) {
          _autoScrollEnabled = false;
        } else if (notification.metrics.extentAfter < _autoScrollBottomThreshold) {
          _autoScrollEnabled = true;
        }
      } else if (!_isProgrammaticScroll &&
          notification.metrics.extentAfter >= _autoScrollBottomThreshold) {
        _autoScrollEnabled = false;
      }
    } else if (notification is ScrollEndNotification) {
      _userDragging = false;
      if (!_isProgrammaticScroll) {
        _autoScrollEnabled =
            notification.metrics.extentAfter < _autoScrollBottomThreshold;
      }
    }
    return false;
  }

  void _scrollToBottom({bool force = false}) {
    if (force) {
      _forceScroll = true;
    }
    if (_scrollScheduled) return;
    _scrollScheduled = true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _scrollScheduled = false;
      final shouldForce = _forceScroll;
      _forceScroll = false;
      if (!mounted || !_scrollController.hasClients) return;
      final position = _scrollController.position;
      if (!shouldForce) {
        if (_userDragging ||
            !_autoScrollEnabled ||
            position.userScrollDirection == ScrollDirection.forward) {
          return;
        }
      }
      final target = position.maxScrollExtent;
      if ((target - position.pixels).abs() < 1.0) return;
      if (_isProgrammaticScroll) {
        final token = ++_programmaticScrollToken;
        _isProgrammaticScroll = true;
        try {
          _scrollController.jumpTo(target);
        } finally {
          if (_programmaticScrollToken == token) {
            _isProgrammaticScroll = false;
          }
        }
      } else {
        final token = ++_programmaticScrollToken;
        _isProgrammaticScroll = true;
        _scrollController
            .animateTo(
              target,
              duration: const Duration(milliseconds: 250),
              curve: Curves.easeOut,
            )
            .whenComplete(() {
              if (_programmaticScrollToken == token) {
                _isProgrammaticScroll = false;
                if (shouldForce &&
                    mounted &&
                    _scrollController.hasClients &&
                    !_userDragging &&
                    _autoScrollEnabled) {
                  _scrollToBottom(force: true);
                }
              }
            });
      }
    });
  }

  @override
  void dispose() {
    LiveScreen.isActive = false;
    _pulseController.dispose();
    _transcriptSub?.cancel();
    _warningSub?.cancel();
    _audioHealthSub?.cancel();
    _scrollController.dispose();
    super.dispose();
  }

  String _formatTimer(int seconds) {
    int mins = seconds ~/ 60;
    int secs = seconds % 60;
    return '${mins.toString().padLeft(2, '0')}:${secs.toString().padLeft(2, '0')}';
  }

  String _formatBytes(int bytes) {
    if (bytes < 1024) return '$bytes B';
    if (bytes < 1024 * 1024) return '${(bytes / 1024).toStringAsFixed(1)} KB';
    return '${(bytes / (1024 * 1024)).toStringAsFixed(2)} MB';
  }

  void _minimizeToHome() {
    if (_stopping || !mounted) return;
    Navigator.pop(context);
  }

  Future<void> _confirmBackNavigation() async {
    if (_stopping || _confirmDialogOpen) return;
    _confirmDialogOpen = true;

    try {
      final action = await showDialog<String>(
        context: context,
        builder: (ctx) => AlertDialog(
          title: const Text('Recording in Progress'),
          content: const Text(
            'You can minimize this screen and keep recording in the background, or finish and diarize now.',
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, 'stay'),
              child: const Text('Stay'),
            ),
            OutlinedButton(
              onPressed: () => Navigator.pop(ctx, 'minimize'),
              child: const Text('Minimize'),
            ),
            FilledButton(
              style: FilledButton.styleFrom(
                backgroundColor: Colors.red.shade600,
                foregroundColor: Colors.white,
              ),
              onPressed: () => Navigator.pop(ctx, 'finish'),
              child: const Text('Finish & Diarize'),
            ),
          ],
        ),
      );

      if (!mounted) return;
      if (action == 'minimize') {
        Navigator.pop(context);
      } else if (action == 'finish') {
        await _stopAndProcess();
      }
    } finally {
      _confirmDialogOpen = false;
    }
  }

  Future<void> _stopAndProcess() async {
    setState(() => _stopping = true);

    try {
      final session = await SessionManager.instance.stopRecording();
      if (!mounted) return;

      if (session != null && session.status == SessionStatus.processing) {
        final messenger = ScaffoldMessenger.of(context);
        final navigator = Navigator.of(context);
        navigator.pop();
        messenger.clearSnackBars();
        messenger.showSnackBar(
          SnackBar(
            persist: false,
            content: Text(
              SessionManager.instance.isDiarizing(session.id)
                  ? 'Recording saved — diarizing in background...'
                  : (SessionManager.instance.lastUploadError ??
                      'Recording saved on device and queued for retry.'),
            ),
            action: SnackBarAction(
              label: 'Open',
              onPressed: () {
                navigator.push(
                  MaterialPageRoute(
                    builder: (_) => SessionDetailScreen(session: session),
                  ),
                );
              },
            ),
            duration: const Duration(seconds: 5),
          ),
        );
      } else if (session != null) {
        Navigator.pushReplacement(
          context,
          MaterialPageRoute(
            builder: (ctx) => SessionDetailScreen(session: session),
          ),
        );
      } else {
        Navigator.pop(context);
      }
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Failed to finish recording: $e')),
      );
      Navigator.pop(context);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);

    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop) {
          _confirmBackNavigation();
        }
      },
      child: Scaffold(
        appBar: AppBar(
          title: const Text('Live Recording'),
          leading: IconButton(
            icon: const Icon(Icons.keyboard_arrow_down),
            tooltip: 'Minimize (keep recording)',
            onPressed: _stopping ? null : _minimizeToHome,
          ),
        ),
        body: SafeArea(
          child: Column(
            children: [
              if (_foregroundWarning != null)
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
                  color: lustrous.warningContainer.withValues(alpha: 0.65),
                  child: Row(
                    children: [
                      Icon(Icons.warning_amber_rounded, color: lustrous.warning, size: 18),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Text(
                          _foregroundWarning!,
                          style: theme.textTheme.bodySmall?.copyWith(color: lustrous.onWarningContainer),
                        ),
                      ),
                    ],
                  ),
                ),
              // Reassuring live-preview reconnect/pause/auth-blocked banner (distinct from BLE audio capture)
              StreamBuilder<LiveTranscriptionState>(
                stream: SessionManager.instance.liveTranscriptionStateStream,
                initialData: SessionManager.instance.currentLiveTranscriptionState,
                builder: (context, liveSnap) {
                  final liveState = liveSnap.data ?? LiveTranscriptionState.disabled;
                  if (liveState == LiveTranscriptionState.authError) {
                    return StreamBuilder<BackendAccessStatus?>(
                      stream: SessionManager.instance.liveAuthErrorStream,
                      initialData: SessionManager.instance.currentLiveAuthError,
                      builder: (context, authSnap) {
                        final authErr = authSnap.data;
                        final isForbidden = authErr?.isForbidden == true;
                        final bannerText = isForbidden
                            ? 'Live transcription blocked (account not allowlisted — run ${authErr!.authorizeCommand}). Audio is still saved locally and will upload after allowlist authorization.'
                            : 'Live transcription blocked (sign-in required). Audio is still saved locally and will upload after you sign in.';
                        return Container(
                          width: double.infinity,
                          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
                          color: lustrous.dangerContainer.withValues(alpha: 0.75),
                          child: Row(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Icon(
                                isForbidden ? Icons.gpp_bad_outlined : Icons.lock_outline,
                                color: lustrous.danger,
                                size: 18,
                              ),
                              const SizedBox(width: 10),
                              Expanded(
                                child: Text(
                                  bannerText,
                                  style: theme.textTheme.bodySmall?.copyWith(
                                    color: lustrous.onDangerContainer,
                                    fontWeight: FontWeight.w500,
                                  ),
                                ),
                              ),
                            ],
                          ),
                        );
                      },
                    );
                  }
                  if (liveState != LiveTranscriptionState.reconnecting &&
                      liveState != LiveTranscriptionState.paused) {
                    return const SizedBox.shrink();
                  }
                  final isReconnecting = liveState == LiveTranscriptionState.reconnecting;
                  final bannerText = isReconnecting
                      ? 'Live transcription reconnecting — audio is still recording safely and will be fully transcribed on Finish.'
                      : 'Live transcription paused — audio is still recording safely and will be fully transcribed on Finish.';
                  return Container(
                    width: double.infinity,
                    padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
                    color: theme.colorScheme.surfaceContainerHighest.withValues(alpha: 0.85),
                    child: Row(
                      children: [
                        Icon(
                          isReconnecting ? Icons.sync : Icons.cloud_off_outlined,
                          color: theme.colorScheme.onSurfaceVariant,
                          size: 18,
                        ),
                        const SizedBox(width: 10),
                        Expanded(
                          child: Text(
                            bannerText,
                            style: theme.textTheme.bodySmall?.copyWith(
                              color: theme.colorScheme.onSurfaceVariant,
                            ),
                          ),
                        ),
                      ],
                    ),
                  );
                },
              ),
              // Timer & Audio Health Banner
              Container(
                padding: const EdgeInsets.symmetric(vertical: 20, horizontal: 16),
                alignment: Alignment.center,
                child: Column(
                  children: [
                    StreamBuilder<int>(
                      stream: SessionManager.instance.durationStream,
                      initialData: SessionManager.instance.elapsedSeconds,
                      builder: (context, snapshot) {
                        widget.onTimerBuild?.call();
                        return Text(
                          _formatTimer(snapshot.data ?? 0),
                          style: theme.textTheme.displaySmall?.copyWith(
                            fontWeight: FontWeight.bold,
                            letterSpacing: 1.5,
                            color: theme.colorScheme.primary,
                          ),
                        );
                      },
                    ),
                    const SizedBox(height: 8),
                    StreamBuilder<RecordingAudioHealth>(
                      stream: SessionManager.instance.audioHealthStream,
                      initialData: SessionManager.instance.currentAudioHealth,
                      builder: (context, healthSnap) {
                        widget.onAudioHealthBuild?.call();
                        final health = healthSnap.data ?? const RecordingAudioHealth();
                        final isDisconnected = !health.bleConnected;
                        final isStalled = health.stalled;
                        final isQuiet = health.quiet && !isDisconnected && !isStalled;

                        final Color pillColor = isDisconnected
                            ? lustrous.danger
                            : (isStalled
                                ? lustrous.warning
                                : (isQuiet
                                    ? theme.colorScheme.onSurfaceVariant
                                    : (health.bytesReceived > 0
                                        ? lustrous.positive
                                        : theme.colorScheme.primary)));
                        final IconData pillIcon = isDisconnected
                            ? Icons.bluetooth_disabled
                            : (isStalled
                                ? Icons.warning_amber_rounded
                                : (isQuiet ? Icons.hearing : Icons.graphic_eq));
                        final String pillText = isDisconnected
                            ? 'Omi disconnected • ${_formatBytes(health.bytesReceived)} captured'
                            : (isStalled
                                ? (health.bytesReceived == 0
                                    ? 'No audio received from Omi (0 B)'
                                    : 'Audio stream stalled • ${_formatBytes(health.bytesReceived)}')
                                : (isQuiet
                                    ? 'Listening (quiet) • ${_formatBytes(health.bytesReceived)}'
                                    : (health.bytesReceived > 0
                                        ? 'Audio active • ${_formatBytes(health.bytesReceived)} (${health.packetCount} pkts)'
                                        : 'Waiting for Omi audio...')));

                        return Column(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Row(
                              mainAxisAlignment: MainAxisAlignment.center,
                              children: [
                                AnimatedBuilder(
                                  animation: _pulseController,
                                  builder: (context, child) {
                                    final dotColor = isDisconnected ? Colors.amber : Colors.red;
                                    return Container(
                                      width: 10,
                                      height: 10,
                                      decoration: BoxDecoration(
                                        shape: BoxShape.circle,
                                        color: dotColor.withValues(alpha: 0.4 + (_pulseController.value * 0.6)),
                                      ),
                                    );
                                  },
                                ),
                                const SizedBox(width: 8),
                                StreamBuilder<LiveTranscriptionState>(
                                  stream: SessionManager.instance.liveTranscriptionStateStream,
                                  initialData: SessionManager.instance.currentLiveTranscriptionState,
                                  builder: (context, liveSnap) {
                                    final liveState = liveSnap.data ?? LiveTranscriptionState.connected;
                                    final String label;
                                    switch (liveState) {
                                      case LiveTranscriptionState.connecting:
                                        label = 'Connecting live preview…';
                                        break;
                                      case LiveTranscriptionState.reconnecting:
                                        label = 'Live preview reconnecting…';
                                        break;
                                      case LiveTranscriptionState.paused:
                                        label = 'Live preview paused';
                                        break;
                                      case LiveTranscriptionState.authError:
                                        label = 'Live preview blocked (auth required)';
                                        break;
                                      case LiveTranscriptionState.disabled:
                                        label = 'Gemini Transcribe Live 1 (offline)';
                                        break;
                                      case LiveTranscriptionState.connected:
                                        label = 'Gemini Transcribe Live 1';
                                        break;
                                    }
                                    return Text(
                                      label,
                                      style: theme.textTheme.bodySmall?.copyWith(
                                        color: theme.colorScheme.onSurfaceVariant,
                                        fontWeight: FontWeight.w500,
                                      ),
                                    );
                                  },
                                ),
                              ],
                            ),
                            const SizedBox(height: 10),
                            Container(
                              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 5),
                              decoration: BoxDecoration(
                                color: pillColor.withValues(alpha: 0.14),
                                borderRadius: BorderRadius.circular(999),
                                border: Border.all(color: pillColor.withValues(alpha: 0.45)),
                              ),
                              child: Row(
                                mainAxisSize: MainAxisSize.min,
                                children: [
                                  Icon(pillIcon, size: 14, color: pillColor),
                                  const SizedBox(width: 6),
                                  Text(
                                    pillText,
                                    style: theme.textTheme.labelSmall?.copyWith(
                                      color: pillColor,
                                      fontWeight: FontWeight.w600,
                                    ),
                                  ),
                                ],
                              ),
                            ),
                          ],
                        );
                      },
                    ),
                  ],
                ),
              ),

              const Divider(height: 1),

              // Live Transcript Stream View
              Expanded(
                child: Container(
                  padding: const EdgeInsets.all(20.0),
                  width: double.infinity,
                  child: StreamBuilder<LiveTranscriptSnapshot>(
                    stream: SessionManager.instance.liveTranscriptStream,
                    initialData: SessionManager.instance.currentLiveTranscript,
                    builder: (context, snapshot) {
                      final transcript = snapshot.data ?? LiveTranscriptSnapshot.empty;

                      if (transcript.isEmpty) {
                        return Center(
                          child: Column(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              Icon(
                                Icons.mic_none,
                                size: 48,
                                color: theme.colorScheme.onSurfaceVariant.withValues(alpha: 0.4),
                              ),
                              const SizedBox(height: 12),
                              Text(
                                'Listening via Omi device...',
                                style: TextStyle(
                                  color: theme.colorScheme.onSurfaceVariant,
                                  fontSize: 16,
                                ),
                              ),
                              const SizedBox(height: 4),
                              Text(
                                'Speech will appear live in real-time',
                                style: TextStyle(
                                  color: theme.colorScheme.onSurfaceVariant.withValues(alpha: 0.7),
                                  fontSize: 13,
                                ),
                              ),
                            ],
                          ),
                        );
                      }

                      final finalizedTurns = transcript.finalizedTurns;
                      final hasInterim = transcript.interimText.isNotEmpty;
                      final itemCount = transcript.itemCount;
                      final textStyle = theme.textTheme.bodyLarge?.copyWith(
                        fontSize: 18,
                        height: 1.6,
                        fontWeight: FontWeight.w400,
                      );

                      return NotificationListener<ScrollNotification>(
                        onNotification: _handleScrollNotification,
                        child: ListView.builder(
                          key: const ValueKey('live_transcript_list'),
                          controller: _scrollController,
                          itemCount: itemCount,
                          itemBuilder: (context, index) {
                            widget.onTranscriptItemBuild?.call(index);
                            final isInterim = hasInterim && index == finalizedTurns.length;
                            final text = isInterim
                                ? transcript.interimText
                                : finalizedTurns[index];
                            return Padding(
                              padding: EdgeInsets.only(
                                bottom: index == itemCount - 1 ? 0 : 8,
                              ),
                              child: Text(
                                text,
                                style: textStyle,
                              ),
                            );
                          },
                        ),
                      );
                    },
                  ),
                ),
              ),

              // Stop and Diarize Button
              Container(
                padding: const EdgeInsets.all(24.0),
                decoration: BoxDecoration(
                  color: theme.colorScheme.surface,
                  border: Border(top: BorderSide(color: theme.colorScheme.outlineVariant)),
                ),
                child: SizedBox(
                  width: double.infinity,
                  height: 56,
                  child: FilledButton.icon(
                    style: FilledButton.styleFrom(
                      backgroundColor: Colors.red.shade600,
                      foregroundColor: Colors.white,
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(16),
                      ),
                    ),
                    onPressed: _stopping ? null : _stopAndProcess,
                    icon: _stopping
                        ? const SizedBox(
                            width: 20,
                            height: 20,
                            child: CircularProgressIndicator(strokeWidth: 2, color: Colors.white),
                          )
                        : const Icon(Icons.stop),
                    label: Text(
                      _stopping ? 'Saving Recording...' : 'Finish Recording & Diarize',
                      style: const TextStyle(fontSize: 16, fontWeight: FontWeight.bold),
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
