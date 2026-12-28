import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'package:firebase_core/firebase_core.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_foreground_task/flutter_foreground_task.dart';
import 'package:http/http.dart' as http;

import '../models/device.dart';
import '../services/app_http_client.dart';
import '../services/audio_decoder.dart';
import '../services/auth_service.dart';
import '../services/backend_url_validator.dart';
import '../services/ble_service.dart';
import '../services/diagnostic_log_service.dart';
import '../services/session_manager.dart';
import '../services/settings_service.dart';
import '../theme/lustrous_theme.dart';
import 'login_screen.dart';
import 'widgets/accessible_status_banner.dart';
import 'widgets/semantic_section_heading.dart';

class SettingsScreen extends StatefulWidget {
  static const String appVersion = String.fromEnvironment('APP_VERSION', defaultValue: '0.6.1+23');
  final Future<http.Response> Function(Uri uri)? httpGet;
  final Future<void> Function(FirebaseOptions options)? initializeFirebase;

  const SettingsScreen({
    super.key,
    this.httpGet,
    this.initializeFirebase,
  });

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  static const MethodChannel _deviceStateChannel =
      MethodChannel('com.ghchinoy.omi_pixel/device_state');

  final _cloudRunUrlController = TextEditingController();
  String _selectedLanguage = 'en';
  String _selectedLiveMode = 'verbatim';
  String _selectedSummaryModel = SettingsService.defaultSummaryModel;
  String _selectedThemeMode = 'system';
  bool _generateSummary = true;
  bool _hardwareButtonEnabled = true;
  bool _testingConnection = false;
  bool _savingSettings = false;
  String? _urlValidationError;
  String? _connectionStatusMessage;
  bool _connectionSuccess = false;
  String? _backendVersion;
  bool? _ignoringBatteryOptimizations;
  StreamSubscription<OmiDeviceInfo?>? _deviceSub;
  StreamSubscription<void>? _logSub;

  @override
  void initState() {
    super.initState();
    final s = SettingsService.instance;
    _cloudRunUrlController.text = s.cloudRunUrl;
    _selectedLanguage = s.preferredLanguage;
    _selectedLiveMode = s.liveTranscriptionMode;
    _selectedSummaryModel = s.summaryModel;
    _selectedThemeMode = s.themeModePreference;
    _generateSummary = s.generateSummary;
    _hardwareButtonEnabled = s.hardwareButtonEnabled;
    _deviceSub = BleService.instance.deviceStream.listen((_) {
      if (mounted) setState(() {});
    });
    _logSub = DiagnosticLogService.instance.onChanged.listen((_) {
      if (mounted) setState(() {});
    });
    if (s.cloudRunUrl.isNotEmpty) {
      _fetchBackendVersion(s.cloudRunUrl);
    } else if (s.hasInvalidStoredCloudRunUrl) {
      _urlValidationError =
          'Your saved backend URL used insecure http:// and was disabled. Enter an https:// URL to reconnect.';
      _connectionSuccess = false;
    }
    _checkBatteryOptimizationStatus();
  }

  Future<void> _checkBatteryOptimizationStatus() async {
    if (!Platform.isAndroid) return;
    try {
      final ignoring = await FlutterForegroundTask.isIgnoringBatteryOptimizations;
      if (mounted) {
        setState(() => _ignoringBatteryOptimizations = ignoring);
      }
    } catch (_) {}
  }

  Future<void> _requestBatteryOptimizationExemption() async {
    try {
      await FlutterForegroundTask.requestIgnoreBatteryOptimization();
      await _checkBatteryOptimizationStatus();
    } catch (_) {}
  }

  Future<void> _fetchBackendVersion(String baseUrl) async {
    try {
      final validation = BackendUrlValidator.validate(baseUrl);
      if (!validation.isValid || validation.normalizedUrl == null) return;
      final getter = widget.httpGet ??
          (u) => AppHttpClient.instance.get(u).timeout(const Duration(seconds: 5));
      final resp = await getter(
        BackendUrlValidator.buildEndpointUri(validation.normalizedUrl!, '/api/health'),
      );
      if (resp.statusCode == 200 && mounted) {
        final data = jsonDecode(resp.body) as Map<String, dynamic>;
        final ver = data['version'] as String?;
        if (ver != null && ver.isNotEmpty) {
          setState(() {
            _backendVersion = ver;
          });
        }
      }
    } catch (_) {}
  }

