import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:omi_pixel/services/audio_decoder.dart';
import 'package:omi_pixel/services/recording_file_store.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// Delegating [RandomAccessFile] wrapper for deterministic testing of sync vs async
/// disk calls, strict non-concurrency, artificial write latency, and write failures.
class _InstrumentedRandomAccessFile implements RandomAccessFile {
  _InstrumentedRandomAccessFile(
    this._delegate, {
    this.writeDelay = Duration.zero,
    this.failWriteOnCall,
  });

  final RandomAccessFile _delegate;
  final Duration writeDelay;
  final int? failWriteOnCall;

  int syncWriteCount = 0;
  int syncFlushCount = 0;
  int syncSetPositionCount = 0;
  int syncLengthCount = 0;
  int asyncWriteCount = 0;
  int asyncFlushCount = 0;
  int asyncSetPositionCount = 0;
  int closeCount = 0;
  int bytesWritten = 0;
  final List<int> setPositionCalls = <int>[];

  bool _asyncOpInFlight = false;
  int concurrentOpViolations = 0;
  bool get isBusy => _asyncOpInFlight;

  Future<T> _guardedAsync<T>(Future<T> Function() action) async {
    if (_asyncOpInFlight) {
      concurrentOpViolations++;
      throw FileSystemException(
        'An async operation is currently pending',
        _delegate.path,
      );
    }
    _asyncOpInFlight = true;
    try {
      return await action();
    } finally {
      _asyncOpInFlight = false;
    }
  }

  @override
  String get path => _delegate.path;

  @override
  Future<RandomAccessFile> writeFrom(
    List<int> buffer, [
    int start = 0,
    int? end,
  ]) {
    return _guardedAsync(() async {
      asyncWriteCount++;
      if (writeDelay > Duration.zero) {
        await Future<void>.delayed(writeDelay);
      }
      if (failWriteOnCall != null && asyncWriteCount == failWriteOnCall) {
        throw FileSystemException('Simulated async write failure', _delegate.path);
      }
      final effectiveEnd = end ?? buffer.length;
      await _delegate.writeFrom(buffer, start, end);
      bytesWritten += effectiveEnd - start;
      return this;
    });
  }

  @override
  void writeFromSync(List<int> buffer, [int start = 0, int? end]) {
    syncWriteCount++;
    _delegate.writeFromSync(buffer, start, end);
  }

  @override
  Future<RandomAccessFile> flush() {
    return _guardedAsync(() async {
      asyncFlushCount++;
      await _delegate.flush();
      return this;
    });
  }

  @override
  void flushSync() {
    syncFlushCount++;
    _delegate.flushSync();
  }

  @override
  Future<void> close() {
    return _guardedAsync(() async {
      closeCount++;
      await _delegate.close();
    });
  }

  @override
  void closeSync() => _delegate.closeSync();

  @override
  Future<int> length() => _guardedAsync(() => _delegate.length());

  @override
  int lengthSync() {
    syncLengthCount++;
    return _delegate.lengthSync();
  }

  @override
  Future<RandomAccessFile> lock([
    FileLock mode = FileLock.exclusive,
    int start = 0,
    int end = -1,
  ]) =>
      _delegate.lock(mode, start, end);

  @override
  void lockSync([
    FileLock mode = FileLock.exclusive,
    int start = 0,
    int end = -1,
  ]) =>
      _delegate.lockSync(mode, start, end);

  @override
  Future<int> position() => _delegate.position();

  @override
  int positionSync() => _delegate.positionSync();

  @override
  Future<Uint8List> read(int count) => _delegate.read(count);

  @override
  Future<int> readByte() => _delegate.readByte();

  @override
  int readByteSync() => _delegate.readByteSync();

  @override
  Future<int> readInto(List<int> buffer, [int start = 0, int? end]) =>
      _delegate.readInto(buffer, start, end);

  @override
  int readIntoSync(List<int> buffer, [int start = 0, int? end]) =>
      _delegate.readIntoSync(buffer, start, end);

  @override
  Uint8List readSync(int count) => _delegate.readSync(count);

  @override
  Future<RandomAccessFile> setPosition(int position) {
    return _guardedAsync(() async {
      asyncSetPositionCount++;
      setPositionCalls.add(position);
      await _delegate.setPosition(position);
      return this;
    });
  }

  @override
  void setPositionSync(int position) {
    syncSetPositionCount++;
    _delegate.setPositionSync(position);
  }

  @override
  Future<RandomAccessFile> truncate(int length) => _delegate.truncate(length);

  @override
  void truncateSync(int length) => _delegate.truncateSync(length);

  @override
  Future<RandomAccessFile> unlock([int start = 0, int end = -1]) =>
      _delegate.unlock(start, end);

  @override
  void unlockSync([int start = 0, int end = -1]) =>
      _delegate.unlockSync(start, end);

  @override
  Future<RandomAccessFile> writeByte(int value) => _delegate.writeByte(value);

