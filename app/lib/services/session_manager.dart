import 'dart:async';
import 'dart:collection';
import 'dart:io';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_foreground_task/flutter_foreground_task.dart';
import 'package:uuid/uuid.dart';

import '../models/backend_access_status.dart';
import '../models/device.dart';
import '../models/segment.dart';
import '../models/session.dart';
import 'api_client.dart';
import 'audio_decoder.dart';
import 'auth_service.dart';
import 'ble_service.dart';
import 'diagnostic_log_service.dart';
import 'gemini_live_service.dart';
import 'recording_file_store.dart';
import 'session_cache_store.dart';
import 'settings_service.dart';

/// Snapshot of live BLE connection and PCM audio capture health during a recording.
class RecordingAudioHealth {
  final int bytesReceived;
  final int packetCount;
  final bool bleConnected;
  final bool stalled;
  /// True when BLE is connected and audio was previously received, but Omi hardware
  /// VAD/silence suppression has paused packet transmission during a quiet room stretch.
  final bool quiet;

  const RecordingAudioHealth({
    this.bytesReceived = 0,
    this.packetCount = 0,
    this.bleConnected = true,
    this.stalled = false,
    this.quiet = false,
  });

  bool get hasWarning => !bleConnected || stalled;
}

class _FrozenTurnList extends ListBase<String> {
  final List<String> _backing;
  @override
  final int length;

  _FrozenTurnList(this._backing, this.length);

  @override
  String operator [](int index) {
    RangeError.checkValidIndex(index, this, 'index', length);
    return _backing[index];
  }

  @override
  void operator []=(int index, String value) {
    throw UnsupportedError('Cannot modify an unmodifiable list');
  }

  @override
  set length(int newLength) {
    throw UnsupportedError('Cannot change the length of an unmodifiable list');
  }
}

/// Immutable snapshot of finalized live transcript turns and the current interim preview.
class LiveTranscriptSnapshot {
  final List<String> finalizedTurns;
  final String interimText;

  const LiveTranscriptSnapshot._({
    this.finalizedTurns = const <String>[],
    this.interimText = '',
  });

  factory LiveTranscriptSnapshot({
    List<String> finalizedTurns = const <String>[],
    String interimText = '',
  }) {
    return LiveTranscriptSnapshot._(
      finalizedTurns: List<String>.unmodifiable(finalizedTurns),
      interimText: interimText,
    );
  }

  static const LiveTranscriptSnapshot empty = LiveTranscriptSnapshot._();

  bool get isEmpty => finalizedTurns.isEmpty && interimText.isEmpty;
  bool get isNotEmpty => !isEmpty;

  int get itemCount => finalizedTurns.length + (interimText.isNotEmpty ? 1 : 0);
}

@pragma('vm:entry-point')
void omiForegroundTaskCallback() {
  FlutterForegroundTask.setTaskHandler(_OmiRecordingTaskHandler());
}

class _OmiRecordingTaskHandler extends TaskHandler {
  @override
  Future<void> onStart(DateTime timestamp, TaskStarter starter) async {}

  @override
  void onRepeatEvent(DateTime timestamp) {}

  @override
  Future<void> onDestroy(DateTime timestamp, bool isTimeout) async {}

  @override
  void onNotificationPressed() {
    FlutterForegroundTask.sendDataToMain('open_live_recording');
  }
}

class SessionManager with WidgetsBindingObserver {
  static final SessionManager instance = SessionManager._();
  SessionManager._() {
    AuthService.instance.addSessionInvalidatedListener(clearCachedSessions);
  }

  bool _lifecycleObserverRegistered = false;
  AppLifecycleState? _lastLifecycleState;

  GeminiLiveService _geminiLive = GeminiLiveService();
  RecordingFileStore _fileStore = RecordingFileStore();
  SessionCacheStore _cacheStore = SessionCacheStore();
  int _recordingGeneration = 0;
  static const Duration _audioHealthEmitInterval = Duration(milliseconds: 500);
  int _totalRecordedBytes = 0;
  int _receivedPacketCount = 0;
  DateTime? _lastAudioAt;
  DateTime? _lastAudioHealthEmittedAt;
  bool _bleDisconnectedDuringRecording = false;
  bool _stalledWarningEmitted = false;
  bool _retryingPendingUploads = false;

  Session? _activeSession;
  Session? get activeSession => _activeSession;

  bool _isRecording = false;
  bool get isRecording => _isRecording;

  List<String> _finalizedTranscriptTurns = <String>[];
  List<String> _finalizedTranscriptView = const <String>[];
  String _interimTranscript = '';
  LiveTranscriptSnapshot _currentLiveTranscript = LiveTranscriptSnapshot.empty;

  LiveTranscriptSnapshot get currentLiveTranscript => _currentLiveTranscript;
  String get liveTranscript => _finalizedTranscriptTurns.join(' ');

  final _liveTranscriptController = StreamController<LiveTranscriptSnapshot>.broadcast();
  Stream<LiveTranscriptSnapshot> get liveTranscriptStream => _liveTranscriptController.stream;

  final _transcriptStreamController = StreamController<String>.broadcast();
  Stream<String> get transcriptStream => _transcriptStreamController.stream;

  final _recordingStateController = StreamController<bool>.broadcast();
  Stream<bool> get recordingStateStream => _recordingStateController.stream;

  final _durationController = StreamController<int>.broadcast();
  Stream<int> get durationStream => _durationController.stream;

  final _sessionsController = StreamController<List<Session>>.broadcast();
  Stream<List<Session>> get sessionsStream => _sessionsController.stream;

  final _warningController = StreamController<String>.broadcast();
  Stream<String> get warningStream => _warningController.stream;

  final _audioHealthController = StreamController<RecordingAudioHealth>.broadcast();
  Stream<RecordingAudioHealth> get audioHealthStream => _audioHealthController.stream;

  final _liveTranscriptionStateController =
      StreamController<LiveTranscriptionState>.broadcast();
  Stream<LiveTranscriptionState> get liveTranscriptionStateStream =>
      _liveTranscriptionStateController.stream;

  final _backendAccessStatusController =
      StreamController<BackendAccessStatus>.broadcast();
  Stream<BackendAccessStatus> get backendAccessStatusStream =>
      _backendAccessStatusController.stream;

  final _liveAuthErrorController =
      StreamController<BackendAccessStatus?>.broadcast();
  Stream<BackendAccessStatus?> get liveAuthErrorStream =>
      _liveAuthErrorController.stream;

  final _pendingUploadsController = StreamController<List<PendingAudioUpload>>.broadcast();
  Stream<List<PendingAudioUpload>> get pendingUploadsStream => _pendingUploadsController.stream;

  final _diarizingSessionsController = StreamController<Set<String>>.broadcast();
  Stream<Set<String>> get diarizingSessionsStream => _diarizingSessionsController.stream;

  final _diarizationCompletedController = StreamController<Session>.broadcast();
  Stream<Session> get diarizationCompletedStream => _diarizationCompletedController.stream;

  final _hardwareButtonActionController = StreamController<String>.broadcast();
  Stream<String> get hardwareButtonActionStream => _hardwareButtonActionController.stream;

  static const MethodChannel _deviceStateChannel =
      MethodChannel('com.ghchinoy.omi_pixel/device_state');
  static const Duration _hardwareButtonDebounce = Duration(milliseconds: 1500);
  DateTime? _lastHardwareButtonHandledAt;
  StreamSubscription<OmiButtonEvent>? _hardwareButtonSub;

