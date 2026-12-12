import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'package:flutter/foundation.dart';
import 'package:path_provider/path_provider.dart';

import 'audio_decoder.dart';

/// Metadata for a locally persisted WAV file waiting to be uploaded to Cloud Run.
class PendingAudioUpload {
  final String sessionId;
  final String wavPath;
  final DateTime createdAt;
  final int attempts;
  final String? lastError;

  const PendingAudioUpload({
    required this.sessionId,
    required this.wavPath,
    required this.createdAt,
    this.attempts = 0,
    this.lastError,
  });

  PendingAudioUpload copyWith({
    int? attempts,
    String? lastError,
  }) {
    return PendingAudioUpload(
      sessionId: sessionId,
      wavPath: wavPath,
      createdAt: createdAt,
      attempts: attempts ?? this.attempts,
      lastError: lastError ?? this.lastError,
    );
  }

  Map<String, dynamic> toJson() => {
        'session_id': sessionId,
        'wav_path': wavPath,
        'created_at': createdAt.toUtc().toIso8601String(),
        'attempts': attempts,
        if (lastError != null) 'last_error': lastError,
      };

  factory PendingAudioUpload.fromJson(Map<String, dynamic> json) {
    return PendingAudioUpload(
      sessionId: json['session_id'] as String? ?? '',
      wavPath: json['wav_path'] as String? ?? '',
      createdAt: DateTime.tryParse(json['created_at'] as String? ?? '')?.toLocal() ?? DateTime.now(),
      attempts: json['attempts'] as int? ?? 0,
      lastError: json['last_error'] as String?,
    );
  }
}

/// Persists active PCM recording streams and finalized WAV files under
/// `getApplicationDocumentsDirectory()/omi_recordings` with a durable pending upload queue.
class RecordingFileStore {
  RecordingFileStore({
    Future<Directory> Function()? baseDirProvider,
    int flushThresholdBytes = defaultFlushThresholdBytes,
    Duration flushInterval = defaultFlushInterval,
    @visibleForTesting Future<RandomAccessFile> Function(File file)? fileOpener,
  })  : _baseDirProvider = baseDirProvider ?? getApplicationDocumentsDirectory,
        _flushThresholdBytes = flushThresholdBytes,
        _flushInterval = flushInterval,
        _fileOpener = fileOpener ?? _defaultFileOpener;

  static const String _recordingsSubdir = 'omi_recordings';
  static const String _queueFileName = 'pending_uploads.json';

  /// Default batch size threshold: 16 KB (~0.5 seconds of 16 kHz 16-bit mono PCM).
  static const int defaultFlushThresholdBytes = 16 * 1024;

  /// Default durability flush cadence: 2 seconds so orphaned `.pcm` files survive crashes.
  static const Duration defaultFlushInterval = Duration(seconds: 2);

  static Future<RandomAccessFile> _defaultFileOpener(File file) =>
      file.open(mode: FileMode.write);

  final Future<Directory> Function() _baseDirProvider;
  final int _flushThresholdBytes;
  final Duration _flushInterval;
  final Future<RandomAccessFile> Function(File file) _fileOpener;

  RandomAccessFile? _activePcmFile;
  File? _activePcmPath;
  String? _activeSessionId;

  final BytesBuilder _pendingBuffer = BytesBuilder();
  Timer? _flushTimer;
  Future<void>? _drainFuture;
  Future<void>? _closeFuture;
  bool _flushRequested = false;
  bool _hasUnflushedWrites = false;
  bool _closing = false;
  DateTime? _lastDiskFlushAt;

  Future<Directory> _recordingsDir() async {
    final base = await _baseDirProvider();
    final dir = Directory('${base.path}/$_recordingsSubdir');
    if (!await dir.exists()) {
      await dir.create(recursive: true);
    }
    return dir;
  }

  Future<File> _queueFile() async {
    final dir = await _recordingsDir();
    return File('${dir.path}/$_queueFileName');
  }

  /// Opens a new on-device PCM file for streaming chunks during an active recording.
  Future<File> startPcmStream(String sessionId) async {
    await closeActivePcmStream();
    final dir = await _recordingsDir();
    final pcmFile = File('${dir.path}/$sessionId.pcm');
    final raf = await _fileOpener(pcmFile);
    _activePcmPath = pcmFile;
    _activeSessionId = sessionId;
    _pendingBuffer.clear();
    _flushRequested = false;
    _hasUnflushedWrites = false;
    _closing = false;
    _lastDiskFlushAt = DateTime.now();
    _activePcmFile = raf;
    _flushTimer = Timer.periodic(_flushInterval, (_) => _onFlushTimerTick());
    return pcmFile;
  }

