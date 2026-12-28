import 'dart:async';
import 'dart:convert';
import 'package:firebase_auth/firebase_auth.dart';
import 'package:firebase_core/firebase_core.dart';
import 'package:flutter/foundation.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

import '../firebase_options.dart';
import 'app_http_client.dart';
import 'backend_url_validator.dart';

/// Callback invoked when the active auth session or backend changes and
/// cached user sessions must be invalidated.
typedef SessionInvalidatedCallback = Future<void> Function();

/// Explicit authentication mode derived from backend `GET /api/client-config`
/// or baked-in `DefaultFirebaseOptions`.
enum BackendAuthMode {
  unconfigured,
  localNoAuth,
  firebaseConfigured,
  configurationError,
}

/// Structured result of parsing `GET /api/client-config`.
class ClientConfigParseResult {
  final BackendAuthMode mode;
  final FirebaseOptions? firebaseOptions;
  final String? errorMessage;

  const ClientConfigParseResult({
    required this.mode,
    this.firebaseOptions,
    this.errorMessage,
  });
}

/// Structured result of verifying `/api/health` and bootstrapping `/api/client-config`.
class BackendBootstrapResult {
  final bool reachable;
  final BackendAuthMode authMode;
  final String? backendVersion;
  final String? projectId;
  final String? errorMessage;
  final bool switchedBackend;

  const BackendBootstrapResult({
    required this.reachable,
    required this.authMode,
    this.backendVersion,
    this.projectId,
    this.errorMessage,
    this.switchedBackend = false,
  });

  bool get isReady =>
      reachable &&
      (authMode == BackendAuthMode.localNoAuth ||
          authMode == BackendAuthMode.firebaseConfigured);
}

class AuthService {
  static final AuthService instance = AuthService._();
  AuthService._();

  static const String _keyRuntimeFirebaseConfig = 'runtime_firebase_config';

  bool _isAvailable = false;
  bool get isAvailable => _isAvailable;
  bool _usedRuntimeConfig = false;
  bool get usedRuntimeConfig => _usedRuntimeConfig;
  bool _googleSignInInitialized = false;

  BackendAuthMode _authMode = BackendAuthMode.unconfigured;
  BackendAuthMode get authMode => _authMode;
  final ValueNotifier<BackendAuthMode> authModeNotifier =
      ValueNotifier<BackendAuthMode>(BackendAuthMode.unconfigured);

  final List<SessionInvalidatedCallback> _sessionInvalidatedListeners = [];

  void addSessionInvalidatedListener(SessionInvalidatedCallback listener) {
    if (!_sessionInvalidatedListeners.contains(listener)) {
      _sessionInvalidatedListeners.add(listener);
    }
  }

  void removeSessionInvalidatedListener(SessionInvalidatedCallback listener) {
    _sessionInvalidatedListeners.remove(listener);
  }

  Future<void> _notifySessionInvalidated() async {
    for (final listener in List<SessionInvalidatedCallback>.of(_sessionInvalidatedListeners)) {
      await listener();
    }
  }

  String? _lastConfigError;
  String? get lastConfigError => _lastConfigError;

  FirebaseOptions? _activeFirebaseOptions;
  FirebaseOptions? get activeFirebaseOptions => _activeFirebaseOptions;
  String? get activeProjectId => _activeFirebaseOptions?.projectId;

  FirebaseApp? _activeApp;
  @visibleForTesting
  FirebaseApp? get activeAppForTesting => _activeApp;
  FirebaseAuth? _authOverrideForTesting;
  Future<OAuthCredential?> Function()? _nativeCredentialProviderForTesting;
  int _runtimeAppCounter = 0;

  bool get isLocalNoAuth => _authMode == BackendAuthMode.localNoAuth;
  bool get isFirebaseConfigured =>
      _authMode == BackendAuthMode.firebaseConfigured && _isAvailable;

  void _setAuthMode(BackendAuthMode mode, {String? error}) {
    _authMode = mode;
    _lastConfigError = error;
    authModeNotifier.value = mode;
  }