  final Set<String> _activeDiarizingSessions = {};
  Set<String> get activeDiarizingSessions => Set.unmodifiable(_activeDiarizingSessions);

  final Map<String, Future<AudioUploadResult>> _inFlightUploads = {};
  bool isUploadInFlight(String sessionId) => _inFlightUploads.containsKey(sessionId);

  Future<BackendAccessStatus>? _refreshInFlight;
  int _cacheGeneration = 0;

  bool isDiarizing(String sessionId) => _activeDiarizingSessions.contains(sessionId);

  List<PendingAudioUpload> _pendingUploads = [];
  List<PendingAudioUpload> get pendingUploads => List.unmodifiable(_pendingUploads);

  bool hasPendingUpload(String sessionId) =>
      _pendingUploads.any((u) => u.sessionId == sessionId);

  PendingAudioUpload? pendingUploadFor(String sessionId) {
    for (final u in _pendingUploads) {
      if (u.sessionId == sessionId) return u;
    }
    return null;
  }

  @visibleForTesting
  void setGeminiLiveForTesting(GeminiLiveService service) {
    _geminiLive = service;
  }

  @visibleForTesting
  void resetGeminiLiveForTesting() {
    _geminiLive = GeminiLiveService();
  }

  @visibleForTesting
  void setFileStoreForTesting(RecordingFileStore store) {
    _fileStore = store;
  }

  @visibleForTesting
  void setCacheStoreForTesting(SessionCacheStore store) {
    _cacheStore = store;
  }

  @visibleForTesting
  Future<void> loadLocalSessionsForTesting() => _loadLocalSessions();

  @visibleForTesting
  Future<void> flushCacheWritesForTesting() => _cacheStore.flushPendingWrites();

  @visibleForTesting
  void setRecordingStateForTesting(bool recording, {int elapsedSeconds = 0}) {
    _isRecording = recording;
    _elapsedSeconds = elapsedSeconds;
    _recordingStateController.add(recording);
    _durationController.add(elapsedSeconds);
  }

  RecordingAudioHealth _currentAudioHealth = const RecordingAudioHealth();
  RecordingAudioHealth get currentAudioHealth => _currentAudioHealth;

  LiveTranscriptionState _currentLiveTranscriptionState = LiveTranscriptionState.disabled;
  LiveTranscriptionState get currentLiveTranscriptionState => _currentLiveTranscriptionState;

  BackendAccessStatus _backendAccessStatus = const BackendAccessStatus.unknown();
  BackendAccessStatus get backendAccessStatus => _backendAccessStatus;

  BackendAccessStatus? _currentLiveAuthError;
  BackendAccessStatus? get currentLiveAuthError => _currentLiveAuthError;

  void _setBackendAccessStatus(BackendAccessStatus status) {
    _backendAccessStatus = status;
    _backendAccessStatusController.add(status);
  }

  @visibleForTesting
  void setBackendAccessStatusForTesting(BackendAccessStatus status) {
    _setBackendAccessStatus(status);
  }

  @visibleForTesting
  void setLiveTranscriptionStateForTesting(
    LiveTranscriptionState state, {
    BackendAccessStatus? authError,
  }) {
    _currentLiveAuthError =
        state == LiveTranscriptionState.authError ? authError : null;
    _liveAuthErrorController.add(_currentLiveAuthError);
    _currentLiveTranscriptionState = state;
    _liveTranscriptionStateController.add(state);
  }

  void _ingestTranscriptEvent(LiveTranscriptEvent event) {
    final text = event.text;
    if (event.isTurnComplete) {
      if (text.isNotEmpty) {
        _finalizedTranscriptTurns.add(text);
        _finalizedTranscriptView = _FrozenTurnList(
          _finalizedTranscriptTurns,
          _finalizedTranscriptTurns.length,
        );
      }
      _interimTranscript = '';
    } else {
      _interimTranscript = text;
    }

    _currentLiveTranscript = LiveTranscriptSnapshot._(
      finalizedTurns: _finalizedTranscriptView,
      interimText: _interimTranscript,
    );
    _liveTranscriptController.add(_currentLiveTranscript);

    if (_transcriptStreamController.hasListener) {
      final finalized = _finalizedTranscriptTurns.join(' ');
      if (_interimTranscript.isEmpty) {
        _transcriptStreamController.add(finalized);
      } else if (finalized.isEmpty) {
        _transcriptStreamController.add(_interimTranscript);
      } else {
        _transcriptStreamController.add('$finalized $_interimTranscript');
      }
    }
  }

  void _resetLiveTranscript() {
    _finalizedTranscriptTurns = <String>[];
    _finalizedTranscriptView = const <String>[];
    _interimTranscript = '';
    _currentLiveTranscript = LiveTranscriptSnapshot.empty;
    _liveTranscriptController.add(_currentLiveTranscript);
    if (_transcriptStreamController.hasListener) {
      _transcriptStreamController.add('');
    }
  }

  @visibleForTesting
  void ingestTranscriptEventForTesting(LiveTranscriptEvent event) {
    _ingestTranscriptEvent(event);
  }

  @visibleForTesting
  void resetLiveTranscriptForTesting() {
    _resetLiveTranscript();
  }

  String? _lastForegroundServiceError;
  String? get lastForegroundServiceError => _lastForegroundServiceError;

  String? _lastUploadError;
  String? get lastUploadError => _lastUploadError;

  Timer? _durationTimer;
  int _elapsedSeconds = 0;
  int get elapsedSeconds => _elapsedSeconds;

  StreamSubscription? _audioStreamSub;
  StreamSubscription? _geminiTranscriptSub;
  StreamSubscription<LiveTranscriptionState>? _geminiStateSub;
  StreamSubscription<BackendAccessStatus?>? _geminiAuthErrorSub;
  StreamSubscription<OmiDeviceInfo?>? _bleDeviceSub;

  List<Session> _cachedSessions = [];
  List<Session> get cachedSessions => _cachedSessions;

  Future<void> init() async {
    if (!_lifecycleObserverRegistered) {
      WidgetsBinding.instance.addObserver(this);
      _lifecycleObserverRegistered = true;
      _lastLifecycleState = WidgetsBinding.instance.lifecycleState;
    }
    await _loadLocalSessions();
    _initForegroundTask();
    // Clean up any stale foreground notification in the background so cold launch
    // does not wait on a platform-channel round-trip before rendering the first frame.
    if (!_isRecording) {
      unawaited(_stopForegroundRecordingService());
    }
    await _hardwareButtonSub?.cancel();
    _hardwareButtonSub = BleService.instance.buttonEventStream.listen((event) {
      unawaited(handleHardwareButtonEvent(event));
    });
    unawaited(_recoverAndRetryPendingUploadsOnStartup());
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final prev = _lastLifecycleState?.name ?? 'none';
    _lastLifecycleState = state;
    if (_isRecording) {
      DiagnosticLogService.instance.info(
        'SessionManager',
        'App lifecycle changed during recording: $prev -> ${state.name} (${_audioDiagnosticsSummary()})',
      );
    } else {
      DiagnosticLogService.instance.info(
        'SessionManager',
        'App lifecycle changed: $prev -> ${state.name}',
      );
    }
  }

  String _currentLifecycleName() {
    AppLifecycleState? state = _lastLifecycleState;
    try {
      state = WidgetsBinding.instance.lifecycleState ?? state;
    } catch (_) {}
    return state?.name ?? 'unknown';
  }

