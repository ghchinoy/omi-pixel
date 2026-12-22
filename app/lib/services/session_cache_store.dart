import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:path_provider/path_provider.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../models/session.dart';

/// Persists cached sessions as a lightweight metadata index (`sessions_index.json`)
/// alongside per-session full detail files (`sessions/<sanitized_id>.json`) under
/// `getApplicationDocumentsDirectory()/omi_session_cache`.
///
/// Provides one-time migration from the legacy `SharedPreferences` key
/// `'local_sessions_cache'`, path sanitization for session IDs, and atomic
/// temp-file-and-rename JSON writes.
class SessionCacheStore {
  SessionCacheStore({
    Future<Directory> Function()? baseDirProvider,
    @visibleForTesting Future<void> Function(File target, String content)? atomicWriterForTesting,
  })  : _baseDirProvider = baseDirProvider,
        _atomicWriterOverride = atomicWriterForTesting;

  static const String legacyPrefsKey = 'local_sessions_cache';
  static const String _cacheSubdir = 'omi_session_cache';
  static const String _indexFileName = 'sessions_index.json';
  static const String _sessionsSubdir = 'sessions';

  static final RegExp _safeDirectIdPattern = RegExp(r'^[A-Za-z0-9_-]{1,128}$');

  final Future<Directory> Function()? _baseDirProvider;
  final Future<void> Function(File target, String content)? _atomicWriterOverride;
  Directory? _cachedBaseDir;

  Future<void>? _activeWrite;
  int _tempWriteCounter = 0;
  int _clearGeneration = 0;

  @visibleForTesting
  int indexWriteCount = 0;

  @visibleForTesting
  int detailWriteCount = 0;

  /// Waits for all queued asynchronous cache writes to complete.
  Future<void> flushPendingWrites() async {
    while (_activeWrite != null) {
      final pending = _activeWrite!;
      try {
        await pending;
      } catch (_) {}
      if (identical(_activeWrite, pending)) {
        break;
      }
    }
  }

  /// Sanitizes a [sessionId] into a collision-free filename stem guaranteed to
  /// contain no path separators or traversal segments.
  ///
  /// Returns `null` if [sessionId] is empty.
  static String? sanitizeSessionId(String sessionId) {
    if (sessionId.isEmpty) return null;
    if (_safeDirectIdPattern.hasMatch(sessionId)) {
      return sessionId;
    }
    final encoded = base64Url.encode(utf8.encode(sessionId)).replaceAll('=', '');
    return 'enc_$encoded';
  }

  static String? _detailFileName(String sessionId) {
    final safe = sanitizeSessionId(sessionId);
    if (safe == null) return null;
    return '$safe.json';
  }

  Future<Directory?> _resolveBaseDir() async {
    if (_cachedBaseDir != null) return _cachedBaseDir;
    final provider = _baseDirProvider;
    if (provider == null) {
      if (Platform.environment.containsKey('FLUTTER_TEST')) {
        return null;
      }
      _cachedBaseDir = await getApplicationDocumentsDirectory();
      return _cachedBaseDir;
    }
    _cachedBaseDir = await provider();
    return _cachedBaseDir;
  }

  Future<Directory?> _cacheDir({bool create = true}) async {
    final base = await _resolveBaseDir();
    if (base == null) return null;
    final dir = Directory('${base.path}/$_cacheSubdir');
    if (create && !await dir.exists()) {
      await dir.create(recursive: true);
    }
    return dir;
  }

  Future<Directory?> _sessionsDir({bool create = true}) async {
    final cache = await _cacheDir(create: create);
    if (cache == null) return null;
    final dir = Directory('${cache.path}/$_sessionsSubdir');
    if (create && !await dir.exists()) {
      await dir.create(recursive: true);
    }
    return dir;
  }

  Future<File?> _indexFile({bool create = true}) async {
    final cache = await _cacheDir(create: create);
    if (cache == null) return null;
    return File('${cache.path}/$_indexFileName');
  }

  Future<File?> _detailFile(String sessionId, {bool create = true}) async {
    final fileName = _detailFileName(sessionId);
    if (fileName == null) return null;
    final dir = await _sessionsDir(create: create);
    if (dir == null) return null;
    return File('${dir.path}/$fileName');
  }

  Future<void> _enqueueWrite(Future<void> Function() action) {
    final prev = _activeWrite;
    final Future<void> next = prev == null
        ? action()
        : prev.catchError((_) {}).then((_) => action());
    _activeWrite = next;
    return next.whenComplete(() {
      if (identical(_activeWrite, next)) {
        _activeWrite = null;
      }
    });
  }

