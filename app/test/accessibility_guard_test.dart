import 'dart:io';
import 'package:flutter_test/flutter_test.dart';

const Set<String> _iconButtonWidgetConstructors = {
  'filled',
  'filledTonal',
  'outlined',
};

bool _isIdentStart(int codeUnit) =>
    (codeUnit >= 0x41 && codeUnit <= 0x5A) || // A-Z
    (codeUnit >= 0x61 && codeUnit <= 0x7A) || // a-z
    codeUnit == 0x5F; // _

bool _isIdentChar(int codeUnit) =>
    _isIdentStart(codeUnit) || (codeUnit >= 0x30 && codeUnit <= 0x39); // 0-9

bool _isWhitespace(int codeUnit) =>
    codeUnit == 0x20 || codeUnit == 0x09 || codeUnit == 0x0A || codeUnit == 0x0D;

int _lineAt(String source, int offset) {
  var line = 1;
  for (var i = 0; i < offset && i < source.length; i++) {
    if (source.codeUnitAt(i) == 0x0A) line++;
  }
  return line;
}

/// Skips a Dart line (`//...`) or block (`/*...*/`, including nested) comment
/// starting at [index], returning the index immediately after the comment.
int _skipComment(String source, int index) {
  if (source.startsWith('//', index)) {
    var i = index + 2;
    while (i < source.length && source.codeUnitAt(i) != 0x0A) {
      i++;
    }
    return i;
  }
  if (source.startsWith('/*', index)) {
    var i = index + 2;
    var depth = 1;
    while (i < source.length && depth > 0) {
      if (source.startsWith('/*', i)) {
        depth++;
        i += 2;
      } else if (source.startsWith('*/', i)) {
        depth--;
        i += 2;
      } else {
        i++;
      }
    }
    return i;
  }
  return index;
}

/// Returns true if [index] begins a Dart string literal (`'`, `"`, `r'`, `r"`).
bool _isStringStart(String source, int index) {
  if (index >= source.length) return false;
  final c = source.codeUnitAt(index);
  if (c == 0x27 || c == 0x22) return true; // ' or "
  if ((c == 0x72 || c == 0x52) && index + 1 < source.length) {
    final prevIsIdent = index > 0 && _isIdentChar(source.codeUnitAt(index - 1));
    final next = source.codeUnitAt(index + 1);
    if (!prevIsIdent && (next == 0x27 || next == 0x22)) {
      return true;
    }
  }
  return false;
}

/// Skips a Dart string literal (raw, single/double, or triple-quoted, including
/// `${...}` interpolations) starting at [index].
int _skipString(String source, int index) {
  var i = index;
  var isRaw = false;
  if (source.codeUnitAt(i) == 0x72 || source.codeUnitAt(i) == 0x52) {
    isRaw = true;
    i++;
  }
  final quoteChar = source[i];
  final triple = quoteChar * 3;
  final delimiter = source.startsWith(triple, i) ? triple : quoteChar;
  i += delimiter.length;

  while (i < source.length) {
    if (!isRaw && source.codeUnitAt(i) == 0x5C) {
      // Backslash escape
      i += 2;
      continue;
    }
    if (!isRaw && source.startsWith(r'${', i)) {
      i += 2;
      var braceDepth = 1;
      while (i < source.length && braceDepth > 0) {
        if (source.startsWith('//', i) || source.startsWith('/*', i)) {
          i = _skipComment(source, i);
        } else if (_isStringStart(source, i)) {
          i = _skipString(source, i);
        } else if (source.codeUnitAt(i) == 0x7B) {
          braceDepth++;
          i++;
        } else if (source.codeUnitAt(i) == 0x7D) {
          braceDepth--;
          i++;
        } else {
          i++;
        }
      }
      continue;
    }
    if (source.startsWith(delimiter, i)) {
      return i + delimiter.length;
    }
    i++;
  }
  return source.length;
}