  String _audioDiagnosticsSummary() {
    final now = DateTime.now();
    final ble = BleService.instance;
    final dec = AudioDecoder.instance;
    final sinceRawMs = ble.lastRawAudioPacketAt != null
        ? now.difference(ble.lastRawAudioPacketAt!).inMilliseconds
        : -1;
    final sincePcmMs = _lastAudioAt != null
        ? now.difference(_lastAudioAt!).inMilliseconds
        : -1;
    final lifecycle = _currentLifecycleName();
    return 't=${_elapsedSeconds}s'
        ' rawBlePkts=${ble.rawAudioPacketCount}'
        ' shortPkts=${ble.shortAudioPacketCount}'
        ' decodedPkts=$_receivedPacketCount'
        ' bytes=$_totalRecordedBytes'
        ' sinceRawMs=$sinceRawMs'
        ' sincePcmMs=$sincePcmMs'
        ' seqLast=${ble.lastAudioSequenceNumber ?? -1}'
        ' seqGaps=${ble.audioSequenceGapCount}'
        ' seqWraps=${ble.audioSequenceWrapCount}'
        ' opusErrs=${dec.decodeErrors}'
        ' bleConn=${!_bleDisconnectedDuringRecording}'
        ' wsConn=${_geminiLive.isConnected}'
        ' ${_geminiLive.audioGateDiagnosticsSummary}'
        ' lifecycle=$lifecycle';
  }

  Future<bool> _isDeviceLocked() async {
    if (!Platform.isAndroid) return false;
    try {
      final locked = await _deviceStateChannel.invokeMethod<bool>('isDeviceLocked');
      return locked == true;
    } catch (_) {
      return false;
    }
  }

  /// Handles decoded Omi hardware button notifications:
  /// - Single tap (`1`) when idle + Pixel unlocked -> starts recording + 1x haptic buzz.
  /// - Double tap (`2`) when actively recording -> finishes & diarizes + 2x haptic buzz.
  /// - Long press (`3`, firmware power-off) & release (`5`) -> ignored.
  @visibleForTesting
  Future<String?> handleHardwareButtonEvent(
    OmiButtonEvent event, {
    bool? featureEnabled,
    DateTime? nowOverride,
    Future<bool> Function()? isDeviceLocked,
    Future<bool> Function()? startRecordingFn,
    Future<Session?> Function()? stopRecordingFn,
    Future<bool> Function()? playStartHaptic,
    Future<bool> Function()? playStopHaptic,
  }) async {
    final enabled = featureEnabled ?? SettingsService.instance.hardwareButtonEnabled;
    if (!enabled) return null;

    if (event.type != OmiButtonEventType.singleTap &&
        event.type != OmiButtonEventType.doubleTap) {
      return null;
    }

    final now = nowOverride ?? DateTime.now();
    if (_lastHardwareButtonHandledAt != null &&
        now.difference(_lastHardwareButtonHandledAt!) < _hardwareButtonDebounce) {
      debugPrint('[SessionManager] Debounced Omi button event: ${event.type.name}');
      return 'debounced';
    }

    if (event.type == OmiButtonEventType.singleTap) {
      if (_isRecording) return null;

      final locked = await (isDeviceLocked ?? _isDeviceLocked)();
      if (locked) {
        debugPrint('[SessionManager] Ignored Omi single-tap start because device is locked.');
        return 'blocked_locked';
      }

      _lastHardwareButtonHandledAt = now;
      final started = await (startRecordingFn ?? startRecording)();
      if (!started) return 'start_failed';

      unawaited((playStartHaptic ?? () => BleService.instance.playHaptic(level: 2))());
      _hardwareButtonActionController.add('started');
      return 'started';
    }

    if (event.type == OmiButtonEventType.doubleTap) {
      if (!_isRecording) return null;

      _lastHardwareButtonHandledAt = now;
      await (stopRecordingFn ?? stopRecording)();
      unawaited((playStopHaptic ?? BleService.instance.playDoubleHaptic)());
      _hardwareButtonActionController.add('stopped');
      return 'stopped';
    }

    return null;
  }

  @visibleForTesting
  void resetHardwareButtonDebounceForTesting() {
    _lastHardwareButtonHandledAt = null;
  }

  Future<void> _recoverAndRetryPendingUploadsOnStartup() async {
    try {
      _pendingUploads = await _fileStore.recoverOrphanedPcmFiles(
        activeSessionId: _activeSession?.id,
        activeSessionIdProvider: () => _activeSession?.id,
      );
      _pendingUploadsController.add(_pendingUploads);
      if (_pendingUploads.isNotEmpty && ApiClient.instance.isConfigured) {
        DiagnosticLogService.instance.info(
          'SessionManager',
          'Found ${_pendingUploads.length} pending audio upload(s) on startup; retrying in background: '
              '${_pendingUploads.map((u) => u.sessionId).join(",")}',
        );
        unawaited(retryAllPendingUploads());
      }
    } catch (e, st) {
      DiagnosticLogService.instance.error('SessionManager', 'Error recovering pending uploads', e, st);
    }
  }

  void _initForegroundTask() {
    FlutterForegroundTask.init(
      androidNotificationOptions: AndroidNotificationOptions(
        channelId: 'omi_pixel_recording',
        channelName: 'Omi Pixel Recording',
        channelDescription: 'Recording audio from Omi wearable device',
        channelImportance: NotificationChannelImportance.LOW,
        priority: NotificationPriority.LOW,
      ),
      iosNotificationOptions: const IOSNotificationOptions(
        showNotification: true,
        playSound: false,
      ),
      foregroundTaskOptions: ForegroundTaskOptions(
        eventAction: ForegroundTaskEventAction.nothing(),
        autoRunOnBoot: false,
        autoRunOnMyPackageReplaced: false,
        allowWakeLock: true,
        allowWifiLock: true,
      ),
    );
  }

  /// Starts (or restarts) the Android foreground service for active BLE recording.
  ///
  /// Uses [ForegroundServiceTypes.connectedDevice] at runtime so Android 14+ does
  /// not require RECORD_AUDIO when capturing exclusively from an Omi BLE wearable.
  /// Any failure is logged via [debugPrint] and surfaced on [warningStream].
  @visibleForTesting
  Future<bool> startForegroundRecordingService({
    Future<NotificationPermission> Function()? checkNotificationPermission,
    Future<NotificationPermission> Function()? requestNotificationPermission,
    Future<bool> Function()? isRunningService,
    Future<ServiceRequestResult> Function()? restartService,
    Future<ServiceRequestResult> Function()? startService,
  }) async {
    _lastForegroundServiceError = null;
    try {
      final checkPerm =
          checkNotificationPermission ?? FlutterForegroundTask.checkNotificationPermission;
      final reqPerm =
          requestNotificationPermission ?? FlutterForegroundTask.requestNotificationPermission;
      if (await checkPerm() != NotificationPermission.granted) {
        await reqPerm();
      }

      final running = await (isRunningService ?? () => FlutterForegroundTask.isRunningService)();
      final ServiceRequestResult result;
      if (running) {
        result = await (restartService ?? FlutterForegroundTask.restartService)();
      } else {
        result = await (startService ??
            () => FlutterForegroundTask.startService(
                  serviceId: 256,
                  serviceTypes: const [ForegroundServiceTypes.connectedDevice],
                  notificationTitle: 'Omi Recording Active',
                  notificationText: 'Streaming and transcribing conversation...',
                  notificationInitialRoute: '/live',
                  callback: omiForegroundTaskCallback,
                ))();
      }

      if (result is ServiceRequestFailure) {
        final msg = 'Background recording service failed to start: ${result.error}';
        _lastForegroundServiceError = msg;
        DiagnosticLogService.instance.error('SessionManager', msg);
        _warningController.add(msg);
        return false;
      }

      DiagnosticLogService.instance.info('SessionManager', 'Foreground recording service started.');
      return true;
    } catch (e, st) {
      final msg = 'Background recording service error: $e';
      _lastForegroundServiceError = msg;
      DiagnosticLogService.instance.error('SessionManager', msg, e, st);
      _warningController.add(msg);
      return false;
    }
  }

