import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:intl/intl.dart';

import '../models/backend_access_status.dart';
import '../models/device.dart';
import '../models/session.dart';
import '../services/auth_service.dart';
import '../services/ble_service.dart';
import '../services/recording_file_store.dart';
import '../services/session_manager.dart';
import '../services/settings_service.dart';
import '../theme/lustrous_theme.dart';
import 'live_screen.dart';
import 'login_screen.dart';
import 'session_detail_screen.dart';
import 'settings_screen.dart';
import 'setup_wizard_screen.dart';

class HomeScreen extends StatefulWidget {
  @visibleForTesting
  final bool autoRefreshOnInit;

  const HomeScreen({super.key, this.autoRefreshOnInit = true});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  bool _retryingUploads = false;
  bool _setupBannerDismissed = false;
  StreamSubscription<Session>? _diarizationDoneSub;

  @override
  void initState() {
    super.initState();
    if (widget.autoRefreshOnInit) {
      SessionManager.instance.refreshSessions();
    }
    BleService.instance.tryReconnectLastDevice();
    _diarizationDoneSub = SessionManager.instance.diarizationCompletedStream.listen((session) {
      if (!mounted) return;
      final messenger = ScaffoldMessenger.of(context);
      messenger.clearSnackBars();
      messenger.showSnackBar(
        SnackBar(
          persist: false,
          content: Text('Diarization ready: ${session.title}'),
          action: SnackBarAction(
            label: 'View',
            onPressed: () {
              if (!mounted) return;
              Navigator.push(
                context,
                MaterialPageRoute(builder: (_) => SessionDetailScreen(session: session)),
              );
            },
          ),
          duration: const Duration(seconds: 5),
        ),
      );
    });
  }

  @override
  void dispose() {
    _diarizationDoneSub?.cancel();
    super.dispose();
  }