int _skipWhitespaceAndComments(String source, int index) {
  var i = index;
  while (i < source.length) {
    if (_isWhitespace(source.codeUnitAt(i))) {
      i++;
    } else if (source.startsWith('//', i) || source.startsWith('/*', i)) {
      i = _skipComment(source, i);
    } else {
      break;
    }
  }
  return i;
}

/// Strips comments outside string literals without corrupting `//` or `/*`
/// inside strings (such as `https://...` URLs).
String _stripCommentsPreservingStrings(String source) {
  final buffer = StringBuffer();
  var i = 0;
  while (i < source.length) {
    if (source.startsWith('//', i) || source.startsWith('/*', i)) {
      i = _skipComment(source, i);
      buffer.write(' ');
    } else if (_isStringStart(source, i)) {
      final end = _skipString(source, i);
      buffer.write(source.substring(i, end));
      i = end;
    } else {
      buffer.writeCharCode(source.codeUnitAt(i));
      i++;
    }
  }
  return buffer.toString();
}

/// Finds the matching closing `)` for the `(` at [openParenIndex], skipping
/// comments and string literals. Returns -1 if unmatched.
int _findMatchingParen(String source, int openParenIndex) {
  var i = openParenIndex + 1;
  var depth = 1;
  while (i < source.length && depth > 0) {
    if (source.startsWith('//', i) || source.startsWith('/*', i)) {
      i = _skipComment(source, i);
    } else if (_isStringStart(source, i)) {
      i = _skipString(source, i);
    } else {
      final c = source.codeUnitAt(i);
      if (c == 0x28) {
        depth++;
      } else if (c == 0x29) {
        depth--;
        if (depth == 0) return i;
      }
      i++;
    }
  }
  return -1;
}

/// Splits a call's argument list at top-level commas and returns a map of
/// `namedArgName -> rawValueExpression` for top-level named arguments.
Map<String, String> _extractTopLevelNamedArgs(String argsSource) {
  final result = <String, String>{};
  final segments = <String>[];
  var start = 0;
  var parenDepth = 0;
  var bracketDepth = 0;
  var braceDepth = 0;
  var i = 0;

  while (i < argsSource.length) {
    if (argsSource.startsWith('//', i) || argsSource.startsWith('/*', i)) {
      i = _skipComment(argsSource, i);
      continue;
    }
    if (_isStringStart(argsSource, i)) {
      i = _skipString(argsSource, i);
      continue;
    }
    final c = argsSource.codeUnitAt(i);
    if (c == 0x28) {
      parenDepth++;
    } else if (c == 0x29) {
      parenDepth--;
    } else if (c == 0x5B) {
      bracketDepth++;
    } else if (c == 0x5D) {
      bracketDepth--;
    } else if (c == 0x7B) {
      braceDepth++;
    } else if (c == 0x7D) {
      braceDepth--;
    } else if (c == 0x2C && parenDepth == 0 && bracketDepth == 0 && braceDepth == 0) {
      segments.add(argsSource.substring(start, i));
      start = i + 1;
    }
    i++;
  }
  if (start < argsSource.length) {
    segments.add(argsSource.substring(start));
  }

  for (final segment in segments) {
    final clean = _stripCommentsPreservingStrings(segment).trim();
    if (clean.isEmpty) continue;
    final colonMatch = RegExp(r'^([A-Za-z_][A-Za-z0-9_]*)\s*:\s*([\s\S]*)$').firstMatch(clean);
    if (colonMatch != null) {
      result[colonMatch.group(1)!] = colonMatch.group(2)!.trim();
    }
  }
  return result;
}

/// Unwraps outer matching parentheses if they wrap the entire expression.
String _unwrapOuterParens(String expr) {
  var current = expr.trim();
  while (current.startsWith('(') && current.endsWith(')')) {
    if (_findMatchingParen(current, 0) == current.length - 1) {
      current = current.substring(1, current.length - 1).trim();
    } else {
      break;
    }
  }
  return current;
}

