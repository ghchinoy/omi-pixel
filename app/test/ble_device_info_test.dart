import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:omi_pixel/models/device.dart';
import 'package:omi_pixel/services/ble_service.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/home_screen.dart';
import 'package:omi_pixel/ui/settings_screen.dart';
import 'package:omi_pixel/services/omi_ble_protocol.dart';

void main() {
  group('BLE Device Information Service (0x180A) decoding & model', () {
    test('decodeBleUtf8String strips trailing NUL padding and whitespace', () {
      expect(decodeBleUtf8String(const []), isNull);
      expect(decodeBleUtf8String(const [0, 0, 0]), isNull);
      expect(decodeBleUtf8String(utf8.encode('   \x00\x00')), isNull);
      expect(decodeBleUtf8String([...utf8.encode('Omi CV 1'), 0, 0]), 'Omi CV 1');
      expect(decodeBleUtf8String([...utf8.encode('3.0.18'), 0]), '3.0.18');
      expect(decodeBleUtf8String(utf8.encode(' 5.0 ')), '5.0');
    });

    test('OmiDeviceInfo.hardwareSummary formats available DIS fields and copyWith preserves them', () {
      final bare = OmiDeviceInfo(id: 'dev-1', name: 'Omi');
      expect(bare.hardwareSummary, isNull);

      final cv1 = bare.copyWith(
        isConnected: true,
        codec: DeviceCodec.opusCV1,
        batteryLevel: 100,
        modelNumber: 'Omi CV 1',
        firmwareRevision: '3.0.18',
        hardwareRevision: '5.0',
        manufacturerName: 'Based Hardware',
      );
      expect(cv1.hardwareSummary, 'Omi CV 1 • FW 3.0.18 • HW 5.0');
      expect(cv1.manufacturerName, 'Based Hardware');

      final partial = OmiDeviceInfo(
        id: 'dev-2',
        name: 'Omi',
        firmwareRevision: '2.0.10',
      );
      expect(partial.hardwareSummary, 'FW 2.0.10');

      final preserved = cv1.copyWith(batteryLevel: 85);
      expect(preserved.batteryLevel, 85);
      expect(preserved.hardwareSummary, 'Omi CV 1 • FW 3.0.18 • HW 5.0');
    });
  });

  group('BLE Device Information Service UI readout', () {
    setUp(() async {
      SharedPreferences.setMockInitialValues({'onboarding_skipped': true});
      await SettingsService.instance.init();
      SessionManager.instance.setRecordingStateForTesting(false);
      BleService.instance.setCurrentDeviceForTesting(null);
    });

    tearDown(() {
      BleService.instance.setCurrentDeviceForTesting(null);
    });

    testWidgets('HomeScreen displays model, firmware, and hardware summary when connected', (
      WidgetTester tester,
    ) async {
      BleService.instance.setCurrentDeviceForTesting(
        OmiDeviceInfo(
          id: 'AA:BB:CC:DD:EE:FF',
          name: 'Omi',
          isConnected: true,
          batteryLevel: 94,
          codec: DeviceCodec.opusCV1,
          modelNumber: 'Omi CV 1',
          firmwareRevision: '3.0.18',
          hardwareRevision: '5.0',
          manufacturerName: 'Based Hardware',
        ),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const HomeScreen(autoRefreshOnInit: false),
        ),
      );
      await tester.pump();

      expect(find.text('Codec: Opus FS320 (20ms / 50fps)'), findsOneWidget);
      expect(find.text('Omi CV 1 • FW 3.0.18 • HW 5.0'), findsOneWidget);
    });

    testWidgets('SettingsScreen displays hardware summary when connected', (
      WidgetTester tester,
    ) async {
      BleService.instance.setCurrentDeviceForTesting(
        OmiDeviceInfo(
          id: 'AA:BB:CC:DD:EE:FF',
          name: 'Omi',
          isConnected: true,
          batteryLevel: 94,
          codec: DeviceCodec.opusCV1,
          modelNumber: 'Omi CV 1',
          firmwareRevision: '3.0.18',
          hardwareRevision: '5.0',
        ),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const SettingsScreen(),
        ),
      );
      await tester.pump();

      final summaryFinder = find.text('Omi CV 1 • FW 3.0.18 • HW 5.0');
      await tester.scrollUntilVisible(
        summaryFinder,
        300.0,
        scrollable: find.byType(Scrollable).first,
      );
      expect(summaryFinder, findsOneWidget);
    });
  });
}