  Future<void> _handleRetryPendingUploads() async {
    if (_retryingUploads) return;
    setState(() => _retryingUploads = true);
    try {
      final count = await SessionManager.instance.retryAllPendingUploads();
      if (!mounted) return;
      final remaining = SessionManager.instance.pendingUploads.length;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            remaining == 0
                ? 'Uploaded $count pending recording(s).'
                : 'Uploaded $count; $remaining still pending (${SessionManager.instance.lastUploadError ?? "check connection"}).',
          ),
        ),
      );
    } finally {
      if (mounted) {
        setState(() => _retryingUploads = false);
      }
    }
  }

  void _showScanBottomSheet() {
    showModalBottomSheet(
      context: context,
      isScrollControlled: true,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      ),
      builder: (ctx) {
        return const _ScanBottomSheetContent();
      },
    );
  }

  Future<void> _handleStartRecording() async {
    final device = BleService.instance.currentDevice;
    if (device == null || !device.isConnected) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Please connect to an Omi device first')),
      );
      return;
    }

    final success = await SessionManager.instance.startRecording();
    if (success && mounted) {
      Navigator.push(
        context,
        MaterialPageRoute(builder: (_) => const LiveScreen()),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(
        title: Row(
          children: [
            const Text('🎙️', style: TextStyle(fontSize: 22)),
            const SizedBox(width: 8),
            Text(
              'Omi Pixel',
              style: theme.textTheme.titleLarge?.copyWith(fontWeight: FontWeight.bold),
            ),
          ],
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.settings),
            tooltip: 'Settings',
            onPressed: _openSettingsScreen,
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () => SessionManager.instance.refreshSessions(),
        child: ListView(
          padding: const EdgeInsets.all(16.0),
          children: [
            // Dismissible Setup Banner when backend URL is not configured
            _buildSetupBanner(context),

            // Device Status Card
            _buildDeviceCard(context),

            const SizedBox(height: 16),

            // Start Recording CTA
            _buildRecordingCta(context),

            // Pending On-Device Audio Uploads Banner
            _buildPendingUploadsCard(context),

            const SizedBox(height: 24),

            // Auth / Allowlist Status Banner (Firebase mode only)
            _buildAuthStatusBanner(context),

            // Recent Sessions Header
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Expanded(
                  child: Text(
                    'Recent Conversations',
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold),
                  ),
                ),
                IconButton(
                  icon: const Icon(Icons.refresh, size: 20),
                  onPressed: () => SessionManager.instance.refreshSessions(),
                ),
              ],
            ),

            const SizedBox(height: 8),

            // Sessions Stream List
            ValueListenableBuilder<String>(
              valueListenable: SettingsService.instance.cloudRunUrlNotifier,
              builder: (context, cloudRunUrl, _) {
                return ValueListenableBuilder<BackendAuthMode>(
                  valueListenable: AuthService.instance.authModeNotifier,
                  builder: (context, authMode, _) {
                    return StreamBuilder<BackendAccessStatus>(
                      stream: SessionManager.instance.backendAccessStatusStream,
                      initialData: SessionManager.instance.backendAccessStatus,
                      builder: (context, accessSnap) {
                        final accessStatus =
                            accessSnap.data ?? const BackendAccessStatus.unknown();
                        final isFirebaseMode = cloudRunUrl.isNotEmpty &&
                            authMode == BackendAuthMode.firebaseConfigured;
                        final isSignedOutInFirebase = isFirebaseMode &&
                            !accessStatus.isAuthorized &&
                            !AuthService.instance.isSignedIn;
                        final authBlocked = isFirebaseMode &&
                            (accessStatus.isAuthBlocked || isSignedOutInFirebase);

                        return StreamBuilder<Set<String>>(
                          stream: SessionManager.instance.diarizingSessionsStream,
                          initialData: SessionManager.instance.activeDiarizingSessions,
                          builder: (context, _) {
                            return StreamBuilder<List<Session>>(
                              stream: SessionManager.instance.sessionsStream,
                              initialData: SessionManager.instance.cachedSessions,
                              builder: (context, snapshot) {
                                final sessions = snapshot.data ?? [];

                                if (sessions.isEmpty) {
                                  final emptyTitle = authBlocked
                                      ? (accessStatus.isForbidden
                                          ? 'Account not yet authorized.'
                                          : 'Sign in to load your conversations.')
                                      : 'No conversations recorded yet.';
                                  final emptySubtitle = authBlocked
                                      ? (accessStatus.isForbidden
                                          ? 'Authorize your account above, then tap Retry.'
                                          : 'You can still record locally via BLE and sync after signing in.')
                                      : 'Tap "Start Conversation" to record and diarize.';
                                  return Container(
                                    padding: const EdgeInsets.all(32.0),
                                    alignment: Alignment.center,
                                    child: Column(
                                      children: [
                                        Icon(
                                          authBlocked ? Icons.lock_outline : Icons.speaker_notes_off,
                                          size: 48,
                                          color: theme.colorScheme.onSurfaceVariant
                                              .withValues(alpha: 0.4),
                                        ),
                                        const SizedBox(height: 12),
                                        Text(
                                          emptyTitle,
                                          style: TextStyle(color: theme.colorScheme.onSurfaceVariant),
                                        ),
                                        const SizedBox(height: 4),
                                        Text(
                                          emptySubtitle,
                                          textAlign: TextAlign.center,
                                          style: TextStyle(
                                            color: theme.colorScheme.onSurfaceVariant
                                                .withValues(alpha: 0.7),
                                            fontSize: 13,
                                          ),
                                        ),
                                      ],
                                    ),
                                  );
                                }

                                return Column(
                                  children: sessions.map((s) => _buildSessionCard(context, s)).toList(),
                                );
                              },
                            );
                          },
                        );
                      },
                    );
                  },
                );
              },
            ),
          ],
        ),
      ),
    );
  }

  Future<void> _openLoginScreen() async {
    await Navigator.push(
      context,
      MaterialPageRoute(builder: (_) => const LoginScreen()),
    );
    if (!mounted) return;
    await SessionManager.instance.refreshSessions();
    if (mounted) setState(() {});
  }

  Future<void> _openSettingsScreen() async {
    await Navigator.push(
      context,
      MaterialPageRoute(builder: (_) => const SettingsScreen()),
    );
    if (!mounted) return;
    await SessionManager.instance.refreshSessions();
    if (mounted) setState(() {});
  }

  Widget _buildAuthStatusBanner(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);

    return ValueListenableBuilder<String>(
      valueListenable: SettingsService.instance.cloudRunUrlNotifier,
      builder: (context, cloudRunUrl, _) {
        if (cloudRunUrl.isEmpty) {
          return const SizedBox.shrink();
        }
        return ValueListenableBuilder<BackendAuthMode>(
          valueListenable: AuthService.instance.authModeNotifier,
          builder: (context, authMode, _) {
            // Never show sign-in or allowlist banners in Local No-Auth Mode
            if (authMode != BackendAuthMode.firebaseConfigured) {
              return const SizedBox.shrink();
            }
            return StreamBuilder<BackendAccessStatus>(
              stream: SessionManager.instance.backendAccessStatusStream,
              initialData: SessionManager.instance.backendAccessStatus,
              builder: (context, accessSnap) {
                final status = accessSnap.data ?? const BackendAccessStatus.unknown();

                // 1. HTTP 403 Forbidden (authenticated, not on allowlist)
                if (status.isForbidden) {
                  final email = status.email ?? AuthService.instance.currentUser?.email ?? '';
                  final command = status.authorizeCommand;
                  return Padding(
                    padding: const EdgeInsets.only(bottom: 16.0),
                    child: Card(
                      color: lustrous.dangerContainer.withValues(alpha: 0.4),
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(14),
                        side: BorderSide(color: lustrous.danger.withValues(alpha: 0.55)),
                      ),
                      child: Padding(
                        padding: const EdgeInsets.all(14.0),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Icon(Icons.gpp_bad_outlined, color: lustrous.danger, size: 22),
                                const SizedBox(width: 8),
                                Expanded(
                                  child: Text(
                                    'Access Denied — Not Allowlisted',
                                    style: theme.textTheme.titleSmall?.copyWith(
                                      fontWeight: FontWeight.bold,
                                      color: lustrous.onDangerContainer,
                                    ),
                                  ),
                                ),
                              ],
                            ),
                            const SizedBox(height: 6),
                            Text(
                              'Your account (${email.isNotEmpty ? email : 'signed-in user'}) is not on the authorized users allowlist. Run:',
                              style: theme.textTheme.bodySmall?.copyWith(
                                color: theme.colorScheme.onSurface,
                              ),
                            ),
                            const SizedBox(height: 8),
                            Container(
                              width: double.infinity,
                              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                              decoration: BoxDecoration(
                                color: theme.colorScheme.surfaceContainerHighest,
                                borderRadius: BorderRadius.circular(8),
                                border: Border.all(color: theme.colorScheme.outlineVariant),
                              ),
                              child: SelectableText(
                                command,
                                style: const TextStyle(
                                  fontFamily: 'monospace',
                                  fontSize: 12,
                                  fontWeight: FontWeight.w600,
                                ),
                              ),
                            ),
                            const SizedBox(height: 10),
                            Wrap(
                              spacing: 8,
                              runSpacing: 6,
                              children: [
                                FilledButton.tonalIcon(
                                  onPressed: () async {
                                    await Clipboard.setData(ClipboardData(text: command));
                                    if (!context.mounted) return;
                                    ScaffoldMessenger.of(context).showSnackBar(
                                      const SnackBar(
                                        content: Text('Copied allowlist command to clipboard'),
                                        duration: Duration(seconds: 2),
                                      ),
                                    );
                                  },
                                  icon: const Icon(Icons.copy, size: 16),
                                  label: const Text('Copy Command'),
                                ),
                                OutlinedButton.icon(
                                  onPressed: () => SessionManager.instance.refreshSessions(),
                                  icon: const Icon(Icons.refresh, size: 16),
                                  label: const Text('Retry'),
                                ),
                                TextButton(
                                  onPressed: _openSettingsScreen,
                                  child: const Text('Settings'),
                                ),
                              ],
                            ),
                          ],
                        ),
                      ),
                    ),
                  );
                }

                // 2. HTTP 401 Unauthenticated (token expired / rejected after retry)
                if (status.isUnauthenticated && status.statusCode == 401) {
                  return Padding(
                    padding: const EdgeInsets.only(bottom: 16.0),
                    child: Card(
                      color: lustrous.warningContainer.withValues(alpha: 0.45),
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(14),
                        side: BorderSide(color: lustrous.warning.withValues(alpha: 0.55)),
                      ),
                      child: Padding(
                        padding: const EdgeInsets.all(14.0),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Icon(Icons.lock_clock_outlined, color: lustrous.warning, size: 22),
                                const SizedBox(width: 8),
                                Expanded(
                                  child: Text(
                                    'Re-sign In Required',
                                    style: theme.textTheme.titleSmall?.copyWith(
                                      fontWeight: FontWeight.bold,
                                      color: lustrous.onWarningContainer,
                                    ),
                                  ),
                                ),
                              ],
                            ),
                            const SizedBox(height: 6),
                            Text(
                              status.message ??
                                  'Your session expired or was rejected by the backend (HTTP 401). Sign in again to sync conversations.',
                              style: theme.textTheme.bodySmall?.copyWith(
                                color: theme.colorScheme.onSurface,
                              ),
                            ),
                            const SizedBox(height: 10),
                            Wrap(
                              spacing: 8,
                              runSpacing: 6,
                              children: [
                                FilledButton.icon(
                                  onPressed: _openLoginScreen,
                                  icon: const Icon(Icons.login, size: 16),
                                  label: const Text('Sign In'),
                                ),
                                OutlinedButton.icon(
                                  onPressed: () => SessionManager.instance.refreshSessions(),
                                  icon: const Icon(Icons.refresh, size: 16),
                                  label: const Text('Retry'),
                                ),
                                TextButton(
                                  onPressed: _openSettingsScreen,
                                  child: const Text('Settings'),
                                ),
                              ],
                            ),
                          ],
                        ),
                      ),
                    ),
                  );
                }

                // 3. Signed out in Firebase mode
                if (!status.isAuthorized &&
                    (!AuthService.instance.isSignedIn || status.isUnauthenticated)) {
                  return Padding(
                    padding: const EdgeInsets.only(bottom: 16.0),
                    child: Card(
                      color: theme.colorScheme.primaryContainer.withValues(alpha: 0.45),
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(14),
                        side: BorderSide(color: theme.colorScheme.primary.withValues(alpha: 0.4)),
                      ),
                      child: Padding(
                        padding: const EdgeInsets.all(14.0),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Icon(Icons.account_circle_outlined,
                                    color: theme.colorScheme.primary, size: 22),
                                const SizedBox(width: 8),
                                Expanded(
                                  child: Text(
                                    'Sign In Required',
                                    style: theme.textTheme.titleSmall?.copyWith(
                                      fontWeight: FontWeight.bold,
                                      color: theme.colorScheme.onPrimaryContainer,
                                    ),
                                  ),
                                ),
                              ],
                            ),
                            const SizedBox(height: 6),
                            Text(
                              'Sign in with your allowlisted Google account to sync and view conversations from Cloud Run.',
                              style: theme.textTheme.bodySmall?.copyWith(
                                color: theme.colorScheme.onSurfaceVariant,
                              ),
                            ),
                            const SizedBox(height: 10),
                            Wrap(
                              spacing: 8,
                              runSpacing: 6,
                              children: [
                                FilledButton.icon(
                                  onPressed: _openLoginScreen,
                                  icon: const Icon(Icons.login, size: 16),
                                  label: const Text('Sign In'),
                                ),
                                TextButton(
                                  onPressed: _openSettingsScreen,
                                  child: const Text('Settings'),
                                ),
                              ],
                            ),
                          ],
                        ),
                      ),
                    ),
                  );
                }

                return const SizedBox.shrink();
              },
            );
          },
        );
      },
    );
  }

  Widget _buildSetupBanner(BuildContext context) {
    final theme = Theme.of(context);

    return ValueListenableBuilder<String>(
      valueListenable: SettingsService.instance.cloudRunUrlNotifier,
      builder: (context, cloudRunUrl, _) {
        if (cloudRunUrl.isNotEmpty || _setupBannerDismissed) {
          return const SizedBox.shrink();
        }
        return Padding(
          padding: const EdgeInsets.only(bottom: 12.0),
          child: Card(
            color: theme.colorScheme.primaryContainer.withValues(alpha: 0.45),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(14),
              side: BorderSide(color: theme.colorScheme.primary.withValues(alpha: 0.4)),
            ),
            child: Padding(
              padding: const EdgeInsets.fromLTRB(12, 10, 6, 10),
              child: Row(
                children: [
                  Icon(Icons.cloud_off_outlined, color: theme.colorScheme.primary, size: 22),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Text(
                          'Backend not configured',
                          style: theme.textTheme.titleSmall?.copyWith(
                            fontWeight: FontWeight.bold,
                            color: theme.colorScheme.onPrimaryContainer,
                          ),
                        ),
                        Text(
                          'Connect Cloud Run or local server to transcribe.',
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: theme.colorScheme.onSurfaceVariant,
                          ),
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(width: 4),
                  FilledButton.tonal(
                    style: FilledButton.styleFrom(
                      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
                      minimumSize: Size.zero,
                      tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                    ),
                    onPressed: () {
                      Navigator.push(
                        context,
                        MaterialPageRoute(builder: (_) => const SetupWizardScreen()),
                      );
                    },
                    child: const Text('Set Up'),
                  ),
                  IconButton(
                    icon: Icon(Icons.close, size: 18, color: theme.colorScheme.onSurfaceVariant),
                    tooltip: 'Dismiss setup banner',
                    visualDensity: VisualDensity.compact,
                    onPressed: () {
                      setState(() => _setupBannerDismissed = true);
                    },
                  ),
                ],
              ),
            ),
          ),
        );
      },
    );
  }

  Widget _buildDeviceCard(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);

    return StreamBuilder<bool>(
      stream: BleService.instance.reconnectingStream,
      initialData: BleService.instance.isReconnecting,
      builder: (context, reconnSnapshot) {
        final isReconnecting = reconnSnapshot.data ?? false;

        return StreamBuilder<OmiDeviceInfo?>(
          stream: BleService.instance.deviceStream,
          initialData: BleService.instance.currentDevice,
          builder: (context, snapshot) {
            final device = snapshot.data;
            final isConnected = device != null && device.isConnected;

            return Card(
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(16),
                side: BorderSide(
                  color: isConnected ? theme.colorScheme.primary.withValues(alpha: 0.5) : theme.colorScheme.outlineVariant,
                ),
              ),
              child: Padding(
                padding: const EdgeInsets.all(16.0),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        Expanded(
                          child: Row(
                            children: [
                              if (isReconnecting && !isConnected)
                                const SizedBox(
                                  width: 20,
                                  height: 20,
                                  child: CircularProgressIndicator(strokeWidth: 2),
                                )
                              else
                                Icon(
                                  isConnected ? Icons.bluetooth_connected : Icons.bluetooth,
                                  color: isConnected ? theme.colorScheme.primary : theme.colorScheme.onSurfaceVariant,
                                ),
                              const SizedBox(width: 8),
                              Expanded(
                                child: Text(
                                  isConnected
                                      ? device.name
                                      : (isReconnecting ? 'Reconnecting to Omi...' : 'No Device Connected'),
                                  overflow: TextOverflow.ellipsis,
                                  style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 16),
                                ),
                              ),
                            ],
                          ),
                        ),
                        if (isConnected && device.batteryLevel >= 0)
                          Container(
                            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                            decoration: BoxDecoration(
                              color: lustrous.positiveContainer,
                              borderRadius: BorderRadius.circular(999),
                            ),
                            child: Row(
                              children: [
                                Icon(Icons.battery_std, size: 14, color: lustrous.onPositiveContainer),
                                const SizedBox(width: 2),
                                Text(
                                  '${device.batteryLevel}%',
                                  style: TextStyle(
                                    fontSize: 12,
                                    fontWeight: FontWeight.bold,
                                    color: lustrous.onPositiveContainer,
                                  ),
                                ),
                              ],
                            ),
                          ),
                      ],
                    ),
                    if (isConnected) ...[
                      const SizedBox(height: 8),
                      Text(
                        'Codec: ${device.codec.label}',
                        style: TextStyle(color: theme.colorScheme.onSurfaceVariant, fontSize: 13),
                      ),
                      const SizedBox(height: 12),
                      OutlinedButton.icon(
                        onPressed: () => BleService.instance.disconnect(),
                        icon: const Icon(Icons.link_off),
                        label: const Text('Disconnect'),
                      ),
                    ] else ...[
                      const SizedBox(height: 8),
                      Text(
                        isReconnecting
                            ? 'Restoring connection to previously paired wearable...'
                            : 'Pair your Omi wearable to stream audio.',
                        style: TextStyle(color: theme.colorScheme.onSurfaceVariant, fontSize: 13),
                      ),
                      const SizedBox(height: 12),
                      FilledButton.icon(
                        onPressed: isReconnecting ? null : _showScanBottomSheet,
                        icon: const Icon(Icons.bluetooth_searching),
                        label: const Text('Scan for Omi Device'),
                      ),
                    ],
                  ],
                ),
              ),
            );
          },
        );
      },
    );
  }

  String _formatElapsed(int seconds) {
    final mins = seconds ~/ 60;
    final secs = seconds % 60;
    return '${mins.toString().padLeft(2, '0')}:${secs.toString().padLeft(2, '0')}';
  }

  void _showLiveModePicker() {
    HapticFeedback.mediumImpact();
    final currentMode = SettingsService.instance.liveTranscriptionMode;

    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      ),
      builder: (ctx) {
        final theme = Theme.of(ctx);
        return SafeArea(
          child: SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(20, 20, 20, 16),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Live Transcription Mode',
                  style: theme.textTheme.titleLarge?.copyWith(fontWeight: FontWeight.bold),
                ),
                const SizedBox(height: 6),
                Text(
                  'Choose how Gemini Transcribe Live 1 formats real-time speech.',
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
                const SizedBox(height: 16),
                _buildLiveModeOption(
                  ctx: ctx,
                  value: 'verbatim',
                  selected: currentMode == 'verbatim',
                  icon: Icons.record_voice_over,
                  title: 'Verbatim',
                  subtitle: 'Exact word-for-word live transcription including filler words.',
                ),
                const SizedBox(height: 10),
                _buildLiveModeOption(
                  ctx: ctx,
                  value: 'smart',
                  selected: currentMode == 'smart',
                  icon: Icons.auto_fix_high,
                  title: 'Smart (Inline Self-Corrections)',
                  subtitle: 'Removes disfluencies and applies verbal self-corrections inline during live speech.',
                ),
              ],
            ),
          ),
        );
      },
    );
  }

  Widget _buildLiveModeOption({
    required BuildContext ctx,
    required String value,
    required bool selected,
    required IconData icon,
    required String title,
    required String subtitle,
  }) {
    final theme = Theme.of(ctx);
    return Card(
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
        onTap: () {
          HapticFeedback.selectionClick();
          SettingsService.instance.liveTranscriptionMode = value;
          Navigator.pop(ctx);
          final messenger = ScaffoldMessenger.of(context);
          messenger.clearSnackBars();
          messenger.showSnackBar(
            SnackBar(
              persist: false,
              content: Text(
                value == 'smart'
                    ? 'Live mode: Smart (inline self-corrections enabled)'
                    : 'Live mode: Verbatim',
              ),
              duration: const Duration(seconds: 3),
            ),
          );
        },
        child: Padding(
          padding: const EdgeInsets.all(14.0),
          child: Row(
            children: [
              Icon(
                icon,
                color: selected ? theme.colorScheme.primary : theme.colorScheme.onSurfaceVariant,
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
                Icon(Icons.check_circle, color: theme.colorScheme.primary),
            ],
          ),
        ),
      ),
    );
  }

  void _openActiveLiveScreen() {
    Navigator.push(
      context,
      MaterialPageRoute(builder: (_) => const LiveScreen()),
    );
  }

  Widget _buildRecordingCta(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);
    return StreamBuilder<bool>(
      stream: SessionManager.instance.recordingStateStream,
      initialData: SessionManager.instance.isRecording,
      builder: (context, recSnapshot) {
        final isRecording = recSnapshot.data ?? false;
        if (isRecording) {
          return Card(
            color: lustrous.dangerContainer.withValues(alpha: 0.45),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(16),
              side: BorderSide(color: lustrous.danger.withValues(alpha: 0.7)),
            ),
            child: Padding(
              padding: const EdgeInsets.all(16.0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    mainAxisAlignment: MainAxisAlignment.spaceBetween,
                    children: [
                      Row(
                        children: [
                          Container(
                            width: 10,
                            height: 10,
                            decoration: BoxDecoration(
                              shape: BoxShape.circle,
                              color: lustrous.danger,
                            ),
                          ),
                          const SizedBox(width: 8),
                          Text(
                            'Recording in Progress',
                            style: theme.textTheme.titleMedium?.copyWith(
                              fontWeight: FontWeight.bold,
                              color: lustrous.onDangerContainer,
                            ),
                          ),
                        ],
                      ),
                      StreamBuilder<int>(
                        stream: SessionManager.instance.durationStream,
                        initialData: SessionManager.instance.elapsedSeconds,
                        builder: (context, durSnapshot) {
                          return Text(
                            _formatElapsed(durSnapshot.data ?? 0),
                            style: theme.textTheme.titleMedium?.copyWith(
                              fontWeight: FontWeight.bold,
                              color: theme.colorScheme.primary,
                            ),
                          );
                        },
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  SizedBox(
                    width: double.infinity,
                    height: 48,
                    child: FilledButton.icon(
                      style: FilledButton.styleFrom(
                        backgroundColor: Colors.red.shade600,
                        foregroundColor: Colors.white,
                        shape: RoundedRectangleBorder(
                          borderRadius: BorderRadius.circular(12),
                        ),
                      ),
                      onPressed: _openActiveLiveScreen,
                      icon: const Icon(Icons.graphic_eq),
                      label: const Text(
                        'Return to Live Recording',
                        style: TextStyle(fontSize: 15, fontWeight: FontWeight.bold),
                      ),
                    ),
                  ),
                ],
              ),
            ),
          );
        }

        return ValueListenableBuilder<String>(
          valueListenable: SettingsService.instance.liveModeNotifier,
          builder: (context, liveMode, _) {
            final modeLabel = liveMode == 'smart' ? 'Smart' : 'Verbatim';
            return Column(
              children: [
                SizedBox(
                  width: double.infinity,
                  height: 56,
                  child: FilledButton.icon(
                    style: FilledButton.styleFrom(
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(16),
                      ),
                    ),
                    onPressed: _handleStartRecording,
                    onLongPress: _showLiveModePicker,
                    icon: const Icon(Icons.mic, size: 22),
                    label: const Text(
                      'Start Conversation',
                      style: TextStyle(fontSize: 16, fontWeight: FontWeight.bold),
                    ),
                  ),
                ),
                const SizedBox(height: 6),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 8.0),
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Icon(
                        liveMode == 'smart' ? Icons.auto_fix_high : Icons.record_voice_over,
                        size: 13,
                        color: theme.colorScheme.onSurfaceVariant,
                      ),
                      const SizedBox(width: 5),
                      Flexible(
                        child: Text(
                          'Mode: $modeLabel • Hold to switch',
                          textAlign: TextAlign.center,
                          softWrap: true,
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: theme.colorScheme.onSurfaceVariant,
                            fontSize: 12,
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            );
          },
        );
      },
    );
  }

  Widget _buildPendingUploadsCard(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);
    return StreamBuilder<Set<String>>(
      stream: SessionManager.instance.diarizingSessionsStream,
      initialData: SessionManager.instance.activeDiarizingSessions,
      builder: (context, diarizingSnap) {
        final activeIds = diarizingSnap.data ?? const <String>{};
        return StreamBuilder<List<PendingAudioUpload>>(
          stream: SessionManager.instance.pendingUploadsStream,
          initialData: SessionManager.instance.pendingUploads,
          builder: (context, snapshot) {
            final pending = (snapshot.data ?? const [])
                .where((u) => !activeIds.contains(u.sessionId))
                .toList();
            if (pending.isEmpty) {
              return const SizedBox.shrink();
            }
            final lastErr = pending.first.lastError;
            return Padding(
              padding: const EdgeInsets.only(top: 16.0),
              child: Card(
                color: lustrous.warningContainer.withValues(alpha: 0.45),
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(14),
                  side: BorderSide(color: lustrous.warning.withValues(alpha: 0.5)),
                ),
                child: Padding(
                  padding: const EdgeInsets.all(14.0),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Icon(Icons.cloud_upload_outlined, color: lustrous.warning, size: 20),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(
                              '${pending.length} recording${pending.length == 1 ? '' : 's'} saved on device (upload pending)',
                              style: theme.textTheme.titleSmall?.copyWith(
                                color: lustrous.onWarningContainer,
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                          ),
                        ],
                      ),
                      if (lastErr != null && lastErr.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        Text(
                          lastErr,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.onSurfaceVariant),
                        ),
                      ],
                      const SizedBox(height: 10),
                      Align(
                        alignment: Alignment.centerRight,
                        child: FilledButton.tonalIcon(
                          onPressed: _retryingUploads ? null : _handleRetryPendingUploads,
                          icon: _retryingUploads
                              ? const SizedBox(
                                  width: 14,
                                  height: 14,
                                  child: CircularProgressIndicator(strokeWidth: 2),
                                )
                              : const Icon(Icons.refresh, size: 16),
                          label: Text(_retryingUploads ? 'Uploading...' : 'Retry Upload'),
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
    );
  }

  Widget _buildSessionCard(BuildContext context, Session session) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);
    final dateFormat = DateFormat('MMM dd, HH:mm');
    final isActivelyDiarizing = SessionManager.instance.isDiarizing(session.id);
    final hasPendingAudio = !isActivelyDiarizing && SessionManager.instance.hasPendingUpload(session.id);

    Color statusColor = theme.colorScheme.onSurfaceVariant;
    Color statusBg = theme.colorScheme.surfaceContainerHigh;
    if (session.status == SessionStatus.completed) {
      statusColor = lustrous.onPositiveContainer;
      statusBg = lustrous.positiveContainer;
    }
    if (session.status == SessionStatus.processing || hasPendingAudio) {
      statusColor = lustrous.onWarningContainer;
      statusBg = lustrous.warningContainer;
    }
    if (isActivelyDiarizing) {
      statusColor = theme.colorScheme.onPrimaryContainer;
      statusBg = theme.colorScheme.primaryContainer;
    }
    if (session.status == SessionStatus.failed) {
      statusColor = lustrous.onDangerContainer;
      statusBg = lustrous.dangerContainer;
    }

    final statusLabel = isActivelyDiarizing
        ? 'DIARIZING'
        : (hasPendingAudio ? 'UPLOAD PENDING' : session.status.name.toUpperCase());

    return Card(
      margin: const EdgeInsets.only(bottom: 10.0),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: BorderSide(color: theme.colorScheme.outlineVariant.withValues(alpha: 0.5)),
      ),
      child: InkWell(
        borderRadius: BorderRadius.circular(12),
        onTap: () {
          Navigator.push(
            context,
            MaterialPageRoute(
              builder: (_) => SessionDetailScreen(session: session),
            ),
          );
        },
        child: Padding(
          padding: const EdgeInsets.all(14.0),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Expanded(
                    child: Text(
                      session.title,
                      style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 15),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  if (session.isSmartMode) ...[
                    const SizedBox(width: 6),
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 3),
                      decoration: BoxDecoration(
                        color: lustrous.speakerColorFor(0).container,
                        borderRadius: BorderRadius.circular(999),
                      ),
                      child: Text(
                        'SMART',
                        style: TextStyle(
                          fontSize: 10,
                          fontWeight: FontWeight.bold,
                          color: lustrous.speakerColorFor(0).onContainer,
                        ),
                      ),
                    ),
                  ],
                  const SizedBox(width: 6),
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                    decoration: BoxDecoration(
                      color: statusBg,
                      borderRadius: BorderRadius.circular(999),
                    ),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        if (isActivelyDiarizing || session.status == SessionStatus.processing) ...[
                          SizedBox(
                            width: 10,
                            height: 10,
                            child: CircularProgressIndicator(
                              strokeWidth: 1.5,
                              color: statusColor,
                            ),
                          ),
                          const SizedBox(width: 5),
                        ],
                        Text(
                          statusLabel,
                          style: TextStyle(fontSize: 10, fontWeight: FontWeight.bold, color: statusColor),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
              if (session.summary.isNotEmpty) ...[
                const SizedBox(height: 6),
                Text(
                  session.summary,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: theme.colorScheme.onSurfaceVariant,
                    fontSize: 13,
                    height: 1.4,
                  ),
                ),
              ],
              const SizedBox(height: 8),
              Row(
                children: [
                  Text(
                    dateFormat.format(session.startedAt.toLocal()),
                    style: TextStyle(color: theme.colorScheme.onSurfaceVariant, fontSize: 12),
                  ),
                  if (session.durationSeconds > 0) ...[
                    const SizedBox(width: 12),
                    Text(
                      '⏱️ ${session.durationSeconds.toInt()}s',
                      style: TextStyle(color: theme.colorScheme.onSurfaceVariant, fontSize: 12),
                    ),
                  ],
                  if (session.segments.isNotEmpty) ...[
                    const SizedBox(width: 12),
                    Text(
                      '👥 ${session.segments.length} turns',
                      style: TextStyle(color: theme.colorScheme.onSurfaceVariant, fontSize: 12),
                    ),
                  ],
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ScanBottomSheetContent extends StatefulWidget {
  const _ScanBottomSheetContent();

  @override
  State<_ScanBottomSheetContent> createState() => _ScanBottomSheetContentState();
}

class _ScanBottomSheetContentState extends State<_ScanBottomSheetContent> {
  List<OmiDeviceInfo> _devices = [];
  StreamSubscription? _scanSub;
  bool _connecting = false;

  @override
  void initState() {
    super.initState();
    _startScan();
  }

  void _startScan() {
    _scanSub?.cancel();
    setState(() {
      _devices = [];
    });

    _scanSub = BleService.instance.scanDevicesStream().listen((results) {
      if (!mounted) return;
      setState(() {
        _devices = results;
      });
    });
  }

  @override
  void dispose() {
    _scanSub?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return StreamBuilder<bool>(
      stream: BleService.instance.scanningStream,
      initialData: BleService.instance.isScanning,
      builder: (context, snapshot) {
        final isScanning = snapshot.data ?? false;

        return Container(
          padding: const EdgeInsets.all(20.0),
          constraints: BoxConstraints(
            maxHeight: MediaQuery.of(context).size.height * 0.65,
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  const Text(
                    'Discover Omi Devices',
                    style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
                  ),
                  if (isScanning || _connecting)
                    const SizedBox(
                      width: 18,
                      height: 18,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    ),
                ],
              ),
              const SizedBox(height: 8),
              Text(
                isScanning
                    ? 'Scanning for nearby BLE devices...'
                    : (_devices.isEmpty ? 'No devices found.' : 'Select your Omi device to connect.'),
                style: const TextStyle(color: Colors.grey, fontSize: 13),
              ),
              const SizedBox(height: 16),
              Expanded(
                child: _devices.isEmpty
                    ? Center(
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(
                              Icons.bluetooth_searching,
                              size: 40,
                              color: theme.colorScheme.onSurfaceVariant.withValues(alpha: 0.4),
                            ),
                            const SizedBox(height: 12),
                            Text(
                              isScanning
                                  ? 'Listening for Bluetooth signals...'
                                  : 'No devices found. Ensure device is blinking red.',
                              style: const TextStyle(color: Colors.grey),
                              textAlign: TextAlign.center,
                            ),
                          ],
                        ),
                      )
                    : ListView.separated(
                        itemCount: _devices.length,
                        separatorBuilder: (_, __) => const Divider(height: 1),
                        itemBuilder: (context, idx) {
                          final dev = _devices[idx];
                          final isOmi = dev.name.toLowerCase().contains('omi') ||
                              dev.name.toLowerCase().contains('friend') ||
                              dev.name.toLowerCase().contains('devkit');

                          return ListTile(
                            leading: CircleAvatar(
                              backgroundColor: isOmi
                                  ? theme.colorScheme.primaryContainer
                                  : theme.colorScheme.surfaceContainerHighest,
                              child: Icon(
                                Icons.bluetooth,
                                color: isOmi ? theme.colorScheme.primary : Colors.grey,
                              ),
                            ),
                            title: Text(
                              dev.name,
                              style: TextStyle(
                                fontWeight: isOmi ? FontWeight.bold : FontWeight.w500,
                              ),
                            ),
                            subtitle: Text('RSSI: ${dev.rssi} dBm'),
                            trailing: ElevatedButton(
                              onPressed: _connecting
                                  ? null
                                  : () async {
                                      setState(() => _connecting = true);
                                      final messenger = ScaffoldMessenger.of(context);
                                      final navigator = Navigator.of(context);
                                      final success = await BleService.instance.connect(dev);
                                      if (mounted) {
                                        navigator.pop();
                                        messenger.showSnackBar(
                                          SnackBar(
                                            content: Text(success
                                                ? 'Connected to ${dev.name}'
                                                : 'Failed to connect to ${dev.name}'),
                                          ),
                                        );
                                      }
                                    },
                              child: const Text('Connect'),
                            ),
                          );
                        },
                      ),
              ),
              if (!isScanning && !_connecting)
                Padding(
                  padding: const EdgeInsets.only(top: 8.0),
                  child: SizedBox(
                    width: double.infinity,
                    child: OutlinedButton.icon(
                      onPressed: _startScan,
                      icon: const Icon(Icons.refresh),
                      label: const Text('Scan Again'),
                    ),
                  ),
                ),
            ],
          ),
        );
      },
    );
  }
}