/// Returns true if [rawExpr] is empty, `null`, a blank string literal, or a
/// ternary expression with a blank/null branch.
bool _isBlankOrNullTooltip(String rawExpr) {
  final expr = _unwrapOuterParens(_stripCommentsPreservingStrings(rawExpr));
  if (expr.isEmpty || expr == 'null') return true;

  // Check for top-level ternary: cond ? thenExpr : elseExpr
  var parenDepth = 0;
  var bracketDepth = 0;
  var braceDepth = 0;
  var ternaryDepth = 0;
  var questionIdx = -1;
  var colonIdx = -1;
  var i = 0;
  while (i < expr.length) {
    if (_isStringStart(expr, i)) {
      i = _skipString(expr, i);
      continue;
    }
    final c = expr.codeUnitAt(i);
    if (c == 0x28) {
      parenDepth++;
    } else if (c == 0x29) {
      parenDepth--;
    } else if (c == 0x5B) {
      bracketDepth++;
    } else if (c == 0x5D) {
      bracketDepth--;
    } else if (c == 0x7B) {
      braceDepth++;
    } else if (c == 0x7D) {
      braceDepth--;
    } else if (parenDepth == 0 && bracketDepth == 0 && braceDepth == 0) {
      if (c == 0x3F) {
        final next = i + 1 < expr.length ? expr.codeUnitAt(i + 1) : -1;
        // Ignore ?. and ?? and ?[
        if (next != 0x2E && next != 0x3F && next != 0x5B) {
          if (questionIdx == -1) {
            questionIdx = i;
          } else {
            ternaryDepth++;
          }
        } else {
          i += 2;
          continue;
        }
      } else if (c == 0x3A && questionIdx != -1) {
        if (ternaryDepth == 0) {
          colonIdx = i;
          break;
        }
        ternaryDepth--;
      }
    }
    i++;
  }

  if (questionIdx != -1 && colonIdx != -1) {
    final thenBranch = expr.substring(questionIdx + 1, colonIdx);
    final elseBranch = expr.substring(colonIdx + 1);
    return _isBlankOrNullTooltip(thenBranch) || _isBlankOrNullTooltip(elseBranch);
  }

  // If the expression consists solely of string literals (possibly adjacent or
  // concatenated with `+`), inspect their unquoted contents.
  final combined = StringBuffer();
  var sawLiteral = false;
  var j = 0;
  while (j < expr.length) {
    final c = expr.codeUnitAt(j);
    if (_isWhitespace(c) || c == 0x2B /* + */) {
      j++;
      continue;
    }
    if (!_isStringStart(expr, j)) {
      // Dynamic expression (variable, getter, function call, etc.)
      return false;
    }
    sawLiteral = true;
    final end = _skipString(expr, j);
    final literal = expr.substring(j, end);
    final isRaw = literal.startsWith('r') || literal.startsWith('R');
    final bodyStart = isRaw ? 1 : 0;
    final quote = literal[bodyStart];
    final delim = literal.startsWith(quote * 3, bodyStart) ? quote * 3 : quote;
    final content = literal.substring(bodyStart + delim.length, literal.length - delim.length);
    if (!isRaw && RegExp(r'(?<!\\)\$').hasMatch(content)) {
      // Contains string interpolation; treat as dynamic non-empty
      return false;
    }
    final unescaped = isRaw
        ? content
        : content
            .replaceAll(r'\n', '\n')
            .replaceAll(r'\r', '\r')
            .replaceAll(r'\t', '\t');
    combined.write(unescaped);
    j = end;
  }

  if (sawLiteral) {
    return combined.toString().trim().isEmpty;
  }
  return false;
}

