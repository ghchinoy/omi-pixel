import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:omi_pixel/models/backend_access_status.dart';
import 'package:omi_pixel/models/segment.dart';
import 'package:omi_pixel/models/session.dart';
import 'package:omi_pixel/services/recording_file_store.dart';
import 'package:omi_pixel/services/session_cache_store.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/session_detail_screen.dart';

Session _buildRichSession(
  String id, {
  String title = 'Design Review',
  String summary = 'Discussed architecture and latency.',
  SessionStatus status = SessionStatus.completed,
  int segmentCount = 5,
  String smartTranscript = '',
}) {
  final base = DateTime.utc(2026, 12, 20, 10, 0, 0);
  final segments = List<Segment>.generate(
    segmentCount,
    (i) => Segment(
      speaker: i.isEven ? 'Speaker 1' : 'Speaker 2',
      speakerId: i.isEven ? 0 : 1,
      text: 'Utterance $i for $id discussing split session index and per-session detail caching.',
      start: i * 4.0,
      end: i * 4.0 + 3.5,
      isUser: i.isEven,
    ),
  );
  return Session(
    id: id,
    deviceId: 'omi_cv1',
    title: title,
    summary: summary,
    audioUrl: '/api/sessions/$id/audio',
    hasAudio: true,
    status: status,
    language: 'en',
    transcriptionMode: smartTranscript.isNotEmpty ? 'smart' : 'verbatim',
    smartTranscript: smartTranscript,
    hasSmartTranscript: smartTranscript.isNotEmpty,
    durationSeconds: segmentCount * 4.0,
    startedAt: base,
    finishedAt: base.add(Duration(seconds: segmentCount * 4)),
    createdAt: base,
    segments: segments,
  );
}

