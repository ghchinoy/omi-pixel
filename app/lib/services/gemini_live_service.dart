import 'dart:async';
import 'dart:collection';
import 'dart:convert';
import 'dart:math' as math;
import 'dart:typed_data';
import 'package:flutter/foundation.dart';
import 'package:web_socket_channel/io.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import '../models/backend_access_status.dart';
import 'auth_service.dart';
import 'backend_url_validator.dart';
import 'diagnostic_log_service.dart';

/// Live transcription preview WebSocket lifecycle state (distinct from BLE audio capture health).
enum LiveTranscriptionState {
  disabled,
  connecting,
  connected,
  reconnecting,
  paused,
  authError,
}

class LiveTranscriptEvent {
  final String text;
  final bool isTurnComplete;
  final double timestamp;

  LiveTranscriptEvent({
    required this.text,
    this.isTurnComplete = false,
    required this.timestamp,
  });
}

typedef LiveWebSocketChannelFactory = WebSocketChannel Function(
  Uri uri,
  Map<String, dynamic>? headers,
);

typedef LiveIdTokenProvider = Future<String?> Function({bool forceRefresh});

class GeminiLiveService {
  static const List<Duration> defaultReconnectDelays = [
    Duration(seconds: 1),
    Duration(seconds: 2),
    Duration(seconds: 4),
    Duration(seconds: 8),
    Duration(seconds: 15),
    Duration(seconds: 30),
  ];

  // Rotate cleanly before Vertex AI Live API's ~10-minute session duration ceiling.
  static const Duration defaultSessionRotationInterval = Duration(minutes: 9);

  // Send a 100ms zero-PCM keepalive during long Omi VAD quiet stretches so upstream
  // WebSockets do not idle-timeout while the user is paused.
  static const Duration defaultKeepaliveInterval = Duration(seconds: 20);

  // Batch live WebSocket PCM frames to 300ms (9,600 B @ 16kHz 16-bit mono) to cut
  // Base64/JSON/Wi-Fi TX packet overhead ~3x while preserving low caption latency.
  static const int defaultMinBytesToSend = 9600; // ~300ms of 16kHz 16-bit mono
  static const int _keepaliveBytes = 3200; // ~100ms zero-PCM keepalive frame
  static const int _maxFlushFrameBytes = 16000; // ~500ms of 16kHz 16-bit mono
  // Bounded pre-connect PCM ring buffer cap: 320,000 bytes == 10s of 16kHz 16-bit mono PCM.
  static const int defaultMaxPreConnectBufferBytes = 320000;
  // Conservative on-device DC-removed AC-RMS silence gate (~-45 dBFS floor) with
  // stationary noise-floor adaptation and 2s hangover so trailing silence reaches
  // Vertex AI for clean turn-completion while quiet stretches idle on the 20s
  // keepalive (local WAV recording remains 100% lossless).
  static const double defaultSilenceRmsThreshold = 180.0;
  static const double defaultAdaptiveNoiseMargin = 2.2;
  static const double defaultMaxAdaptiveFloorRms = 800.0;
  static const Duration defaultSilenceHangover = Duration(seconds: 2);
  static final String _silenceKeepaliveBase64 = base64Encode(Uint8List(_keepaliveBytes));

  final LiveWebSocketChannelFactory? _channelFactory;
  final LiveIdTokenProvider? _tokenProvider;
  final List<Duration> _reconnectDelays;
  final Duration _sessionRotationInterval;
  final Duration _keepaliveInterval;
  final int _maxPreConnectBufferBytes;
  final int _minBytesToSend;
  final bool _enableSilenceGating;
  final double _silenceRmsThreshold;
  final double _adaptiveNoiseMargin;
  final double _maxAdaptiveFloorRms;
  final Duration _silenceHangover;
  final DateTime Function() _clock;