  Future<void> _updateForegroundNotificationForDiarization() async {
    try {
      if (await FlutterForegroundTask.isRunningService) {
        await FlutterForegroundTask.updateService(
          notificationTitle: 'Omi Diarizing in Background',
          notificationText: 'Uploading & processing conversation audio...',
        );
      }
    } catch (e) {
      debugPrint('[SessionManager] Error updating foreground notification: $e');
    }
  }

  Future<void> _stopForegroundServiceIfIdle() async {
    if (_isRecording || _activeDiarizingSessions.isNotEmpty) return;
    await _stopForegroundRecordingService();
  }

  Future<void> _stopForegroundRecordingService() async {
    try {
      if (await FlutterForegroundTask.isRunningService) {
        final result = await FlutterForegroundTask.stopService();
        if (result is ServiceRequestFailure) {
          debugPrint('[SessionManager] Foreground service failed to stop: ${result.error}');
        }
      }
    } catch (e) {
      debugPrint('[SessionManager] Error stopping foreground service: $e');
    }
  }

  Future<void> _connectGeminiLiveInBackground({
    required int generation,
    required String cloudRunUrl,
    required String sessionId,
    required String language,
    required String mode,
  }) async {
    await _geminiLive.connect(
      cloudRunUrl: cloudRunUrl,
      sessionId: sessionId,
      language: language,
      mode: mode,
      autoReconnect: true,
    );
    if (!_isRecording || _recordingGeneration != generation) {
      await _geminiLive.disconnect();
    }
  }

  Future<void> _startForegroundServiceForGeneration(
    int generation, {
    Future<bool> Function()? startForegroundServiceFn,
  }) async {
    await (startForegroundServiceFn ?? startForegroundRecordingService)();
    if (!_isRecording || _recordingGeneration != generation) {
      await _stopForegroundServiceIfIdle();
    }
  }

  Future<bool> startRecording({
    @visibleForTesting Stream<List<int>> Function()? pcmAudioStreamProvider,
    @visibleForTesting Future<Session?> Function(Session session)? createSessionFn,
    @visibleForTesting Future<bool> Function()? startForegroundServiceFn,
  }) async {
    if (_isRecording) return true;

    final device = BleService.instance.currentDevice;
    if (device == null || !device.isConnected) {
      return false;
    }

    final generation = ++_recordingGeneration;
    final sessionId = 'sess_${const Uuid().v4().substring(0, 8)}';
    final now = DateTime.now();

    _activeSession = Session(
      id: sessionId,
      deviceId: device.id,
      title: 'Conversation with ${device.name}',
      status: SessionStatus.recording,
      language: SettingsService.instance.preferredLanguage,
      transcriptionMode: SettingsService.instance.liveTranscriptionMode,
      startedAt: now,
      createdAt: now,
    );

    _totalRecordedBytes = 0;
    _receivedPacketCount = 0;
    _lastAudioAt = null;
    _lastAudioHealthEmittedAt = null;
    _bleDisconnectedDuringRecording = false;
    _stalledWarningEmitted = false;
    _lastUploadError = null;
    _resetLiveTranscript();
    _elapsedSeconds = 0;
    _isRecording = true;
    AudioDecoder.instance.resetStats();
    BleService.instance.resetAudioTelemetry();
    _emitAudioHealth(bleConnected: true, stalled: false, force: true);
    _recordingStateController.add(true);

    // Open on-device PCM file under ApplicationDocumentsDirectory for crash-safe streaming
    // BEFORE launching background network/foreground work so capture starts immediately.
    try {
      await _fileStore.startPcmStream(sessionId);
    } catch (e) {
      final msg = 'Failed to open local recording file: $e';
      DiagnosticLogService.instance.error('SessionManager', msg);
      _warningController.add(msg);
    }

    if (!_isRecording || _recordingGeneration != generation) {
      return false;
    }

    // Monitor BLE connection drops during recording
    await _bleDeviceSub?.cancel();
    _bleDeviceSub = BleService.instance.deviceStream.listen((dev) {
      if (!_isRecording) return;
      final connected = dev != null && dev.isConnected;
      if (!connected && !_bleDisconnectedDuringRecording) {
        _bleDisconnectedDuringRecording = true;
        _emitAudioHealth(bleConnected: false, stalled: true, force: true);
        const msg = 'Omi device disconnected during recording. Tap Finish to save captured audio.';
        DiagnosticLogService.instance.warn('SessionManager', '$msg (${_audioDiagnosticsSummary()})');
        _warningController.add(msg);
      } else if (connected && _bleDisconnectedDuringRecording) {
        _bleDisconnectedDuringRecording = false;
        _emitAudioHealth(bleConnected: true, stalled: false, force: true);
        DiagnosticLogService.instance.info('SessionManager', 'Omi device reconnected during recording (${_audioDiagnosticsSummary()})');
      }
    });

    // 1. Notify Cloud Run of session start (non-blocking)
    unawaited((createSessionFn ?? ApiClient.instance.createSession)(_activeSession!));

    // 2. Start Gemini Transcribe Live 1 Streaming via Cloud Run proxy in background
    // so recording start never stalls on token refresh or WebSocket handshake.
    await _geminiTranscriptSub?.cancel();
    _geminiTranscriptSub = null;
    await _geminiStateSub?.cancel();
    _geminiStateSub = null;
    await _geminiAuthErrorSub?.cancel();
    _geminiAuthErrorSub = null;
    _currentLiveAuthError = null;
    _liveAuthErrorController.add(null);

    final cloudRunUrl = SettingsService.instance.cloudRunUrl;
    if (cloudRunUrl.isNotEmpty) {
      _geminiAuthErrorSub = _geminiLive.authErrorStream.listen((authErr) {
        if (!_isRecording || _recordingGeneration != generation) return;
        _currentLiveAuthError = authErr;
        _liveAuthErrorController.add(authErr);
        if (authErr != null && authErr.isAuthBlocked) {
          _setBackendAccessStatus(authErr);
        }
      });

      _geminiStateSub = _geminiLive.stateStream.listen((state) {
        if (!_isRecording || _recordingGeneration != generation) return;
        _currentLiveTranscriptionState = state;
        _liveTranscriptionStateController.add(state);
        DiagnosticLogService.instance.info(
          'SessionManager',
          'Live transcription state -> ${state.name} (${_audioDiagnosticsSummary()})',
        );
      });

      // Attach transcript listener unconditionally so reconnects stream captions immediately.
      _geminiTranscriptSub = _geminiLive.transcriptStream.listen((event) {
        if (!_isRecording || _recordingGeneration != generation) return;
        _ingestTranscriptEvent(event);
      });

      unawaited(_connectGeminiLiveInBackground(
        generation: generation,
        cloudRunUrl: cloudRunUrl,
        sessionId: sessionId,
        language: SettingsService.instance.preferredLanguage,
        mode: SettingsService.instance.liveTranscriptionMode,
      ));
    } else {
      _currentLiveTranscriptionState = LiveTranscriptionState.disabled;
      _liveTranscriptionStateController.add(LiveTranscriptionState.disabled);
    }

    // 3. Start timer & periodic audio stall detection
    _durationTimer?.cancel();
    _durationTimer = Timer.periodic(const Duration(seconds: 1), (timer) {
      _elapsedSeconds++;
      _durationController.add(_elapsedSeconds);

      if (_elapsedSeconds % 30 == 0) {
        DiagnosticLogService.instance.info(
          'SessionManager',
          'Heartbeat ${_audioDiagnosticsSummary()}',
        );
      }

      _evaluateAudioHealthTick();
    });

    // 4. Subscribe to BLE Audio Stream immediately (PCM chunks buffer in
    // GeminiLiveService's bounded ring buffer until the Live Proxy is ready).
    // Ensure native libopus is loaded lazily on first real BLE capture.
    if (pcmAudioStreamProvider == null && !AudioDecoder.instance.isOpusLoaded) {
      await AudioDecoder.instance.init();
      if (!_isRecording || _recordingGeneration != generation) {
        return false;
      }
    }
    await _audioStreamSub?.cancel();
    final audioStream = pcmAudioStreamProvider != null
        ? pcmAudioStreamProvider()
        : BleService.instance.startPcmAudioStream();
    _audioStreamSub = audioStream.listen(
      (pcmBytes) {
        final chunk = pcmBytes is Uint8List ? pcmBytes : Uint8List.fromList(pcmBytes);
        _fileStore.appendPcmChunk(chunk);
        _recordIncomingAudioPacket(chunk.length);

        // Stream to Gemini Live (buffered while connecting, flushed on 'ready')
        _geminiLive.sendPcmChunk(chunk);
      },
      onError: (Object err, StackTrace st) {
        DiagnosticLogService.instance.error(
          'SessionManager',
          'BLE audio stream error (${_audioDiagnosticsSummary()})',
          err,
          st,
        );
        _emitAudioHealth(bleConnected: false, stalled: true, force: true);
        _warningController.add('Audio stream interrupted: $err');
      },
      onDone: () {
        if (!_isRecording) return;
        DiagnosticLogService.instance.warn(
          'SessionManager',
          'BLE audio stream closed unexpectedly during recording (${_audioDiagnosticsSummary()})',
        );
        _bleDisconnectedDuringRecording = true;
        _emitAudioHealth(bleConnected: false, stalled: true, force: true);
        _warningController.add('Omi audio stream ended unexpectedly. Tap Finish to save captured audio.');
      },
    );

    // 5. Start Foreground notification service & log battery telemetry without
    // blocking UI navigation or local PCM capture.
    unawaited(_startForegroundServiceForGeneration(
      generation,
      startForegroundServiceFn: startForegroundServiceFn,
    ));

    unawaited(() async {
      String batteryOptStatus = 'n/a';
      if (Platform.isAndroid) {
        try {
          final ignoring = await FlutterForegroundTask.isIgnoringBatteryOptimizations;
          batteryOptStatus = ignoring ? 'unrestricted' : 'restricted';
        } catch (_) {
          batteryOptStatus = 'unknown';
        }
      }
      DiagnosticLogService.instance.info(
        'SessionManager',
        'Recording started: session=$sessionId device=${device.name}(${device.id})'
            ' codec=${device.codec.name} battery=${device.batteryLevel}%'
            ' mtu=${BleService.instance.negotiatedMtu}'
            ' opusLoaded=${AudioDecoder.instance.isOpusLoaded}'
            ' mode=${SettingsService.instance.liveTranscriptionMode}'
            ' lang=${SettingsService.instance.preferredLanguage}'
            ' batteryOpt=$batteryOptStatus'
            ' lifecycle=${_currentLifecycleName()}',
      );
    }());

    return true;
  }