  @override
  int writeByteSync(int value) => _delegate.writeByteSync(value);

  @override
  Future<RandomAccessFile> writeString(
    String string, {
    Encoding encoding = utf8,
  }) =>
      _delegate.writeString(string, encoding: encoding);

  @override
  void writeStringSync(String string, {Encoding encoding = utf8}) =>
      _delegate.writeStringSync(string, encoding: encoding);
}

void main() {
  group('RecordingFileStore buffered async PCM writes', () {
    test('Benchmark: appendPcmChunk dispatches without sync I/O and batches disk writes', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_async_bench_');
      addTearDown(() => tempDir.delete(recursive: true));

      final opened = <_InstrumentedRandomAccessFile>[];
      final store = RecordingFileStore(
        baseDirProvider: () async => tempDir,
        fileOpener: (file) async {
          final raf = _InstrumentedRandomAccessFile(await file.open(mode: FileMode.write));
          opened.add(raf);
          return raf;
        },
      );

      // Brief JIT warmup so cold compilation is not counted in dispatch wall time
      final warmupChunk = Uint8List(640);
      await store.startPcmStream('bench_warmup');
      for (int i = 0; i < 60; i++) {
        store.appendPcmChunk(warmupChunk);
      }
      await store.finalizeActiveToWav('bench_warmup');

      // 1) opusCV1: 1,000 chunks of 640 bytes (20s @ 50 Hz) — burst dispatch timing
      final chunk640 = Uint8List.fromList(List<int>.generate(640, (i) => i & 0xFF));
      await store.startPcmStream('bench_cv1');
      final swCv1 = Stopwatch()..start();
      for (int i = 0; i < 1000; i++) {
        store.appendPcmChunk(chunk640);
      }
      swCv1.stop();
      final wavCv1 = await store.finalizeActiveToWav('bench_cv1');
      final rafCv1 = opened.last;

      expect(wavCv1, isNotNull);
      expect(await wavCv1!.length(), 44 + 1000 * 640);
      expect(rafCv1.syncWriteCount, 0);
      expect(rafCv1.syncFlushCount, 0);
      expect(rafCv1.concurrentOpViolations, 0);
      expect(rafCv1.asyncWriteCount, lessThanOrEqualTo(45));
      expect(swCv1.elapsedMicroseconds / 10, lessThan(5000)); // < 5 ms per 100 frames (tolerant of CI CPU contention)

      // 2) opusDevKit: 2,000 chunks of 320 bytes (20s @ 100 Hz) — paced arrival simulation
      final chunk320 = Uint8List.fromList(List<int>.generate(320, (i) => (i * 3) & 0xFF));
      await store.startPcmStream('bench_devkit');
      int devKitDispatchUs = 0;
      for (int batch = 0; batch < 40; batch++) {
        final swBatch = Stopwatch()..start();
        for (int i = 0; i < 50; i++) {
          store.appendPcmChunk(chunk320);
        }
        swBatch.stop();
        devKitDispatchUs += swBatch.elapsedMicroseconds;
        // Yield between ~16 KB bursts to simulate real-time 100 Hz frame arrival
        await Future<void>.delayed(Duration.zero);
      }
      final wavDevKit = await store.finalizeActiveToWav('bench_devkit');
      final rafDevKit = opened.last;

      expect(wavDevKit, isNotNull);
      expect(await wavDevKit!.length(), 44 + 2000 * 320);
      expect(rafDevKit.syncWriteCount, 0);
      expect(rafDevKit.syncFlushCount, 0);
      expect(rafDevKit.concurrentOpViolations, 0);
      expect(rafDevKit.asyncWriteCount, inInclusiveRange(1, 45));
      expect(devKitDispatchUs / 20, lessThan(5000)); // < 5 ms per 100 frames (tolerant of CI CPU contention)

      // ignore: avoid_print
      print(
        'POST-FIX opusCV1 (1000x640B): ${swCv1.elapsedMicroseconds} us total '
        '(${(swCv1.elapsedMicroseconds / 10).toStringAsFixed(1)} us / 100 frames, '
        '${rafCv1.asyncWriteCount} async writes, ${rafCv1.syncWriteCount} sync writes)',
      );
      // ignore: avoid_print
      print(
        'POST-FIX opusDevKit (2000x320B paced): $devKitDispatchUs us total '
        '(${(devKitDispatchUs / 20).toStringAsFixed(1)} us / 100 frames, '
        '${rafDevKit.asyncWriteCount} async writes, ${rafDevKit.syncWriteCount} sync writes)',
      );
    });

    test('appendPcmChunk performs zero sync writes and finalizeActiveToWav preserves exact FIFO bytes', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_fifo_test_');
      addTearDown(() => tempDir.delete(recursive: true));

      final opened = <_InstrumentedRandomAccessFile>[];
      final store = RecordingFileStore(
        baseDirProvider: () async => tempDir,
        fileOpener: (file) async {
          final raf = _InstrumentedRandomAccessFile(await file.open(mode: FileMode.write));
          opened.add(raf);
          return raf;
        },
      );

      // Test both small (100 x 320B) and large (6,000 x 640B) sessions
      for (final spec in [
        (sessionId: 'sess_small', count: 100, chunkSize: 320),
        (sessionId: 'sess_large', count: 6000, chunkSize: 640),
      ]) {
        final expected = BytesBuilder();
        final pcmFile = await store.startPcmStream(spec.sessionId);

        for (int i = 0; i < spec.count; i++) {
          final chunk = Uint8List(spec.chunkSize);
          final fill = i & 0xFF;
          final marker = (i >> 8) & 0xFF;
          chunk.fillRange(0, chunk.length, fill);
          chunk[0] = marker;
          chunk[chunk.length - 1] = (fill ^ marker) & 0xFF;
          expected.add(chunk);
          store.appendPcmChunk(chunk);
        }

        final raf = opened.last;
        expect(raf.syncWriteCount, 0);
        expect(raf.syncFlushCount, 0);

        final wavFile = await store.finalizeActiveToWav(spec.sessionId);
        expect(wavFile, isNotNull);
        expect(await wavFile!.exists(), isTrue);
        expect(await pcmFile.exists(), isFalse);
        expect(raf.concurrentOpViolations, 0);
        expect(raf.closeCount, 1);

        final wavBytes = await wavFile.readAsBytes();
        final expectedBytes = expected.takeBytes();
        expect(wavBytes.length, 44 + expectedBytes.length);
        expect(String.fromCharCodes(wavBytes.sublist(0, 4)), 'RIFF');
        expect(String.fromCharCodes(wavBytes.sublist(8, 12)), 'WAVE');
        expect(wavBytes.sublist(44), orderedEquals(expectedBytes));
      }
    });

    test('periodic durability flush persists orphaned PCM for recoverOrphanedPcmFiles without finalizeActiveToWav', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_crash_recovery_test_');
      addTearDown(() => tempDir.delete(recursive: true));

      final opened = <_InstrumentedRandomAccessFile>[];
      final crashingStore = RecordingFileStore(
        baseDirProvider: () async => tempDir,
        flushThresholdBytes: 64 * 1024, // Keep threshold high so only the periodic timer drives flushes
        flushInterval: const Duration(milliseconds: 50),
        fileOpener: (file) async {
          final raf = _InstrumentedRandomAccessFile(await file.open(mode: FileMode.write));
          opened.add(raf);
          return raf;
        },
      );
      addTearDown(() => crashingStore.closeActivePcmStream());

      final pcmFile = await crashingStore.startPcmStream('sess_crash_periodic');
      final expected = BytesBuilder();

      final raf = opened.single;

      // Append chunks across 3 periodic flush intervals without finalizing.
      // Wait for each timer-driven async flush to complete (with a bounded
      // deadline) so slow CI fsyncs do not coalesce intervals and flake.
      for (int interval = 0; interval < 3; interval++) {
        final targetFlushes = raf.asyncFlushCount + 1;
        final chunk = Uint8List.fromList(List<int>.filled(640, interval + 10));
        expected.add(chunk);
        crashingStore.appendPcmChunk(chunk);

        final deadline = DateTime.now().add(const Duration(seconds: 2));
        while ((raf.asyncFlushCount < targetFlushes || raf._asyncOpInFlight) &&
            DateTime.now().isBefore(deadline)) {
          await Future<void>.delayed(const Duration(milliseconds: 20));
        }
      }

      expect(raf.syncWriteCount, 0);
      expect(raf.syncFlushCount, 0);
      expect(raf.syncSetPositionCount, 0);
      expect(raf.asyncFlushCount, greaterThanOrEqualTo(2));
      expect(pcmFile.path, endsWith('.wav.part'));
      expect(await pcmFile.exists(), isTrue);
      expect(await pcmFile.length(), 44 + 640 * 3);

      // Close handle without calling finalizeActiveToWav (simulates process kill after periodic flush)
      await crashingStore.closeActivePcmStream();

      // New store instance after restart recovers orphaned .pcm -> .wav + pending_uploads.json
      final restartedStore = RecordingFileStore(baseDirProvider: () async => tempDir);
      final recovered = await restartedStore.recoverOrphanedPcmFiles();

      expect(recovered.any((u) => u.sessionId == 'sess_crash_periodic'), isTrue);
      expect(await pcmFile.exists(), isFalse);

      final item = recovered.firstWhere((u) => u.sessionId == 'sess_crash_periodic');
      final wavFile = File(item.wavPath);
      expect(await wavFile.exists(), isTrue);
      final wavBytes = await wavFile.readAsBytes();
      final expectedBytes = expected.takeBytes();
      expect(wavBytes.length, 44 + expectedBytes.length);
      expect(String.fromCharCodes(wavBytes.sublist(0, 4)), 'RIFF');
      expect(wavBytes.sublist(44), orderedEquals(expectedBytes));

      final persistedQueue = await restartedStore.loadPendingUploads();
      expect(persistedQueue.any((u) => u.sessionId == 'sess_crash_periodic'), isTrue);
    });

    test('concurrency: finalizeActiveToWav and startPcmStream wait for in-flight writes with zero dropped bytes', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_concurrency_test_');
      addTearDown(() => tempDir.delete(recursive: true));

      final opened = <_InstrumentedRandomAccessFile>[];
      final store = RecordingFileStore(
        baseDirProvider: () async => tempDir,
        flushThresholdBytes: 4 * 1024,
        flushInterval: const Duration(milliseconds: 100),
        fileOpener: (file) async {
          final raf = _InstrumentedRandomAccessFile(
            await file.open(mode: FileMode.write),
            writeDelay: const Duration(milliseconds: 25),
          );
          opened.add(raf);
          return raf;
        },
      );

      // 1) Burst append followed immediately by finalizeActiveToWav while writeFrom is in flight
      await store.startPcmStream('sess_conc_finalize');
      final expected = BytesBuilder();
      for (int i = 0; i < 40; i++) {
        final chunk = Uint8List.fromList(List<int>.filled(640, (i + 1) & 0xFF));
        expected.add(chunk);
        store.appendPcmChunk(chunk);
      }

      final wavFile = await store.finalizeActiveToWav('sess_conc_finalize');
      final raf1 = opened[0];
      expect(wavFile, isNotNull);
      expect(raf1.concurrentOpViolations, 0);
      expect(raf1.closeCount, 1);

      final wavBytes = await wavFile!.readAsBytes();
      final expectedBytes = expected.takeBytes();
      expect(wavBytes.length, 44 + expectedBytes.length);
      expect(wavBytes.sublist(44), orderedEquals(expectedBytes));

      // 2) Burst append followed immediately by startPcmStream(newSession) + concurrent closeActivePcmStream
      await store.startPcmStream('sess_conc_first');
      for (int i = 0; i < 20; i++) {
        store.appendPcmChunk(Uint8List.fromList(List<int>.filled(640, 7)));
      }
      // Immediately start a new stream while first stream's async write is in flight
      await store.startPcmStream('sess_conc_second');
      final raf2 = opened[1];
      expect(raf2.concurrentOpViolations, 0);
      expect(raf2.closeCount, 1);

      // Append to second stream and issue two concurrent closeActivePcmStream calls
      for (int i = 0; i < 15; i++) {
        store.appendPcmChunk(Uint8List.fromList(List<int>.filled(640, 9)));
      }
      await Future.wait([
        store.closeActivePcmStream(),
        store.closeActivePcmStream(),
      ]);
      final raf3 = opened[2];
      expect(raf3.concurrentOpViolations, 0);
      expect(raf3.closeCount, 1);
      expect(raf3.bytesWritten, 44 + 15 * 640);
    });

    test('async write error is logged and clears in-flight state without deadlocking subsequent writes or close', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_error_test_');
      addTearDown(() => tempDir.delete(recursive: true));

      final logs = <String>[];
      final originalDebugPrint = debugPrint;
      debugPrint = (String? message, {int? wrapWidth}) {
        if (message != null) logs.add(message);
      };
      addTearDown(() => debugPrint = originalDebugPrint);

      final opened = <_InstrumentedRandomAccessFile>[];
      final store = RecordingFileStore(
        baseDirProvider: () async => tempDir,
        flushThresholdBytes: 1024,
        fileOpener: (file) async {
          final raf = _InstrumentedRandomAccessFile(
            await file.open(mode: FileMode.write),
            // Call 1 writes the 44-byte placeholder header; call 2 is the first PCM chunk batch.
            failWriteOnCall: 2,
          );
          opened.add(raf);
          return raf;
        },
      );

      await store.startPcmStream('sess_err_recovery');
      // Trigger first failing batch
      store.appendPcmChunk(Uint8List.fromList(List<int>.filled(1024, 1)));
      await Future<void>.delayed(const Duration(milliseconds: 20));

      expect(
        logs.any((m) => m.contains('Failed writing PCM chunk for sess_err_recovery')),
        isTrue,
      );

      // Subsequent chunks and finalization must still succeed without deadlocking
      final secondChunk = Uint8List.fromList(List<int>.filled(1024, 2));
      store.appendPcmChunk(secondChunk);
      final wavFile = await store.finalizeActiveToWav('sess_err_recovery');

      final raf = opened.single;
      expect(raf.concurrentOpViolations, 0);
      expect(raf.closeCount, 1);
      expect(wavFile, isNotNull);
      final wavBytes = await wavFile!.readAsBytes();
      expect(wavBytes.length, 44 + secondChunk.length);
      expect(wavBytes.sublist(44), orderedEquals(secondChunk));
    });
  });

  group('In-place WAV header reservation and O(1) finalization', () {
    test('Benchmark: before-and-after O(1) finalization and .wav.part recovery across 1-min and 60-min payloads', () async {
      const int bytesPerMinute = 60 * 32000; // 1,920,000 bytes (1.92 MB)
      const int oneMinuteBytes = bytesPerMinute;
      const int sixtyMinuteBytes = 60 * bytesPerMinute; // 115,200,000 bytes (115.2 MB)
      const int blockSize = 1024 * 1024; // 1 MiB streaming block for fast fixture creation
      final block = Uint8List.fromList(List<int>.generate(blockSize, (i) => i & 0xFF));

      Future<void> writePayloadToFile(File file, int pcmBytes, {required bool includePlaceholderHeader}) async {
        final raf = await file.open(mode: FileMode.write);
        try {
          if (includePlaceholderHeader) {
            await raf.writeFrom(AudioDecoder.createWavHeader(0));
          }
          int remaining = pcmBytes;
          while (remaining > 0) {
            final n = remaining >= blockSize ? blockSize : remaining;
            await raf.writeFrom(n == blockSize ? block : Uint8List.sublistView(block, 0, n));
            remaining -= n;
          }
          await raf.flush();
        } finally {
          await raf.close();
        }
      }

      for (final spec in [
        (label: '1-min (1.92 MB)', pcmBytes: oneMinuteBytes),
        (label: '60-min (115.2 MB)', pcmBytes: sixtyMinuteBytes),
      ]) {
        final tempDir = await Directory.systemTemp.createTemp('omi_o1_bench_');
        try {
          final recordingsDir = Directory('${tempDir.path}/omi_recordings');
          await recordingsDir.create(recursive: true);

          // 1) BEFORE (legacy O(duration) full-file copy via convertPcmFileToWav)
          final legacyStore = RecordingFileStore(baseDirProvider: () async => tempDir);
          final legacyPcm = File('${recordingsDir.path}/legacy_${spec.pcmBytes}.pcm');
          await writePayloadToFile(legacyPcm, spec.pcmBytes, includePlaceholderHeader: false);

          final swLegacy = Stopwatch()..start();
          final legacyWav = await legacyStore.convertPcmFileToWav('legacy_${spec.pcmBytes}', legacyPcm);
          swLegacy.stop();
          expect(legacyWav, isNotNull);
          expect(await legacyWav!.length(), 44 + spec.pcmBytes);
          await legacyWav.delete();

          // 2) AFTER: in-place finalizeActiveToWav on an active stream with pre-drained payload
          final openedFinalize = <_InstrumentedRandomAccessFile>[];
          final finalizeStore = RecordingFileStore(
            baseDirProvider: () async => tempDir,
            flushThresholdBytes: blockSize,
            flushInterval: const Duration(milliseconds: 5),
            fileOpener: (file) async {
              final raf = _InstrumentedRandomAccessFile(await file.open(mode: FileMode.write));
              openedFinalize.add(raf);
              return raf;
            },
          );

          await finalizeStore.startPcmStream('active_${spec.pcmBytes}');
          int remaining = spec.pcmBytes;
          while (remaining > 0) {
            final n = remaining >= blockSize ? blockSize : remaining;
            finalizeStore.appendPcmChunk(
              n == blockSize ? block : Uint8List.sublistView(block, 0, n),
            );
            remaining -= n;
            // Let async drain keep up as in real-time streaming so only header patch is measured
            await Future<void>.delayed(Duration.zero);
          }
          // Wait until all payload bytes are written and periodic durability flush has persisted them
          // before timing finalizeActiveToWav
          final activeRaf = openedFinalize.single;
          while (activeRaf.bytesWritten < 44 + spec.pcmBytes ||
              activeRaf.asyncFlushCount == 0 ||
              activeRaf.isBusy) {
            await Future<void>.delayed(const Duration(milliseconds: 2));
          }
          final bytesWrittenBeforeFinalize = activeRaf.bytesWritten;

          final swFinalize = Stopwatch()..start();
          final finalizedWav = await finalizeStore.finalizeActiveToWav('active_${spec.pcmBytes}');
          swFinalize.stop();

          expect(finalizedWav, isNotNull);
          expect(await finalizedWav!.length(), 44 + spec.pcmBytes);
          expect(activeRaf.bytesWritten - bytesWrittenBeforeFinalize, 44);
          expect(activeRaf.setPositionCalls, [0]);
          expect(activeRaf.syncWriteCount, 0);
          expect(activeRaf.syncFlushCount, 0);
          expect(activeRaf.syncSetPositionCount, 0);
          expect(activeRaf.concurrentOpViolations, 0);
          await finalizedWav.delete();

          // 3) AFTER: in-place .wav.part crash recovery via recoverOrphanedPcmFiles
          final openedRecover = <_InstrumentedRandomAccessFile>[];
          final recoverStore = RecordingFileStore(
            baseDirProvider: () async => tempDir,
            appendFileOpener: (file) async {
              final raf = _InstrumentedRandomAccessFile(await file.open(mode: FileMode.append));
              openedRecover.add(raf);
              return raf;
            },
          );
          final orphanPart = File('${recordingsDir.path}/orphan_${spec.pcmBytes}.wav.part');
          await writePayloadToFile(orphanPart, spec.pcmBytes, includePlaceholderHeader: true);

          final swRecover = Stopwatch()..start();
          final recovered = await recoverStore.recoverOrphanedPcmFiles();
          swRecover.stop();

          final recoveredItem = recovered.firstWhere((u) => u.sessionId == 'orphan_${spec.pcmBytes}');
          final recoveredWav = File(recoveredItem.wavPath);
          expect(await recoveredWav.length(), 44 + spec.pcmBytes);
          expect(await orphanPart.exists(), isFalse);
          expect(openedRecover.single.bytesWritten, 44);
          expect(openedRecover.single.setPositionCalls, [0]);
          expect(openedRecover.single.syncWriteCount, 0);
          expect(openedRecover.single.syncFlushCount, 0);
          expect(openedRecover.single.syncSetPositionCount, 0);

          // ignore: avoid_print
          print(
            'BENCHMARK ${spec.label}: legacy copy=${swLegacy.elapsedMilliseconds}ms | '
            'in-place finalize=${swFinalize.elapsedMicroseconds}us (${activeRaf.bytesWritten - bytesWrittenBeforeFinalize}B written) | '
            'in-place .wav.part recovery=${swRecover.elapsedMicroseconds}us (${openedRecover.single.bytesWritten}B written)',
          );
          // O(1) byte-count invariants (44B written, seek to 0) are verified
          // strictly above; keep a generous wall-clock ceiling so busy CI
          // runners do not flake on transient fsync spikes.
          expect(swFinalize.elapsedMilliseconds, lessThan(500));
          expect(swRecover.elapsedMilliseconds, lessThan(500));
        } finally {
          await tempDir.delete(recursive: true);
        }
      }
    });

    test('Regression: finalizeActiveToWav and .wav.part recovery never copy PCM bytes or exceed 44B header patch', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_regression_o1_');
      addTearDown(() => tempDir.delete(recursive: true));

      final openedWrite = <_InstrumentedRandomAccessFile>[];
      final openedAppend = <_InstrumentedRandomAccessFile>[];
      final store = RecordingFileStore(
        baseDirProvider: () async => tempDir,
        flushThresholdBytes: 4096,
        fileOpener: (file) async {
          final raf = _InstrumentedRandomAccessFile(await file.open(mode: FileMode.write));
          openedWrite.add(raf);
          return raf;
        },
        appendFileOpener: (file) async {
          final raf = _InstrumentedRandomAccessFile(await file.open(mode: FileMode.append));
          openedAppend.add(raf);
          return raf;
        },
      );

      // 1) finalizeActiveToWav writes exactly 44 bytes after payload drain and leaves only 1 audio file
      const int payloadSize = 64 * 1024;
      final payload = Uint8List.fromList(List<int>.generate(payloadSize, (i) => (i * 7) & 0xFF));
      final partFile = await store.startPcmStream('sess_reg_finalize');
      expect(partFile.path, endsWith('.wav.part'));
      store.appendPcmChunk(payload);

      final raf = openedWrite.single;
      while (raf.bytesWritten < 44 + payloadSize) {
        await Future<void>.delayed(const Duration(milliseconds: 1));
      }
      final beforeFinalizeBytes = raf.bytesWritten;
      final wavFile = await store.finalizeActiveToWav('sess_reg_finalize');

      expect(wavFile, isNotNull);
      expect(raf.bytesWritten - beforeFinalizeBytes, 44);
      expect(raf.setPositionCalls, [0]);
      expect(raf.syncWriteCount, 0);
      expect(raf.syncFlushCount, 0);
      expect(raf.syncSetPositionCount, 0);
      expect(raf.concurrentOpViolations, 0);

      final recordingsDir = Directory('${tempDir.path}/omi_recordings');
      final audioFilesAfterFinalize = recordingsDir
          .listSync()
          .whereType<File>()
          .where((f) => f.path.endsWith('.wav') || f.path.endsWith('.wav.part') || f.path.endsWith('.pcm'))
          .toList();
      expect(audioFilesAfterFinalize, hasLength(1));
      expect(audioFilesAfterFinalize.single.path, wavFile!.path);
      await wavFile.delete();

      // 2) .wav.part crash recovery writes exactly 44 bytes via FileMode.append and creates no second audio file
      final orphanPart = File('${recordingsDir.path}/sess_reg_recover.wav.part');
      final rawPart = BytesBuilder()
        ..add(AudioDecoder.createWavHeader(0))
        ..add(payload);
      await orphanPart.writeAsBytes(rawPart.takeBytes(), flush: true);

      final recovered = await store.recoverOrphanedPcmFiles();
      expect(recovered, hasLength(1));
      expect(openedAppend, hasLength(1));
      expect(openedAppend.single.bytesWritten, 44);
      expect(openedAppend.single.setPositionCalls, [0]);
      expect(openedAppend.single.syncWriteCount, 0);
      expect(openedAppend.single.syncFlushCount, 0);
      expect(openedAppend.single.syncSetPositionCount, 0);
      expect(openedAppend.single.concurrentOpViolations, 0);

      final audioFilesAfterRecover = recordingsDir
          .listSync()
          .whereType<File>()
          .where((f) => f.path.endsWith('.wav') || f.path.endsWith('.wav.part') || f.path.endsWith('.pcm'))
          .toList();
      expect(audioFilesAfterRecover, hasLength(1));
      expect(audioFilesAfterRecover.single.path, endsWith('sess_reg_recover.wav'));
    });

    test('exact byte-for-byte WAV equivalence with AudioDecoder.createWav for finalize and .wav.part recovery', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_wav_equiv_');
      addTearDown(() => tempDir.delete(recursive: true));

      final store = RecordingFileStore(baseDirProvider: () async => tempDir);
      final pcmPayload = Uint8List.fromList(List<int>.generate(12345, (i) => (i * 31 + 17) & 0xFF));
      final expectedWav = AudioDecoder.createWav(pcmPayload);

      // Active finalize path
      await store.startPcmStream('sess_equiv_finalize');
      store.appendPcmChunk(pcmPayload.sublist(0, 4000));
      store.appendPcmChunk(pcmPayload.sublist(4000));
      final finalizedWav = await store.finalizeActiveToWav('sess_equiv_finalize');
      expect(finalizedWav, isNotNull);
      final finalizedBytes = await finalizedWav!.readAsBytes();
      expect(finalizedBytes, orderedEquals(expectedWav));

      // Verify RIFF chunkSize and dataSize fields explicitly
      final bd = ByteData.sublistView(finalizedBytes, 0, 44);
      expect(bd.getUint32(4, Endian.little), 36 + pcmPayload.length);
      expect(bd.getUint32(40, Endian.little), pcmPayload.length);

      // Orphan .wav.part recovery path
      final partFile = await store.startPcmStream('sess_equiv_recover');
      store.appendPcmChunk(pcmPayload);
      await store.closeActivePcmStream();
      expect(await partFile.exists(), isTrue);

      final recovered = await store.recoverOrphanedPcmFiles();
      final item = recovered.firstWhere((u) => u.sessionId == 'sess_equiv_recover');
      final recoveredBytes = await File(item.wavPath).readAsBytes();
      expect(recoveredBytes, orderedEquals(expectedWav));
    });

    test('zero-byte recordings (<= 44 bytes) are deleted and return null on finalize and recovery', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_zero_byte_');
      addTearDown(() => tempDir.delete(recursive: true));

      final store = RecordingFileStore(baseDirProvider: () async => tempDir);

      // 1) Active stream with 0 PCM bytes (only 44-byte placeholder header)
      final emptyPart = await store.startPcmStream('sess_zero_active');
      expect(await emptyPart.exists(), isTrue);
      final finalized = await store.finalizeActiveToWav('sess_zero_active');
      expect(finalized, isNull);
      expect(await emptyPart.exists(), isFalse);
      expect(
        await File('${tempDir.path}/omi_recordings/sess_zero_active.wav').exists(),
        isFalse,
      );

      // 2) Orphaned 44-byte and truncated 20-byte .wav.part files are deleted during recovery
      final recordingsDir = Directory('${tempDir.path}/omi_recordings');
      final orphanEmpty44 = File('${recordingsDir.path}/sess_zero_44.wav.part');
      await orphanEmpty44.writeAsBytes(AudioDecoder.createWavHeader(0));
      final orphanTrunc20 = File('${recordingsDir.path}/sess_zero_20.wav.part');
      await orphanTrunc20.writeAsBytes(Uint8List(20));

      final recovered = await store.recoverOrphanedPcmFiles();
      expect(recovered, isEmpty);
      expect(await orphanEmpty44.exists(), isFalse);
      expect(await orphanTrunc20.exists(), isFalse);
    });

    test('recoverOrphanedPcmFiles recovers both .wav.part and legacy .pcm while skipping activeSessionId', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_mixed_recover_');
      addTearDown(() => tempDir.delete(recursive: true));

      final store = RecordingFileStore(baseDirProvider: () async => tempDir);
      final recordingsDir = Directory('${tempDir.path}/omi_recordings');
      await recordingsDir.create(recursive: true);

      final partPcm = Uint8List.fromList(List<int>.generate(2048, (i) => (i + 1) & 0xFF));
      final legacyPcm = Uint8List.fromList(List<int>.generate(1024, (i) => (i + 99) & 0xFF));
      final activePcm = Uint8List.fromList(List<int>.generate(512, (i) => 0x55));

      final orphanPart = File('${recordingsDir.path}/sess_orphan_part.wav.part');
      await orphanPart.writeAsBytes(
        (BytesBuilder()
              ..add(AudioDecoder.createWavHeader(0))
              ..add(partPcm))
            .takeBytes(),
      );

      final orphanLegacy = File('${recordingsDir.path}/sess_orphan_legacy.pcm');
      await orphanLegacy.writeAsBytes(legacyPcm);

      final activePart = File('${recordingsDir.path}/sess_currently_recording.wav.part');
      await activePart.writeAsBytes(
        (BytesBuilder()
              ..add(AudioDecoder.createWavHeader(0))
              ..add(activePcm))
            .takeBytes(),
      );

      final recovered = await store.recoverOrphanedPcmFiles(
        activeSessionIdProvider: () => 'sess_currently_recording',
      );

      final recoveredIds = recovered.map((u) => u.sessionId).toSet();
      expect(recoveredIds, containsAll(['sess_orphan_part', 'sess_orphan_legacy']));
      expect(recoveredIds, isNot(contains('sess_currently_recording')));

      expect(await orphanPart.exists(), isFalse);
      expect(await orphanLegacy.exists(), isFalse);
      expect(await activePart.exists(), isTrue);

      final partWav = File(recovered.firstWhere((u) => u.sessionId == 'sess_orphan_part').wavPath);
      final legacyWav = File(recovered.firstWhere((u) => u.sessionId == 'sess_orphan_legacy').wavPath);
      expect(await partWav.readAsBytes(), orderedEquals(AudioDecoder.createWav(partPcm)));
      expect(await legacyWav.readAsBytes(), orderedEquals(AudioDecoder.createWav(legacyPcm)));
    });

    test('SessionManager.init returns without blocking on slow recovery and emits pendingUploadsStream on completion', () async {
      TestWidgetsFlutterBinding.ensureInitialized();
      SharedPreferences.setMockInitialValues({});

      final tempDir = await Directory.systemTemp.createTemp('omi_startup_nonblock_');
      addTearDown(() async {
        SessionManager.instance.setFileStoreForTesting(RecordingFileStore());
        await tempDir.delete(recursive: true);
      });

      final recoveryStarted = Completer<void>();
      final allowRecoveryToFinish = Completer<void>();
      final slowStore = _DelayedRecoveryFileStore(
        baseDirProvider: () async => tempDir,
        onRecoveryStarted: () {
          if (!recoveryStarted.isCompleted) {
            recoveryStarted.complete();
          }
        },
        recoveryGate: allowRecoveryToFinish.future,
      );

      // Seed an orphaned .wav.part file on disk
      final recordingsDir = Directory('${tempDir.path}/omi_recordings');
      await recordingsDir.create(recursive: true);
      final orphanPart = File('${recordingsDir.path}/sess_startup_orphan.wav.part');
      final pcmPayload = Uint8List.fromList(List<int>.filled(1600, 42));
      await orphanPart.writeAsBytes(
        (BytesBuilder()
              ..add(AudioDecoder.createWavHeader(0))
              ..add(pcmPayload))
            .takeBytes(),
      );

      SessionManager.instance.setFileStoreForTesting(slowStore);

      final emittedQueues = <List<PendingAudioUpload>>[];
      final sub = SessionManager.instance.pendingUploadsStream.listen(emittedQueues.add);
      addTearDown(sub.cancel);

      // SessionManager.init must return immediately even while recoveryGate is still pending
      await SessionManager.instance.init().timeout(const Duration(seconds: 2));
      await recoveryStarted.future.timeout(const Duration(seconds: 2));
      expect(allowRecoveryToFinish.isCompleted, isFalse);
      expect(emittedQueues, isEmpty);

      // Now allow background recovery to complete and verify pendingUploadsStream emits the recovered entry
      final nextEmission = SessionManager.instance.pendingUploadsStream.first;
      allowRecoveryToFinish.complete();
      final recoveredQueue = await nextEmission.timeout(const Duration(seconds: 2));

      expect(recoveredQueue.any((u) => u.sessionId == 'sess_startup_orphan'), isTrue);
      expect(await orphanPart.exists(), isFalse);
    });
  });
}

class _DelayedRecoveryFileStore extends RecordingFileStore {
  _DelayedRecoveryFileStore({
    required super.baseDirProvider,
    required this.onRecoveryStarted,
    required this.recoveryGate,
  });

  final VoidCallback onRecoveryStarted;
  final Future<void> recoveryGate;

  @override
  Future<List<PendingAudioUpload>> recoverOrphanedPcmFiles({
    String? activeSessionId,
    String? Function()? activeSessionIdProvider,
  }) async {
    onRecoveryStarted();
    await recoveryGate;
    return super.recoverOrphanedPcmFiles(
      activeSessionId: activeSessionId,
      activeSessionIdProvider: activeSessionIdProvider,
    );
  }
}