  GeminiLiveService({
    LiveWebSocketChannelFactory? channelFactory,
    LiveIdTokenProvider? tokenProvider,
    List<Duration> reconnectDelays = defaultReconnectDelays,
    Duration sessionRotationInterval = defaultSessionRotationInterval,
    Duration keepaliveInterval = defaultKeepaliveInterval,
    int maxPreConnectBufferBytes = defaultMaxPreConnectBufferBytes,
    int minBytesToSend = defaultMinBytesToSend,
    bool enableSilenceGating = true,
    double silenceRmsThreshold = defaultSilenceRmsThreshold,
    double adaptiveNoiseMargin = defaultAdaptiveNoiseMargin,
    double maxAdaptiveFloorRms = defaultMaxAdaptiveFloorRms,
    Duration silenceHangover = defaultSilenceHangover,
    @visibleForTesting DateTime Function()? clock,
  })  : _channelFactory = channelFactory,
        _tokenProvider = tokenProvider,
        _reconnectDelays = reconnectDelays.isEmpty ? defaultReconnectDelays : reconnectDelays,
        _sessionRotationInterval = sessionRotationInterval,
        _keepaliveInterval = keepaliveInterval,
        _maxPreConnectBufferBytes = maxPreConnectBufferBytes,
        _minBytesToSend = minBytesToSend > 0 ? minBytesToSend : defaultMinBytesToSend,
        _enableSilenceGating = enableSilenceGating,
        _silenceRmsThreshold = silenceRmsThreshold,
        _adaptiveNoiseMargin = adaptiveNoiseMargin > 1.0 ? adaptiveNoiseMargin : defaultAdaptiveNoiseMargin,
        _maxAdaptiveFloorRms = maxAdaptiveFloorRms > 0 ? maxAdaptiveFloorRms : defaultMaxAdaptiveFloorRms,
        _silenceHangover = silenceHangover,
        _clock = clock ?? DateTime.now;

  WebSocketChannel? _channel;
  StreamSubscription? _sub;

  final _transcriptController = StreamController<LiveTranscriptEvent>.broadcast();
  Stream<LiveTranscriptEvent> get transcriptStream => _transcriptController.stream;

  final _connectedController = StreamController<bool>.broadcast();
  Stream<bool> get connectedStream => _connectedController.stream;

  final _stateController = StreamController<LiveTranscriptionState>.broadcast();
  Stream<LiveTranscriptionState> get stateStream => _stateController.stream;

  final _authErrorController = StreamController<BackendAccessStatus?>.broadcast();
  Stream<BackendAccessStatus?> get authErrorStream => _authErrorController.stream;

  LiveTranscriptionState _state = LiveTranscriptionState.disabled;
  LiveTranscriptionState get state => _state;

  BackendAccessStatus? _authErrorStatus;
  BackendAccessStatus? get authErrorStatus => _authErrorStatus;

  bool _isConnected = false;
  bool get isConnected => _isConnected;

  bool _autoReconnectEnabled = false;
  bool _didAuthRetry = false;
  int _connectionToken = 0;
  int _reconnectAttempt = 0;
  Timer? _reconnectTimer;
  Timer? _rotationTimer;
  Timer? _keepaliveTimer;
  DateTime? _lastAudioSentAt;

  String _cloudRunUrl = '';
  String _language = 'en';
  String _mode = 'verbatim';
  String? _sessionId;

  final BytesBuilder _pcmBuilder = BytesBuilder();
  final Queue<Uint8List> _preConnectPcmBuffer = Queue<Uint8List>();
  int _preConnectBufferedBytes = 0;
  int _preConnectDroppedBytes = 0;
  bool _preConnectOverflowLogged = false;
  int _sentChunksCount = 0;
  int _gatedSilenceChunksCount = 0;
  DateTime? _lastVoiceActivityAt;
  Uint8List? _preRollSilenceFrame;
  double _noiseFloorRms = 0.0;
  double? _prevFrameAcRms;
  double _lastFrameAcRms = 0.0;
  double _lastFrameDcMean = 0.0;

  @visibleForTesting
  int get reconnectAttempt => _reconnectAttempt;

  @visibleForTesting
  int get sentChunksCount => _sentChunksCount;

  @visibleForTesting
  int get gatedSilenceChunksCount => _gatedSilenceChunksCount;

  @visibleForTesting
  double get noiseFloorRms => _noiseFloorRms;

  @visibleForTesting
  double get currentSilenceThreshold => math.max(
        _silenceRmsThreshold,
        _noiseFloorRms * _adaptiveNoiseMargin,
      );

  /// Numeric-only diagnostics summary for SessionManager's periodic heartbeat log
  /// (never logs audio samples or transcript content).
  String get audioGateDiagnosticsSummary =>
      'gate(rms=${_lastFrameAcRms.toStringAsFixed(0)}'
      ' dc=${_lastFrameDcMean.toStringAsFixed(0)}'
      ' floor=${_noiseFloorRms.toStringAsFixed(0)}'
      ' thr=${currentSilenceThreshold.toStringAsFixed(0)}'
      ' sent=$_sentChunksCount'
      ' gated=$_gatedSilenceChunksCount)';