  void _evaluateAudioHealthTick({DateTime? now}) {
    final timestamp = now ?? DateTime.now();
    final isZeroByteStall = !_bleDisconnectedDuringRecording &&
        _elapsedSeconds >= 5 &&
        _totalRecordedBytes == 0;
    final isStalled = _bleDisconnectedDuringRecording || isZeroByteStall;
    final isQuiet = !_bleDisconnectedDuringRecording &&
        _totalRecordedBytes > 0 &&
        _lastAudioAt != null &&
        timestamp.difference(_lastAudioAt!).inSeconds >= 5;

    final enteredQuiet = isQuiet && !_currentAudioHealth.quiet;
    if (isStalled != _currentAudioHealth.stalled ||
        isQuiet != _currentAudioHealth.quiet) {
      _emitAudioHealth(
        bleConnected: !_bleDisconnectedDuringRecording,
        stalled: isStalled,
        quiet: isQuiet,
        force: true,
        now: timestamp,
      );
      if (enteredQuiet) {
        DiagnosticLogService.instance.info(
          'SessionManager',
          'Audio stream idle (Omi VAD quiet) | ${_audioDiagnosticsSummary()}',
        );
      }
    }

    // Only raise a warning toast/banner for real connection faults (0 bytes received),
    // never for normal Omi firmware VAD silence suppression while BLE is connected.
    if (isZeroByteStall && !_stalledWarningEmitted) {
      _stalledWarningEmitted = true;
      const msg = 'No audio packets received from Omi yet. Check wearable connection.';
      final lastOpusErr = AudioDecoder.instance.lastDecodeError;
      final errSuffix = lastOpusErr != null ? ' lastOpusErr="$lastOpusErr"' : '';
      DiagnosticLogService.instance.warn(
        'SessionManager',
        '$msg | ${_audioDiagnosticsSummary()}$errSuffix',
      );
      unawaited(DiagnosticLogService.instance.flush());
      _warningController.add(msg);
    }
  }

  void _recordIncomingAudioPacket(int byteLength, {DateTime? now}) {
    final timestamp = now ?? DateTime.now();
    final isFirstPacket = _receivedPacketCount == 0;
    final wasStalled = _stalledWarningEmitted;
    final wasQuiet = _currentAudioHealth.quiet;
    final recoveredFromStall = wasStalled || _currentAudioHealth.stalled;
    _totalRecordedBytes += byteLength;
    _receivedPacketCount++;
    _lastAudioAt = timestamp;
    _stalledWarningEmitted = false;
    if (wasStalled) {
      DiagnosticLogService.instance.info(
        'SessionManager',
        'Audio stream recovered from stall | ${_audioDiagnosticsSummary()}',
      );
    } else if (wasQuiet) {
      DiagnosticLogService.instance.info(
        'SessionManager',
        'Audio stream active after quiet pause | ${_audioDiagnosticsSummary()}',
      );
    }
    _emitAudioHealth(
      bleConnected: !_bleDisconnectedDuringRecording,
      stalled: false,
      quiet: false,
      force: isFirstPacket || recoveredFromStall || wasQuiet,
      now: timestamp,
    );
  }

  void _emitAudioHealth({
    required bool bleConnected,
    required bool stalled,
    bool quiet = false,
    bool force = false,
    DateTime? now,
  }) {
    final timestamp = now ?? DateTime.now();
    final stateChanged =
        bleConnected != _currentAudioHealth.bleConnected ||
        stalled != _currentAudioHealth.stalled ||
        quiet != _currentAudioHealth.quiet;
    final elapsed = _lastAudioHealthEmittedAt == null
        ? null
        : timestamp.difference(_lastAudioHealthEmittedAt!);
    if (!force &&
        !stateChanged &&
        elapsed != null &&
        !elapsed.isNegative &&
        elapsed < _audioHealthEmitInterval) {
      return;
    }
    _lastAudioHealthEmittedAt = timestamp;
    _currentAudioHealth = RecordingAudioHealth(
      bytesReceived: _totalRecordedBytes,
      packetCount: _receivedPacketCount,
      bleConnected: bleConnected,
      stalled: stalled,
      quiet: quiet,
    );
    _audioHealthController.add(_currentAudioHealth);
  }