void main() {
  late Directory tempDir;
  late SessionCacheStore cacheStore;

  setUp(() async {
    SharedPreferences.setMockInitialValues({});
    await SettingsService.instance.init();
    tempDir = await Directory.systemTemp.createTemp('omi_session_cache_test_');
    cacheStore = SessionCacheStore(baseDirProvider: () async => tempDir);
    SessionManager.instance.setCacheStoreForTesting(cacheStore);
    SessionManager.instance.setFileStoreForTesting(
      RecordingFileStore(baseDirProvider: () async => tempDir),
    );
    await SessionManager.instance.clearCachedSessions();
  });

  tearDown(() async {
    await SessionManager.instance.flushCacheWritesForTesting();
    SessionManager.instance.setCacheStoreForTesting(SessionCacheStore());
    SessionManager.instance.setFileStoreForTesting(RecordingFileStore());
    if (await tempDir.exists()) {
      await tempDir.delete(recursive: true);
    }
  });

  group('SessionCacheStore migration & safety', () {
    test('migrates legacy local_sessions_cache into lightweight index + per-session detail files and removes legacy key', () async {
      final s1 = _buildRichSession(
        'sess_mig_1',
        title: 'Migrated Smart Session',
        segmentCount: 4,
        smartTranscript: 'Cleaned prose from legacy cache.',
      );
      final s2 = _buildRichSession(
        'sess_mig_2',
        title: 'Migrated Verbatim Session',
        segmentCount: 3,
      );

      final legacyJson = jsonEncode([s1.toJson(), s2.toJson()]);
      SharedPreferences.setMockInitialValues({
        SessionCacheStore.legacyPrefsKey: legacyJson,
      });

      final loadedIndex = await cacheStore.loadIndex();
      expect(loadedIndex, hasLength(2));
      expect(loadedIndex[0].id, 'sess_mig_1');
      expect(loadedIndex[0].title, 'Migrated Smart Session');
      expect(loadedIndex[0].hasSmartTranscript, isTrue);
      // Lightweight index omits segments and smart_transcript.
      expect(loadedIndex[0].segments, isEmpty);
      expect(loadedIndex[0].smartTranscript, isEmpty);
      expect(loadedIndex[1].id, 'sess_mig_2');
      expect(loadedIndex[1].segments, isEmpty);

      // Legacy key is removed only after successful migration.
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString(SessionCacheStore.legacyPrefsKey), isNull);

      // Verify sessions_index.json on disk omits segments and smart_transcript.
      final indexFile = File('${tempDir.path}/omi_session_cache/sessions_index.json');
      expect(await indexFile.exists(), isTrue);
      final indexRaw = await indexFile.readAsString();
      expect(indexRaw.contains('"segments"'), isFalse);
      expect(indexRaw.contains('"smart_transcript"'), isFalse);
      expect(indexRaw.contains('"has_smart_transcript":true'), isTrue);

      // Full detail files exist and decode cleanly for offline reads.
      final detail1 = await cacheStore.loadDetail('sess_mig_1');
      expect(detail1, isNotNull);
      expect(detail1!.segments, hasLength(4));
      expect(detail1.smartTranscript, 'Cleaned prose from legacy cache.');

      final detail2 = await cacheStore.loadDetail('sess_mig_2');
      expect(detail2, isNotNull);
      expect(detail2!.segments, hasLength(3));

      // No leftover temporary atomic-write files.
      final cacheDir = Directory('${tempDir.path}/omi_session_cache');
      final allPaths = cacheDir
          .listSync(recursive: true)
          .map((e) => e.path)
          .toList();
      expect(allPaths.where((p) => p.contains('.tmp.')), isEmpty);
    });

    test('keeps local_sessions_cache intact when legacy JSON is corrupt', () async {
      SharedPreferences.setMockInitialValues({
        SessionCacheStore.legacyPrefsKey: '{not valid json',
      });

      final loaded = await cacheStore.loadIndex();
      expect(loaded, isEmpty);

      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString(SessionCacheStore.legacyPrefsKey), '{not valid json');
    });

    test('keeps local_sessions_cache intact when migration fails mid-way', () async {
      final s1 = _buildRichSession('sess_fail_1', segmentCount: 2);
      final s2 = _buildRichSession('sess_fail_2', segmentCount: 2);
      final legacyJson = jsonEncode([s1.toJson(), s2.toJson()]);
      SharedPreferences.setMockInitialValues({
        SessionCacheStore.legacyPrefsKey: legacyJson,
      });

      int writeAttempt = 0;
      final failingStore = SessionCacheStore(
        baseDirProvider: () async => tempDir,
        atomicWriterForTesting: (File target, String content) async {
          writeAttempt++;
          if (writeAttempt == 2) {
            throw const FileSystemException('Simulated disk full');
          }
          await target.writeAsString(content, flush: true);
        },
      );

      final loaded = await failingStore.loadIndex();
      // Falls back safely with parsed sessions in memory without crashing.
      expect(loaded, hasLength(2));

      // Legacy key must remain intact because migration did not finish cleanly.
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString(SessionCacheStore.legacyPrefsKey), legacyJson);
    });

    test('sanitizes unsafe session IDs and prevents path traversal', () async {
      const dangerousIds = [
        '../../etc/passwd',
        'nested/path/id',
        r'win\path\id',
        'dots..and spaces',
      ];

      for (final id in dangerousIds) {
        final session = _buildRichSession(id, title: 'Title for $id', segmentCount: 1);
        await cacheStore.saveDetail(session);
        final loaded = await cacheStore.loadDetail(id);
        expect(loaded, isNotNull);
        expect(loaded!.id, id);
        expect(loaded.segments, hasLength(1));
      }

      // Every file must live directly inside omi_session_cache/sessions/.
      final sessionsDir = Directory('${tempDir.path}/omi_session_cache/sessions');
      final files = sessionsDir.listSync().whereType<File>().toList();
      expect(files, hasLength(dangerousIds.length));
      for (final f in files) {
        expect(f.parent.path, sessionsDir.path);
      }

      // Empty ID is safely ignored.
      expect(SessionCacheStore.sanitizeSessionId(''), isNull);
      expect(await cacheStore.loadDetail(''), isNull);
    });

    test('concurrent clear() during legacy migration aborts remaining writes and leaves no stale files or sessions', () async {
      final s1 = _buildRichSession('sess_race_1', segmentCount: 2);
      final s2 = _buildRichSession('sess_race_2', segmentCount: 2);
      final legacyJson = jsonEncode([s1.toJson(), s2.toJson()]);
      SharedPreferences.setMockInitialValues({
        SessionCacheStore.legacyPrefsKey: legacyJson,
      });

      final firstWriteStarted = Completer<void>();
      final allowFirstWriteToFinish = Completer<void>();
      final writtenTargets = <String>[];

      final racingStore = SessionCacheStore(
        baseDirProvider: () async => tempDir,
        atomicWriterForTesting: (File target, String content) async {
          writtenTargets.add(target.uri.pathSegments.last);
          if (writtenTargets.length == 1) {
            firstWriteStarted.complete();
            await allowFirstWriteToFinish.future;
          }
          await target.writeAsString(content, flush: true);
        },
      );

      // Start legacy migration via loadIndex().
      final loadFuture = racingStore.loadIndex();
      await firstWriteStarted.future;

      // Trigger concurrent clear() while migration is mid-write on s1.
      final clearFuture = racingStore.clear();

      // Release s1's in-flight write; migration must see clearGeneration changed,
      // skip s2 + sessions_index.json, and let serialized clear() wipe disk + prefs.
      allowFirstWriteToFinish.complete();

      final loaded = await loadFuture;
      await clearFuture;

      expect(loaded, isEmpty);
      // Only the already-in-flight first write ran; s2 and sessions_index.json were aborted.
      expect(writtenTargets, ['sess_race_1.json']);

      // Neither cache directory nor legacy SharedPreferences key survives clear().
      final cacheDir = Directory('${tempDir.path}/omi_session_cache');
      expect(await cacheDir.exists(), isFalse);
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getString(SessionCacheStore.legacyPrefsKey), isNull);

      expect(await racingStore.loadDetail('sess_race_1'), isNull);
      expect(await racingStore.loadDetail('sess_race_2'), isNull);
      expect(await racingStore.loadIndex(), isEmpty);

      // Returned empty list must be mutable so callers mutating in place do not throw.
      final probe = _buildRichSession('sess_after_race', segmentCount: 1);
      expect(() => loaded.add(probe), returnsNormally);
      expect(loaded, hasLength(1));
    });

    test('SessionManager remains mutable when clearCachedSessions() races with _loadLocalSessions()', () async {
      final s1 = _buildRichSession('sess_sm_race_1', segmentCount: 1);
      SharedPreferences.setMockInitialValues({
        SessionCacheStore.legacyPrefsKey: jsonEncode([s1.toJson()]),
      });

      final firstWriteStarted = Completer<void>();
      final allowFirstWriteToFinish = Completer<void>();

      final racingStore = SessionCacheStore(
        baseDirProvider: () async => tempDir,
        atomicWriterForTesting: (File target, String content) async {
          if (!firstWriteStarted.isCompleted) {
            firstWriteStarted.complete();
            await allowFirstWriteToFinish.future;
          }
          await target.writeAsString(content, flush: true);
        },
      );

      final sm = SessionManager.instance;
      sm.setCacheStoreForTesting(racingStore);

      final loadFuture = sm.loadLocalSessionsForTesting();
      await firstWriteStarted.future;

      final clearFuture = sm.clearCachedSessions();
      allowFirstWriteToFinish.complete();

      await loadFuture;
      await clearFuture;

      final nextSession = _buildRichSession('sess_after_clear', segmentCount: 1);
      expect(() => sm.updateCachedSession(nextSession), returnsNormally);
      await sm.flushCacheWritesForTesting();
      expect(sm.cachedSessions.map((s) => s.id), ['sess_after_clear']);
    });
  });

  group('SessionManager change detection, offline reload & deletion cleanup', () {
    test('skips disk writes on unchanged updates and skips index write when only detail changes', () async {
      final sm = SessionManager.instance;
      final baseSession = _buildRichSession(
        'sess_change_1',
        title: 'Initial Title',
        segmentCount: 0,
      );

      // 1. First insert writes both detail and index.
      sm.updateCachedSession(baseSession);
      await sm.flushCacheWritesForTesting();
      expect(cacheStore.detailWriteCount, 1);
      expect(cacheStore.indexWriteCount, 1);

      // 2. Identical update skips both detail and index writes.
      sm.updateCachedSession(Session.fromJson(baseSession.toJson()));
      await sm.flushCacheWritesForTesting();
      expect(cacheStore.detailWriteCount, 1);
      expect(cacheStore.indexWriteCount, 1);

      // 3. Adding segments while keeping metadata identical writes detail ONLY.
      final withSegments = baseSession.copyWith(
        segments: [
          Segment(
            speaker: 'Speaker 1',
            speakerId: 0,
            text: 'Transcript arrived.',
            start: 0.0,
            end: 2.0,
          ),
        ],
      );
      sm.updateCachedSession(withSegments);
      await sm.flushCacheWritesForTesting();
      expect(cacheStore.detailWriteCount, 2);
      expect(cacheStore.indexWriteCount, 1);

      // 4. Repeated identical full-detail update skips all writes.
      sm.updateCachedSession(Session.fromJson(withSegments.toJson()));
      await sm.flushCacheWritesForTesting();
      expect(cacheStore.detailWriteCount, 2);
      expect(cacheStore.indexWriteCount, 1);

      // 5. Updating metadata (title) writes both detail and index.
      sm.updateCachedSession(withSegments.copyWith(title: 'Renamed Title'));
      await sm.flushCacheWritesForTesting();
      expect(cacheStore.detailWriteCount, 3);
      expect(cacheStore.indexWriteCount, 2);
    });

    test('deleteSession and refreshSessions prune removed detail files while preserving retained details', () async {
      final sm = SessionManager.instance;
      final s1 = _buildRichSession('sess_keep', segmentCount: 3);
      final s2 = _buildRichSession('sess_delete', segmentCount: 3);
      final s3 = _buildRichSession('sess_pruned', segmentCount: 3);

      sm.updateCachedSession(s1);
      sm.updateCachedSession(s2);
      sm.updateCachedSession(s3);
      await sm.flushCacheWritesForTesting();

      expect(await cacheStore.loadDetail('sess_keep'), isNotNull);
      expect(await cacheStore.loadDetail('sess_delete'), isNotNull);
      expect(await cacheStore.loadDetail('sess_pruned'), isNotNull);

      // Delete sess_delete -> removes from index and deletes detail file.
      final deleted = await sm.deleteSession(
        'sess_delete',
        deleteRemote: (_) async => true,
      );
      expect(deleted, isTrue);
      expect(await cacheStore.loadDetail('sess_delete'), isNull);
      expect(await cacheStore.loadDetail('sess_keep'), isNotNull);

      // Refresh returns only lightweight sess_keep -> prunes sess_pruned detail
      // while preserving sess_keep's full detail on disk.
      final lightweightKeep = Session.fromJson(s1.toIndexJson());
      final status = await sm.refreshSessions(
        isApiConfigured: true,
        listSessionsDetailed: () async => ApiResult<List<Session>>(
          data: [lightweightKeep],
          accessStatus: const BackendAccessStatus.authorized(statusCode: 200),
        ),
      );
      expect(status.isAuthorized, isTrue);
      expect(await cacheStore.loadDetail('sess_pruned'), isNull);

      final preservedDetail = await sm.loadCachedSessionDetail('sess_keep');
      expect(preservedDetail, isNotNull);
      expect(preservedDetail!.segments, hasLength(3));
    });

    testWidgets('SessionDetailScreen loads cached detail offline when opened from lightweight index', (WidgetTester tester) async {
      final sm = SessionManager.instance;
      final full = _buildRichSession(
        'sess_offline_1',
        title: 'Offline Meeting',
        segmentCount: 2,
        smartTranscript: 'Offline smart transcript body.',
      );
      final indexSession = await tester.runAsync(() async {
        sm.updateCachedSession(full);
        await sm.flushCacheWritesForTesting();
        // Reload lightweight index (simulating cold start without network).
        await sm.loadLocalSessionsForTesting();
        return sm.cachedSessions.single;
      });
      expect(indexSession, isNotNull);
      expect(indexSession!.segments, isEmpty);
      expect(indexSession.smartTranscript, isEmpty);

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(session: indexSession),
        ),
      );
      // Wait for offline cached detail load to complete and rebuild.
      final verifyDetail = await tester.runAsync(
        () => sm.loadCachedSessionDetail('sess_offline_1'),
      );
      expect(verifyDetail?.smartTranscript, 'Offline smart transcript body.');

      for (int i = 0; i < 50; i++) {
        await tester.pump();
        if (find.text('Offline smart transcript body.').evaluate().isNotEmpty) {
          break;
        }
        await tester.runAsync(() async {
          await Future<void>.delayed(const Duration(milliseconds: 20));
        });
      }
      await tester.pump();

      expect(find.text('Offline smart transcript body.'), findsOneWidget);
    });

    testWidgets('SessionDetailScreen skips redundant updateCachedSession during unchanged processing polls', (WidgetTester tester) async {
      final sm = SessionManager.instance;
      final processing = _buildRichSession(
        'sess_poll_1',
        title: 'Processing Meeting',
        status: SessionStatus.processing,
        segmentCount: 2,
      );
      await tester.runAsync(() async {
        sm.updateCachedSession(processing);
        await sm.flushCacheWritesForTesting();
      });

      final initialDetailWrites = cacheStore.detailWriteCount;
      final initialIndexWrites = cacheStore.indexWriteCount;
      int fetchCount = 0;

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(
            session: processing,
            sessionDetailFetcher: (id) async {
              fetchCount++;
              // Return an identical clone on every poll.
              return Session.fromJson(processing.toJson());
            },
          ),
        ),
      );
      await tester.pump();
      // Advance through 3 periodic 4-second poll ticks.
      await tester.pump(const Duration(seconds: 4));
      await tester.pump(const Duration(seconds: 4));
      await tester.pump(const Duration(seconds: 4));
      await tester.runAsync(() => sm.flushCacheWritesForTesting());

      expect(fetchCount, greaterThanOrEqualTo(3));
      expect(cacheStore.detailWriteCount, initialDetailWrites);
      expect(cacheStore.indexWriteCount, initialIndexWrites);
    });
  });

  group('Performance benchmark: 200 sessions x 50 segments', () {
    test('Benchmark: single-session detail write and lightweight index load vs legacy full-blob SharedPreferences', () async {
      const sessionCount = 200;
      const segmentsPerSession = 50;
      final sessions = List<Session>.generate(
        sessionCount,
        (i) => _buildRichSession(
          'sess_bench_$i',
          title: 'Benchmark Session $i',
          segmentCount: segmentsPerSession,
          smartTranscript: i % 5 == 0
              ? 'Smart transcript summary paragraph for benchmark session $i. ' * 4
              : '',
        ),
      );

      // Seed split store once (outside measured hot-path).
      await cacheStore.saveIndex(sessions);
      await cacheStore.saveDetail(sessions.first);
      await cacheStore.flushPendingWrites();

      // 1. Legacy full-blob serialize (O(sessions * segments)).
      final legacyEncodeSw = Stopwatch()..start();
      final legacyBlob = jsonEncode(sessions.map((s) => s.toJson()).toList());
      legacyEncodeSw.stop();

      // 2. New single-session detail serialize (O(segments) for 1 session).
      final updatedFirst = sessions.first.copyWith(summary: 'Updated summary');
      final singleEncodeSw = Stopwatch()..start();
      final singleDetailBlob = jsonEncode(updatedFirst.toJson());
      singleEncodeSw.stop();

      // Also exercise the real atomic detail write path on disk.
      final singleDiskWriteSw = Stopwatch()..start();
      await cacheStore.saveDetail(updatedFirst);
      await cacheStore.flushPendingWrites();
      singleDiskWriteSw.stop();

      // 3. Legacy full-blob cold-start decode (O(sessions * segments)).
      final legacyDecodeSw = Stopwatch()..start();
      final legacyDecoded = (jsonDecode(legacyBlob) as List<dynamic>)
          .map((e) => Session.fromJson(e as Map<String, dynamic>))
          .toList();
      legacyDecodeSw.stop();

      // 4. New lightweight index cold-start load & decode (O(sessions)).
      final indexLoadSw = Stopwatch()..start();
      final indexDecoded = await cacheStore.loadIndex();
      indexLoadSw.stop();

      final indexFile = File('${tempDir.path}/omi_session_cache/sessions_index.json');
      final indexBytes = await indexFile.length();

      debugPrint(
        'BENCHMARK (200 sessions x 50 segments): '
        'legacyEncode=${legacyEncodeSw.elapsedMicroseconds}us '
        '(${(legacyBlob.length / 1024).toStringAsFixed(1)} KB) vs '
        'singleDetailEncode=${singleEncodeSw.elapsedMicroseconds}us '
        '(${(singleDetailBlob.length / 1024).toStringAsFixed(1)} KB, '
        'diskWrite=${singleDiskWriteSw.elapsedMicroseconds}us); '
        'legacyDecode=${legacyDecodeSw.elapsedMicroseconds}us vs '
        'indexLoad=${indexLoadSw.elapsedMicroseconds}us '
        '(${(indexBytes / 1024).toStringAsFixed(1)} KB)',
      );

      expect(legacyDecoded, hasLength(sessionCount));
      expect(indexDecoded, hasLength(sessionCount));
      expect(indexDecoded.first.segments, isEmpty);
      // Lightweight index and single detail payloads are >10x smaller than full blob.
      expect(indexBytes, lessThan(legacyBlob.length ~/ 10));
      expect(singleDetailBlob.length, lessThan(legacyBlob.length ~/ 50));
      // Serialization and cold-start decode latencies are dramatically faster.
      expect(singleEncodeSw.elapsedMicroseconds, lessThan(legacyEncodeSw.elapsedMicroseconds));
      expect(indexLoadSw.elapsedMicroseconds, lessThan(legacyDecodeSw.elapsedMicroseconds));
    });
  });
}