  @visibleForTesting
  int get preConnectBufferedBytes => _preConnectBufferedBytes;

  @visibleForTesting
  int get preConnectDroppedBytes => _preConnectDroppedBytes;

  /// Computes DC-removed (AC) RMS and DC mean over 16-bit signed little-endian mono PCM.
  /// Removing DC bias prevents MEMS microphone offset from defeating silence detection.
  @visibleForTesting
  static ({double acRms, double dcMean}) computePcm16Stats(Uint8List pcmBytes) {
    final sampleCount = pcmBytes.length ~/ 2;
    if (sampleCount == 0) return (acRms: 0.0, dcMean: 0.0);
    final data = ByteData.sublistView(pcmBytes);
    double sum = 0.0;
    for (int i = 0; i < sampleCount; i++) {
      sum += data.getInt16(i * 2, Endian.little);
    }
    final mean = sum / sampleCount;
    double sumSquares = 0.0;
    for (int i = 0; i < sampleCount; i++) {
      final centered = data.getInt16(i * 2, Endian.little) - mean;
      sumSquares += centered * centered;
    }
    return (acRms: math.sqrt(sumSquares / sampleCount), dcMean: mean);
  }

  /// Computes DC-removed (AC) root-mean-square amplitude over 16-bit signed little-endian PCM.
  @visibleForTesting
  static double computePcm16Rms(Uint8List pcmBytes) => computePcm16Stats(pcmBytes).acRms;

  void _resetSilenceGateState() {
    _preRollSilenceFrame = null;
    _lastVoiceActivityAt = null;
    _noiseFloorRms = 0.0;
    _prevFrameAcRms = null;
    _lastFrameAcRms = 0.0;
    _lastFrameDcMean = 0.0;
  }

  /// Builds the Cloud Run Live WebSocket proxy URI without embedding auth tokens in the query string.
  ///
  /// Enforces `wss://` for all remote hosts and permits `ws://` only for loopback
  /// hosts when [isDebugMode] is true. Throws a [FormatException] for disallowed URLs.
  @visibleForTesting
  static Uri buildLiveProxyUri(
    String cloudRunUrl, {
    String language = 'en',
    String mode = 'verbatim',
    String? sessionId,
    @visibleForTesting bool isDebugMode = kDebugMode,
  }) {
    final queryParams = <String, String>{};
    if (language.isNotEmpty) {
      queryParams['lang'] = language;
    }
    if (mode.isNotEmpty) {
      queryParams['mode'] = mode;
    }
    if (sessionId != null && sessionId.isNotEmpty) {
      queryParams['session'] = sessionId;
    }

    return BackendUrlValidator.buildWebSocketUri(
      cloudRunUrl,
      '/api/live',
      queryParameters: queryParams.isEmpty ? null : queryParams,
      isDebugMode: isDebugMode,
    );
  }

  /// Inspects a WebSocket upgrade exception or close reason for HTTP 401 or 403.
  @visibleForTesting
  static int? extractHttpAuthStatusCode(
    Object? error, {
    int? closeCode,
    String? closeReason,
  }) {
    final candidates = <String>[];
    if (error != null) {
      candidates.add(error.toString());
      if (error is WebSocketChannelException && error.inner != null) {
        candidates.add(error.inner.toString());
      }
    }
    if (closeReason != null && closeReason.isNotEmpty) {
      candidates.add(closeReason);
    }

    final statusRegex = RegExp(
      r'(?:(?:HTTP\s+status\s+code|status(?:\s+code)?)\s*[:=]\s*|HTTP(?:/\d+(?:\.\d+)?)?\s+)(401|403)\b|\b(401)\s+Unauthorized\b|\b(403)\s+Forbidden\b',
      caseSensitive: false,
    );
    for (final text in candidates) {
      final match = statusRegex.firstMatch(text);
      if (match != null) {
        final rawCode = match.group(1) ?? match.group(2) ?? match.group(3);
        final parsed = rawCode != null ? int.tryParse(rawCode) : null;
        if (parsed == 401 || parsed == 403) {
          return parsed;
        }
      }
    }
    return null;
  }

  void _setState(LiveTranscriptionState next) {
    if (_state == next) return;
    _state = next;
    _stateController.add(next);
  }