  @visibleForTesting
  void resetAudioHealthForTesting({DateTime? now}) {
    _totalRecordedBytes = 0;
    _receivedPacketCount = 0;
    _lastAudioAt = null;
    _lastAudioHealthEmittedAt = null;
    _bleDisconnectedDuringRecording = false;
    _stalledWarningEmitted = false;
    _emitAudioHealth(bleConnected: true, stalled: false, quiet: false, force: true, now: now);
  }

  @visibleForTesting
  void recordAudioPacketHealthForTesting(int byteLength, {DateTime? now}) {
    _recordIncomingAudioPacket(byteLength, now: now);
  }

  @visibleForTesting
  void evaluateAudioHealthTickForTesting({required int elapsedSeconds, DateTime? now}) {
    _elapsedSeconds = elapsedSeconds;
    _evaluateAudioHealthTick(now: now);
  }

  @visibleForTesting
  void emitAudioHealthForTesting({
    required bool bleConnected,
    required bool stalled,
    bool quiet = false,
    bool force = false,
    bool? bleDisconnected,
    bool? stalledWarningEmitted,
    DateTime? now,
  }) {
    if (bleDisconnected != null) {
      _bleDisconnectedDuringRecording = bleDisconnected;
    }
    if (stalledWarningEmitted != null) {
      _stalledWarningEmitted = stalledWarningEmitted;
    }
    _emitAudioHealth(
      bleConnected: bleConnected,
      stalled: stalled,
      quiet: quiet,
      force: force,
      now: now,
    );
  }

  Future<Session?> stopRecording() async {
    if (!_isRecording) return _activeSession;

    DiagnosticLogService.instance.info(
      'SessionManager',
      'Stopping recording: session=${_activeSession?.id} | ${_audioDiagnosticsSummary()}',
    );
    unawaited(DiagnosticLogService.instance.flush());

    _recordingGeneration++;
    _isRecording = false;
    _recordingStateController.add(false);
    _durationTimer?.cancel();
    _durationTimer = null;

    await _bleDeviceSub?.cancel();
    _bleDeviceSub = null;
    await _audioStreamSub?.cancel();
    _audioStreamSub = null;
    await _geminiTranscriptSub?.cancel();
    _geminiTranscriptSub = null;
    await _geminiStateSub?.cancel();
    _geminiStateSub = null;
    await _geminiAuthErrorSub?.cancel();
    _geminiAuthErrorSub = null;
    _currentLiveAuthError = null;
    _liveAuthErrorController.add(null);
    await _geminiLive.disconnect();
    _currentLiveTranscriptionState = LiveTranscriptionState.disabled;
    _liveTranscriptionStateController.add(LiveTranscriptionState.disabled);

    if (_activeSession == null) {
      await _stopForegroundServiceIfIdle();
      return null;
    }

    final finishTime = DateTime.now();
    final durationSec = _elapsedSeconds.toDouble();

    // Finalize disk-streamed PCM file into a durable local WAV file (<100ms)
    final wavFile = await _fileStore.finalizeActiveToWav(_activeSession!.id);

    final updatedSession = await finalizeStoppedSession(
      session: _activeSession!,
      wavFile: wavFile,
      liveTranscript: liveTranscript,
      finishTime: finishTime,
      durationSec: durationSec,
      awaitUpload: false,
    );

    _activeSession = null;
    _totalRecordedBytes = 0;
    _receivedPacketCount = 0;
    _lastAudioAt = null;
    _lastAudioHealthEmittedAt = null;
    _bleDisconnectedDuringRecording = false;
    _stalledWarningEmitted = false;
    _resetLiveTranscript();

    if (_activeDiarizingSessions.isNotEmpty) {
      await _updateForegroundNotificationForDiarization();
    } else {
      await _stopForegroundServiceIfIdle();
    }

    return updatedSession;
  }

  /// Finalizes a stopped session locally and on the backend.
  ///
  /// When [awaitUpload] is `false` (default for interactive stop), the finalized
  /// WAV is durably queued and uploaded/diarized asynchronously in the background
  /// so callers return immediately without blocking UI navigation.
  /// Handles 0-audio recordings cleanly so Firestore never remains stuck in `status='recording'`.
  @visibleForTesting
  Future<Session> finalizeStoppedSession({
    required Session session,
    File? wavFile,
    Uint8List? wavBytes,
    required String liveTranscript,
    required DateTime finishTime,
    required double durationSec,
    bool awaitUpload = true,
    bool? apiConfigured,
    Future<AudioUploadResult> Function(String sessionId, File wavFile)? uploadAudioFile,
    Future<Session?> Function(String sessionId, Uint8List wavBytes)? uploadAudio,
    Future<bool> Function(
      String sessionId,
      List<Segment> segments, {
      String title,
      String summary,
      String? status,
    })? saveSegments,
  }) async {
    final isConfigured = apiConfigured ?? ApiClient.instance.isConfigured;
    final doUploadFile = uploadAudioFile ??
        (String id, File file) => ApiClient.instance.uploadAudioFile(
              id,
              file,
              mode: session.transcriptionMode,
            );
    final doSaveSegments = saveSegments ?? ApiClient.instance.saveSegments;

    Session updatedSession = session.copyWith(
      status: SessionStatus.processing,
      errorMessage: '',
      finishedAt: finishTime,
      durationSeconds: durationSec,
    );
    _saveSessionLocally(updatedSession);

    final hasWavFile = wavFile != null && await wavFile.exists() && await wavFile.length() > 44;
    final hasWavBytes = wavBytes != null && wavBytes.length > 44;

    if (hasWavFile) {
      // Enqueue durably BEFORE uploading so interruptions/failures never lose the WAV
      _pendingUploads = await _fileStore.enqueuePendingUpload(
        PendingAudioUpload(
          sessionId: updatedSession.id,
          wavPath: wavFile.path,
          createdAt: finishTime,
        ),
      );
      _pendingUploadsController.add(_pendingUploads);

      if (isConfigured) {
        if (awaitUpload) {
          final result = await _uploadQueuedItem(
            updatedSession.id,
            wavFile,
            doUploadFile: doUploadFile,
          );
          if (result.session != null) {
            return result.session!;
          }
          return updatedSession;
        }

        // Non-blocking background upload & diarization
        _activeDiarizingSessions.add(updatedSession.id);
        _diarizingSessionsController.add(Set.unmodifiable(_activeDiarizingSessions));
        unawaited(_runBackgroundUpload(
          updatedSession.id,
          wavFile,
          doUploadFile: doUploadFile,
        ));
        return updatedSession;
      }
      const msg = 'Cloud Run URL not configured. Recording saved on device for later upload.';
      _lastUploadError = msg;
      _pendingUploads = await _fileStore.recordUploadFailure(updatedSession.id, msg);
      _pendingUploadsController.add(_pendingUploads);
      _warningController.add(msg);
      return updatedSession;
    }

    if (isConfigured && hasWavBytes) {
      try {
        final doUploadBytes = uploadAudio ?? ApiClient.instance.uploadAudio;
        final diarizedSession = await doUploadBytes(updatedSession.id, wavBytes);
        if (diarizedSession != null) {
          updatedSession = diarizedSession;
          _saveSessionLocally(updatedSession);
          return updatedSession;
        }
      } catch (e) {
        debugPrint('[SessionManager] Audio upload failed for ${updatedSession.id}: $e');
      }
      return updatedSession;
    }

    final cleanTranscript = liveTranscript.trim();
    if (cleanTranscript.isNotEmpty) {
      final seg = Segment(
        speaker: 'Speaker 1',
        speakerId: 0,
        text: cleanTranscript,
        start: 0.0,
        end: durationSec,
      );
      updatedSession = updatedSession.copyWith(
        status: SessionStatus.completed,
        errorMessage: '',
        segments: [seg],
      );
      _saveSessionLocally(updatedSession);

      if (isConfigured) {
        await doSaveSegments(
          updatedSession.id,
          [seg],
          title: updatedSession.title,
          summary: updatedSession.summary,
          status: SessionStatus.completed.name,
        );
      }
      return updatedSession;
    }

    // Zero audio bytes AND zero live transcript: transition cleanly to failed
    // so neither local cache nor Firestore stays stuck in status='recording'.
    const noAudioSummary = 'No audio was received from the Omi device.';
    updatedSession = updatedSession.copyWith(
      status: SessionStatus.failed,
      summary: noAudioSummary,
    );
    _saveSessionLocally(updatedSession);

    if (isConfigured) {
      await doSaveSegments(
        updatedSession.id,
        const [],
        title: updatedSession.title,
        summary: noAudioSummary,
        status: SessionStatus.failed.name,
      );
    }
    return updatedSession;
  }

