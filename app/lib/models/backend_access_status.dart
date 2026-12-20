import 'dart:convert';

/// High-level backend authentication and allowlist authorization state.
enum BackendAccessState {
  unknown,
  authorized,
  unauthenticated,
  forbidden,
  networkError,
}

/// Typed status describing the outcome of an authenticated backend request or
/// live WebSocket upgrade check.
class BackendAccessStatus {
  final BackendAccessState state;
  final int? statusCode;
  final String? email;
  final String? message;

  const BackendAccessStatus({
    required this.state,
    this.statusCode,
    this.email,
    this.message,
  });

  const BackendAccessStatus.unknown({this.email, this.message})
      : state = BackendAccessState.unknown,
        statusCode = null;

  const BackendAccessStatus.authorized({
    this.statusCode = 200,
    this.email,
    this.message,
  }) : state = BackendAccessState.authorized;

  const BackendAccessStatus.unauthenticated({
    this.statusCode,
    this.email,
    this.message,
  }) : state = BackendAccessState.unauthenticated;

  const BackendAccessStatus.forbidden({
    this.statusCode = 403,
    this.email,
    this.message,
  }) : state = BackendAccessState.forbidden;

  const BackendAccessStatus.networkError({
    this.statusCode,
    this.email,
    this.message,
  }) : state = BackendAccessState.networkError;

  bool get isUnknown => state == BackendAccessState.unknown;
  bool get isAuthorized => state == BackendAccessState.authorized;
  bool get isUnauthenticated => state == BackendAccessState.unauthenticated;
  bool get isForbidden => state == BackendAccessState.forbidden;
  bool get isNetworkError => state == BackendAccessState.networkError;
  bool get isAuthBlocked => isUnauthenticated || isForbidden;

  /// CLI command matching the web dashboard's Access Denied view
  /// (`service/web/templates.go`).
  String get authorizeCommand {
    final trimmed = email?.trim() ?? '';
    return 'make authorize EMAIL=${trimmed.isNotEmpty ? trimmed : 'you@gmail.com'}';
  }

  /// Extracts a human-readable error message from a backend JSON response body
  /// (e.g. `{"error": "..."}`), without ever exposing raw tokens.
  static String? extractErrorMessage(String body) {
    final trimmed = body.trim();
    if (trimmed.isEmpty) return null;
    try {
      final decoded = jsonDecode(trimmed);
      if (decoded is Map<String, dynamic>) {
        final err = decoded['error'];
        if (err is String && err.trim().isNotEmpty) {
          return err.trim();
        }
      }
    } catch (_) {}
    return trimmed.length > 200 ? '${trimmed.substring(0, 200)}...' : trimmed;
  }

  /// Attempts to extract the caller's email from a backend HTTP 403 message
  /// such as `Forbidden: account "user@example.com" is not on the authorized users allowlist`.
  static String? extractEmailFromMessage(String? message) {
    if (message == null || message.isEmpty) return null;
    final match = RegExp(r'account\s+"([^"\s]+@[^"\s]+)"').firstMatch(message);
    return match?.group(1);
  }

  @override
  bool operator ==(Object other) {
    if (identical(this, other)) return true;
    return other is BackendAccessStatus &&
        other.state == state &&
        other.statusCode == statusCode &&
        other.email == email &&
        other.message == message;
  }

  @override
  int get hashCode => Object.hash(state, statusCode, email, message);

  @override
  String toString() =>
      'BackendAccessStatus(state: $state, statusCode: $statusCode, email: $email, message: $message)';
}

/// Typed wrapper returned by detailed [ApiClient] methods containing both the
/// parsed payload (when authorized) and the [BackendAccessStatus].
class ApiResult<T> {
  final T? data;
  final BackendAccessStatus accessStatus;

  const ApiResult({
    this.data,
    required this.accessStatus,
  });

  bool get isSuccess => accessStatus.isAuthorized;
}