  void _setAuthError(BackendAccessStatus? status) {
    _authErrorStatus = status;
    _authErrorController.add(status);
  }

  void _clearPreConnectBuffer() {
    _preConnectPcmBuffer.clear();
    _preConnectBufferedBytes = 0;
    _preConnectDroppedBytes = 0;
    _preConnectOverflowLogged = false;
  }

  Future<bool> connect({
    required String cloudRunUrl,
    String language = 'en',
    String mode = 'verbatim',
    String? sessionId,
    bool autoReconnect = true,
  }) async {
    final validation = BackendUrlValidator.validate(cloudRunUrl);
    if (!validation.isValid || validation.normalizedUrl == null) {
      DiagnosticLogService.instance.warn(
        'GeminiLive',
        'Blocked Live Proxy connection due to invalid backend URL: ${validation.errorMessage}',
      );
      _autoReconnectEnabled = false;
      _clearPreConnectBuffer();
      _setAuthError(null);
      _setState(LiveTranscriptionState.disabled);
      return false;
    }

    // Synchronously advance the connection token, detach any prior socket, and
    // transition into `connecting` BEFORE the first await so incoming PCM chunks
    // are buffered immediately and a concurrent disconnect() cancels cleanly.
    final token = ++_connectionToken;
    _cancelActiveTimers();
    _isConnected = false;
    _connectedController.add(false);
    _pcmBuilder.clear();
    _resetSilenceGateState();
    _clearPreConnectBuffer();
    _sentChunksCount = 0;
    _gatedSilenceChunksCount = 0;
    _lastAudioSentAt = null;
    final oldSub = _sub;
    final oldChannel = _channel;
    _sub = null;
    _channel = null;

    _cloudRunUrl = validation.normalizedUrl!;
    _language = language;
    _mode = mode;
    _sessionId = sessionId;
    _autoReconnectEnabled = autoReconnect;
    _reconnectAttempt = 0;
    _didAuthRetry = false;
    _setAuthError(null);
    _setState(LiveTranscriptionState.connecting);

    if (oldSub != null) {
      await oldSub.cancel();
    }
    if (oldChannel != null) {
      await oldChannel.sink.close();
    }
    if (token != _connectionToken) {
      return false;
    }

    return _openSocket(isReconnect: false, existingToken: token);
  }

  Future<bool> _openSocket({
    required bool isReconnect,
    bool forceTokenRefresh = false,
    int? existingToken,
  }) async {
    final token = existingToken ?? ++_connectionToken;
    _cancelActiveTimers();

    final wsUri = buildLiveProxyUri(
      _cloudRunUrl,
      language: _language,
      mode: _mode,
      sessionId: _sessionId,
    );

    final headers = <String, dynamic>{};
    final forceRefresh = forceTokenRefresh || (isReconnect && _reconnectAttempt >= 2);
    final idToken = _tokenProvider != null
        ? await _tokenProvider(forceRefresh: forceRefresh)
        : await AuthService.instance.getIdToken(forceRefresh: forceRefresh);
    if (token != _connectionToken) {
      return false;
    }
    if (idToken != null && idToken.isNotEmpty) {
      headers['Authorization'] = 'Bearer $idToken';
    }

    WebSocketChannel? channel;
    try {
      _sentChunksCount = 0;
      _pcmBuilder.clear();
      _preRollSilenceFrame = null;
      DiagnosticLogService.instance.info(
        'GeminiLive',
        isReconnect
            ? 'Reconnecting to Cloud Run Live Proxy (attempt=$_reconnectAttempt, uri=$wsUri)...'
            : 'Connecting to Cloud Run Live Proxy ($wsUri)...',
      );

      channel = _channelFactory != null
          ? _channelFactory(wsUri, headers.isEmpty ? null : headers)
          : IOWebSocketChannel.connect(
              wsUri,
              headers: headers.isEmpty ? null : headers,
              pingInterval: const Duration(seconds: 20),
              connectTimeout: const Duration(seconds: 12),
            );
      _channel = channel;

      await channel.ready;
      if (token != _connectionToken) {
        if (identical(_channel, channel)) {
          _channel = null;
        }
        unawaited(channel.sink.close());
        return false;
      }

      DiagnosticLogService.instance.info('GeminiLive', 'Proxy WebSocket connected. Listening for events...');

      _sub = channel.stream.listen(
        (message) => _handleServerMessage(message, token),
        onError: (err) {
          if (token != _connectionToken) return;
          final code = _channel?.closeCode;
          final reason = _channel?.closeReason;
          DiagnosticLogService.instance.warn(
            'GeminiLive',
            'Proxy WebSocket error (sentChunks=$_sentChunksCount, closeCode=$code, reason=$reason): $err',
          );
          final authCode = extractHttpAuthStatusCode(
            err,
            closeCode: code,
            closeReason: reason,
          );
          if (authCode != null) {
            unawaited(_handleAuthRejection(token, authCode, err.toString()));
            return;
          }
          _handleUnexpectedDisconnect(token);
        },
        onDone: () {
          if (token != _connectionToken) return;
          final code = _channel?.closeCode;
          final reason = _channel?.closeReason;
          DiagnosticLogService.instance.warn(
            'GeminiLive',
            'Proxy WebSocket closed (sentChunks=$_sentChunksCount, closeCode=$code, reason=$reason)',
          );
          final authCode = extractHttpAuthStatusCode(
            null,
            closeCode: code,
            closeReason: reason,
          );
          if (authCode != null) {
            unawaited(_handleAuthRejection(token, authCode, reason ?? ''));
            return;
          }
          _handleUnexpectedDisconnect(token);
        },
        cancelOnError: true,
      );

      return true;
    } catch (e) {
      if (token != _connectionToken) {
        if (channel != null) {
          if (identical(_channel, channel)) {
            _channel = null;
          }
          unawaited(channel.sink.close());
        }
        return false;
      }
      final authCode = extractHttpAuthStatusCode(e);
      if (authCode != null) {
        return _handleAuthRejection(token, authCode, e.toString());
      }
      DiagnosticLogService.instance.error('GeminiLive', 'Failed to connect to proxy', e);
      _handleUnexpectedDisconnect(token);
      return false;
    }
  }