  Future<void> _writeFileAtomically(File target, String content) async {
    if (_atomicWriterOverride != null) {
      await _atomicWriterOverride(target, content);
      return;
    }
    final tmp = File('${target.path}.tmp.${_tempWriteCounter++}');
    try {
      await tmp.writeAsString(content, flush: true);
      await tmp.rename(target.path);
    } catch (_) {
      try {
        if (await tmp.exists()) {
          await tmp.delete();
        }
      } catch (_) {}
      rethrow;
    }
  }

  Future<void> _writeIndexUnlocked(List<Session> sessions) async {
    final file = await _indexFile(create: true);
    if (file == null) return;
    final payload = jsonEncode(sessions.map((s) => s.toIndexJson()).toList());
    await _writeFileAtomically(file, payload);
    indexWriteCount++;
  }

  Future<void> _writeDetailUnlocked(Session session) async {
    final file = await _detailFile(session.id, create: true);
    if (file == null) return;
    final payload = jsonEncode(session.toJson());
    await _writeFileAtomically(file, payload);
    detailWriteCount++;
  }

  /// Loads lightweight session metadata from `sessions_index.json`, performing
  /// one-time migration from legacy `SharedPreferences` `'local_sessions_cache'`
  /// when present.
  Future<List<Session>> loadIndex() async {
    await flushPendingWrites();
    final clearGen = _clearGeneration;

    // 1. Check for legacy SharedPreferences cache and migrate if present.
    try {
      final prefs = await SharedPreferences.getInstance();
      if (_clearGeneration != clearGen) return const <Session>[];
      final legacyRaw = prefs.getString(legacyPrefsKey);
      if (legacyRaw != null) {
        final migrated = await _migrateLegacyCache(prefs, legacyRaw, clearGen);
        if (migrated != null) {
          return migrated;
        }
      }
    } catch (e) {
      debugPrint('[SessionCacheStore] Legacy migration check failed: $e');
    }

    if (_clearGeneration != clearGen) return const <Session>[];

    // 2. Load lightweight metadata index from disk.
    try {
      final file = await _indexFile(create: false);
      if (_clearGeneration != clearGen) return const <Session>[];
      if (file == null || !await file.exists()) return [];
      final raw = await file.readAsString();
      if (_clearGeneration != clearGen) return const <Session>[];
      final decoded = jsonDecode(raw);
      if (decoded is! List<dynamic>) return [];
      return decoded
          .whereType<Map<String, dynamic>>()
          .map(Session.fromJson)
          .toList();
    } catch (e) {
      debugPrint('[SessionCacheStore] Failed loading sessions index: $e');
      return [];
    }
  }

  /// Attempts one-time migration from [legacyRaw] into per-session detail files
  /// and `sessions_index.json`. Removes [legacyPrefsKey] ONLY after all files
  /// are written cleanly.
  ///
  /// Serializes all disk writes and `prefs.remove(legacyPrefsKey)` through
  /// [_enqueueWrite] and checks [_clearGeneration] against [clearGen] so a
  /// concurrent [clear] call cannot be overwritten or resurrected by an
  /// in-progress migration.
  ///
  /// Returns the lightweight index sessions if [legacyRaw] parsed cleanly (even
  /// if disk persistence failed, so startup does not lose user history), an
  /// empty list if aborted by a concurrent [clear], or `null` if [legacyRaw]
  /// was corrupt so caller can fall back to existing files.
  Future<List<Session>?> _migrateLegacyCache(
    SharedPreferences prefs,
    String legacyRaw,
    int clearGen,
  ) async {
    final List<Session> fullSessions;
    try {
      final decoded = jsonDecode(legacyRaw);
      if (decoded is! List<dynamic>) {
        debugPrint('[SessionCacheStore] Corrupt legacy cache (not a JSON list); keeping intact');
        return null;
      }
      fullSessions = <Session>[];
      for (final item in decoded) {
        if (item is! Map<String, dynamic>) {
          debugPrint('[SessionCacheStore] Corrupt legacy cache entry; keeping intact');
          return null;
        }
        fullSessions.add(Session.fromJson(item));
      }
    } catch (e) {
      debugPrint('[SessionCacheStore] Corrupt legacy cache JSON ($e); keeping intact');
      return null;
    }

    var aborted = false;
    await _enqueueWrite(() async {
      if (_clearGeneration != clearGen) {
        aborted = true;
        return;
      }
      try {
        final baseDir = await _resolveBaseDir();
        if (_clearGeneration != clearGen) {
          aborted = true;
          return;
        }
        if (baseDir != null) {
          for (final session in fullSessions) {
            if (_clearGeneration != clearGen) {
              aborted = true;
              return;
            }
            await _writeDetailUnlocked(session);
          }
          if (_clearGeneration != clearGen) {
            aborted = true;
            return;
          }
          await _writeIndexUnlocked(fullSessions);
          if (_clearGeneration != clearGen) {
            aborted = true;
            return;
          }
          await prefs.remove(legacyPrefsKey);
        }
      } catch (e) {
        debugPrint('[SessionCacheStore] Migration write failed ($e); keeping legacy cache intact');
      }
    });

    if (aborted || _clearGeneration != clearGen) {
      return const <Session>[];
    }

    // Return lightweight index-shaped sessions matching sessions_index.json.
    return fullSessions
        .map((s) => Session.fromJson(s.toIndexJson()))
        .toList();
  }