  /// Buffers a decoded 16kHz PCM chunk in memory and triggers asynchronous batched disk writes.
  void appendPcmChunk(Uint8List chunk) {
    if (_activePcmFile == null || _closing || chunk.isEmpty) return;
    _pendingBuffer.add(chunk);
    if (_pendingBuffer.length >= _flushThresholdBytes) {
      _triggerDrain();
    }
  }

  void _onFlushTimerTick() {
    if (_activePcmFile == null || _closing) return;
    if (_pendingBuffer.isNotEmpty || _hasUnflushedWrites) {
      _flushRequested = true;
      _triggerDrain();
    }
  }

  void _triggerDrain() {
    if (_drainFuture != null) return;
    final raf = _activePcmFile;
    if (raf == null) return;
    _drainFuture = _drainLoop(raf);
  }

  Future<void> _drainLoop(RandomAccessFile raf) async {
    try {
      while (true) {
        if (_pendingBuffer.isNotEmpty) {
          final batch = _pendingBuffer.takeBytes();
          await raf.writeFrom(batch);
          _hasUnflushedWrites = true;
        }

        final now = DateTime.now();
        final durabilityDue = _flushRequested ||
            (_lastDiskFlushAt != null &&
                now.difference(_lastDiskFlushAt!) >= _flushInterval);
        if (durabilityDue && _hasUnflushedWrites) {
          _flushRequested = false;
          await raf.flush();
          _hasUnflushedWrites = false;
          _lastDiskFlushAt = DateTime.now();
        } else if (_flushRequested && !_hasUnflushedWrites) {
          _flushRequested = false;
        }

        if (_pendingBuffer.isEmpty && !(_flushRequested && _hasUnflushedWrites)) {
          break;
        }
      }
    } catch (e) {
      debugPrint('[RecordingFileStore] Failed writing PCM chunk for $_activeSessionId: $e');
    } finally {
      _drainFuture = null;
    }
  }

  /// Closes the active PCM file without deleting it.
  Future<void> closeActivePcmStream() {
    if (_closeFuture != null) return _closeFuture!;
    final future = _performCloseActivePcmStream();
    _closeFuture = future;
    return future.whenComplete(() {
      if (identical(_closeFuture, future)) {
        _closeFuture = null;
      }
    });
  }

  Future<void> _performCloseActivePcmStream() async {
    _flushTimer?.cancel();
    _flushTimer = null;

    final raf = _activePcmFile;
    if (raf == null) {
      _pendingBuffer.clear();
      _flushRequested = false;
      _hasUnflushedWrites = false;
      _lastDiskFlushAt = null;
      return;
    }

    _closing = true;
    try {
      if (_drainFuture != null) {
        await _drainFuture;
      }

      if (_pendingBuffer.isNotEmpty) {
        final remaining = _pendingBuffer.takeBytes();
        try {
          await raf.writeFrom(remaining);
          _hasUnflushedWrites = true;
        } catch (e) {
          debugPrint('[RecordingFileStore] Failed writing final PCM chunk for $_activeSessionId: $e');
        }
      }

      try {
        await raf.flush();
      } catch (e) {
        debugPrint('[RecordingFileStore] Failed flushing PCM stream for $_activeSessionId: $e');
      }
      try {
        await raf.close();
      } catch (e) {
        debugPrint('[RecordingFileStore] Failed closing PCM stream for $_activeSessionId: $e');
      }
    } finally {
      _activePcmFile = null;
      _pendingBuffer.clear();
      _flushRequested = false;
      _hasUnflushedWrites = false;
      _lastDiskFlushAt = null;
      _closing = false;
    }
  }

  /// Finalizes the active PCM file into a RIFF WAV file on disk and deletes the temp `.pcm`.
  ///
  /// Returns `null` if no PCM bytes were written (0-byte recording).
  Future<File?> finalizeActiveToWav(String sessionId) async {
    final pcmFile = _activePcmPath;
    await closeActivePcmStream();
    _activePcmPath = null;
    _activeSessionId = null;

    if (pcmFile == null || !await pcmFile.exists()) {
      return null;
    }

    return convertPcmFileToWav(sessionId, pcmFile);
  }