  Future<void> _runBackgroundUpload(
    String sessionId,
    File wavFile, {
    required Future<AudioUploadResult> Function(String sessionId, File wavFile) doUploadFile,
  }) async {
    try {
      final result = await _uploadQueuedItem(
        sessionId,
        wavFile,
        doUploadFile: doUploadFile,
      );
      if (result.isSuccess && result.session != null) {
        _diarizationCompletedController.add(result.session!);
      }
    } finally {
      _activeDiarizingSessions.remove(sessionId);
      _diarizingSessionsController.add(Set.unmodifiable(_activeDiarizingSessions));
      await _stopForegroundServiceIfIdle();
    }
  }

  Future<AudioUploadResult> _uploadQueuedItem(
    String sessionId,
    File wavFile, {
    required Future<AudioUploadResult> Function(String sessionId, File wavFile) doUploadFile,
  }) async {
    final existing = _inFlightUploads[sessionId];
    if (existing != null) {
      DiagnosticLogService.instance.info(
        'SessionManager',
        'Coalescing duplicate upload request for in-flight session=$sessionId',
      );
      return existing;
    }

    final addedToActive = _activeDiarizingSessions.add(sessionId);
    if (addedToActive) {
      _diarizingSessionsController.add(Set.unmodifiable(_activeDiarizingSessions));
    }

    final future = () async {
      int fileBytes = 0;
      try {
        fileBytes = await wavFile.length();
      } catch (_) {}
      DiagnosticLogService.instance.info(
        'SessionManager',
        'Queued upload starting: session=$sessionId bytes=$fileBytes lifecycle=${_currentLifecycleName()} activeDiarizing=${_activeDiarizingSessions.length}',
      );
      final result = await doUploadFile(sessionId, wavFile);
      if (result.isSuccess && result.session != null) {
        _lastUploadError = null;
        _saveSessionLocally(result.session!);
        _pendingUploads = await _fileStore.markUploadComplete(sessionId);
        _pendingUploadsController.add(_pendingUploads);
        DiagnosticLogService.instance.info(
          'SessionManager',
          'Uploaded and cleaned up local WAV: session=$sessionId status=${result.statusCode} remainingPending=${_pendingUploads.length}',
        );
        unawaited(DiagnosticLogService.instance.flush());
        return result;
      }

      final errMsg = result.error ?? 'Audio upload failed; saved on device for retry.';
      _lastUploadError = errMsg;
      _pendingUploads = await _fileStore.recordUploadFailure(sessionId, errMsg);
      _pendingUploadsController.add(_pendingUploads);
      _warningController.add(errMsg);
      DiagnosticLogService.instance.warn(
        'SessionManager',
        'Keeping local WAV after upload failure: session=$sessionId status=${result.statusCode} lifecycle=${_currentLifecycleName()} err="$errMsg"',
      );
      unawaited(DiagnosticLogService.instance.flush());
      return result;
    }();

    _inFlightUploads[sessionId] = future;
    try {
      return await future;
    } finally {
      _inFlightUploads.remove(sessionId);
      if (addedToActive) {
        _activeDiarizingSessions.remove(sessionId);
        _diarizingSessionsController.add(Set.unmodifiable(_activeDiarizingSessions));
      }
    }
  }

  /// Retries uploading a single pending session WAV from disk.
  ///
  /// Coalesces with any already in-flight upload for [sessionId] to prevent
  /// duplicate concurrent uploads. When retrying after a prior failure or
  /// timeout (`attempts > 0`), checks if the backend already completed
  /// diarization for [sessionId] before re-uploading.
  Future<AudioUploadResult> retryPendingUpload(
    String sessionId, {
    Future<AudioUploadResult> Function(String sessionId, File wavFile)? uploadAudioFile,
    Future<Session?> Function(String sessionId)? fetchSession,
  }) async {
    final existing = _inFlightUploads[sessionId];
    if (existing != null) {
      DiagnosticLogService.instance.info(
        'SessionManager',
        'Retry coalesced with already in-flight upload: session=$sessionId',
      );
      return existing;
    }

    final item = pendingUploadFor(sessionId);
    if (item == null) {
      return const AudioUploadResult(error: 'No pending upload found for this session.');
    }
    DiagnosticLogService.instance.info(
      'SessionManager',
      'Retrying pending upload: session=$sessionId attempts=${item.attempts} inFlight=${_activeDiarizingSessions.contains(sessionId)} prevErr="${item.lastError ?? ""}"',
    );

    // If a prior upload timed out on the client after the server already
    // finished diarizing, reconcile with the completed server session instead
    // of uploading a duplicate copy.
    final checkRemote = fetchSession ??
        (uploadAudioFile == null && ApiClient.instance.isConfigured
            ? ApiClient.instance.getSession
            : null);
    if (item.attempts > 0 && checkRemote != null) {
      try {
        final remote = await checkRemote(sessionId);
        if (remote != null &&
            remote.status == SessionStatus.completed &&
            remote.hasAudio &&
            remote.segments.isNotEmpty) {
          _lastUploadError = null;
          _saveSessionLocally(remote);
          _pendingUploads = await _fileStore.markUploadComplete(sessionId);
          _pendingUploadsController.add(_pendingUploads);
          _diarizationCompletedController.add(remote);
          DiagnosticLogService.instance.info(
            'SessionManager',
            'Reconciled already-completed backend session on retry (skipped duplicate upload): session=$sessionId segments=${remote.segments.length}',
          );
          unawaited(DiagnosticLogService.instance.flush());
          return AudioUploadResult(session: remote, statusCode: 200);
        }
      } catch (e) {
        DiagnosticLogService.instance.warn(
          'SessionManager',
          'Pre-retry backend status check failed for session=$sessionId: $e',
        );
      }
    }

    final wavFile = File(item.wavPath);
    if (!await wavFile.exists()) {
      _pendingUploads = await _fileStore.markUploadComplete(sessionId);
      _pendingUploadsController.add(_pendingUploads);
      DiagnosticLogService.instance.warn(
        'SessionManager',
        'Pending upload local file missing on disk: session=$sessionId path=${item.wavPath}',
      );
      return const AudioUploadResult(error: 'Local audio file no longer exists on device.');
    }
    return _uploadQueuedItem(
      sessionId,
      wavFile,
      doUploadFile: uploadAudioFile ?? ApiClient.instance.uploadAudioFile,
    );
  }