  @override
  void dispose() {
    _deviceSub?.cancel();
    _logSub?.cancel();
    _cloudRunUrlController.dispose();
    super.dispose();
  }

  String _buildDiagnosticReport() {
    final dev = BleService.instance.currentDevice;
    final batteryOpt = _ignoringBatteryOptimizations == null
        ? 'unknown'
        : (_ignoringBatteryOptimizations! ? 'unrestricted' : 'restricted');
    return DiagnosticLogService.instance.exportText(
      metadata: {
        'App Version': SettingsScreen.appVersion,
        if (_backendVersion != null) 'Backend Version': _backendVersion!,
        'Platform': '${Platform.operatingSystem} (${Platform.operatingSystemVersion})',
        'Battery Optimization': batteryOpt,
        'BLE Device': dev != null
            ? '${dev.name} (${dev.id}) connected=${dev.isConnected} codec=${dev.codec.name} '
              'battery=${dev.batteryLevel}% mtu=${BleService.instance.negotiatedMtu} '
              'model=${dev.modelNumber ?? '-'} fw=${dev.firmwareRevision ?? '-'} '
              'hw=${dev.hardwareRevision ?? '-'}'
            : 'none',
        'Opus Loaded': '${AudioDecoder.instance.isOpusLoaded} (errs=${AudioDecoder.instance.decodeErrors})',
        'Recording Active': '${SessionManager.instance.isRecording} (elapsed=${SessionManager.instance.elapsedSeconds}s)',
      },
    );
  }