  Future<bool> _handleAuthRejection(
    int token,
    int statusCode,
    String rawError,
  ) async {
    if (token != _connectionToken) return false;
    _cancelActiveTimers();
    _isConnected = false;
    _channel = null;
    _sub = null;
    _pcmBuilder.clear();
    _preRollSilenceFrame = null;
    _connectedController.add(false);

    if (statusCode == 401 && !_didAuthRetry) {
      _didAuthRetry = true;
      DiagnosticLogService.instance.warn(
        'GeminiLive',
        'Live Proxy rejected WebSocket with HTTP 401; refreshing Firebase token and retrying once.',
      );
      _setState(LiveTranscriptionState.reconnecting);
      return _openSocket(isReconnect: true, forceTokenRefresh: true);
    }

    _autoReconnectEnabled = false;
    _clearPreConnectBuffer();
    final currentEmail = AuthService.instance.currentUser?.email ??
        BackendAccessStatus.extractEmailFromMessage(rawError);
    final status = statusCode == 403
        ? BackendAccessStatus.forbidden(
            statusCode: 403,
            email: currentEmail,
            message:
                'Live transcription blocked (HTTP 403). Account is not on the authorized users allowlist.',
          )
        : BackendAccessStatus.unauthenticated(
            statusCode: 401,
            email: currentEmail,
            message:
                'Live transcription blocked (HTTP 401). Sign in again to resume cloud transcription.',
          );

    DiagnosticLogService.instance.error(
      'GeminiLive',
      'Stopping live transcription reconnects due to HTTP $statusCode auth rejection.',
    );
    _setAuthError(status);
    _setState(LiveTranscriptionState.authError);
    return false;
  }

  void _handleUnexpectedDisconnect(int token) {
    if (token != _connectionToken) return;
    _cancelActiveTimers();
    _isConnected = false;
    _channel = null;
    _sub = null;
    _pcmBuilder.clear();
    _preRollSilenceFrame = null;
    _connectedController.add(false);

    if (!_autoReconnectEnabled) {
      _clearPreConnectBuffer();
      _setState(LiveTranscriptionState.paused);
      return;
    }

    _scheduleReconnect();
  }

