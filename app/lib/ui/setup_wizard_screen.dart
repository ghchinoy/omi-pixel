import 'package:firebase_auth/firebase_auth.dart';
import 'package:firebase_core/firebase_core.dart';
import 'package:http/http.dart' as http;
import 'package:material_ui/material_ui.dart';

import '../services/auth_service.dart';
import '../services/session_manager.dart';
import '../services/settings_service.dart';
import '../theme/lustrous_theme.dart';
import 'home_screen.dart';

/// Guided two-step first-launch setup wizard.
///
/// Step 1: Enter backend URL (Cloud Run or local `make run-local-noauth`),
/// verify `/api/health`, and automatically bootstrap `GET /api/client-config`.
/// Step 2: Sign in with Google (shown only when Firebase auth is enabled;
/// automatically skipped when `auth_disabled: true`).
class SetupWizardScreen extends StatefulWidget {
  final Future<http.Response> Function(Uri uri)? httpGet;
  final Future<void> Function(FirebaseOptions options)? initializeFirebase;
  final Future<UserCredential?> Function()? signInWithGoogle;
  final VoidCallback? onCompleted;

  const SetupWizardScreen({
    super.key,
    this.httpGet,
    this.initializeFirebase,
    this.signInWithGoogle,
    this.onCompleted,
  });

  @override
  State<SetupWizardScreen> createState() => _SetupWizardScreenState();
}

class _SetupWizardScreenState extends State<SetupWizardScreen> {
  final _urlController = TextEditingController();
  int _currentStep = 0; // 0 = Backend URL, 1 = Google Sign-In
  bool _connecting = false;
  bool _signingIn = false;
  String? _step1Error;
  String? _step2Error;
  String? _connectedBackendVersion;
  String? _connectedProjectId;

  @override
  void initState() {
    super.initState();
    if (SettingsService.instance.cloudRunUrl.isNotEmpty) {
      _urlController.text = SettingsService.instance.cloudRunUrl;
    }
  }

  @override
  void dispose() {
    _urlController.dispose();
    super.dispose();
  }

  void _finishToHome() {
    widget.onCompleted?.call();
    if (!mounted) return;
    if (Navigator.canPop(context)) {
      Navigator.pop(context, true);
    } else {
      Navigator.pushReplacement(
        context,
        MaterialPageRoute(builder: (_) => const HomeScreen()),
      );
    }
  }

  void _handleSkip() {
    SettingsService.instance.onboardingSkipped = true;
    _finishToHome();
  }

  Future<void> _handleConnectBackend() async {
    final rawUrl = _urlController.text.trim();
    if (rawUrl.isEmpty) {
      setState(() {
        _step1Error = 'Please enter your Cloud Run or local backend URL.';
      });
      return;
    }

    setState(() {
      _connecting = true;
      _step1Error = null;
    });

    final result = await AuthService.instance.bootstrapFromBackend(
      rawUrl,
      httpGet: widget.httpGet,
      initializeFirebase: widget.initializeFirebase,
    );

    if (!mounted) return;

    if (!result.reachable) {
      setState(() {
        _connecting = false;
        _step1Error = result.errorMessage ?? 'Could not reach backend service.';
      });
      return;
    }

    if (result.authMode == BackendAuthMode.configurationError) {
      setState(() {
        _connecting = false;
        _step1Error = result.errorMessage ??
            'Backend is reachable, but Firebase client configuration is incomplete.';
      });
      return;
    }

    // Persist verified backend URL and mark onboarding complete
    SettingsService.instance.cloudRunUrl = rawUrl;
    SettingsService.instance.onboardingSkipped = true;
    if (result.authMode == BackendAuthMode.localNoAuth ||
        AuthService.instance.isSignedIn) {
      SessionManager.instance.refreshSessions();
    }

    if (result.authMode == BackendAuthMode.localNoAuth) {
      setState(() => _connecting = false);
      final messenger = ScaffoldMessenger.maybeOf(context);
      messenger?.clearSnackBars();
      messenger?.showSnackBar(
        const SnackBar(
          content: Text('Connected in Local No-Auth Mode — ready to record!'),
          duration: Duration(seconds: 3),
        ),
      );
      _finishToHome();
      return;
    }

    // Firebase configured
    if (AuthService.instance.isSignedIn) {
      setState(() => _connecting = false);
      _finishToHome();
      return;
    }

    setState(() {
      _connecting = false;
      _connectedBackendVersion = result.backendVersion;
      _connectedProjectId = result.projectId;
      _step2Error = null;
      _currentStep = 1;
    });
  }