  FirebaseAuth? get _auth {
    if (!_isAvailable || _authMode != BackendAuthMode.firebaseConfigured) {
      return null;
    }
    if (_authOverrideForTesting != null) {
      return _authOverrideForTesting;
    }
    try {
      return _activeApp != null
          ? FirebaseAuth.instanceFor(app: _activeApp!)
          : FirebaseAuth.instance;
    } catch (_) {
      return null;
    }
  }

  User? get currentUser => _auth?.currentUser;
  bool get isSignedIn => _auth?.currentUser != null;

  Stream<User?> get authStateChanges {
    final a = _auth;
    if (a == null) {
      return Stream<User?>.value(null);
    }
    return a.authStateChanges();
  }

  /// Compares two [FirebaseOptions] instances for runtime configuration equality.
  @visibleForTesting
  static bool areFirebaseOptionsEqual(FirebaseOptions? a, FirebaseOptions? b) {
    if (identical(a, b)) return true;
    if (a == null || b == null) return false;
    return a.apiKey == b.apiKey &&
        a.appId == b.appId &&
        a.messagingSenderId == b.messagingSenderId &&
        a.projectId == b.projectId &&
        a.authDomain == b.authDomain &&
        a.storageBucket == b.storageBucket;
  }

  /// Normalizes a backend base URL by trimming whitespace and trailing slashes.
  static String normalizeBaseUrl(String raw) {
    var base = raw.trim();
    while (base.endsWith('/')) {
      base = base.substring(0, base.length - 1);
    }
    return base;
  }

  /// Parses public Firebase client options returned by `GET /api/client-config`.
  /// Returns `null` when `auth_disabled` is true or required fields are missing.
  @visibleForTesting
  static FirebaseOptions? parseClientConfigJson(Map<String, dynamic> json) {
    if (json['auth_disabled'] == true) return null;
    final apiKey = (json['api_key'] as String? ?? '').trim();
    final appId = (json['app_id'] as String? ?? '').trim();
    final messagingSenderId = (json['messaging_sender_id'] as String? ?? '').trim();
    final projectId = (json['project_id'] as String? ?? '').trim();
    if (apiKey.isEmpty || appId.isEmpty || projectId.isEmpty) {
      return null;
    }
    final authDomain = (json['auth_domain'] as String? ?? '').trim();
    final storageBucket = (json['storage_bucket'] as String? ?? '').trim();
    return FirebaseOptions(
      apiKey: apiKey,
      appId: appId,
      messagingSenderId: messagingSenderId,
      projectId: projectId,
      authDomain: authDomain.isNotEmpty ? authDomain : '$projectId.firebaseapp.com',
      storageBucket: storageBucket.isNotEmpty ? storageBucket : '$projectId.firebasestorage.app',
    );
  }

  /// Parses `GET /api/client-config` into an explicit [ClientConfigParseResult]
  /// distinguishing local no-auth mode from valid Firebase config and errors.
  @visibleForTesting
  static ClientConfigParseResult parseClientConfig(Map<String, dynamic> json) {
    if (json['auth_disabled'] == true) {
      return const ClientConfigParseResult(mode: BackendAuthMode.localNoAuth);
    }
    final options = parseClientConfigJson(json);
    if (options != null) {
      return ClientConfigParseResult(
        mode: BackendAuthMode.firebaseConfigured,
        firebaseOptions: options,
      );
    }
    return const ClientConfigParseResult(
      mode: BackendAuthMode.configurationError,
      errorMessage:
          'Backend returned incomplete Firebase client configuration (missing api_key, app_id, or project_id).',
    );
  }