  void _scheduleReconnect() {
    _reconnectTimer?.cancel();
    final delayIdx = _reconnectAttempt < _reconnectDelays.length
        ? _reconnectAttempt
        : _reconnectDelays.length - 1;
    final delay = _reconnectDelays[delayIdx];
    _reconnectAttempt++;

    // After 3 quick retries, surface a calm 'paused' status while continuing
    // periodic background retries in case connectivity recovers.
    if (_reconnectAttempt <= 3) {
      _setState(LiveTranscriptionState.reconnecting);
    } else {
      _clearPreConnectBuffer();
      _setState(LiveTranscriptionState.paused);
    }

    DiagnosticLogService.instance.info(
      'GeminiLive',
      'Scheduling Live Proxy reconnect attempt #$_reconnectAttempt in ${delay.inMilliseconds}ms',
    );
    _reconnectTimer = Timer(delay, () {
      if (!_autoReconnectEnabled) return;
      unawaited(_openSocket(isReconnect: true));
    });
  }

  void _startSessionTimers(int token) {
    _rotationTimer?.cancel();
    if (_autoReconnectEnabled && _sessionRotationInterval > Duration.zero) {
      _rotationTimer = Timer(_sessionRotationInterval, () {
        if (token != _connectionToken || !_autoReconnectEnabled) return;
        unawaited(_rotateSession());
      });
    }

    _keepaliveTimer?.cancel();
    if (_keepaliveInterval > Duration.zero) {
      _keepaliveTimer = Timer.periodic(_keepaliveInterval, (_) {
        if (token != _connectionToken || !_isConnected || _channel == null) return;
        _sendSilenceKeepaliveIfIdle();
      });
    }
  }

  Future<void> _rotateSession() async {
    if (!_autoReconnectEnabled) return;
    DiagnosticLogService.instance.info(
      'GeminiLive',
      'Proactively rotating Live Proxy session after ${_sessionRotationInterval.inSeconds}s to avoid upstream duration limit',
    );

    // Advance token before closing the old socket so its onDone does not race.
    _connectionToken++;
    _cancelActiveTimers();
    _isConnected = false;
    _connectedController.add(false);
    _setState(LiveTranscriptionState.reconnecting);

    final oldSub = _sub;
    final oldChannel = _channel;
    _sub = null;
    _channel = null;
    _pcmBuilder.clear();
    _preRollSilenceFrame = null;
    _lastVoiceActivityAt = null;
    _prevFrameAcRms = null;

    await oldSub?.cancel();
    await oldChannel?.sink.close();

    if (!_autoReconnectEnabled) return;
    _reconnectAttempt = 0;
    await _openSocket(isReconnect: true);
  }

  void _sendSilenceKeepaliveIfIdle() {
    if (!_isConnected || _channel == null) return;
    final now = _clock();
    if (_lastAudioSentAt != null && now.difference(_lastAudioSentAt!) < _keepaliveInterval) {
      return;
    }
    final frame = {
      'audio': _silenceKeepaliveBase64,
      'mimeType': 'audio/pcm;rate=16000',
    };
    try {
      _channel!.sink.add(jsonEncode(frame));
      _lastAudioSentAt = now;
      _sentChunksCount++;
    } catch (e) {
      DiagnosticLogService.instance.warn('GeminiLive', 'Failed to send silence keepalive: $e');
    }
  }

  void _cancelActiveTimers() {
    _reconnectTimer?.cancel();
    _reconnectTimer = null;
    _rotationTimer?.cancel();
    _rotationTimer = null;
    _keepaliveTimer?.cancel();
    _keepaliveTimer = null;
  }

  void _handleServerMessage(dynamic message, int token) {
    if (token != _connectionToken) return;
    try {
      String messageStr;
      if (message is String) {
        messageStr = message;
      } else if (message is List<int>) {
        messageStr = utf8.decode(message);
      } else {
        return;
      }

      final json = jsonDecode(messageStr) as Map<String, dynamic>;
      final type = json['type'] as String? ?? '';

      if (type == 'ready') {
        _isConnected = true;
        _reconnectAttempt = 0;
        _didAuthRetry = false;
        _setAuthError(null);
        _lastAudioSentAt = _clock();
        _connectedController.add(true);
        _setState(LiveTranscriptionState.connected);
        _startSessionTimers(token);
        _flushPreConnectBuffer();
        DiagnosticLogService.instance.info('GeminiLive', 'Live Proxy Ready (Session: ${json['sessionId']})');
        return;
      }

      if (type == 'error') {
        DiagnosticLogService.instance.warn('GeminiLive', 'Proxy Error: ${json['error']}');
        return;
      }

      if (type == 'transcript') {
        final text = json['text'] as String?;
        final isFinal = json['isFinal'] == true;
        final ts = (json['timestamp'] as num?)?.toDouble() ?? 0.0;

        if (text != null && text.trim().isNotEmpty) {
          final trimmed = text.trim();
          if (kDebugMode) {
            debugPrint(
              '[GeminiLive] >>> [${isFinal ? "Final" : "Interim"}] '
              'transcript received (${trimmed.length} chars)',
            );
          }
          _transcriptController.add(LiveTranscriptEvent(
            text: trimmed,
            isTurnComplete: isFinal,
            timestamp: ts,
          ));
        }
      }
    } catch (e) {
      if (kDebugMode) {
        debugPrint('[GeminiLive] Error parsing proxy message: $e');
      }
    }
  }

