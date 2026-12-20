import 'dart:io';
import 'package:flutter_test/flutter_test.dart';

/// Strips Dart line (`//`) and block (`/* ... */`) comments so documentation
/// comments referencing `IconButton(` do not trigger false positives.
String _stripDartComments(String source) {
  final withoutBlock = source.replaceAll(RegExp(r'/\*[\s\S]*?\*/'), '');
  return withoutBlock.replaceAll(RegExp(r'//[^\n]*'), '');
}

void main() {
  test('lib/ui/ screens must use AccessibleIconButton instead of raw IconButton', () {
    final uiDir = Directory('lib/ui');
    expect(uiDir.existsSync(), isTrue, reason: 'Expected lib/ui directory to exist');

    final wrapperFile = File('lib/ui/widgets/accessible_icon_button.dart');
    expect(
      wrapperFile.existsSync(),
      isTrue,
      reason: 'Expected lib/ui/widgets/accessible_icon_button.dart to exist',
    );

    final rawIconButtonPattern = RegExp(
      r'(?<![A-Za-z0-9_])IconButton(?:\.[A-Za-z_][A-Za-z0-9_]*)?\s*\(',
    );

    final violations = <String>[];
    final dartFiles = uiDir
        .listSync(recursive: true)
        .whereType<File>()
        .where((f) => f.path.endsWith('.dart'))
        .toList()
      ..sort((a, b) => a.path.compareTo(b.path));

    expect(dartFiles, isNotEmpty);

    for (final file in dartFiles) {
      final normalizedPath = file.path.replaceAll('\\', '/');
      if (normalizedPath.endsWith('lib/ui/widgets/accessible_icon_button.dart')) {
        continue;
      }

      final stripped = _stripDartComments(file.readAsStringSync());
      final lines = stripped.split('\n');
      for (var i = 0; i < lines.length; i++) {
        if (rawIconButtonPattern.hasMatch(lines[i])) {
          violations.add('$normalizedPath:${i + 1}: ${lines[i].trim()}');
        }
      }
    }

    expect(
      violations,
      isEmpty,
      reason: 'Use AccessibleIconButton instead of raw IconButton in lib/ui/:\n'
          '${violations.join('\n')}',
    );
  });
}
