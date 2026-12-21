import 'dart:io';
import 'package:flutter_test/flutter_test.dart';

/// Extracts the opening `<application ...>` tag from an AndroidManifest.xml string.
String _extractApplicationOpeningTag(String manifestXml) {
  final match = RegExp(r'<application\b[^>]*>', dotAll: true).firstMatch(manifestXml);
  expect(
    match,
    isNotNull,
    reason: 'Expected AndroidManifest.xml to contain an <application> element',
  );
  return match!.group(0)!;
}

/// Extracts the inner body of a single XML block such as `<cloud-backup>...</cloud-backup>`.
String _extractXmlBlock(String xml, String tagName) {
  final match = RegExp(
    '<$tagName\\b[^>]*>([\\s\\S]*?)</$tagName>',
  ).firstMatch(xml);
  expect(
    match,
    isNotNull,
    reason: 'Expected XML to contain a <$tagName>...</$tagName> block',
  );
  return match!.group(1)!;
}

/// Returns true if [xmlBlock] contains an `<exclude ... />` element matching both
/// `domain="$domain"` and `path="."` in any attribute order.
bool _hasExcludeAllForDomain(String xmlBlock, String domain) {
  final excludeTags = RegExp(r'<exclude\b[^>]*/?>').allMatches(xmlBlock);
  final domainPattern = RegExp('domain\\s*=\\s*"${RegExp.escape(domain)}"');
  final pathPattern = RegExp(r'path\s*=\s*"\."');
  for (final match in excludeTags) {
    final tag = match.group(0)!;
    if (domainPattern.hasMatch(tag) && pathPattern.hasMatch(tag)) {
      return true;
    }
  }
  return false;
}

void main() {
  const manifestPath = 'android/app/src/main/AndroidManifest.xml';
  const backupRulesPath = 'android/app/src/main/res/xml/backup_rules.xml';
  const dataExtractionRulesPath =
      'android/app/src/main/res/xml/data_extraction_rules.xml';
  const requiredExcludedDomains = ['root', 'file', 'database', 'sharedpref'];

  group('Android backup and device transfer exclusion config', () {
    test('AndroidManifest.xml disables backup and references both exclusion XML rules', () {
      final manifestFile = File(manifestPath);
      expect(manifestFile.existsSync(), isTrue, reason: 'Missing $manifestPath');

      final manifestXml = manifestFile.readAsStringSync();
      final appTag = _extractApplicationOpeningTag(manifestXml);

      expect(
        appTag,
        contains('android:allowBackup="false"'),
        reason: 'AndroidManifest.xml <application> must set android:allowBackup="false"',
      );
      expect(
        appTag,
        contains('android:fullBackupContent="@xml/backup_rules"'),
        reason:
            'AndroidManifest.xml <application> must set android:fullBackupContent="@xml/backup_rules"',
      );
      expect(
        appTag,
        contains('android:dataExtractionRules="@xml/data_extraction_rules"'),
        reason:
            'AndroidManifest.xml <application> must set android:dataExtractionRules="@xml/data_extraction_rules"',
      );
    });

    test('backup_rules.xml exists and excludes all app data domains', () {
      final file = File(backupRulesPath);
      expect(file.existsSync(), isTrue, reason: 'Missing $backupRulesPath');

      final xml = file.readAsStringSync();
      final block = _extractXmlBlock(xml, 'full-backup-content');

      expect(
        RegExp(r'<include\b').hasMatch(block),
        isFalse,
        reason: 'backup_rules.xml must not include any domains',
      );

      for (final domain in requiredExcludedDomains) {
        expect(
          _hasExcludeAllForDomain(block, domain),
          isTrue,
          reason: 'backup_rules.xml must exclude domain="$domain" path="."',
        );
      }
    });

    test('data_extraction_rules.xml exists and excludes all app data domains for cloud backup and device transfer', () {
      final file = File(dataExtractionRulesPath);
      expect(file.existsSync(), isTrue, reason: 'Missing $dataExtractionRulesPath');

      final xml = file.readAsStringSync();
      final rootBlock = _extractXmlBlock(xml, 'data-extraction-rules');

      for (final section in ['cloud-backup', 'device-transfer']) {
        final sectionBlock = _extractXmlBlock(rootBlock, section);
        expect(
          RegExp(r'<include\b').hasMatch(sectionBlock),
          isFalse,
          reason: 'data_extraction_rules.xml <$section> must not include any domains',
        );

        for (final domain in requiredExcludedDomains) {
          expect(
            _hasExcludeAllForDomain(sectionBlock, domain),
            isTrue,
            reason:
                'data_extraction_rules.xml <$section> must exclude domain="$domain" path="."',
          );
        }
      }
    });

    test('debug and profile manifests do not re-enable allowBackup', () {
      for (final path in [
        'android/app/src/debug/AndroidManifest.xml',
        'android/app/src/profile/AndroidManifest.xml',
      ]) {
        final file = File(path);
        if (!file.existsSync()) continue;
        final xml = file.readAsStringSync();
        expect(
          xml,
          isNot(contains('android:allowBackup="true"')),
          reason: '$path must not re-enable android:allowBackup="true"',
        );
      }
    });
  });
}