  void _enqueuePreConnectChunk(Uint8List pcmChunk) {
    if (_maxPreConnectBufferBytes <= 0 || pcmChunk.isEmpty) return;

    final cap = _maxPreConnectBufferBytes >= 2
        ? _maxPreConnectBufferBytes - (_maxPreConnectBufferBytes % 2)
        : _maxPreConnectBufferBytes;

    if (pcmChunk.length >= cap) {
      if (_preConnectBufferedBytes > 0) {
        _preConnectDroppedBytes += _preConnectBufferedBytes;
      }
      final dropFromChunk = pcmChunk.length - cap;
      _preConnectDroppedBytes += dropFromChunk;
      _preConnectPcmBuffer.clear();
      _preConnectPcmBuffer.addLast(
        Uint8List.fromList(pcmChunk.sublist(dropFromChunk)),
      );
      _preConnectBufferedBytes = cap;
      _logPreConnectOverflowOnce();
      return;
    }

    _preConnectPcmBuffer.addLast(Uint8List.fromList(pcmChunk));
    _preConnectBufferedBytes += pcmChunk.length;

    bool droppedAny = false;
    while (_preConnectBufferedBytes > cap && _preConnectPcmBuffer.isNotEmpty) {
      final oldest = _preConnectPcmBuffer.removeFirst();
      _preConnectBufferedBytes -= oldest.length;
      _preConnectDroppedBytes += oldest.length;
      droppedAny = true;
    }
    if (droppedAny) {
      _logPreConnectOverflowOnce();
    }
  }

  void _logPreConnectOverflowOnce() {
    if (_preConnectOverflowLogged) return;
    _preConnectOverflowLogged = true;
    DiagnosticLogService.instance.warn(
      'GeminiLive',
      'Pre-connect PCM ring buffer reached ${_maxPreConnectBufferBytes}B cap; dropping oldest chunks while waiting for Live Proxy ready',
    );
  }

  void _sendPcmFrame(Uint8List pcmBytes) {
    if (_channel == null || !_isConnected || pcmBytes.isEmpty) return;
    final frame = {
      'audio': base64Encode(pcmBytes),
      'mimeType': 'audio/pcm;rate=16000',
    };

    try {
      _channel!.sink.add(jsonEncode(frame));
      _lastAudioSentAt = _clock();
      _sentChunksCount++;
      if (_sentChunksCount % 20 == 0) {
        debugPrint('[GeminiLive] Streamed $_sentChunksCount audio chunks to proxy');
      }
    } catch (e) {
      DiagnosticLogService.instance.warn('GeminiLive', 'Failed to send media chunk: $e');
    }
  }

  void _flushPreConnectBuffer() {
    if (_preConnectPcmBuffer.isEmpty || !_isConnected || _channel == null) {
      return;
    }

    final totalBytes = _preConnectBufferedBytes;
    final droppedBytes = _preConnectDroppedBytes;
    final frameChunks = <Uint8List>[];
    int frameBytes = 0;

    void flushCurrentFrame() {
      if (frameBytes == 0) return;
      final combined = Uint8List(frameBytes);
      int offset = 0;
      for (final chunk in frameChunks) {
        combined.setRange(offset, offset + chunk.length, chunk);
        offset += chunk.length;
      }
      frameChunks.clear();
      frameBytes = 0;
      _sendPcmFrame(combined);
    }

    while (_preConnectPcmBuffer.isNotEmpty && _isConnected && _channel != null) {
      final chunk = _preConnectPcmBuffer.removeFirst();
      _preConnectBufferedBytes -= chunk.length;

      if (chunk.length > _maxFlushFrameBytes) {
        flushCurrentFrame();
        int start = 0;
        while (start < chunk.length && _isConnected && _channel != null) {
          final end = (start + _maxFlushFrameBytes < chunk.length)
              ? start + _maxFlushFrameBytes
              : chunk.length;
          _sendPcmFrame(Uint8List.sublistView(chunk, start, end));
          start = end;
        }
        continue;
      }

      if (frameBytes + chunk.length > _maxFlushFrameBytes) {
        flushCurrentFrame();
      }
      frameChunks.add(chunk);
      frameBytes += chunk.length;
    }

    flushCurrentFrame();
    _lastVoiceActivityAt = _clock();
    _preConnectPcmBuffer.clear();
    _preConnectBufferedBytes = 0;
    _preConnectOverflowLogged = false;

    DiagnosticLogService.instance.info(
      'GeminiLive',
      'Flushed $totalBytes pre-connect PCM bytes (dropped=$droppedBytes) after Live Proxy ready',
    );
  }

