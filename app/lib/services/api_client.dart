import 'dart:convert';
import 'dart:io';
import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;

import '../models/backend_access_status.dart';
import '../models/segment.dart';
import '../models/session.dart';
import 'app_http_client.dart';
import 'auth_service.dart';
import 'backend_url_validator.dart';
import 'diagnostic_log_service.dart';
import 'settings_service.dart';

/// Result of uploading session WAV audio to Cloud Run for diarization.
class AudioUploadResult {
  final Session? session;
  final int? statusCode;
  final String? error;

  const AudioUploadResult({
    this.session,
    this.statusCode,
    this.error,
  });

  bool get isSuccess => session != null;
}

class ApiClient {
  static final ApiClient instance = ApiClient._();
  ApiClient._();

  http.Client get httpClient => AppHttpClient.instance;

  String get _baseUrl => SettingsService.instance.cloudRunUrl;

  bool get isConfigured => _baseUrl.isNotEmpty;

  Future<Map<String, String>> _authHeaders([
    Map<String, String>? extra,
    bool forceRefresh = false,
    Future<String?> Function({bool forceRefresh})? tokenProvider,
  ]) async {
    final headers = <String, String>{};
    if (extra != null) {
      headers.addAll(extra);
    }
    final getToken = tokenProvider ??
        ({bool forceRefresh = false}) =>
            AuthService.instance.getIdToken(forceRefresh: forceRefresh);
    final token = await getToken(forceRefresh: forceRefresh);
    if (token != null && token.isNotEmpty) {
      headers['Authorization'] = 'Bearer $token';
    }
    return headers;
  }

  /// Sends an HTTP request with Firebase ID token headers and retries once
  /// with `forceRefresh: true` if the backend responds with HTTP 401.
  Future<http.Response> _sendWithAuthRetry(
    String operation,
    Future<http.Response> Function(Map<String, String> headers) send, {
    Map<String, String>? extraHeaders,
    Future<String?> Function({bool forceRefresh})? tokenProvider,
  }) async {
    var headers = await _authHeaders(extraHeaders, false, tokenProvider);
    var resp = await send(headers);
    if (resp.statusCode == 401) {
      DiagnosticLogService.instance.warn(
        'ApiClient',
        '$operation received HTTP 401; refreshing Firebase token and retrying once.',
      );
      headers = await _authHeaders(extraHeaders, true, tokenProvider);
      resp = await send(headers);
    }
    return resp;
  }

  /// Classifies an HTTP response into a typed [BackendAccessStatus].
  @visibleForTesting
  static BackendAccessStatus classifyHttpResponse(
    http.Response resp, {
    String? email,
  }) {
    final trimmedEmail =
        (email != null && email.trim().isNotEmpty) ? email.trim() : null;

    // Fast path: 2xx responses contain normal API payloads, not error envelopes;
    // avoid double-decoding JSON bodies on the UI isolate before callers parse them.
    if (resp.statusCode >= 200 && resp.statusCode < 300) {
      return BackendAccessStatus.authorized(
        statusCode: resp.statusCode,
        email: trimmedEmail,
      );
    }

    final extractedMessage = BackendAccessStatus.extractErrorMessage(resp.body);
    final resolvedEmail =
        trimmedEmail ?? BackendAccessStatus.extractEmailFromMessage(extractedMessage);
    if (resp.statusCode == 401) {
      return BackendAccessStatus.unauthenticated(
        statusCode: 401,
        email: resolvedEmail,
        message: extractedMessage ??
            'Authentication required (HTTP 401). Please sign in again.',
      );
    }
    if (resp.statusCode == 403) {
      return BackendAccessStatus.forbidden(
        statusCode: 403,
        email: resolvedEmail,
        message: extractedMessage ??
            'Access denied (HTTP 403). Your account is not on the authorized users allowlist.',
      );
    }
    return BackendAccessStatus.networkError(
      statusCode: resp.statusCode,
      email: resolvedEmail,
      message: extractedMessage ?? 'Backend returned HTTP ${resp.statusCode}.',
    );
  }

  Future<Session?> createSession(Session session) async {
    final result = await createSessionDetailed(session);
    return result.data;
  }