  /// Atomically writes lightweight metadata for [sessions] to `sessions_index.json`.
  Future<void> saveIndex(List<Session> sessions) {
    final snapshot = List<Session>.from(sessions);
    return _enqueueWrite(() async {
      try {
        await _writeIndexUnlocked(snapshot);
      } catch (e) {
        debugPrint('[SessionCacheStore] Failed saving sessions index: $e');
      }
    });
  }

  /// Atomically writes the full payload for a single [session] to
  /// `sessions/<sanitized_id>.json`.
  Future<void> saveDetail(Session session) {
    return _enqueueWrite(() async {
      try {
        await _writeDetailUnlocked(session);
      } catch (e) {
        debugPrint('[SessionCacheStore] Failed saving session detail ${session.id}: $e');
      }
    });
  }

  /// Loads a single full session payload from `sessions/<sanitized_id>.json`.
  /// Returns `null` if missing or unreadable.
  Future<Session?> loadDetail(String sessionId) async {
    await flushPendingWrites();
    try {
      final file = await _detailFile(sessionId, create: false);
      if (file == null || !await file.exists()) return null;
      final raw = await file.readAsString();
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) return null;
      return Session.fromJson(decoded);
    } catch (e) {
      debugPrint('[SessionCacheStore] Failed loading session detail $sessionId: $e');
      return null;
    }
  }

  /// Deletes the detail file for [sessionId] if it exists.
  Future<void> deleteDetail(String sessionId) {
    return _enqueueWrite(() async {
      try {
        final file = await _detailFile(sessionId, create: false);
        if (file != null && await file.exists()) {
          await file.delete();
        }
      } catch (e) {
        debugPrint('[SessionCacheStore] Failed deleting session detail $sessionId: $e');
      }
    });
  }

  /// Removes any `sessions/*.json` detail files whose session IDs are not in
  /// [keepSessionIds].
  Future<void> pruneDetails(Set<String> keepSessionIds) {
    final keepNames = <String>{};
    for (final id in keepSessionIds) {
      final name = _detailFileName(id);
      if (name != null) keepNames.add(name);
    }
    return _enqueueWrite(() async {
      try {
        final dir = await _sessionsDir(create: false);
        if (dir == null || !await dir.exists()) return;
        await for (final entity in dir.list()) {
          if (entity is! File) continue;
          final fileName = entity.uri.pathSegments.last;
          if (!fileName.endsWith('.json')) continue;
          if (!keepNames.contains(fileName)) {
            try {
              await entity.delete();
            } catch (e) {
              debugPrint('[SessionCacheStore] Failed pruning detail file $fileName: $e');
            }
          }
        }
      } catch (e) {
        debugPrint('[SessionCacheStore] Failed pruning detail directory: $e');
      }
    });
  }

  /// Clears all cached session files (`sessions_index.json` and `sessions/`)
  /// as well as the legacy `SharedPreferences` `'local_sessions_cache'` key.
  Future<void> clear() {
    _clearGeneration++;
    return _enqueueWrite(() async {
      try {
        final prefs = await SharedPreferences.getInstance();
        await prefs.remove(legacyPrefsKey);
      } catch (e) {
        debugPrint('[SessionCacheStore] Failed clearing legacy cache key: $e');
      }
      try {
        final cache = await _cacheDir(create: false);
        if (cache != null && await cache.exists()) {
          await cache.delete(recursive: true);
        }
      } catch (e) {
        debugPrint('[SessionCacheStore] Failed clearing session cache directory: $e');
      }
    });
  }
}