  void sendPcmChunk(Uint8List pcmChunk) {
    if (pcmChunk.isEmpty) return;

    if (_channel == null || !_isConnected) {
      if (_state == LiveTranscriptionState.connecting ||
          _state == LiveTranscriptionState.reconnecting) {
        _enqueuePreConnectChunk(pcmChunk);
      }
      return;
    }

    _pcmBuilder.add(pcmChunk);

    if (_pcmBuilder.length >= _minBytesToSend) {
      final combined = _pcmBuilder.takeBytes();
      if (!_enableSilenceGating) {
        _sendPcmFrame(combined);
        return;
      }

      final now = _clock();
      final stats = computePcm16Stats(combined);
      final acRms = stats.acRms;
      _lastFrameAcRms = acRms;
      _lastFrameDcMean = stats.dcMean;

      // Update adaptive noise floor on quieter or stationary ambient frames
      // (steady HVAC/fan/MEMS preamp hiss has low frame-to-frame variance, whereas
      // speech syllables fluctuate rapidly or exceed _maxAdaptiveFloorRms).
      final prev = _prevFrameAcRms;
      _prevFrameAcRms = acRms;
      final isStationaryAmbient = prev != null &&
          acRms <= _maxAdaptiveFloorRms &&
          (acRms - prev).abs() <= math.max(40.0, prev * 0.25);
      if (_noiseFloorRms <= 0.0) {
        if (acRms <= _maxAdaptiveFloorRms) {
          _noiseFloorRms = acRms;
        }
      } else if (acRms < _noiseFloorRms) {
        _noiseFloorRms = _noiseFloorRms * 0.7 + acRms * 0.3;
      } else if (isStationaryAmbient) {
        _noiseFloorRms =
            (_noiseFloorRms * 0.75 + acRms * 0.25).clamp(0.0, _maxAdaptiveFloorRms);
      }

      final threshold = currentSilenceThreshold;
      if (acRms >= threshold) {
        _lastVoiceActivityAt = now;
        final preRoll = _preRollSilenceFrame;
        _preRollSilenceFrame = null;
        if (preRoll != null && preRoll.isNotEmpty) {
          final merged = Uint8List(preRoll.length + combined.length);
          merged.setRange(0, preRoll.length, preRoll);
          merged.setRange(preRoll.length, merged.length, combined);
          _sendPcmFrame(merged);
        } else {
          _sendPcmFrame(combined);
        }
        return;
      }

      final withinHangover = _lastVoiceActivityAt != null &&
          now.difference(_lastVoiceActivityAt!) < _silenceHangover;
      if (withinHangover) {
        _sendPcmFrame(combined);
      } else {
        // Keep one quiet frame as pre-roll so speech onset consonants are never clipped.
        _preRollSilenceFrame = combined;
        _gatedSilenceChunksCount++;
      }
    }
  }

  Future<void> disconnect({bool resetState = true}) async {
    _autoReconnectEnabled = false;
    _didAuthRetry = false;
    _connectionToken++;
    _cancelActiveTimers();
    _isConnected = false;
    _connectedController.add(false);
    if (resetState) {
      _setAuthError(null);
      _setState(LiveTranscriptionState.disabled);
    }
    _pcmBuilder.clear();
    _resetSilenceGateState();
    _clearPreConnectBuffer();
    _sentChunksCount = 0;
    _gatedSilenceChunksCount = 0;
    _lastAudioSentAt = null;
    final oldSub = _sub;
    final oldChannel = _channel;
    _sub = null;
    _channel = null;
    await oldSub?.cancel();
    await oldChannel?.sink.close();
  }
}