  /// Retries all pending on-device WAV uploads sequentially.
  Future<int> retryAllPendingUploads({
    Future<AudioUploadResult> Function(String sessionId, File wavFile)? uploadAudioFile,
    Future<Session?> Function(String sessionId)? fetchSession,
  }) async {
    if (_retryingPendingUploads) return 0;
    _retryingPendingUploads = true;
    int succeeded = 0;
    try {
      final snapshot = List<PendingAudioUpload>.from(_pendingUploads);
      for (final item in snapshot) {
        final res = await retryPendingUpload(
          item.sessionId,
          uploadAudioFile: uploadAudioFile,
          fetchSession: fetchSession,
        );
        if (res.isSuccess) {
          succeeded++;
        }
      }
    } finally {
      _retryingPendingUploads = false;
    }
    return succeeded;
  }

  Future<BackendAccessStatus> refreshSessions({
    @visibleForTesting Future<ApiResult<List<Session>>> Function()? listSessionsDetailed,
    @visibleForTesting bool? isApiConfigured,
    @visibleForTesting BackendAuthMode? authModeOverride,
    @visibleForTesting bool? isSignedInOverride,
    @visibleForTesting String? emailOverride,
  }) {
    final existing = _refreshInFlight;
    if (existing != null) {
      return existing;
    }

    final generation = _cacheGeneration;
    late final Future<BackendAccessStatus> future;
    future = _executeRefreshSessions(
      generation: generation,
      listSessionsDetailed: listSessionsDetailed,
      isApiConfigured: isApiConfigured,
      authModeOverride: authModeOverride,
      isSignedInOverride: isSignedInOverride,
      emailOverride: emailOverride,
    ).whenComplete(() {
      if (identical(_refreshInFlight, future)) {
        _refreshInFlight = null;
      }
    });
    _refreshInFlight = future;
    return future;
  }

  Future<BackendAccessStatus> _executeRefreshSessions({
    required int generation,
    Future<ApiResult<List<Session>>> Function()? listSessionsDetailed,
    bool? isApiConfigured,
    BackendAuthMode? authModeOverride,
    bool? isSignedInOverride,
    String? emailOverride,
  }) async {
    final configured = isApiConfigured ?? ApiClient.instance.isConfigured;
    if (!configured) {
      const status = BackendAccessStatus.unknown();
      if (_cacheGeneration == generation) {
        _setBackendAccessStatus(status);
        _sessionsController.add(_cachedSessions);
      }
      return status;
    }

    final authMode = authModeOverride ?? AuthService.instance.authMode;
    final isSignedIn = isSignedInOverride ?? AuthService.instance.isSignedIn;
    if (listSessionsDetailed == null &&
        authMode == BackendAuthMode.firebaseConfigured &&
        !isSignedIn) {
      final status = BackendAccessStatus.unauthenticated(
        email: emailOverride,
        message: 'Sign in with your Google account to sync conversations.',
      );
      if (_cacheGeneration == generation) {
        _setBackendAccessStatus(status);
        _sessionsController.add(_cachedSessions);
      }
      return status;
    }

    try {
      final result = await (listSessionsDetailed ?? ApiClient.instance.listSessionsDetailed)();
      if (_cacheGeneration != generation) {
        return _backendAccessStatus;
      }
      final status = result.accessStatus;
      if (status.isAuthorized) {
        _cachedSessions = result.data ?? [];
        _sessionsController.add(_cachedSessions);
        await _cacheStore.saveIndex(_cachedSessions);
        if (_cacheGeneration != generation) {
          return _backendAccessStatus;
        }
        await _cacheStore.pruneDetails(
          _cachedSessions.map((s) => s.id).toSet(),
        );
        if (_cacheGeneration != generation) {
          return _backendAccessStatus;
        }
        _setBackendAccessStatus(status);
        return status;
      }

      _setBackendAccessStatus(status);
      _sessionsController.add(_cachedSessions);
      return status;
    } catch (e) {
      if (_cacheGeneration != generation) {
        return _backendAccessStatus;
      }
      final status = BackendAccessStatus.networkError(
        email: emailOverride ?? AuthService.instance.currentUser?.email,
        message: 'Failed to refresh sessions: $e',
      );
      _setBackendAccessStatus(status);
      _sessionsController.add(_cachedSessions);
      return status;
    }
  }

  /// Clears in-memory and persisted local sessions cache (e.g., on sign-out or
  /// backend switch) so stale conversations never leak across accounts/backends.
  Future<void> clearCachedSessions({BackendAccessStatus? nextStatus}) async {
    _cacheGeneration++;
    _refreshInFlight = null;
    _cachedSessions = [];
    _sessionsController.add(_cachedSessions);
    await _cacheStore.clear();
    if (nextStatus != null) {
      _setBackendAccessStatus(nextStatus);
    } else if (AuthService.instance.isFirebaseConfigured && !AuthService.instance.isSignedIn) {
      _setBackendAccessStatus(
        const BackendAccessStatus.unauthenticated(
          message: 'Sign in with your Google account to sync conversations.',
        ),
      );
    } else {
      _setBackendAccessStatus(const BackendAccessStatus.unknown());
    }
  }

  void updateCachedSession(Session session) {
    _saveSessionLocally(session);
  }

  /// Loads full cached session detail (including `segments` and `smartTranscript`)
  /// from on-device storage for offline viewing.
  Future<Session?> loadCachedSessionDetail(String sessionId) {
    return _cacheStore.loadDetail(sessionId);
  }

  /// Deletes a session from backend, local cache, and any queued local WAV file.
  Future<bool> deleteSession(
    String sessionId, {
    @visibleForTesting Future<bool> Function(String sessionId)? deleteRemote,
  }) async {
    final remoteOk = await (deleteRemote ?? ApiClient.instance.deleteSession)(sessionId);
    if (!remoteOk) return false;

    _cachedSessions.removeWhere((s) => s.id == sessionId);
    _sessionsController.add(_cachedSessions);
    await _cacheStore.saveIndex(_cachedSessions);
    await _cacheStore.deleteDetail(sessionId);

    _pendingUploads = await _fileStore.markUploadComplete(sessionId);
    _pendingUploadsController.add(_pendingUploads);
    return true;
  }

  void _saveSessionLocally(Session session) {
    final normalized = (session.status == SessionStatus.processing ||
            session.status == SessionStatus.completed) &&
        session.errorMessage.isNotEmpty
        ? session.copyWith(errorMessage: '')
        : session;
    final idx = _cachedSessions.indexWhere((s) => s.id == normalized.id);
    final Session? existing = idx >= 0 ? _cachedSessions[idx] : null;
    if (existing != null && existing.deepEquals(normalized)) {
      return;
    }
    final indexChanged = existing == null || !existing.metadataEquals(normalized);
    if (idx >= 0) {
      _cachedSessions[idx] = normalized;
    } else {
      _cachedSessions.insert(0, normalized);
    }
    _sessionsController.add(_cachedSessions);
    unawaited(_cacheStore.saveDetail(normalized));
    if (indexChanged) {
      unawaited(_cacheStore.saveIndex(_cachedSessions));
    }
  }

  Future<void> _loadLocalSessions() async {
    _cachedSessions = List<Session>.from(await _cacheStore.loadIndex());
    _sessionsController.add(_cachedSessions);
  }
}
