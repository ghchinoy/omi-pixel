import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;

/// Shared persistent [http.Client] pool used across Flutter services so
/// sequential requests to Cloud Run reuse keep-alive TCP/TLS sockets instead
/// of tearing down and re-handshaking connections on every call.
class AppHttpClient {
  AppHttpClient._();

  static http.Client _client = http.Client();

  /// Returns the shared persistent [http.Client] instance.
  static http.Client get instance => _client;

  /// Replaces the shared client for unit/widget tests to verify connection
  /// pooling and inspect requests without touching the network.
  @visibleForTesting
  static void setClientForTesting(http.Client client) {
    _client = client;
  }

  /// Resets the shared client back to a fresh default [http.Client].
  @visibleForTesting
  static void resetForTesting({bool closeCurrent = false}) {
    if (closeCurrent) {
      _client.close();
    }
    _client = http.Client();
  }
}
