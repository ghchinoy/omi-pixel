import 'package:flutter/foundation.dart';

/// Result of validating and normalizing a backend service base URL.
class BackendUrlValidationResult {
  final Uri? uri;
  final String? normalizedUrl;
  final String? errorMessage;

  const BackendUrlValidationResult._({
    this.uri,
    this.normalizedUrl,
    this.errorMessage,
  });

  const BackendUrlValidationResult.valid({
    required Uri uri,
    required String normalizedUrl,
  }) : this._(uri: uri, normalizedUrl: normalizedUrl);

  const BackendUrlValidationResult.invalid(String errorMessage)
      : this._(errorMessage: errorMessage);

  bool get isValid =>
      uri != null && normalizedUrl != null && errorMessage == null;
}

/// Shared validator and normalizer for Omi Pixel backend URLs.
///
/// Enforces TLS (`https://` and `wss://`) for all remote hosts and permits
/// cleartext `http://` / `ws://` only for loopback hosts (`localhost`,
/// `127.0.0.1`, `::1`, `10.0.2.2`) in debug builds (`kDebugMode`).
class BackendUrlValidator {
  BackendUrlValidator._();

  static const Set<String> debugLoopbackHosts = {
    'localhost',
    '127.0.0.1',
    '::1',
    '10.0.2.2',
  };

  /// Returns `true` when [host] is an allowed local debug loopback host.
  static bool isLoopbackHost(String host) {
    var normalized = host.trim().toLowerCase();
    if (normalized.startsWith('[') && normalized.endsWith(']')) {
      normalized = normalized.substring(1, normalized.length - 1);
    }
    return debugLoopbackHosts.contains(normalized);
  }

  /// Validates and normalizes [rawUrl] as a backend base URL.
  ///
  /// Does not silently rewrite `http://` to `https://`.
  static BackendUrlValidationResult validate(
    String rawUrl, {
    bool isDebugMode = kDebugMode,
  }) {
    var trimmed = rawUrl.trim();
    if (trimmed.isEmpty) {
      return const BackendUrlValidationResult.invalid(
        'Please enter a backend URL.',
      );
    }

    while (trimmed.endsWith('/')) {
      trimmed = trimmed.substring(0, trimmed.length - 1);
    }
    if (trimmed.isEmpty) {
      return const BackendUrlValidationResult.invalid(
        'Please enter a valid https:// backend URL.',
      );
    }

    final uri = Uri.tryParse(trimmed);
    if (uri == null || !uri.hasScheme || uri.host.isEmpty) {
      return const BackendUrlValidationResult.invalid(
        'Enter a valid https:// backend URL.',
      );
    }

    if (uri.userInfo.isNotEmpty) {
      return const BackendUrlValidationResult.invalid(
        'Backend URL must not contain embedded credentials.',
      );
    }

    if (uri.hasQuery || uri.hasFragment) {
      return const BackendUrlValidationResult.invalid(
        'Backend URL must not include query parameters or fragments.',
      );
    }

    final scheme = uri.scheme.toLowerCase();
    if (scheme == 'https') {
      final normalizedUri = _normalizeUri(uri);
      return BackendUrlValidationResult.valid(
        uri: normalizedUri,
        normalizedUrl: normalizedUri.toString(),
      );
    }

    if (scheme == 'http') {
      if (isLoopbackHost(uri.host)) {
        if (isDebugMode) {
          final normalizedUri = _normalizeUri(uri);
          return BackendUrlValidationResult.valid(
            uri: normalizedUri,
            normalizedUrl: normalizedUri.toString(),
          );
        }
        return const BackendUrlValidationResult.invalid(
          'Cleartext http:// URLs are not allowed in release builds. Please use https://.',
        );
      }
      return const BackendUrlValidationResult.invalid(
        'Remote backend URLs must use https://. Cleartext http:// is only allowed for local debug hosts (localhost, 127.0.0.1, ::1, 10.0.2.2).',
      );
    }

    return const BackendUrlValidationResult.invalid(
      'Backend URL must use https://.',
    );
  }

  /// Returns the normalized backend URL if valid, or `null` if disallowed.
  static String? normalizeIfValid(
    String rawUrl, {
    bool isDebugMode = kDebugMode,
  }) {
    final result = validate(rawUrl, isDebugMode: isDebugMode);
    return result.isValid ? result.normalizedUrl : null;
  }

  /// Parses and validates [rawUrl], throwing a [FormatException] if disallowed.
  static Uri parseOrThrow(
    String rawUrl, {
    bool isDebugMode = kDebugMode,
  }) {
    final result = validate(rawUrl, isDebugMode: isDebugMode);
    if (!result.isValid || result.uri == null) {
      throw FormatException(result.errorMessage ?? 'Invalid backend URL.');
    }
    return result.uri!;
  }

  /// Validates [rawBaseUrl] and resolves [path] and optional [queryParameters].
  static Uri buildEndpointUri(
    String rawBaseUrl,
    String path, {
    Map<String, String>? queryParameters,
    bool isDebugMode = kDebugMode,
  }) {
    final baseUri = parseOrThrow(rawBaseUrl, isDebugMode: isDebugMode);
    final normalizedPath = path.startsWith('/') ? path : '/$path';
    final combinedPath = '${baseUri.path}$normalizedPath';
    return baseUri.replace(
      path: combinedPath,
      queryParameters:
          (queryParameters == null || queryParameters.isEmpty) ? null : queryParameters,
    );
  }

  /// Validates [rawBaseUrl] and builds a WebSocket URI (`wss://` for `https://`,
  /// or `ws://` only for debug-mode loopback `http://`).
  ///
  /// Throws a [FormatException] for disallowed `http://` or invalid URLs.
  static Uri buildWebSocketUri(
    String rawBaseUrl,
    String path, {
    Map<String, String>? queryParameters,
    bool isDebugMode = kDebugMode,
  }) {
    final baseUri = parseOrThrow(rawBaseUrl, isDebugMode: isDebugMode);
    final wsScheme = baseUri.scheme == 'https' ? 'wss' : 'ws';
    final normalizedPath = path.startsWith('/') ? path : '/$path';
    final combinedPath = '${baseUri.path}$normalizedPath';
    return baseUri.replace(
      scheme: wsScheme,
      path: combinedPath,
      queryParameters:
          (queryParameters == null || queryParameters.isEmpty) ? null : queryParameters,
    );
  }

  static Uri _normalizeUri(Uri uri) {
    var cleanPath = uri.path;
    while (cleanPath.endsWith('/')) {
      cleanPath = cleanPath.substring(0, cleanPath.length - 1);
    }
    return uri.replace(
      scheme: uri.scheme.toLowerCase(),
      host: uri.host.toLowerCase(),
      path: cleanPath,
    );
  }
}
