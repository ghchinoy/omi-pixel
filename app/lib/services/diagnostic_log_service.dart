import 'dart:async';
import 'dart:collection';
import 'dart:io';
import 'package:flutter/foundation.dart';
import 'package:path_provider/path_provider.dart';

/// Lightweight on-device diagnostic ring-buffer logger persisted to disk.
///
/// Mirrors every entry to [debugPrint] (Android `logcat`) while keeping the most
/// recent [maxEntries] entries in memory and persisted under
/// `getApplicationDocumentsDirectory()/omi_logs/diagnostic.log` so diagnostics
/// survive crashes, process kills, and app restarts.
class DiagnosticLogService {
  static final DiagnosticLogService instance = DiagnosticLogService._();
  DiagnosticLogService._();

  static const int maxEntries = 1000;
  static const int maxPersistedBytes = 256 * 1024; // 256 KB cap on disk
  static const String _logsSubdir = 'omi_logs';
  static const String _logFileName = 'diagnostic.log';

  Future<Directory> Function() _baseDirProvider = getApplicationDocumentsDirectory;
  final ListQueue<String> _entries = ListQueue<String>(maxEntries);
  final List<String> _pendingDiskLines = <String>[];
  final StreamController<void> _changedController = StreamController<void>.broadcast();

  File? _logFile;
  bool _initialized = false;
  bool _flushing = false;
  Timer? _flushTimer;

  Stream<void> get onChanged => _changedController.stream;
  List<String> get entries => List<String>.unmodifiable(_entries);
  int get entryCount => _entries.length;
  String? get logFilePath => _logFile?.path;

  @visibleForTesting
  Future<void> resetForTesting({Future<Directory> Function()? baseDirProvider}) async {
    _flushTimer?.cancel();
    _flushTimer = null;
    _entries.clear();
    _pendingDiskLines.clear();
    _logFile = null;
    _initialized = false;
    _flushing = false;
    _baseDirProvider = baseDirProvider ?? getApplicationDocumentsDirectory;
  }

  Future<void> init({Future<Directory> Function()? baseDirProvider}) async {
    if (baseDirProvider != null) {
      _baseDirProvider = baseDirProvider;
    }
    if (_initialized) return;

    try {
      final base = await _baseDirProvider();
      final dir = Directory('${base.path}/$_logsSubdir');
      if (!await dir.exists()) {
        await dir.create(recursive: true);
      }
      final file = File('${dir.path}/$_logFileName');
      _logFile = file;

      if (await file.exists()) {
        final raw = await file.readAsString();
        final lines = raw
            .split('\n')
            .map((l) => l.trimRight())
            .where((l) => l.isNotEmpty)
            .toList();
        final start = lines.length > maxEntries ? lines.length - maxEntries : 0;
        for (int i = start; i < lines.length; i++) {
          _appendMemoryEntry(lines[i]);
        }
        // Trim oversized file on startup so it stays bounded.
        if (await file.length() > maxPersistedBytes) {
          await _rewriteDiskFromMemory();
        }
      }
      _initialized = true;
    } catch (e) {
      debugPrint('[DiagnosticLog] Failed to initialize disk log store: $e');
    }
  }

  void log(
    String tag,
    String message, {
    String level = 'INFO',
    bool persist = true,
    DateTime? timestamp,
  }) {
    final ts = (timestamp ?? DateTime.now()).toIso8601String();
    final sanitized = message.replaceAll('\r', '').replaceAll('\n', ' | ');
    final line = '$ts [$level] [$tag] $sanitized';

    debugPrint('[$tag] $message');

    if (!persist) return;

    _appendMemoryEntry(line);
    _pendingDiskLines.add(line);
    if (!_changedController.isClosed) {
      _changedController.add(null);
    }

    if (level == 'WARN' || level == 'ERROR' || _pendingDiskLines.length >= 25) {
      unawaited(flush());
    } else {
      _scheduleFlush();
    }
  }

  void info(String tag, String message) => log(tag, message, level: 'INFO');

  void warn(String tag, String message) => log(tag, message, level: 'WARN');

  void error(String tag, String message, [Object? err, StackTrace? st]) {
    final suffix = err != null ? ': $err' : '';
    final trace = st != null ? ' (${st.toString().split('\n').first})' : '';
    log(tag, '$message$suffix$trace', level: 'ERROR');
  }

  void _appendMemoryEntry(String line) {
    if (_entries.length >= maxEntries) {
      _entries.removeFirst();
    }
    _entries.addLast(line);
  }

  void _scheduleFlush() {
    _flushTimer ??= Timer(const Duration(seconds: 3), () {
      _flushTimer = null;
      unawaited(flush());
    });
  }

  Future<void> flush() async {
    _flushTimer?.cancel();
    _flushTimer = null;
    if (_flushing || _pendingDiskLines.isEmpty) return;

    final file = _logFile;
    if (file == null) return;

    _flushing = true;
    try {
      final batch = List<String>.from(_pendingDiskLines);
      _pendingDiskLines.clear();
      await file.writeAsString('${batch.join('\n')}\n', mode: FileMode.append, flush: true);

      if (await file.length() > maxPersistedBytes) {
        await _rewriteDiskFromMemory();
      }
    } catch (e) {
      debugPrint('[DiagnosticLog] Failed flushing logs to disk: $e');
    } finally {
      _flushing = false;
    }
  }

  Future<void> _rewriteDiskFromMemory() async {
    final file = _logFile;
    if (file == null) return;
    try {
      final content = _entries.isEmpty ? '' : '${_entries.join('\n')}\n';
      await file.writeAsString(content, mode: FileMode.write, flush: true);
    } catch (e) {
      debugPrint('[DiagnosticLog] Failed compacting log file: $e');
    }
  }

  Future<void> clear() async {
    _flushTimer?.cancel();
    _flushTimer = null;
    _entries.clear();
    _pendingDiskLines.clear();
    final file = _logFile;
    if (file != null) {
      try {
        if (await file.exists()) {
          await file.writeAsString('', mode: FileMode.write, flush: true);
        }
      } catch (e) {
        debugPrint('[DiagnosticLog] Failed clearing log file: $e');
      }
    }
    if (!_changedController.isClosed) {
      _changedController.add(null);
    }
  }

  /// Builds a shareable plain-text diagnostic report with environment metadata.
  String exportText({Map<String, String>? metadata}) {
    final buf = StringBuffer();
    buf.writeln('=== Omi-Pixel Diagnostic Log ===');
    buf.writeln('Exported: ${DateTime.now().toIso8601String()}');
    buf.writeln('Entries: ${_entries.length}');
    if (metadata != null && metadata.isNotEmpty) {
      for (final kv in metadata.entries) {
        buf.writeln('${kv.key}: ${kv.value}');
      }
    }
    buf.writeln('--------------------------------');
    if (_entries.isEmpty) {
      buf.writeln('(No diagnostic log entries recorded yet)');
    } else {
      for (final line in _entries) {
        buf.writeln(line);
      }
    }
    return buf.toString();
  }
}
