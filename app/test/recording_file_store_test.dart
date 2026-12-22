import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:omi_pixel/services/recording_file_store.dart';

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
  int asyncWriteCount = 0;
  int asyncFlushCount = 0;
  int closeCount = 0;
  int bytesWritten = 0;

  bool _asyncOpInFlight = false;
  int concurrentOpViolations = 0;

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
      bytesWritten += effectiveEnd - start;
      await _delegate.writeFrom(buffer, start, end);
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
  Future<int> length() => _delegate.length();

  @override
  int lengthSync() => _delegate.lengthSync();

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
  Future<RandomAccessFile> setPosition(int position) =>
      _delegate.setPosition(position);

  @override
  void setPositionSync(int position) => _delegate.setPositionSync(position);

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
      expect(raf.asyncFlushCount, greaterThanOrEqualTo(2));
      expect(await pcmFile.exists(), isTrue);
      expect(await pcmFile.length(), 640 * 3);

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
      expect(raf3.bytesWritten, 15 * 640);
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
            failWriteOnCall: 1, // First async writeFrom throws FileSystemException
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
}
