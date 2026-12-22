import 'package:material_ui/material_ui.dart';
import '../services/auth_service.dart';
import '../theme/lustrous_theme.dart';

class LoginScreen extends StatefulWidget {
  final VoidCallback? onSignedIn;
  const LoginScreen({super.key, this.onSignedIn});

  @override
  State<LoginScreen> createState() => _LoginScreenState();
}

class _LoginScreenState extends State<LoginScreen> {
  bool _loading = false;
  String? _errorMessage;

  Future<void> _handleGoogleSignIn() async {
    setState(() {
      _loading = true;
      _errorMessage = null;
    });

    try {
      final cred = await AuthService.instance.signInWithGoogle();
      if (cred != null) {
        if (mounted) {
          widget.onSignedIn?.call();
          Navigator.pop(context);
        }
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _errorMessage = 'Sign-in failed: $e';
        });
      }
    } finally {
      if (mounted) {
        setState(() {
          _loading = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final lustrous = LustrousColors.of(context);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Sign In'),
      ),
      body: SafeArea(
        child: ValueListenableBuilder<BackendAuthMode>(
          valueListenable: AuthService.instance.authModeNotifier,
          builder: (context, authMode, _) {
            final isLocalNoAuth = authMode == BackendAuthMode.localNoAuth;
            final isReady = AuthService.instance.isFirebaseConfigured;

            return LayoutBuilder(
              builder: (context, constraints) {
                return SingleChildScrollView(
                  child: ConstrainedBox(
                    constraints: BoxConstraints(minHeight: constraints.maxHeight),
                    child: Center(
                      child: Padding(
                        padding: const EdgeInsets.all(24.0),
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            Icon(
                              isLocalNoAuth ? Icons.lock_open_rounded : Icons.lock_person,
                              size: 72,
                              color: isLocalNoAuth ? lustrous.positive : theme.colorScheme.primary,
                            ),
                            const SizedBox(height: 24),
                            Text(
                              isLocalNoAuth
                                  ? 'Local No-Auth Mode'
                                  : 'Omi Pixel Authentication',
                              style: theme.textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.bold),
                              textAlign: TextAlign.center,
                            ),
                            const SizedBox(height: 12),
                            Text(
                              isLocalNoAuth
                                  ? 'Your backend has AUTH_DISABLED=true. Google Sign-In is not required.'
                                  : (isReady
                                      ? 'Sign in with your authorized Google account to connect to Cloud Run live transcription and diarization services.'
                                      : (AuthService.instance.lastConfigError ??
                                          'Firebase is not configured yet. Enter your Cloud Run URL in Settings and tap Test Connection or Save first.')),
                              style: theme.textTheme.bodyMedium?.copyWith(color: theme.colorScheme.onSurfaceVariant),
                              textAlign: TextAlign.center,
                            ),
                            const SizedBox(height: 32),
                            if (_errorMessage != null) ...[
                              Text(
                                _errorMessage!,
                                style: TextStyle(color: theme.colorScheme.error),
                                textAlign: TextAlign.center,
                              ),
                              const SizedBox(height: 16),
                            ],
                            if (isLocalNoAuth)
                              FilledButton(
                                onPressed: () => Navigator.pop(context),
                                child: const Text('Back to Settings'),
                              )
                            else
                              FilledButton.icon(
                                onPressed: (_loading || !isReady) ? null : _handleGoogleSignIn,
                                icon: _loading
                                    ? const SizedBox(
                                        width: 18,
                                        height: 18,
                                        child: CircularProgressIndicator(strokeWidth: 2),
                                      )
                                    : const Icon(Icons.login),
                                label: const Text('Sign in with Google'),
                                style: FilledButton.styleFrom(
                                  padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 14),
                                ),
                              ),
                          ],
                        ),
                      ),
                    ),
                  ),
                );
              },
            );
          },
        ),
      ),
    );
  }
}