  Future<void> init({
    @visibleForTesting Future<void> Function(FirebaseOptions options)? initializeFirebase,
  }) async {
    try {
      final persisted = await _loadPersistedClientConfig();
      if (persisted != null) {
        if (persisted.mode == BackendAuthMode.localNoAuth) {
          _isAvailable = false;
          _usedRuntimeConfig = false;
          _activeFirebaseOptions = null;
          _activeApp = null;
          _setAuthMode(BackendAuthMode.localNoAuth);
          if (kDebugMode) {
            debugPrint('[AuthService] Restored Local No-Auth Mode from persisted backend config.');
          }
          return;
        }
        if (persisted.mode == BackendAuthMode.firebaseConfigured &&
            persisted.firebaseOptions != null) {
          await _initializeRuntimeFirebaseApp(
            persisted.firebaseOptions!,
            initializeFirebase: initializeFirebase,
          );
          _isAvailable = true;
          _usedRuntimeConfig = true;
          _activeFirebaseOptions = persisted.firebaseOptions;
          _setAuthMode(BackendAuthMode.firebaseConfigured);
          if (kDebugMode) {
            debugPrint(
              '[AuthService] Restored runtime Firebase Auth for project ${persisted.firebaseOptions!.projectId}. '
              'Signed in: ${currentUser != null}',
            );
          }
          return;
        }
      }

      if (Firebase.apps.isEmpty) {
        final defaultOptions = DefaultFirebaseOptions.currentPlatform;
        _activeApp = await Firebase.initializeApp(options: defaultOptions);
        _activeFirebaseOptions = defaultOptions;
        _usedRuntimeConfig = false;
      } else {
        _activeApp = Firebase.apps.first;
        _activeFirebaseOptions = _activeApp!.options;
      }
      _isAvailable = true;
      _setAuthMode(BackendAuthMode.firebaseConfigured);
      if (kDebugMode) {
        debugPrint(
          '[AuthService] Firebase Auth initialized (runtime=$_usedRuntimeConfig). '
          'Signed in: ${currentUser != null}',
        );
      }
    } on UnsupportedError {
      _isAvailable = false;
      _usedRuntimeConfig = false;
      _activeFirebaseOptions = null;
      _activeApp = null;
      _setAuthMode(BackendAuthMode.unconfigured);
      if (kDebugMode) {
        debugPrint('[AuthService] Firebase not configured on device. Waiting for backend URL setup.');
      }
    } catch (e) {
      _isAvailable = false;
      _activeFirebaseOptions = null;
      _activeApp = null;
      _setAuthMode(BackendAuthMode.unconfigured);
      if (kDebugMode) {
        debugPrint('[AuthService] Firebase not configured on device ($e). Running in unconfigured mode.');
      }
    }
  }