  /// Creates a session on the backend, retrying once on HTTP 401 with a forced
  /// token refresh and returning a typed [ApiResult].
  Future<ApiResult<Session>> createSessionDetailed(
    Session session, {
    @visibleForTesting String? baseUrlOverride,
    @visibleForTesting Future<String?> Function({bool forceRefresh})? tokenProvider,
    @visibleForTesting
    Future<http.Response> Function(
      Uri url, {
      Map<String, String>? headers,
      Object? body,
    })? httpPost,
    @visibleForTesting String? emailOverride,
  }) async {
    final baseUrl = baseUrlOverride ?? _baseUrl;
    if (baseUrl.isEmpty) {
      return const ApiResult<Session>(
        accessStatus: BackendAccessStatus.unknown(
          message: 'Cloud Run URL is not configured.',
        ),
      );
    }

    final email = emailOverride ?? AuthService.instance.currentUser?.email;
    final validation = BackendUrlValidator.validate(baseUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      return ApiResult<Session>(
        accessStatus: BackendAccessStatus.networkError(
          email: email,
          message: validation.errorMessage ?? 'Invalid backend URL.',
        ),
      );
    }

    try {
      final url = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/sessions',
      );
      final body = jsonEncode({
        'id': session.id,
        'device_id': session.deviceId,
        'title': session.title,
        'language': session.language,
        'transcription_mode': session.transcriptionMode,
        'started_at': session.startedAt.toUtc().toIso8601String(),
      });
      final postFn = httpPost ??
          (Uri u, {Map<String, String>? headers, Object? body}) =>
              httpClient.post(u, headers: headers, body: body);

      final resp = await _sendWithAuthRetry(
        'createSession',
        (headers) => postFn(url, headers: headers, body: body),
        extraHeaders: const {'Content-Type': 'application/json'},
        tokenProvider: tokenProvider,
      );

      final accessStatus = classifyHttpResponse(resp, email: email);
      if (resp.statusCode == 200 || resp.statusCode == 201) {
        return ApiResult<Session>(
          data: Session.fromJson(jsonDecode(resp.body) as Map<String, dynamic>),
          accessStatus: accessStatus,
        );
      }
      debugPrint(
        '[ApiClient] createSession failed: HTTP ${resp.statusCode} ${accessStatus.message ?? ''}',
      );
      return ApiResult<Session>(accessStatus: accessStatus);
    } catch (e) {
      debugPrint('[ApiClient] createSession error: $e');
      return ApiResult<Session>(
        accessStatus: BackendAccessStatus.networkError(
          email: email,
          message: 'Failed to create session: $e',
        ),
      );
    }
  }

  Future<Session?> uploadAudio(String sessionId, Uint8List wavBytes, {bool? summary}) async {
    final result = await uploadAudioDetailed(sessionId, wavBytes: wavBytes, summary: summary);
    return result.session;
  }

  Future<AudioUploadResult> uploadAudioFile(
    String sessionId,
    File wavFile, {
    bool? summary,
    String? mode,
  }) {
    return uploadAudioDetailed(
      sessionId,
      wavFile: wavFile,
      summary: summary,
      mode: mode,
    );
  }

  /// Uploads WAV audio (from [wavFile] or [wavBytes]) to `POST /api/sessions/{id}/audio`.
  ///
  /// Retries once with `forceRefresh: true` on HTTP 401 so expired Firebase ID
  /// tokens do not cause audio loss after long recordings.
  @visibleForTesting
  Future<AudioUploadResult> uploadAudioDetailed(
    String sessionId, {
    File? wavFile,
    Uint8List? wavBytes,
    bool? summary,
    String? summaryModel,
    String? mode,
    String? baseUrlOverride,
    Future<String?> Function({bool forceRefresh})? tokenProvider,
    Future<http.Response> Function(http.MultipartRequest req)? sendRequest,
  }) async {
    final baseUrl = baseUrlOverride ?? _baseUrl;
    if (baseUrl.isEmpty) {
      return const AudioUploadResult(error: 'Cloud Run URL is not configured.');
    }
    final validation = BackendUrlValidator.validate(baseUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      return AudioUploadResult(
        error: validation.errorMessage ?? 'Invalid backend URL.',
      );
    }
    if (wavFile == null && wavBytes == null) {
      return const AudioUploadResult(error: 'No WAV audio provided for upload.');
    }

    final shouldSummarize = summary ?? SettingsService.instance.generateSummary;
    final selectedSummaryModel =
        (summaryModel ?? SettingsService.instance.summaryModel).trim();
    final selectedMode = mode ?? SettingsService.instance.liveTranscriptionMode;
    final url = BackendUrlValidator.buildEndpointUri(
      validation.normalizedUrl!,
      '/api/sessions/$sessionId/audio',
      queryParameters: {
        'summary': '$shouldSummarize',
        if (!SettingsService.isServerDefaultModelValue(selectedSummaryModel))
          'summary_model': selectedSummaryModel,
        'mode': selectedMode,
      },
    );
    final getToken = tokenProvider ?? ({bool forceRefresh = false}) => AuthService.instance.getIdToken(forceRefresh: forceRefresh);
    final doSend = sendRequest ??
        (http.MultipartRequest req) async {
          final streamedResp =
              await httpClient.send(req).timeout(const Duration(minutes: 3));
          return http.Response.fromStream(streamedResp)
              .timeout(const Duration(minutes: 3));
        };

    Future<http.Response> attempt({required bool forceRefresh}) async {
      final req = http.MultipartRequest('POST', url);
      final token = await getToken(forceRefresh: forceRefresh);
      if (token != null && token.isNotEmpty) {
        req.headers['Authorization'] = 'Bearer $token';
      }
      if (wavFile != null) {
        req.files.add(await http.MultipartFile.fromPath(
          'audio',
          wavFile.path,
          filename: 'session_$sessionId.wav',
        ));
      } else {
        req.files.add(http.MultipartFile.fromBytes(
          'audio',
          wavBytes!,
          filename: 'session_$sessionId.wav',
        ));
      }
      return doSend(req);
    }

    final stopwatch = Stopwatch()..start();
    int payloadBytes = wavBytes?.length ?? 0;
    if (wavFile != null) {
      try {
        payloadBytes = await wavFile.length();
      } catch (_) {}
    }

    DiagnosticLogService.instance.info(
      'ApiClient',
      'Upload started: session=$sessionId bytes=$payloadBytes mode=$selectedMode summary=$shouldSummarize',
    );

    try {
      var resp = await attempt(forceRefresh: false);
      if (resp.statusCode == 401) {
        DiagnosticLogService.instance.warn(
          'ApiClient',
          'Upload HTTP 401 for $sessionId after ${stopwatch.elapsedMilliseconds}ms; refreshing Firebase token and retrying once.',
        );
        resp = await attempt(forceRefresh: true);
      }

      if (resp.statusCode == 200 || resp.statusCode == 202) {
        final session = Session.fromJson(jsonDecode(resp.body) as Map<String, dynamic>);
        DiagnosticLogService.instance.info(
          'ApiClient',
          'Upload succeeded: session=$sessionId status=${resp.statusCode} bytes=$payloadBytes elapsedMs=${stopwatch.elapsedMilliseconds}',
        );
        return AudioUploadResult(session: session, statusCode: resp.statusCode);
      }

      final bodyPreview = resp.body.length > 200 ? '${resp.body.substring(0, 200)}...' : resp.body;
      final errMsg = 'Upload failed (HTTP ${resp.statusCode}): $bodyPreview';
      DiagnosticLogService.instance.error(
        'ApiClient',
        'Upload failed: session=$sessionId status=${resp.statusCode} bytes=$payloadBytes elapsedMs=${stopwatch.elapsedMilliseconds} body=$bodyPreview',
      );
      return AudioUploadResult(statusCode: resp.statusCode, error: errMsg);
    } catch (e, st) {
      final errMsg = 'Upload error: $e';
      DiagnosticLogService.instance.error(
        'ApiClient',
        'Upload exception: session=$sessionId bytes=$payloadBytes elapsedMs=${stopwatch.elapsedMilliseconds} type=${e.runtimeType}',
        e,
        st,
      );
      return AudioUploadResult(error: errMsg);
    }
  }

  Future<List<Session>> listSessions() async {
    final result = await listSessionsDetailed();
    return result.data ?? [];
  }

  /// Lists sessions from `GET /api/sessions`, retrying once on HTTP 401 with a
  /// forced Firebase token refresh and returning a typed [ApiResult].
  Future<ApiResult<List<Session>>> listSessionsDetailed({
    @visibleForTesting String? baseUrlOverride,
    @visibleForTesting Future<String?> Function({bool forceRefresh})? tokenProvider,
    @visibleForTesting
    Future<http.Response> Function(Uri url, {Map<String, String>? headers})? httpGet,
    @visibleForTesting String? emailOverride,
  }) async {
    final baseUrl = baseUrlOverride ?? _baseUrl;
    if (baseUrl.isEmpty) {
      return const ApiResult<List<Session>>(
        accessStatus: BackendAccessStatus.unknown(
          message: 'Cloud Run URL is not configured.',
        ),
      );
    }

    final email = emailOverride ?? AuthService.instance.currentUser?.email;
    final validation = BackendUrlValidator.validate(baseUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      return ApiResult<List<Session>>(
        accessStatus: BackendAccessStatus.networkError(
          email: email,
          message: validation.errorMessage ?? 'Invalid backend URL.',
        ),
      );
    }

    try {
      final url = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/sessions',
      );
      final getFn = httpGet ??
          (Uri u, {Map<String, String>? headers}) =>
              httpClient.get(u, headers: headers).timeout(const Duration(seconds: 10));

      final resp = await _sendWithAuthRetry(
        'listSessions',
        (headers) => getFn(url, headers: headers),
        tokenProvider: tokenProvider,
      );

      final accessStatus = classifyHttpResponse(resp, email: email);
      if (resp.statusCode == 200) {
        final list = jsonDecode(resp.body) as List<dynamic>;
        return ApiResult<List<Session>>(
          data: list.map((s) => Session.fromJson(s as Map<String, dynamic>)).toList(),
          accessStatus: accessStatus,
        );
      }
      debugPrint(
        '[ApiClient] listSessions failed: HTTP ${resp.statusCode} ${accessStatus.message ?? ''}',
      );
      return ApiResult<List<Session>>(accessStatus: accessStatus);
    } catch (e) {
      debugPrint('[ApiClient] listSessions error: $e');
      return ApiResult<List<Session>>(
        accessStatus: BackendAccessStatus.networkError(
          email: email,
          message: 'Failed to load sessions: $e',
        ),
      );
    }
  }

  Future<Session?> getSession(String sessionId) async {
    final result = await getSessionDetailed(sessionId);
    return result.data;
  }

  /// Fetches a single session from `GET /api/sessions/{id}`, retrying once on
  /// HTTP 401 with a forced token refresh and returning a typed [ApiResult].
  Future<ApiResult<Session>> getSessionDetailed(
    String sessionId, {
    @visibleForTesting String? baseUrlOverride,
    @visibleForTesting Future<String?> Function({bool forceRefresh})? tokenProvider,
    @visibleForTesting
    Future<http.Response> Function(Uri url, {Map<String, String>? headers})? httpGet,
    @visibleForTesting String? emailOverride,
  }) async {
    final baseUrl = baseUrlOverride ?? _baseUrl;
    if (baseUrl.isEmpty) {
      return const ApiResult<Session>(
        accessStatus: BackendAccessStatus.unknown(
          message: 'Cloud Run URL is not configured.',
        ),
      );
    }

    final email = emailOverride ?? AuthService.instance.currentUser?.email;
    final validation = BackendUrlValidator.validate(baseUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      return ApiResult<Session>(
        accessStatus: BackendAccessStatus.networkError(
          email: email,
          message: validation.errorMessage ?? 'Invalid backend URL.',
        ),
      );
    }

    try {
      final url = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/sessions/$sessionId',
      );
      final getFn = httpGet ??
          (Uri u, {Map<String, String>? headers}) =>
              httpClient.get(u, headers: headers).timeout(const Duration(seconds: 10));

      final resp = await _sendWithAuthRetry(
        'getSession($sessionId)',
        (headers) => getFn(url, headers: headers),
        tokenProvider: tokenProvider,
      );

      final accessStatus = classifyHttpResponse(resp, email: email);
      if (resp.statusCode == 200) {
        return ApiResult<Session>(
          data: Session.fromJson(jsonDecode(resp.body) as Map<String, dynamic>),
          accessStatus: accessStatus,
        );
      }
      debugPrint(
        '[ApiClient] getSession($sessionId) failed: HTTP ${resp.statusCode} ${accessStatus.message ?? ''}',
      );
      return ApiResult<Session>(accessStatus: accessStatus);
    } catch (e) {
      debugPrint('[ApiClient] getSession($sessionId) error: $e');
      return ApiResult<Session>(
        accessStatus: BackendAccessStatus.networkError(
          email: email,
          message: 'Failed to fetch session: $e',
        ),
      );
    }
  }

  Future<bool> saveSegments(
    String sessionId,
    List<Segment> segments, {
    String title = '',
    String summary = '',
    String? status,
  }) async {
    final result = await saveSegmentsDetailed(
      sessionId,
      segments,
      title: title,
      summary: summary,
      status: status,
    );
    return result.data == true;
  }

  /// Saves session segments to `POST /api/sessions/{id}/segments`, retrying
  /// once on HTTP 401 with a forced token refresh and returning a typed [ApiResult].
  Future<ApiResult<bool>> saveSegmentsDetailed(
    String sessionId,
    List<Segment> segments, {
    String title = '',
    String summary = '',
    String? status,
    @visibleForTesting String? baseUrlOverride,
    @visibleForTesting Future<String?> Function({bool forceRefresh})? tokenProvider,
    @visibleForTesting
    Future<http.Response> Function(
      Uri url, {
      Map<String, String>? headers,
      Object? body,
    })? httpPost,
    @visibleForTesting String? emailOverride,
  }) async {
    final baseUrl = baseUrlOverride ?? _baseUrl;
    if (baseUrl.isEmpty) {
      return const ApiResult<bool>(
        data: false,
        accessStatus: BackendAccessStatus.unknown(
          message: 'Cloud Run URL is not configured.',
        ),
      );
    }

    final email = emailOverride ?? AuthService.instance.currentUser?.email;
    final validation = BackendUrlValidator.validate(baseUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      return ApiResult<bool>(
        data: false,
        accessStatus: BackendAccessStatus.networkError(
          email: email,
          message: validation.errorMessage ?? 'Invalid backend URL.',
        ),
      );
    }

    try {
      final url = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/sessions/$sessionId/segments',
      );
      final payload = <String, dynamic>{
        'title': title,
        'summary': summary,
        'segments': segments.map((s) => s.toJson()).toList(),
      };
      if (status != null && status.isNotEmpty) {
        payload['status'] = status;
      }
      final body = jsonEncode(payload);
      final postFn = httpPost ??
          (Uri u, {Map<String, String>? headers, Object? body}) =>
              httpClient.post(u, headers: headers, body: body);

      final resp = await _sendWithAuthRetry(
        'saveSegments($sessionId)',
        (headers) => postFn(url, headers: headers, body: body),
        extraHeaders: const {'Content-Type': 'application/json'},
        tokenProvider: tokenProvider,
      );

      final accessStatus = classifyHttpResponse(resp, email: email);
      if (resp.statusCode == 200) {
        return ApiResult<bool>(data: true, accessStatus: accessStatus);
      }
      debugPrint(
        '[ApiClient] saveSegments failed: HTTP ${resp.statusCode} ${accessStatus.message ?? ''}',
      );
      return ApiResult<bool>(data: false, accessStatus: accessStatus);
    } catch (e) {
      debugPrint('[ApiClient] saveSegments error: $e');
      return ApiResult<bool>(
        data: false,
        accessStatus: BackendAccessStatus.networkError(
          email: email,
          message: 'Failed to save segments: $e',
        ),
      );
    }
  }

  /// Requests backend reprocessing of an already-stored session WAV in GCS.
  Future<AudioUploadResult> reprocessSession(
    String sessionId, {
    bool? summary,
    String? summaryModel,
    @visibleForTesting String? baseUrlOverride,
    @visibleForTesting Future<String?> Function({bool forceRefresh})? tokenProvider,
    @visibleForTesting
    Future<http.Response> Function(Uri url, {Map<String, String>? headers})? httpPost,
  }) async {
    final baseUrl = baseUrlOverride ?? _baseUrl;
    if (baseUrl.isEmpty) {
      return const AudioUploadResult(error: 'Cloud Run URL is not configured.');
    }
    final validation = BackendUrlValidator.validate(baseUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      return AudioUploadResult(
        error: validation.errorMessage ?? 'Invalid backend URL.',
      );
    }
    final shouldSummarize = summary ?? SettingsService.instance.generateSummary;
    final selectedSummaryModel =
        (summaryModel ?? SettingsService.instance.summaryModel).trim();
    try {
      final url = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/sessions/$sessionId/reprocess',
        queryParameters: {
          'summary': '$shouldSummarize',
          if (!SettingsService.isServerDefaultModelValue(selectedSummaryModel))
            'summary_model': selectedSummaryModel,
        },
      );
      final postFn = httpPost ??
          (Uri u, {Map<String, String>? headers}) =>
              httpClient.post(u, headers: headers).timeout(const Duration(minutes: 3));
      final resp = await _sendWithAuthRetry(
        'reprocessSession($sessionId)',
        (headers) => postFn(url, headers: headers),
        tokenProvider: tokenProvider,
      );
      if (resp.statusCode == 200 || resp.statusCode == 202) {
        return AudioUploadResult(
          session: Session.fromJson(jsonDecode(resp.body) as Map<String, dynamic>),
          statusCode: resp.statusCode,
        );
      }
      final detail = BackendAccessStatus.extractErrorMessage(resp.body);
      final String errorMessage;
      if (resp.statusCode == 429) {
        errorMessage = detail != null
            ? 'Too many retry requests (HTTP 429): $detail'
            : 'Too many retry requests (HTTP 429). Please wait a moment and try again.';
      } else if (resp.statusCode == 401) {
        errorMessage = detail != null
            ? 'Authentication required (HTTP 401): $detail'
            : 'Authentication required (HTTP 401). Please sign in again.';
      } else if (resp.statusCode == 403) {
        errorMessage = detail != null
            ? 'Access denied (HTTP 403): $detail'
            : 'Access denied (HTTP 403). Your account is not authorized to retry this session.';
      } else {
        errorMessage = detail != null
            ? 'Reprocess failed (HTTP ${resp.statusCode}): $detail'
            : 'Reprocess failed (HTTP ${resp.statusCode})';
      }
      return AudioUploadResult(
        statusCode: resp.statusCode,
        error: errorMessage,
      );
    } catch (e) {
      return AudioUploadResult(error: 'Reprocess error: $e');
    }
  }

  /// Deletes a session, its segments, and its stored GCS audio on the backend.
  Future<bool> deleteSession(
    String sessionId, {
    @visibleForTesting String? baseUrlOverride,
    @visibleForTesting Future<String?> Function({bool forceRefresh})? tokenProvider,
    @visibleForTesting
    Future<http.Response> Function(Uri url, {Map<String, String>? headers})? httpDelete,
  }) async {
    final baseUrl = baseUrlOverride ?? _baseUrl;
    if (baseUrl.isEmpty) return true;
    final validation = BackendUrlValidator.validate(baseUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      debugPrint(
        '[ApiClient] deleteSession($sessionId) blocked: ${validation.errorMessage}',
      );
      return false;
    }
    try {
      final url = BackendUrlValidator.buildEndpointUri(
        validation.normalizedUrl!,
        '/api/sessions/$sessionId',
      );
      final deleteFn = httpDelete ??
          (Uri u, {Map<String, String>? headers}) =>
              httpClient.delete(u, headers: headers).timeout(const Duration(seconds: 15));
      final resp = await _sendWithAuthRetry(
        'deleteSession($sessionId)',
        (headers) => deleteFn(url, headers: headers),
        tokenProvider: tokenProvider,
      );
      if (resp.statusCode == 200 || resp.statusCode == 404) {
        return true;
      }
      debugPrint('[ApiClient] deleteSession($sessionId) failed: HTTP ${resp.statusCode}');
      return false;
    } catch (e) {
      debugPrint('[ApiClient] deleteSession($sessionId) error: $e');
      return false;
    }
  }
}