/// Scans [source] for `IconButton` widget invocations and returns a list of
/// human-readable violations for any call missing a non-empty `tooltip:`.
List<String> findIconButtonTooltipViolations(String source, String filePath) {
  final violations = <String>[];
  var i = 0;

  while (i < source.length) {
    if (source.startsWith('//', i) || source.startsWith('/*', i)) {
      i = _skipComment(source, i);
      continue;
    }
    if (_isStringStart(source, i)) {
      i = _skipString(source, i);
      continue;
    }

    if (source.startsWith('IconButton', i)) {
      final prevIsIdent = i > 0 && _isIdentChar(source.codeUnitAt(i - 1));
      final afterToken = i + 'IconButton'.length;
      final nextIsIdent = afterToken < source.length && _isIdentChar(source.codeUnitAt(afterToken));

      if (!prevIsIdent && !nextIsIdent) {
        var cursor = _skipWhitespaceAndComments(source, afterToken);
        String? namedConstructor;
        if (cursor < source.length && source.codeUnitAt(cursor) == 0x2E /* . */) {
          cursor = _skipWhitespaceAndComments(source, cursor + 1);
          final nameStart = cursor;
          while (cursor < source.length && _isIdentChar(source.codeUnitAt(cursor))) {
            cursor++;
          }
          namedConstructor = source.substring(nameStart, cursor);
          cursor = _skipWhitespaceAndComments(source, cursor);
        }

        final isWidgetCtor = namedConstructor == null ||
            _iconButtonWidgetConstructors.contains(namedConstructor);

        if (isWidgetCtor && cursor < source.length && source.codeUnitAt(cursor) == 0x28 /* ( */) {
          final closeParen = _findMatchingParen(source, cursor);
          final line = _lineAt(source, i);
          if (closeParen == -1) {
            violations.add('$filePath:$line: Unclosed IconButton invocation');
          } else {
            final argsSource = source.substring(cursor + 1, closeParen);
            final namedArgs = _extractTopLevelNamedArgs(argsSource);
            final tooltipExpr = namedArgs['tooltip'];
            if (tooltipExpr == null) {
              final label = namedConstructor == null ? 'IconButton' : 'IconButton.$namedConstructor';
              violations.add('$filePath:$line: $label is missing a tooltip: argument');
            } else if (_isBlankOrNullTooltip(tooltipExpr)) {
              final label = namedConstructor == null ? 'IconButton' : 'IconButton.$namedConstructor';
              violations.add('$filePath:$line: $label has a blank or null tooltip ($tooltipExpr)');
            }
          }
        }
        i = afterToken;
        continue;
      }
    }
    i++;
  }

  return violations;
}