  /// Streams a `.pcm` file into `<sessionId>.wav` with a 44-byte RIFF header, then removes `.pcm`.
  Future<File?> convertPcmFileToWav(String sessionId, File pcmFile) async {
    if (!await pcmFile.exists()) return null;
    final pcmLength = await pcmFile.length();
    if (pcmLength <= 0) {
      try {
        await pcmFile.delete();
      } catch (_) {}
      return null;
    }

    final dir = await _recordingsDir();
    final wavFile = File('${dir.path}/$sessionId.wav');
    final sink = wavFile.openWrite();
    try {
      sink.add(AudioDecoder.createWavHeader(pcmLength));
      await sink.addStream(pcmFile.openRead());
      await sink.flush();
    } finally {
      await sink.close();
    }

    try {
      await pcmFile.delete();
    } catch (_) {}

    return wavFile;
  }

  /// Recovers any orphaned `.pcm` files left behind by a crash/process kill and queues them as WAVs.
  Future<List<PendingAudioUpload>> recoverOrphanedPcmFiles({String? activeSessionId}) async {
    final dir = await _recordingsDir();
    final queue = await loadPendingUploads();
    final existingIds = queue.map((e) => e.sessionId).toSet();
    bool changed = false;

    await for (final entity in dir.list()) {
      if (entity is! File || !entity.path.endsWith('.pcm')) continue;
      final fileName = entity.uri.pathSegments.last;
      final sessionId = fileName.substring(0, fileName.length - 4);
      if (sessionId.isEmpty || sessionId == activeSessionId) continue;

      final wavFile = await convertPcmFileToWav(sessionId, entity);
      if (wavFile != null && !existingIds.contains(sessionId)) {
        debugPrint('[RecordingFileStore] Recovered interrupted recording $sessionId -> ${wavFile.path}');
        queue.insert(
          0,
          PendingAudioUpload(
            sessionId: sessionId,
            wavPath: wavFile.path,
            createdAt: DateTime.now(),
            lastError: 'Interrupted before upload completed',
          ),
        );
        existingIds.add(sessionId);
        changed = true;
      }
    }

    // Also prune entries whose WAV file no longer exists on disk
    final validQueue = <PendingAudioUpload>[];
    for (final entry in queue) {
      if (await File(entry.wavPath).exists()) {
        validQueue.add(entry);
      } else {
        changed = true;
      }
    }

    if (changed) {
      await savePendingUploads(validQueue);
    }
    return validQueue;
  }

  Future<List<PendingAudioUpload>> loadPendingUploads() async {
    try {
      final file = await _queueFile();
      if (!await file.exists()) return [];
      final raw = await file.readAsString();
      final decoded = jsonDecode(raw) as List<dynamic>;
      return decoded
          .map((e) => PendingAudioUpload.fromJson(e as Map<String, dynamic>))
          .where((e) => e.sessionId.isNotEmpty && e.wavPath.isNotEmpty)
          .toList();
    } catch (e) {
      debugPrint('[RecordingFileStore] Failed loading pending uploads queue: $e');
      return [];
    }
  }

  Future<void> savePendingUploads(List<PendingAudioUpload> queue) async {
    try {
      final file = await _queueFile();
      await file.writeAsString(jsonEncode(queue.map((e) => e.toJson()).toList()), flush: true);
    } catch (e) {
      debugPrint('[RecordingFileStore] Failed saving pending uploads queue: $e');
    }
  }

  Future<List<PendingAudioUpload>> enqueuePendingUpload(PendingAudioUpload item) async {
    final queue = await loadPendingUploads();
    final idx = queue.indexWhere((e) => e.sessionId == item.sessionId);
    if (idx >= 0) {
      queue[idx] = item;
    } else {
      queue.insert(0, item);
    }
    await savePendingUploads(queue);
    return queue;
  }

  /// Removes a completed upload from the queue and deletes its local WAV file.
  Future<List<PendingAudioUpload>> markUploadComplete(String sessionId) async {
    final queue = await loadPendingUploads();
    final matches = queue.where((e) => e.sessionId == sessionId).toList();
    queue.removeWhere((e) => e.sessionId == sessionId);
    await savePendingUploads(queue);

    for (final item in matches) {
      try {
        final f = File(item.wavPath);
        if (await f.exists()) {
          await f.delete();
        }
      } catch (e) {
        debugPrint('[RecordingFileStore] Failed deleting uploaded WAV ${item.wavPath}: $e');
      }
    }
    return queue;
  }

  Future<List<PendingAudioUpload>> recordUploadFailure(String sessionId, String errorMessage) async {
    final queue = await loadPendingUploads();
    final idx = queue.indexWhere((e) => e.sessionId == sessionId);
    if (idx >= 0) {
      final current = queue[idx];
      queue[idx] = current.copyWith(
        attempts: current.attempts + 1,
        lastError: errorMessage,
      );
      await savePendingUploads(queue);
    }
    return queue;
  }
}