  Future<void> _handleGoogleSignIn() async {
    setState(() {
      _signingIn = true;
      _step2Error = null;
    });

    try {
      final signInFn = widget.signInWithGoogle ?? AuthService.instance.signInWithGoogle;
      final cred = await signInFn();
      if (!mounted) return;
      if (cred != null || widget.signInWithGoogle != null) {
        SessionManager.instance.refreshSessions();
        _finishToHome();
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _step2Error = 'Sign-in failed: $e';
        });
      }
    } finally {
      if (mounted) {
        setState(() => _signingIn = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Setup Omi Pixel'),
        actions: [
          TextButton(
            onPressed: (_connecting || _signingIn) ? null : _handleSkip,
            child: const Text('Skip'),
          ),
        ],
      ),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(20.0),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _buildStepHeader(theme, lustrous),
              const SizedBox(height: 24),
              if (_currentStep == 0)
                _buildStep1Backend(theme, lustrous)
              else
                _buildStep2SignIn(theme, lustrous),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildStepHeader(ThemeData theme, LustrousColors lustrous) {
    return Row(
      children: [
        _buildStepPill(
          theme: theme,
          lustrous: lustrous,
          stepNumber: 1,
          label: 'Backend',
          active: _currentStep == 0,
          completed: _currentStep > 0,
        ),
        Expanded(
          child: Container(
            height: 2,
            margin: const EdgeInsets.symmetric(horizontal: 10),
            color: _currentStep > 0
                ? lustrous.positive
                : theme.colorScheme.outlineVariant,
          ),
        ),
        _buildStepPill(
          theme: theme,
          lustrous: lustrous,
          stepNumber: 2,
          label: 'Sign In',
          active: _currentStep == 1,
          completed: false,
        ),
      ],
    );
  }

  Widget _buildStepPill({
    required ThemeData theme,
    required LustrousColors lustrous,
    required int stepNumber,
    required String label,
    required bool active,
    required bool completed,
  }) {
    final bg = completed
        ? lustrous.positiveContainer
        : (active ? theme.colorScheme.primaryContainer : theme.colorScheme.surfaceContainerHigh);
    final fg = completed
        ? lustrous.onPositiveContainer
        : (active ? theme.colorScheme.onPrimaryContainer : theme.colorScheme.onSurfaceVariant);

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
      decoration: BoxDecoration(
        color: bg,
        borderRadius: BorderRadius.circular(999),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (completed)
            Icon(Icons.check_circle, size: 16, color: fg)
          else
            Text(
              '$stepNumber',
              style: TextStyle(fontWeight: FontWeight.bold, fontSize: 12, color: fg),
            ),
          const SizedBox(width: 6),
          Text(
            label,
            style: TextStyle(fontWeight: FontWeight.w600, fontSize: 13, color: fg),
          ),
        ],
      ),
    );
  }

  Widget _buildStep1Backend(ThemeData theme, LustrousColors lustrous) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Icon(
          Icons.cloud_sync_outlined,
          size: 56,
          color: theme.colorScheme.primary,
        ),
        const SizedBox(height: 16),
        Text(
          'Connect Your Backend',
          style: theme.textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.bold),
          textAlign: TextAlign.center,
        ),
        const SizedBox(height: 8),
        Text(
          'Enter your self-hosted Cloud Run URL or local development server. '
          'Omi Pixel will check /api/health and load authentication settings automatically.',
          style: theme.textTheme.bodyMedium?.copyWith(
            color: theme.colorScheme.onSurfaceVariant,
          ),
          textAlign: TextAlign.center,
        ),
        const SizedBox(height: 24),
        TextField(
          controller: _urlController,
          keyboardType: TextInputType.url,
          autocorrect: false,
          textInputAction: TextInputAction.done,
          onSubmitted: (_) {
            if (!_connecting) _handleConnectBackend();
          },
          decoration: const InputDecoration(
            labelText: 'Backend Service URL',
            hintText: 'https://omi-pixel-service-xyz.a.run.app',
            helperText: 'Use http://localhost:8080 for local make run-local-noauth',
            helperMaxLines: 2,
            border: OutlineInputBorder(),
            prefixIcon: Icon(Icons.cloud),
          ),
        ),
        if (_step1Error != null) ...[
          const SizedBox(height: 12),
          Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: lustrous.dangerContainer.withValues(alpha: 0.5),
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: lustrous.danger.withValues(alpha: 0.5)),
            ),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(Icons.error_outline, size: 18, color: lustrous.danger),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    _step1Error!,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: lustrous.onDangerContainer,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ],
        const SizedBox(height: 20),
        SizedBox(
          height: 50,
          child: FilledButton.icon(
            onPressed: _connecting ? null : _handleConnectBackend,
            icon: _connecting
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.arrow_forward),
            label: Text(_connecting ? 'Connecting...' : 'Connect & Continue'),
          ),
        ),
        const SizedBox(height: 12),
        TextButton(
          onPressed: _connecting ? null : _handleSkip,
          child: const Text('Skip for offline BLE use'),
        ),
      ],
    );
  }

  Widget _buildStep2SignIn(ThemeData theme, LustrousColors lustrous) {
    final isReady = AuthService.instance.isFirebaseConfigured;
    final projectLabel = _connectedProjectId ?? AuthService.instance.activeProjectId;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Icon(
          Icons.verified_user_outlined,
          size: 56,
          color: lustrous.positive,
        ),
        const SizedBox(height: 16),
        Text(
          'Sign In with Google',
          style: theme.textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.bold),
          textAlign: TextAlign.center,
        ),
        const SizedBox(height: 8),
        Text(
          'Firebase is configured and ready. Sign in with your allowlisted Google account '
          'to stream live transcription and save diarized conversations.',
          style: theme.textTheme.bodyMedium?.copyWith(
            color: theme.colorScheme.onSurfaceVariant,
          ),
          textAlign: TextAlign.center,
        ),
        const SizedBox(height: 16),
        Card(
          color: lustrous.positiveContainer.withValues(alpha: 0.4),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12),
            side: BorderSide(color: lustrous.positive.withValues(alpha: 0.45)),
          ),
          child: ListTile(
            leading: Icon(Icons.check_circle, color: lustrous.positive),
            title: const Text(
              'Backend & Firebase Ready',
              style: TextStyle(fontWeight: FontWeight.bold),
            ),
            subtitle: Text(
              [
                if (projectLabel != null && projectLabel.isNotEmpty) 'Project: $projectLabel',
                if (_connectedBackendVersion != null) 'v$_connectedBackendVersion',
              ].join(' • '),
            ),
          ),
        ),
        if (_step2Error != null) ...[
          const SizedBox(height: 12),
          Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: lustrous.dangerContainer.withValues(alpha: 0.5),
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: lustrous.danger.withValues(alpha: 0.5)),
            ),
            child: Text(
              _step2Error!,
              style: theme.textTheme.bodySmall?.copyWith(color: lustrous.onDangerContainer),
            ),
          ),
        ],
        const SizedBox(height: 20),
        SizedBox(
          height: 50,
          child: FilledButton.icon(
            onPressed: (_signingIn || !isReady) ? null : _handleGoogleSignIn,
            icon: _signingIn
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.login),
            label: Text(_signingIn ? 'Signing in...' : 'Sign in with Google'),
          ),
        ),
        const SizedBox(height: 12),
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            TextButton.icon(
              onPressed: _signingIn
                  ? null
                  : () => setState(() {
                        _currentStep = 0;
                        _step2Error = null;
                      }),
              icon: const Icon(Icons.arrow_back, size: 18),
              label: const Text('Back'),
            ),
            TextButton(
              onPressed: _signingIn ? null : _finishToHome,
              child: const Text('Sign in later'),
            ),
          ],
        ),
      ],
    );
  }
}