  Future<ClientConfigParseResult?> _loadPersistedClientConfig() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final raw = prefs.getString(_keyRuntimeFirebaseConfig);
      if (raw == null || raw.isEmpty) return null;
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) return null;
      return parseClientConfig(decoded);
    } catch (e) {
      debugPrint('[AuthService] Failed loading persisted runtime Firebase config: $e');
      return null;
    }
  }

  Future<void> _initializeRuntimeFirebaseApp(
    FirebaseOptions options, {
    Future<void> Function(FirebaseOptions options)? initializeFirebase,
  }) async {
    if (initializeFirebase != null) {
      await initializeFirebase(options);
      return;
    }
    if (Firebase.apps.isEmpty) {
      _activeApp = await Firebase.initializeApp(options: options);
      return;
    }
    // Create a fresh named runtime app so switching projects never reuses stale
    // [DEFAULT] options or throws duplicate-app.
    _runtimeAppCounter++;
    final sanitizedProject = options.projectId.replaceAll(RegExp(r'[^a-zA-Z0-9_-]'), '_');
    final appName = 'omi_runtime_${sanitizedProject}_$_runtimeAppCounter';
    final previousApp = _activeApp;
    _activeApp = await Firebase.initializeApp(name: appName, options: options);
    if (previousApp != null && previousApp.name != defaultFirebaseAppName) {
      try {
        await previousApp.delete();
      } catch (_) {}
    }
  }

  Future<BackendBootstrapResult> _applyClientConfigPayload(
    Map<String, dynamic> payload, {
    String? backendVersion,
    Future<void> Function(FirebaseOptions options)? initializeFirebase,
    Future<void> Function()? signOutFn,
  }) async {
    final parsed = parseClientConfig(payload);
    final prefs = await SharedPreferences.getInstance();

    if (parsed.mode == BackendAuthMode.localNoAuth) {
      final hadFirebaseSession = _authMode == BackendAuthMode.firebaseConfigured || _isAvailable;
      if (hadFirebaseSession) {
        await (signOutFn ?? _signOutProviderOnly)();
      }
      final previousApp = _activeApp;
      _activeApp = null;
      if (previousApp != null && previousApp.name != defaultFirebaseAppName) {
        try {
          await previousApp.delete();
        } catch (_) {}
      }
      await prefs.setString(_keyRuntimeFirebaseConfig, jsonEncode({'auth_disabled': true}));
      _isAvailable = false;
      _usedRuntimeConfig = false;
      _activeFirebaseOptions = null;
      _setAuthMode(BackendAuthMode.localNoAuth);
      if (hadFirebaseSession) {
        await _notifySessionInvalidated();
      }
      debugPrint('[AuthService] Configured Local No-Auth Mode (auth_disabled=true).');
      return BackendBootstrapResult(
        reachable: true,
        authMode: BackendAuthMode.localNoAuth,
        backendVersion: backendVersion,
        switchedBackend: hadFirebaseSession,
      );
    }

    if (parsed.mode == BackendAuthMode.firebaseConfigured && parsed.firebaseOptions != null) {
      final options = parsed.firebaseOptions!;
      final matchesBakedInProject = !_usedRuntimeConfig &&
          _isAvailable &&
          _activeFirebaseOptions != null &&
          _activeFirebaseOptions!.projectId == options.projectId;
      if (matchesBakedInProject) {
        _setAuthMode(BackendAuthMode.firebaseConfigured);
        debugPrint(
          '[AuthService] Backend project ${options.projectId} matches baked-in Firebase config; keeping native FirebaseApp.',
        );
        return BackendBootstrapResult(
          reachable: true,
          authMode: BackendAuthMode.firebaseConfigured,
          backendVersion: backendVersion,
          projectId: options.projectId,
          switchedBackend: false,
        );
      }

      final isSameConfig = _authMode == BackendAuthMode.firebaseConfigured &&
          _isAvailable &&
          areFirebaseOptionsEqual(_activeFirebaseOptions, options);
      final switched = (_authMode == BackendAuthMode.firebaseConfigured &&
              !areFirebaseOptionsEqual(_activeFirebaseOptions, options)) ||
          _authMode == BackendAuthMode.localNoAuth;

      if (!isSameConfig) {
        if (_authMode == BackendAuthMode.firebaseConfigured || _isAvailable) {
          await (signOutFn ?? _signOutProviderOnly)();
        }
        await _initializeRuntimeFirebaseApp(
          options,
          initializeFirebase: initializeFirebase,
        );
      }

      await prefs.setString(_keyRuntimeFirebaseConfig, jsonEncode(payload));
      _activeFirebaseOptions = options;
      _isAvailable = true;
      _usedRuntimeConfig = true;
      _setAuthMode(BackendAuthMode.firebaseConfigured);
      if (!isSameConfig && switched) {
        await _notifySessionInvalidated();
      }
      debugPrint('[AuthService] Configured Firebase at runtime for project ${options.projectId}');
      return BackendBootstrapResult(
        reachable: true,
        authMode: BackendAuthMode.firebaseConfigured,
        backendVersion: backendVersion,
        projectId: options.projectId,
        switchedBackend: switched,
      );
    }

    final err = parsed.errorMessage ?? 'Invalid client configuration from backend.';
    _setAuthMode(BackendAuthMode.configurationError, error: err);
    return BackendBootstrapResult(
      reachable: true,
      authMode: BackendAuthMode.configurationError,
      backendVersion: backendVersion,
      errorMessage: err,
    );
  }

  Future<({http.Response? response, Object? error})> _safeHttpGet(
    Future<http.Response> Function(Uri uri) getter,
    Uri uri,
  ) async {
    try {
      return (response: await getter(uri), error: null);
    } catch (e) {
      return (response: null, error: e);
    }
  }

  /// Probes `<cloudRunUrl>/api/health` and `<cloudRunUrl>/api/client-config`
  /// read-only WITHOUT signing out, mutating [authMode], initializing Firebase,
  /// clearing cached sessions, or writing persisted preferences.
  Future<BackendBootstrapResult> probeBackend(
    String cloudRunUrl, {
    Future<http.Response> Function(Uri uri)? httpGet,
  }) async {
    final validation = BackendUrlValidator.validate(cloudRunUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      return BackendBootstrapResult(
        reachable: false,
        authMode: BackendAuthMode.unconfigured,
        errorMessage: validation.errorMessage ?? 'Enter a valid https:// backend URL.',
      );
    }

    final Uri healthUri;
    final Uri configUri;
    try {
      healthUri = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/health',
      );
      configUri = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/client-config',
      );
    } catch (e) {
      return BackendBootstrapResult(
        reachable: false,
        authMode: BackendAuthMode.unconfigured,
        errorMessage: 'Invalid backend URL: $e',
      );
    }

    final getter = httpGet ??
        (u) => AppHttpClient.instance.get(u).timeout(const Duration(seconds: 6));

    final outcomes = await Future.wait([
      _safeHttpGet(getter, healthUri),
      _safeHttpGet(getter, configUri),
    ]);
    final healthOutcome = outcomes[0];
    final configOutcome = outcomes[1];

    String? backendVersion;
    if (healthOutcome.error != null) {
      return BackendBootstrapResult(
        reachable: false,
        authMode: BackendAuthMode.unconfigured,
        errorMessage: 'Connection failed: ${healthOutcome.error}',
      );
    }
    final healthResp = healthOutcome.response!;
    if (healthResp.statusCode != 200) {
      return BackendBootstrapResult(
        reachable: false,
        authMode: BackendAuthMode.unconfigured,
        errorMessage: 'Service returned HTTP ${healthResp.statusCode} on /api/health',
      );
    }
    try {
      final healthData = jsonDecode(healthResp.body);
      if (healthData is Map<String, dynamic>) {
        final ver = healthData['version'] as String?;
        if (ver != null && ver.isNotEmpty) {
          backendVersion = ver;
        }
      }
    } catch (_) {}

    if (configOutcome.error != null) {
      return BackendBootstrapResult(
        reachable: true,
        authMode: BackendAuthMode.configurationError,
        backendVersion: backendVersion,
        errorMessage: 'Failed to load backend auth config: ${configOutcome.error}',
      );
    }

    try {
      final configResp = configOutcome.response!;
      if (configResp.statusCode != 200) {
        return BackendBootstrapResult(
          reachable: true,
          authMode: BackendAuthMode.configurationError,
          backendVersion: backendVersion,
          errorMessage: 'GET /api/client-config failed with HTTP ${configResp.statusCode}',
        );
      }
      final payload = jsonDecode(configResp.body);
      if (payload is! Map<String, dynamic>) {
        return BackendBootstrapResult(
          reachable: true,
          authMode: BackendAuthMode.configurationError,
          backendVersion: backendVersion,
          errorMessage: 'Unexpected JSON response from /api/client-config',
        );
      }
      final parsed = parseClientConfig(payload);
      if (parsed.mode == BackendAuthMode.localNoAuth) {
        return BackendBootstrapResult(
          reachable: true,
          authMode: BackendAuthMode.localNoAuth,
          backendVersion: backendVersion,
        );
      }
      if (parsed.mode == BackendAuthMode.firebaseConfigured &&
          parsed.firebaseOptions != null) {
        return BackendBootstrapResult(
          reachable: true,
          authMode: BackendAuthMode.firebaseConfigured,
          backendVersion: backendVersion,
          projectId: parsed.firebaseOptions!.projectId,
        );
      }
      return BackendBootstrapResult(
        reachable: true,
        authMode: BackendAuthMode.configurationError,
        backendVersion: backendVersion,
        errorMessage: parsed.errorMessage ?? 'Invalid client configuration from backend.',
      );
    } catch (e) {
      return BackendBootstrapResult(
        reachable: true,
        authMode: BackendAuthMode.configurationError,
        backendVersion: backendVersion,
        errorMessage: 'Failed to load backend auth config: $e',
      );
    }
  }

  /// Verifies `<cloudRunUrl>/api/health` and fetches `<cloudRunUrl>/api/client-config`
  /// to configure Firebase or Local No-Auth Mode at runtime.
  ///
  /// When the backend is unreachable (offline), preserves the prior [authMode] so
  /// offline BLE pairing and pending upload recovery are never blocked.
  Future<BackendBootstrapResult> bootstrapFromBackend(
    String cloudRunUrl, {
    Future<http.Response> Function(Uri uri)? httpGet,
    Future<void> Function(FirebaseOptions options)? initializeFirebase,
    Future<void> Function()? signOutFn,
  }) async {
    final validation = BackendUrlValidator.validate(cloudRunUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      return BackendBootstrapResult(
        reachable: false,
        authMode: _authMode,
        errorMessage: validation.errorMessage ?? 'Enter a valid https:// backend URL.',
      );
    }

    final Uri healthUri;
    final Uri configUri;
    try {
      healthUri = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/health',
      );
      configUri = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/client-config',
      );
    } catch (e) {
      return BackendBootstrapResult(
        reachable: false,
        authMode: _authMode,
        errorMessage: 'Invalid backend URL: $e',
      );
    }

    final getter = httpGet ??
        (u) => AppHttpClient.instance.get(u).timeout(const Duration(seconds: 6));

    final outcomes = await Future.wait([
      _safeHttpGet(getter, healthUri),
      _safeHttpGet(getter, configUri),
    ]);
    final healthOutcome = outcomes[0];
    final configOutcome = outcomes[1];

    String? backendVersion;
    if (healthOutcome.error != null) {
      return BackendBootstrapResult(
        reachable: false,
        authMode: _authMode,
        errorMessage: 'Connection failed: ${healthOutcome.error}',
      );
    }
    final healthResp = healthOutcome.response!;
    if (healthResp.statusCode != 200) {
      return BackendBootstrapResult(
        reachable: false,
        authMode: _authMode,
        errorMessage: 'Service returned HTTP ${healthResp.statusCode} on /api/health',
      );
    }
    try {
      final healthData = jsonDecode(healthResp.body);
      if (healthData is Map<String, dynamic>) {
        final ver = healthData['version'] as String?;
        if (ver != null && ver.isNotEmpty) {
          backendVersion = ver;
        }
      }
    } catch (_) {}

    if (configOutcome.error != null) {
      final err = 'Failed to load backend auth config: ${configOutcome.error}';
      debugPrint('[AuthService] $err');
      _setAuthMode(BackendAuthMode.configurationError, error: err);
      return BackendBootstrapResult(
        reachable: true,
        authMode: BackendAuthMode.configurationError,
        backendVersion: backendVersion,
        errorMessage: err,
      );
    }

    try {
      final configResp = configOutcome.response!;
      if (configResp.statusCode != 200) {
        final err = 'GET /api/client-config failed with HTTP ${configResp.statusCode}';
        _setAuthMode(BackendAuthMode.configurationError, error: err);
        return BackendBootstrapResult(
          reachable: true,
          authMode: BackendAuthMode.configurationError,
          backendVersion: backendVersion,
          errorMessage: err,
        );
      }
      final payload = jsonDecode(configResp.body);
      if (payload is! Map<String, dynamic>) {
        const err = 'Unexpected JSON response from /api/client-config';
        _setAuthMode(BackendAuthMode.configurationError, error: err);
        return BackendBootstrapResult(
          reachable: true,
          authMode: BackendAuthMode.configurationError,
          backendVersion: backendVersion,
          errorMessage: err,
        );
      }
      return await _applyClientConfigPayload(
        payload,
        backendVersion: backendVersion,
        initializeFirebase: initializeFirebase,
        signOutFn: signOutFn,
      );
    } catch (e) {
      final err = 'Failed to load backend auth config: $e';
      debugPrint('[AuthService] $err');
      _setAuthMode(BackendAuthMode.configurationError, error: err);
      return BackendBootstrapResult(
        reachable: true,
        authMode: BackendAuthMode.configurationError,
        backendVersion: backendVersion,
        errorMessage: err,
      );
    }
  }

  /// Fetches public Firebase config from `<cloudRunUrl>/api/client-config`, persists it,
  /// and initializes Firebase at runtime (or enters Local No-Auth Mode when
  /// `auth_disabled: true`) so universal pre-built APKs work against any self-hosted
  /// Cloud Run or local backend without baked `google-services.json`.
  Future<bool> configureFromBackend(
    String cloudRunUrl, {
    Future<http.Response> Function(Uri uri)? httpGet,
    Future<void> Function(FirebaseOptions options)? initializeFirebase,
    Future<void> Function()? signOutFn,
  }) async {
    final validation = BackendUrlValidator.validate(cloudRunUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      debugPrint(
        '[AuthService] Rejected backend URL for client-config bootstrap: ${validation.errorMessage}',
      );
      return false;
    }

    try {
      final uri = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/client-config',
      );
      final resp = await (httpGet ??
          (u) => AppHttpClient.instance.get(u).timeout(const Duration(seconds: 6)))(uri);
      if (resp.statusCode != 200) {
        final err = 'GET /api/client-config failed: HTTP ${resp.statusCode}';
        debugPrint('[AuthService] $err');
        _setAuthMode(BackendAuthMode.configurationError, error: err);
        return false;
      }

      final payload = jsonDecode(resp.body) as Map<String, dynamic>;
      final result = await _applyClientConfigPayload(
        payload,
        initializeFirebase: initializeFirebase,
        signOutFn: signOutFn,
      );
      return result.isReady;
    } catch (e) {
      debugPrint('[AuthService] Runtime Firebase bootstrap failed: $e');
      _setAuthMode(BackendAuthMode.configurationError, error: '$e');
      return false;
    }
  }

  /// Clears persisted runtime backend auth config (e.g. when backend URL is cleared).
  Future<void> clearRuntimeConfig({Future<void> Function()? signOutFn}) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_keyRuntimeFirebaseConfig);
    if (_isAvailable) {
      await (signOutFn ?? _signOutProviderOnly)();
    }
    final previousApp = _activeApp;
    _activeApp = null;
    if (previousApp != null && previousApp.name != defaultFirebaseAppName) {
      try {
        await previousApp.delete();
      } catch (_) {}
    }
    try {
      final defaultOptions = DefaultFirebaseOptions.currentPlatform;
      FirebaseApp? defaultApp;
      for (final app in Firebase.apps) {
        if (app.name == defaultFirebaseAppName) {
          defaultApp = app;
          break;
        }
      }
      _activeApp = defaultApp;
      _activeFirebaseOptions = defaultApp != null ? defaultOptions : null;
      _usedRuntimeConfig = false;
      _isAvailable = defaultApp != null;
      _setAuthMode(
        _isAvailable ? BackendAuthMode.firebaseConfigured : BackendAuthMode.unconfigured,
      );
    } on UnsupportedError {
      _isAvailable = false;
      _usedRuntimeConfig = false;
      _activeFirebaseOptions = null;
      _activeApp = null;
      _setAuthMode(BackendAuthMode.unconfigured);
    }
    await _notifySessionInvalidated();
  }

  /// Resets in-memory singleton state between unit/widget tests.
  @visibleForTesting
  void resetForTesting({
    BackendAuthMode mode = BackendAuthMode.unconfigured,
    bool isAvailable = false,
    bool usedRuntimeConfig = false,
    FirebaseOptions? activeFirebaseOptions,
    FirebaseApp? activeApp,
    FirebaseAuth? authOverride,
    Future<OAuthCredential?> Function()? nativeCredentialProvider,
    String? lastConfigError,
  }) {
    _isAvailable = isAvailable;
    _usedRuntimeConfig = usedRuntimeConfig;
    _activeFirebaseOptions = activeFirebaseOptions;
    _activeApp = activeApp;
    _authOverrideForTesting = authOverride;
    _nativeCredentialProviderForTesting = nativeCredentialProvider;
    _googleSignInInitialized = false;
    _setAuthMode(mode, error: lastConfigError);
  }

  /// Obtains a valid Firebase ID Token (JWT) to attach to Cloud Run API requests.
  Future<String?> getIdToken({bool forceRefresh = false}) async {
    final user = currentUser;
    if (user == null) return null;
    try {
      return await user.getIdToken(forceRefresh);
    } catch (e) {
      debugPrint('[AuthService] Error fetching ID token: $e');
      return null;
    }
  }

  /// Triggers Google Sign-In on Android/iOS.
  ///
  /// Uses native `GoogleSignIn` when configured with `google-services.json`, and
  /// falls back to `FirebaseAuth.signInWithProvider(GoogleAuthProvider())`
  /// (Chrome Custom Tab via Firebase Authorized Domains) on universal pre-built APKs
  /// where Android SHA-1 is not registered in the user's Firebase project.
  Future<UserCredential?> signInWithGoogle() async {
    if (_authMode == BackendAuthMode.localNoAuth) {
      throw Exception('Sign-in is not required in Local No-Auth Mode.');
    }
    if (!_isAvailable || _authMode != BackendAuthMode.firebaseConfigured) {
      throw Exception(
        'Firebase is not configured yet. Enter your Cloud Run URL in Settings and tap Save Settings, or run make configure-firebase.',
      );
    }

    final a = _auth;
    if (a == null) {
      throw Exception('FirebaseAuth instance unavailable');
    }

    // Universal runtime-configured APK path: browser OAuth via Firebase Authorized Domains
    // requires zero Android SHA-1 registration in the user's Firebase project.
    if (_usedRuntimeConfig) {
      try {
        final provider = GoogleAuthProvider();
        final cred = await a.signInWithProvider(provider);
        if (kDebugMode) {
          debugPrint('[AuthService] Signed in via OAuth provider (signedIn=${cred.user != null}).');
        }
        return cred;
      } catch (e) {
        if (kDebugMode) {
          debugPrint('[AuthService] Browser OAuth Sign-In failed: $e');
        }
        rethrow;
      }
    }

    try {
      final OAuthCredential credential;
      if (_nativeCredentialProviderForTesting != null) {
        final injected = await _nativeCredentialProviderForTesting!();
        if (injected == null) {
          return null;
        }
        credential = injected;
      } else {
        final googleSignIn = GoogleSignIn.instance;
        if (!_googleSignInInitialized) {
          await googleSignIn.initialize();
          _googleSignInInitialized = true;
        }

        final GoogleSignInAccount googleUser;
        try {
          googleUser = await googleSignIn.authenticate();
        } on GoogleSignInException catch (e) {
          if (e.code == GoogleSignInExceptionCode.canceled) {
            return null;
          }
          if (e.code == GoogleSignInExceptionCode.clientConfigurationError) {
            if (kDebugMode) {
              debugPrint('[AuthService] Native GoogleSignIn config error; falling back to browser OAuth provider.');
            }
            return await a.signInWithProvider(GoogleAuthProvider());
          }
          rethrow;
        }

        final GoogleSignInAuthentication googleAuth = googleUser.authentication;
        credential = GoogleAuthProvider.credential(
          idToken: googleAuth.idToken,
        );
      }

      final userCredential = await a.signInWithCredential(credential);
      if (kDebugMode) {
        debugPrint('[AuthService] Successfully signed in (signedIn=${userCredential.user != null}).');
      }
      return userCredential;
    } catch (e) {
      if (kDebugMode) {
        debugPrint('[AuthService] Google Sign-In failed: $e');
      }
      rethrow;
    }
  }

  Future<void> _signOutProviderOnly() async {
    try {
      if (_googleSignInInitialized) {
        await GoogleSignIn.instance.signOut();
      }
      await _auth?.signOut();
      if (kDebugMode) {
        debugPrint('[AuthService] User signed out');
      }
    } catch (e) {
      if (kDebugMode) {
        debugPrint('[AuthService] Sign-out error: $e');
      }
    }
  }

  /// Signs out of Firebase and Google.
  Future<void> signOut() async {
    try {
      await _signOutProviderOnly();
    } finally {
      await _notifySessionInvalidated();
    }
  }
}