void main() {
  test('every IconButton in lib/ui/ provides a non-empty tooltip', () {
    final uiDir = Directory('lib/ui');
    expect(uiDir.existsSync(), isTrue, reason: 'Expected lib/ui directory to exist');

    final dartFiles = uiDir
        .listSync(recursive: true)
        .whereType<File>()
        .where((f) => f.path.endsWith('.dart'))
        .toList()
      ..sort((a, b) => a.path.compareTo(b.path));

    expect(dartFiles, isNotEmpty);

    final violations = <String>[];
    for (final file in dartFiles) {
      final normalizedPath = file.path.replaceAll('\\', '/');
      violations.addAll(
        findIconButtonTooltipViolations(file.readAsStringSync(), normalizedPath),
      );
    }

    expect(
      violations,
      isEmpty,
      reason: 'Every IconButton in lib/ui/ must provide a non-empty tooltip:\n'
          '${violations.join('\n')}',
    );
  });

  group('findIconButtonTooltipViolations scanner unit tests', () {
    test('flags missing tooltip on IconButton and named widget constructors', () {
      const src = '''
        final a = IconButton(icon: const Icon(Icons.add), onPressed: () {});
        final b = IconButton.filled(icon: const Icon(Icons.add), onPressed: () {});
        final c = IconButton.filledTonal(icon: const Icon(Icons.add), onPressed: () {});
        final d = IconButton.outlined(icon: const Icon(Icons.add), onPressed: () {});
      ''';
      final violations = findIconButtonTooltipViolations(src, 'sample.dart');
      expect(violations, hasLength(4));
    });

    test('flags empty, whitespace-only, null, and blank-branch ternary tooltips', () {
      const src = '''
        final a = IconButton(icon: const Icon(Icons.add), tooltip: '', onPressed: () {});
        final b = IconButton(icon: const Icon(Icons.add), tooltip: '   \\t\\n ', onPressed: () {});
        final c = IconButton(icon: const Icon(Icons.add), tooltip: null, onPressed: () {});
        final d = IconButton(icon: const Icon(Icons.add), tooltip: saving ? 'Saving' : '', onPressed: () {});
        final e = IconButton(icon: const Icon(Icons.add), tooltip: saving ? null : 'Save', onPressed: () {});
      ''';
      final violations = findIconButtonTooltipViolations(src, 'sample.dart');
      expect(violations, hasLength(5));
    });

    test('accepts valid tooltips including URLs with // inside strings and ignores comments/styleFrom', () {
      const src = '''
        // IconButton(icon: const Icon(Icons.add), onPressed: () {})
        /* IconButton.filled(icon: const Icon(Icons.add), onPressed: () {}) */
        final style = IconButton.styleFrom(backgroundColor: Colors.blue);
        final a = IconButton(
          icon: const Icon(Icons.link),
          tooltip: 'Open https://example.com/docs',
          onPressed: () {},
        );
        final b = IconButton.filledTonal(
          icon: const Icon(Icons.save),
          tooltip: saving ? 'Saving settings' : 'Save settings',
          onPressed: () {},
        );
      ''';
      expect(findIconButtonTooltipViolations(src, 'sample.dart'), isEmpty);
    });

    test('does not let a nested child tooltip satisfy the outer IconButton', () {
      const src = '''
        final a = IconButton(
          icon: const Tooltip(tooltip: 'Inner', child: Icon(Icons.add)),
          onPressed: () {},
        );
      ''';
      final violations = findIconButtonTooltipViolations(src, 'sample.dart');
      expect(violations, hasLength(1));
    });
  });

  group('AccessibleStatusBanner & input errorText regression guards', () {
    test('AccessibleStatusBanner declares Semantics(liveRegion: true)', () {
      final bannerFile = File('lib/ui/widgets/accessible_status_banner.dart');
      expect(
        bannerFile.existsSync(),
        isTrue,
        reason: 'Expected lib/ui/widgets/accessible_status_banner.dart to exist',
      );
      final code = _stripCommentsPreservingStrings(bannerFile.readAsStringSync());
      expect(
        RegExp(r'\bliveRegion\s*:\s*true\b').hasMatch(code),
        isTrue,
        reason: 'AccessibleStatusBanner must set Semantics(liveRegion: true)',
      );
    });

    test('all six Android screens use AccessibleStatusBanner for dynamic status banners', () {
      const screens = [
        'lib/ui/setup_wizard_screen.dart',
        'lib/ui/settings_screen.dart',
        'lib/ui/login_screen.dart',
        'lib/ui/live_screen.dart',
        'lib/ui/session_detail_screen.dart',
        'lib/ui/home_screen.dart',
      ];

      final missing = <String>[];
      for (final path in screens) {
        final file = File(path);
        expect(file.existsSync(), isTrue, reason: 'Expected $path to exist');
        final code = _stripCommentsPreservingStrings(file.readAsStringSync());
        if (!RegExp(r'\bAccessibleStatusBanner\s*\(').hasMatch(code)) {
          missing.add(path);
        }
      }

      expect(
        missing,
        isEmpty,
        reason: 'Expected all dynamic status screens to use AccessibleStatusBanner:\n'
            '${missing.join('\n')}',
      );
    });

    test('SetupWizardScreen and SettingsScreen wire InputDecoration.errorText for URL validation', () {
      const urlScreens = [
        'lib/ui/setup_wizard_screen.dart',
        'lib/ui/settings_screen.dart',
      ];

      for (final path in urlScreens) {
        final file = File(path);
        expect(file.existsSync(), isTrue, reason: 'Expected $path to exist');
        final code = _stripCommentsPreservingStrings(file.readAsStringSync());
        expect(
          RegExp(r'\berrorText\s*:').hasMatch(code),
          isTrue,
          reason: '$path must bind validation errors via InputDecoration.errorText',
        );
        expect(
          RegExp(r'\berrorMaxLines\s*:').hasMatch(code),
          isTrue,
          reason: '$path should set InputDecoration.errorMaxLines so multi-line errors are not truncated',
        );
      }
    });
  });
}