  Future<void> _copyDiagnosticLogs() async {
    await DiagnosticLogService.instance.flush();
    final report = _buildDiagnosticReport();
    await Clipboard.setData(ClipboardData(text: report));
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text('Copied ${DiagnosticLogService.instance.entryCount} diagnostic log entries to clipboard'),
        duration: const Duration(seconds: 3),
      ),
    );
  }

  Future<void> _shareDiagnosticLogs() async {
    await DiagnosticLogService.instance.flush();
    final report = _buildDiagnosticReport();
    if (Platform.isAndroid) {
      try {
        await _deviceStateChannel.invokeMethod<bool>('shareText', {
          'subject': 'Omi-Pixel Diagnostic Logs (v${SettingsScreen.appVersion})',
          'text': report,
        });
        return;
      } catch (_) {
        // Fall through to clipboard copy
      }
    }
    await Clipboard.setData(ClipboardData(text: report));
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(
        content: Text('Share unavailable — copied diagnostic logs to clipboard instead'),
        duration: Duration(seconds: 3),
      ),
    );
  }

  Future<void> _openLogViewer() async {
    await Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => _DiagnosticLogViewerScreen(
          buildReport: _buildDiagnosticReport,
          onCopy: _copyDiagnosticLogs,
          onShare: _shareDiagnosticLogs,
        ),
      ),
    );
    if (mounted) setState(() {});
  }

  String _formatBootstrapStatus(
    BackendBootstrapResult result, {
    bool isReadOnlyProbe = false,
    String? probedUrl,
  }) {
    final verSuffix = result.backendVersion != null ? ' (v${result.backendVersion})' : '';
    if (!result.reachable) {
      return result.errorMessage ?? 'Connection failed';
    }
    final needsSaveHint = isReadOnlyProbe &&
        (probedUrl != SettingsService.instance.cloudRunUrl ||
            result.authMode != AuthService.instance.authMode ||
            (result.projectId != null &&
                result.projectId != AuthService.instance.activeProjectId));
    final saveHint = needsSaveHint ? ' • Tap Save Settings to apply' : '';
    switch (result.authMode) {
      case BackendAuthMode.localNoAuth:
        return isReadOnlyProbe
            ? 'Backend reachable$verSuffix • Local No-Auth Mode detected$saveHint'
            : 'Backend reachable$verSuffix • Local No-Auth Mode (sign-in skipped)';
      case BackendAuthMode.firebaseConfigured:
        final project = result.projectId != null ? ' (${result.projectId})' : '';
        final switchedPrefix = result.switchedBackend ? 'Switched backend • ' : '';
        return isReadOnlyProbe
            ? 'Cloud Run reachable$verSuffix • Firebase detected$project$saveHint'
            : '${switchedPrefix}Cloud Run reachable$verSuffix • Firebase configured$project';
      case BackendAuthMode.configurationError:
        return result.errorMessage ?? 'Backend reachable$verSuffix, but Firebase config failed';
      case BackendAuthMode.unconfigured:
        return 'Backend reachable$verSuffix';
    }
  }

  Future<void> _saveSettings({bool popOnComplete = false}) async {
    if (_savingSettings) return;

    final rawUrl = _cloudRunUrlController.text.trim();
    String urlStr = '';
    if (rawUrl.isNotEmpty) {
      final validation = BackendUrlValidator.validate(rawUrl);
      if (!validation.isValid || validation.normalizedUrl == null) {
        final errMsg = validation.errorMessage ?? 'Enter a valid https:// backend URL.';
        setState(() {
          _urlValidationError = errMsg;
          _connectionStatusMessage = null;
          _connectionSuccess = false;
        });
        final theme = Theme.of(context);
        final lustrous = LustrousColors.of(context);
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(
              errMsg,
              style: TextStyle(color: theme.colorScheme.onError),
            ),
            backgroundColor: lustrous.danger,
          ),
        );
        return;
      }
      urlStr = validation.normalizedUrl!;
    }

    setState(() {
      _savingSettings = true;
      _urlValidationError = null;
    });

    final s = SettingsService.instance;
    s.cloudRunUrl = urlStr;
    s.preferredLanguage = _selectedLanguage;
    s.liveTranscriptionMode = _selectedLiveMode;
    s.summaryModel = _selectedSummaryModel;
    s.themeModePreference = _selectedThemeMode;
    s.generateSummary = _generateSummary;
    s.hardwareButtonEnabled = _hardwareButtonEnabled;
    if (urlStr.isNotEmpty) {
      s.onboardingSkipped = true;
    }

    String snackMessage = 'Settings saved successfully';
    bool snackPositive = true;

    try {
      if (urlStr.isEmpty) {
        await AuthService.instance.clearRuntimeConfig();
      } else {
        final result = await AuthService.instance.bootstrapFromBackend(
          urlStr,
          httpGet: widget.httpGet,
          initializeFirebase: widget.initializeFirebase,
        );
        if (mounted) {
          setState(() {
            _backendVersion = result.backendVersion ?? _backendVersion;
            _connectionStatusMessage = _formatBootstrapStatus(result);
            _connectionSuccess = result.isReady;
          });
        }
        if (result.isReady) {
          SessionManager.instance.refreshSessions();
          snackMessage = result.authMode == BackendAuthMode.localNoAuth
              ? 'Settings saved • Local No-Auth Mode active'
              : 'Settings saved • Firebase configured';
        } else {
          snackPositive = false;
          snackMessage = result.reachable
              ? 'Settings saved • ${result.errorMessage ?? "Auth config incomplete"}'
              : 'Settings saved (backend unreachable — offline mode)';
        }
      }
    } finally {
      if (mounted) {
        setState(() => _savingSettings = false);
      }
    }

    if (!mounted) return;
    final lustrous = LustrousColors.of(context);
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(snackMessage),
        backgroundColor: snackPositive ? lustrous.positive : lustrous.warning,
      ),
    );
    if (popOnComplete && Navigator.canPop(context)) {
      Navigator.pop(context);
    }
  }

  Future<void> _testCloudRun() async {
    final urlStr = _cloudRunUrlController.text.trim();
    if (urlStr.isEmpty) {
      setState(() {
        _urlValidationError = 'Please enter a Cloud Run URL';
        _connectionStatusMessage = null;
        _connectionSuccess = false;
      });
      return;
    }

    final validation = BackendUrlValidator.validate(urlStr);
    if (!validation.isValid || validation.normalizedUrl == null) {
      setState(() {
        _urlValidationError =
            validation.errorMessage ?? 'Enter a valid https:// backend URL.';
        _connectionStatusMessage = null;
        _connectionSuccess = false;
      });
      return;
    }
    final normalizedUrl = validation.normalizedUrl!;

    setState(() {
      _testingConnection = true;
      _urlValidationError = null;
      _connectionStatusMessage = null;
    });

    try {
      final result = await AuthService.instance.probeBackend(
        normalizedUrl,
        httpGet: widget.httpGet,
      );
      if (!mounted) return;
      setState(() {
        if (normalizedUrl == SettingsService.instance.cloudRunUrl &&
            result.backendVersion != null) {
          _backendVersion = result.backendVersion;
        }
        _connectionStatusMessage = _formatBootstrapStatus(
          result,
          isReadOnlyProbe: true,
          probedUrl: normalizedUrl,
        );
        _connectionSuccess = result.isReady;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _connectionStatusMessage = 'Connection failed: $e';
        _connectionSuccess = false;
      });
    } finally {
      if (mounted) {
        setState(() {
          _testingConnection = false;
        });
      }
    }
  }

  Widget _buildAuthenticationCard(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);

    return ValueListenableBuilder<BackendAuthMode>(
      valueListenable: AuthService.instance.authModeNotifier,
      builder: (context, authMode, _) {
        if (authMode == BackendAuthMode.localNoAuth) {
          return Card(
            color: lustrous.positiveContainer.withValues(alpha: 0.4),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(14),
              side: BorderSide(color: lustrous.positive.withValues(alpha: 0.45)),
            ),
            child: ListTile(
              leading: Icon(
                Icons.lock_open_rounded,
                color: lustrous.positive,
                size: 32,
              ),
              title: const Text(
                'Local No-Auth Mode',
                style: TextStyle(fontWeight: FontWeight.bold),
              ),
              subtitle: const Text(
                'Backend has AUTH_DISABLED=true. Google Sign-In is not required.',
              ),
            ),
          );
        }

        if (authMode == BackendAuthMode.firebaseConfigured &&
            AuthService.instance.isAvailable) {
          final signedIn = AuthService.instance.isSignedIn;
          return Card(
            child: ListTile(
              leading: Icon(
                signedIn ? Icons.account_circle : Icons.no_accounts,
                color: signedIn
                    ? lustrous.positive
                    : theme.colorScheme.onSurfaceVariant,
                size: 36,
              ),
              title: Text(
                AuthService.instance.currentUser?.displayName ??
                    (signedIn ? 'Signed In' : 'Not signed in'),
                style: const TextStyle(fontWeight: FontWeight.bold),
              ),
              subtitle: Text(
                AuthService.instance.currentUser?.email ??
                    'Sign in to access authorized Cloud Run endpoints',
              ),
              trailing: signedIn
                  ? OutlinedButton(
                      onPressed: () async {
                        await AuthService.instance.signOut();
                        await SessionManager.instance.clearCachedSessions();
                        if (mounted) setState(() {});
                      },
                      child: const Text('Sign Out'),
                    )
                  : FilledButton(
                      onPressed: () async {
                        await Navigator.push(
                          context,
                          MaterialPageRoute(builder: (_) => const LoginScreen()),
                        );
                        if (mounted) setState(() {});
                      },
                      child: const Text('Sign In'),
                    ),
            ),
          );
        }

        final isError = authMode == BackendAuthMode.configurationError;
        return Card(
          color: isError ? lustrous.dangerContainer.withValues(alpha: 0.35) : null,
          child: ListTile(
            leading: Icon(
              isError ? Icons.error_outline : Icons.cloud_off_outlined,
              color: isError ? lustrous.danger : theme.colorScheme.onSurfaceVariant,
              size: 32,
            ),
            title: Text(
              isError ? 'Auth Configuration Error' : 'Firebase Not Configured',
              style: const TextStyle(fontWeight: FontWeight.bold),
            ),
            subtitle: Text(
              isError
                  ? (AuthService.instance.lastConfigError ??
                      'Could not load Firebase config from backend. Verify your URL above and tap Save Settings.')
                  : 'Enter your Cloud Run backend URL above and tap Save Settings to configure Firebase automatically.',
            ),
            trailing: const FilledButton(
              onPressed: null,
              child: Text('Sign In'),
            ),
          ),
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Settings'),
        actions: [
          IconButton(
            tooltip: _savingSettings ? 'Saving settings' : 'Save settings',
            icon: _savingSettings
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.check),
            onPressed: _savingSettings ? null : () => _saveSettings(popOnComplete: true),
          ),
        ],
      ),
      body: ListView(
        padding: const EdgeInsets.all(16.0),
        children: [
          SemanticSectionHeading.titleMedium(
            'Cloud Run Backend Service',
            color: theme.colorScheme.primary,
          ),
          const SizedBox(height: 8),
          TextField(
            controller: _cloudRunUrlController,
            keyboardType: TextInputType.url,
            autocorrect: false,
            onChanged: (_) {
              if (_urlValidationError != null) {
                setState(() => _urlValidationError = null);
              }
            },
            decoration: InputDecoration(
              labelText: 'Cloud Run Service URL',
              hintText: 'https://omi-pixel-service-xyz.a.run.app',
              border: const OutlineInputBorder(),
              prefixIcon: const Icon(Icons.cloud),
              helperText: 'Provides Gemini Live streaming, batch diarization & auth config',
              helperMaxLines: 2,
              errorText: _urlValidationError,
              errorMaxLines: 3,
            ),
          ),
          const SizedBox(height: 12),
          Row(
            children: [
              ElevatedButton.icon(
                onPressed: (_testingConnection || _savingSettings) ? null : _testCloudRun,
                icon: _testingConnection
                    ? const SizedBox(width: 16, height: 16, child: CircularProgressIndicator(strokeWidth: 2))
                    : const Icon(Icons.network_check),
                label: const Text('Test Connection'),
              ),
            ],
          ),
          if (_connectionStatusMessage != null) ...[
            const SizedBox(height: 8),
            AccessibleStatusBanner(
              tone: _connectionSuccess
                  ? AccessibleStatusTone.positive
                  : AccessibleStatusTone.danger,
              message: _connectionStatusMessage!,
            ),
          ],
          const SizedBox(height: 24),
          const Divider(),
          const SizedBox(height: 12),
          SemanticSectionHeading.titleMedium(
            'Google Account & Authentication',
            color: theme.colorScheme.primary,
          ),
          const SizedBox(height: 8),
          _buildAuthenticationCard(context),
          const SizedBox(height: 24),
          const Divider(),
          const SizedBox(height: 12),
          SemanticSectionHeading.titleMedium(
            'Google Gemini Models (Vertex AI)',
            color: theme.colorScheme.primary,
          ),
          const SizedBox(height: 8),
          const ListTile(
            leading: Icon(Icons.stream),
            title: Text('Live Streaming Model'),
            subtitle: Text('gemini-transcribe-live-1 (US)'),
            dense: true,
          ),
          const ListTile(
            leading: Icon(Icons.people),
            title: Text('Batch Diarization Model'),
            subtitle: Text('gemini-transcribe-1 (US)'),
            dense: true,
          ),
          const ListTile(
            leading: Icon(Icons.title),
            title: Text('Title Generation Model'),
            subtitle: Text('gemini-helium (Global)'),
            dense: true,
          ),
          const SizedBox(height: 12),
          DropdownButtonFormField<String>(
            isExpanded: true,
            initialValue: _selectedSummaryModel,
            decoration: const InputDecoration(
              labelText: 'Summary Generation Model',
              helperText: 'Used on Vertex AI (Global) when AI Summary is enabled',
              border: OutlineInputBorder(),
              prefixIcon: Icon(Icons.summarize),
            ),
            items: const [
              DropdownMenuItem(
                value: SettingsService.serverDefaultSummaryModel,
                child: Text('Server Default (Recommended)'),
              ),
              DropdownMenuItem(
                value: 'gemini-helium',
                child: Text('Gemini Helium'),
              ),
              DropdownMenuItem(
                value: 'gemini-4-hydrogen',
                child: Text('Gemini 4 Hydrogen'),
              ),
              DropdownMenuItem(
                value: 'gemini-3.8-flash',
                child: Text('Gemini 3.8 Flash'),
              ),
            ],
            onChanged: (val) {
              if (val != null) setState(() => _selectedSummaryModel = val);
            },
          ),
          const SizedBox(height: 8),
          SwitchListTile(
            title: const Text('Generate AI Summary'),
            subtitle: Text(
              SettingsService.isServerDefaultModelValue(_selectedSummaryModel)
                  ? 'Uses server-configured SUMMARY_MODEL after batch diarization completes'
                  : 'Uses $_selectedSummaryModel after batch diarization completes',
            ),
            value: _generateSummary,
            onChanged: (val) => setState(() => _generateSummary = val),
            secondary: const Icon(Icons.auto_awesome),
          ),
          const SizedBox(height: 24),
          const Divider(),
          const SizedBox(height: 12),
          SemanticSectionHeading.titleMedium(
            'Appearance & Preferences',
            color: theme.colorScheme.primary,
          ),
          const SizedBox(height: 12),
          SegmentedButton<String>(
            segments: const [
              ButtonSegment(value: 'light', label: Text('Light'), icon: Icon(Icons.light_mode)),
              ButtonSegment(value: 'system', label: Text('Auto'), icon: Icon(Icons.contrast)),
              ButtonSegment(value: 'dark', label: Text('Dark'), icon: Icon(Icons.dark_mode)),
            ],
            selected: {_selectedThemeMode},
            onSelectionChanged: (selection) {
              if (selection.isEmpty) return;
              final mode = selection.first;
              setState(() => _selectedThemeMode = mode);
              SettingsService.instance.themeModePreference = mode;
            },
          ),
          const SizedBox(height: 16),
          DropdownButtonFormField<String>(
            isExpanded: true,
            initialValue: _selectedLiveMode,
            decoration: const InputDecoration(
              labelText: 'Live Transcription Mode',
              helperText: 'Smart mode removes disfluencies and applies inline verbal self-corrections (or long-press Start Conversation)',
              border: OutlineInputBorder(),
              prefixIcon: Icon(Icons.tune),
            ),
            items: const [
              DropdownMenuItem(
                value: 'verbatim',
                child: Text('Verbatim (Exact audio transcription)'),
              ),
              DropdownMenuItem(
                value: 'smart',
                child: Text('Smart (Inline self-corrections & cleaned disfluencies)'),
              ),
            ],
            onChanged: (val) {
              if (val != null) setState(() => _selectedLiveMode = val);
            },
          ),
          const SizedBox(height: 16),
          DropdownButtonFormField<String>(
            isExpanded: true,
            initialValue: _selectedLanguage,
            decoration: const InputDecoration(
              labelText: 'Spoken Language',
              border: OutlineInputBorder(),
              prefixIcon: Icon(Icons.language),
            ),
            items: const [
              DropdownMenuItem(value: 'en', child: Text('English (en)')),
              DropdownMenuItem(value: 'es', child: Text('Spanish (es)')),
              DropdownMenuItem(value: 'fr', child: Text('French (fr)')),
              DropdownMenuItem(value: 'de', child: Text('German (de)')),
              DropdownMenuItem(value: 'ja', child: Text('Japanese (ja)')),
              DropdownMenuItem(value: 'zh', child: Text('Chinese (zh)')),
              DropdownMenuItem(value: 'multi', child: Text('Auto-detect (multi)')),
            ],
            onChanged: (val) {
              if (val != null) setState(() => _selectedLanguage = val);
            },
          ),
          const SizedBox(height: 32),
          if (Platform.isAndroid && _ignoringBatteryOptimizations != null) ...[
            SemanticSectionHeading.titleMedium(
              'Background Recording Reliability',
              color: theme.colorScheme.primary,
            ),
            const SizedBox(height: 8),
            Card(
              color: _ignoringBatteryOptimizations!
                  ? lustrous.positiveContainer.withValues(alpha: 0.45)
                  : lustrous.warningContainer.withValues(alpha: 0.45),
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(12),
                side: BorderSide(
                  color: _ignoringBatteryOptimizations!
                      ? lustrous.positive.withValues(alpha: 0.45)
                      : lustrous.warning.withValues(alpha: 0.5),
                ),
              ),
              child: ListTile(
                leading: Icon(
                  _ignoringBatteryOptimizations! ? Icons.battery_saver : Icons.battery_alert,
                  color: _ignoringBatteryOptimizations! ? lustrous.positive : lustrous.warning,
                ),
                title: Text(
                  _ignoringBatteryOptimizations!
                      ? 'Unrestricted Background Battery'
                      : 'Battery Optimization Restricted',
                  style: const TextStyle(fontWeight: FontWeight.bold),
                ),
                subtitle: Text(
                  _ignoringBatteryOptimizations!
                      ? 'Android will not throttle Omi-Pixel during long background recordings.'
                      : 'Pixel may pause long recordings while locked. Allow unrestricted battery usage for reliable capture.',
                ),
                trailing: _ignoringBatteryOptimizations!
                    ? null
                    : TextButton(
                        onPressed: _requestBatteryOptimizationExemption,
                        child: const Text('Allow'),
                      ),
              ),
            ),
            const SizedBox(height: 24),
          ],
          SemanticSectionHeading.titleMedium(
            'Omi Hardware Button Control',
            color: theme.colorScheme.primary,
          ),
          const SizedBox(height: 8),
          Card(
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 6.0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SwitchListTile(
                    title: const Text('Start & Finish via Omi Button'),
                    subtitle: const Text(
                      'Single tap: start recording (1 buzz) • Double tap: finish & diarize (2 buzzes)',
                    ),
                    value: _hardwareButtonEnabled,
                    onChanged: (val) {
                      setState(() => _hardwareButtonEnabled = val);
                      SettingsService.instance.hardwareButtonEnabled = val;
                    },
                    secondary: const Icon(Icons.radio_button_checked),
                  ),
                  Padding(
                    padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
                    child: Container(
                      padding: const EdgeInsets.all(10),
                      decoration: BoxDecoration(
                        color: theme.colorScheme.surfaceContainer,
                        borderRadius: BorderRadius.circular(10),
                        border: Border.all(color: theme.colorScheme.outlineVariant),
                      ),
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Icon(Icons.info_outline, size: 16, color: theme.colorScheme.onSurfaceVariant),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(
                              'Android disclosure: Starting a new recording with the Omi button requires your Pixel to be unlocked and Omi-Pixel allowed to run in the background (Unrestricted battery). Double-tap to finish works even while locked.',
                              style: theme.textTheme.bodySmall?.copyWith(
                                color: theme.colorScheme.onSurfaceVariant,
                                height: 1.4,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                  if (BleService.instance.currentDevice?.isConnected == true)
                    Padding(
                      padding: const EdgeInsets.fromLTRB(16, 0, 16, 10),
                      child: Row(
                        mainAxisAlignment: MainAxisAlignment.spaceBetween,
                        children: [
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  'Connected: Button ${BleService.instance.hasButtonCharacteristic ? "Ready" : "Unavailable"}'
                                  ' • Haptic ${BleService.instance.hasHapticCharacteristic ? "Ready" : "Unavailable"}',
                                  style: theme.textTheme.bodySmall?.copyWith(
                                    color: theme.colorScheme.onSurfaceVariant,
                                  ),
                                ),
                                if (BleService.instance.currentDevice?.hardwareSummary != null) ...[
                                  const SizedBox(height: 2),
                                  Text(
                                    BleService.instance.currentDevice!.hardwareSummary!,
                                    style: theme.textTheme.bodySmall?.copyWith(
                                      color: theme.colorScheme.onSurfaceVariant,
                                    ),
                                  ),
                                ],
                              ],
                            ),
                          ),
                          if (BleService.instance.hasHapticCharacteristic)
                            FilledButton.tonalIcon(
                              onPressed: () async {
                                final ok = await BleService.instance.playHaptic(level: 2);
                                if (!context.mounted) return;
                                ScaffoldMessenger.of(context).showSnackBar(
                                  SnackBar(
                                    content: Text(ok ? 'Haptic pulse sent (50ms)' : 'Haptic write failed'),
                                    duration: const Duration(seconds: 2),
                                  ),
                                );
                              },
                              icon: const Icon(Icons.vibration, size: 16),
                              label: const Text('Test Haptic'),
                            ),
                        ],
                      ),
                    ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 24),
          FilledButton.icon(
            onPressed: _savingSettings ? null : () => _saveSettings(popOnComplete: true),
            icon: _savingSettings
                ? const SizedBox(
                    width: 16,
                    height: 16,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.save),
            label: Text(_savingSettings ? 'Saving & Verifying...' : 'Save Settings'),
          ),
          const SizedBox(height: 24),
          const Divider(),
          const SizedBox(height: 12),
          SemanticSectionHeading.titleMedium(
            'Diagnostics & Logs',
            color: theme.colorScheme.primary,
          ),
          const SizedBox(height: 8),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(14.0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Icon(Icons.bug_report_outlined, color: theme.colorScheme.primary),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            const Text(
                              'On-Device Diagnostic Logs',
                              style: TextStyle(fontWeight: FontWeight.bold),
                            ),
                            Text(
                              '${DiagnosticLogService.instance.entryCount} buffered entries • BLE, Opus, lifecycle & stall telemetry',
                              style: theme.textTheme.bodySmall?.copyWith(
                                color: theme.colorScheme.onSurfaceVariant,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  Wrap(
                    spacing: 8,
                    runSpacing: 8,
                    children: [
                      FilledButton.tonalIcon(
                        onPressed: _openLogViewer,
                        icon: const Icon(Icons.article_outlined, size: 18),
                        label: const Text('View Logs'),
                      ),
                      OutlinedButton.icon(
                        onPressed: _copyDiagnosticLogs,
                        icon: const Icon(Icons.copy, size: 16),
                        label: const Text('Copy'),
                      ),
                      OutlinedButton.icon(
                        onPressed: _shareDiagnosticLogs,
                        icon: const Icon(Icons.share, size: 16),
                        label: const Text('Share'),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),
          const Divider(),
          const SizedBox(height: 8),
          ListTile(
            leading: const Icon(Icons.info_outline),
            title: const Text('Omi Pixel Version'),
            subtitle: Text(
              _backendVersion != null
                  ? 'App v${SettingsScreen.appVersion} • Backend v$_backendVersion'
                  : 'App v${SettingsScreen.appVersion}',
            ),
            dense: true,
          ),
        ],
      ),
    );
  }
}

class _DiagnosticLogViewerScreen extends StatefulWidget {
  final String Function() buildReport;
  final Future<void> Function() onCopy;
  final Future<void> Function() onShare;

  const _DiagnosticLogViewerScreen({
    required this.buildReport,
    required this.onCopy,
    required this.onShare,
  });

  @override
  State<_DiagnosticLogViewerScreen> createState() => _DiagnosticLogViewerScreenState();
}

class _DiagnosticLogViewerScreenState extends State<_DiagnosticLogViewerScreen> {
  final ScrollController _scrollController = ScrollController();
  StreamSubscription<void>? _sub;

  @override
  void initState() {
    super.initState();
    _sub = DiagnosticLogService.instance.onChanged.listen((_) {
      if (mounted) setState(() {});
    });
    WidgetsBinding.instance.addPostFrameCallback((_) => _scrollToBottom());
  }

  void _scrollToBottom() {
    if (_scrollController.hasClients) {
      _scrollController.jumpTo(_scrollController.position.maxScrollExtent);
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    _scrollController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final report = widget.buildReport();

    return Scaffold(
      appBar: AppBar(
        title: Text('Diagnostic Logs (${DiagnosticLogService.instance.entryCount})'),
        actions: [
          IconButton(
            tooltip: 'Copy logs',
            icon: const Icon(Icons.copy),
            onPressed: () => widget.onCopy(),
          ),
          IconButton(
            tooltip: 'Share logs',
            icon: const Icon(Icons.share),
            onPressed: () => widget.onShare(),
          ),
          IconButton(
            tooltip: 'Clear logs',
            icon: const Icon(Icons.delete_outline),
            onPressed: () async {
              await DiagnosticLogService.instance.clear();
              if (mounted) setState(() {});
            },
          ),
        ],
      ),
      body: SafeArea(
        child: Scrollbar(
          controller: _scrollController,
          child: SingleChildScrollView(
            controller: _scrollController,
            padding: const EdgeInsets.all(14),
            child: SelectableText(
              report,
              style: theme.textTheme.bodySmall?.copyWith(
                fontFamily: 'monospace',
                fontSize: 11.5,
                height: 1.4,
              ),
            ),
          ),
        ),
      ),
    );
  }
}
