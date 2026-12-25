import 'dart:async';
import 'dart:convert';

import 'package:flutter_blue_plus/flutter_blue_plus.dart';

import 'diagnostic_log_service.dart';

/// Standard Omi wearable BLE GATT service & characteristic UUIDs
/// (aligned with upstream `omi` DevKit & CV1 firmware).
class OmiUuids {
  static const String audioService = '19b10000-e8f2-537e-4f6c-d104768a1214';
  static const String audioDataStream = '19b10001-e8f2-537e-4f6c-d104768a1214';
  static const String audioCodec = '19b10002-e8f2-537e-4f6c-d104768a1214';

  static const String buttonService = '23ba7924-0000-1000-7450-346eac492e92';
  static const String buttonTrigger = '23ba7925-0000-1000-7450-346eac492e92';

  static const String hapticService = 'cab1ab95-2ea5-4f4d-bb56-874b72cfc984';
  static const String hapticTrigger = 'cab1ab96-2ea5-4f4d-bb56-874b72cfc984';

  static const String batteryService = '0000180f-0000-1000-8000-00805f9b34fb';
  static const String batteryLevel = '00002a19-0000-1000-8000-00805f9b34fb';

  static const String deviceInfoService = '0000180a-0000-1000-8000-00805f9b34fb';
  static const String modelNumber = '00002a24-0000-1000-8000-00805f9b34fb';
  static const String firmwareRevision = '00002a26-0000-1000-8000-00805f9b34fb';
  static const String hardwareRevision = '00002a27-0000-1000-8000-00805f9b34fb';
  static const String manufacturerName = '00002a29-0000-1000-8000-00805f9b34fb';
}

/// Decodes a BLE GATT UTF-8 string characteristic (e.g. Device Information
/// Service 0x180A), stripping trailing NUL padding and whitespace.
/// Returns `null` when empty.
String? decodeBleUtf8String(List<int> bytes) {
  if (bytes.isEmpty) return null;
  var end = bytes.length;
  while (end > 0 && bytes[end - 1] == 0) {
    end--;
  }
  if (end == 0) return null;
  final decoded = utf8.decode(bytes.sublist(0, end), allowMalformed: true).trim();
  return decoded.isEmpty ? null : decoded;
}

/// Standard BLE Device Information Service (0x180A) metadata read on connect.
class BleDeviceInformation {
  const BleDeviceInformation({
    this.modelNumber,
    this.firmwareRevision,
    this.hardwareRevision,
    this.manufacturerName,
  });

  final String? modelNumber;
  final String? firmwareRevision;
  final String? hardwareRevision;
  final String? manufacturerName;

  bool get isEmpty =>
      modelNumber == null &&
      firmwareRevision == null &&
      hardwareRevision == null &&
      manufacturerName == null;
}

const int omiPacketHeaderBytes = 3;

/// Extracts the 16-bit little-endian sequence number from the 3-byte Omi header
/// (`[seqLSB, seqMSB, flags]`), or returns `null` if the packet is shorter than 3 bytes.
int? extractOmiSequenceNumber(List<int> packet) {
  if (packet.length < omiPacketHeaderBytes) {
    return null;
  }
  return (packet[0] & 0xFF) | ((packet[1] & 0xFF) << 8);
}

/// Strips the 3-byte Omi BLE audio packet header (`[seqLSB, seqMSB, flags]`).
List<int> stripOmiPacketHeader(List<int> packet) {
  if (packet.length <= omiPacketHeaderBytes) {
    return const <int>[];
  }
  return packet.sublist(omiPacketHeaderBytes);
}

/// Discovered BLE wearable metadata returned during scanning.
class ScannedBleDevice {
  const ScannedBleDevice({
    required this.id,
    required this.name,
    this.rssi = 0,
  });

  final String id;
  final String name;
  final int rssi;
}

/// Self-contained Omi BLE GATT transport built directly on `flutter_blue_plus`.
class OmiBleTransport {
  BluetoothDevice? _device;
  List<BluetoothService> _services = const [];
  StreamSubscription<List<int>>? _audioSub;
  final StreamController<List<int>> _audioController = StreamController<List<int>>.broadcast();

  int _rawPacketCount = 0;
  int _shortPacketCount = 0;
  int _sequenceGapCount = 0;
  int _sequenceWrapCount = 0;
  int? _lastSequenceNumber;
  DateTime? _lastPacketAt;
  int? _lastPacketLength;
  int? _negotiatedMtu;

  int get rawPacketCount => _rawPacketCount;
  int get shortPacketCount => _shortPacketCount;
  int get sequenceGapCount => _sequenceGapCount;
  int get sequenceWrapCount => _sequenceWrapCount;
  int? get lastSequenceNumber => _lastSequenceNumber;
  DateTime? get lastPacketAt => _lastPacketAt;
  int? get lastPacketLength => _lastPacketLength;
  int? get negotiatedMtu => _negotiatedMtu;

  void resetAudioStats() {
    _rawPacketCount = 0;
    _shortPacketCount = 0;
    _sequenceGapCount = 0;
    _sequenceWrapCount = 0;
    _lastSequenceNumber = null;
    _lastPacketAt = null;
    _lastPacketLength = null;
  }

  /// Updates raw BLE audio packet counters and sequence gap/wrap telemetry.
  void recordIncomingPacket(List<int> packet, {DateTime? now}) {
    _rawPacketCount++;
    _lastPacketAt = now ?? DateTime.now();
    _lastPacketLength = packet.length;
    if (packet.length <= omiPacketHeaderBytes) {
      _shortPacketCount++;
      return;
    }
    final seq = extractOmiSequenceNumber(packet);
    if (seq == null) return;
    final prev = _lastSequenceNumber;
    if (prev != null) {
      final delta = (seq - prev) & 0xFFFF;
      if (seq < prev && prev > 0xF000 && seq < 0x1000) {
        _sequenceWrapCount++;
        DiagnosticLogService.instance.info(
          'OmiBle',
          '16-bit audio packet sequence wrapped ($prev -> $seq, wraps=$_sequenceWrapCount, rawPkts=$_rawPacketCount)',
        );
      } else if (delta > 1) {
        _sequenceGapCount++;
        if (_sequenceGapCount <= 5 || _sequenceGapCount % 25 == 0) {
          DiagnosticLogService.instance.warn(
            'OmiBle',
            'Audio packet sequence gap #$_sequenceGapCount ($prev -> $seq, delta=$delta, rawPkts=$_rawPacketCount)',
          );
        }
      }
    }
    _lastSequenceNumber = seq;
  }

  static String _norm(String uuid) => uuid.toLowerCase();

  /// Returns true when a BLE advertisement name or service UUID matches Omi wearables.
  static bool isLikelyOmiDevice(String name, List<Guid> serviceUuids) {
    final n = name.trim().toLowerCase();
    if (n.contains('omi') ||
        n.contains('friend') ||
        n.contains('devkit') ||
        n.contains('cv1') ||
        n.contains('bee') ||
        n.contains('compass') ||
        n.contains('fieldy') ||
        n.contains('plaud') ||
        n.contains('limitless')) {
      return true;
    }
    final target = _norm(OmiUuids.audioService);
    for (final u in serviceUuids) {
      if (_norm(u.str128) == target || _norm(u.str) == target) {
        return true;
      }
    }
    return false;
  }

  BluetoothCharacteristic? _findChar(String serviceUuid, String charUuid) {
    final sTarget = _norm(serviceUuid);
    final cTarget = _norm(charUuid);
    for (final s in _services) {
      if (_norm(s.uuid.str128) != sTarget && _norm(s.uuid.str) != sTarget) continue;
      for (final c in s.characteristics) {
        if (_norm(c.uuid.str128) == cTarget || _norm(c.uuid.str) == cTarget) {
          return c;
        }
      }
    }
    // Fallback: search all services by characteristic UUID only.
    for (final s in _services) {
      for (final c in s.characteristics) {
        if (_norm(c.uuid.str128) == cTarget || _norm(c.uuid.str) == cTarget) {
          return c;
        }
      }
    }
    return null;
  }

  Stream<List<ScannedBleDevice>> scanStream({Duration timeout = const Duration(seconds: 8)}) {
    FlutterBluePlus.isSupported.then((supported) {
      if (!supported) return;
      FlutterBluePlus.startScan(
        timeout: timeout,
        withServices: const [],
        androidUsesFineLocation: false,
      );
    });

    return FlutterBluePlus.scanResults.map((results) {
      final seen = <String, ScannedBleDevice>{};
      for (final r in results) {
        final id = r.device.remoteId.str;
        var name = r.advertisementData.advName.trim();
        if (name.isEmpty) {
          name = r.device.platformName.trim();
        }

        final isOmi = isLikelyOmiDevice(name, r.advertisementData.serviceUuids);
        if (name.isNotEmpty || isOmi) {
          final displayName = name.isNotEmpty ? name : (isOmi ? 'Omi Wearable' : 'BLE Device ($id)');
          final prev = seen[id];
          if (prev == null || r.rssi > prev.rssi || prev.name != displayName) {
            seen[id] = ScannedBleDevice(id: id, name: displayName, rssi: r.rssi);
          }
        }
      }

      final list = seen.values.toList()
        ..sort((a, b) {
          final aOmi = isLikelyOmiDevice(a.name, const []);
          final bOmi = isLikelyOmiDevice(b.name, const []);
          if (aOmi && !bOmi) return -1;
          if (!aOmi && bOmi) return 1;
          return b.rssi.compareTo(a.rssi);
        });
      return list;
    });
  }

  Future<List<ScannedBleDevice>> scan({Duration timeout = const Duration(seconds: 8)}) async {
    if (await FlutterBluePlus.isSupported == false) {
      throw UnsupportedError('Bluetooth not supported on this platform');
    }

    final seen = <String, ScannedBleDevice>{};
    try {
      final system = await FlutterBluePlus.systemDevices([Guid(OmiUuids.audioService)]);
      for (final d in system) {
        final id = d.remoteId.str;
        final name = d.platformName.isNotEmpty ? d.platformName : 'Omi Wearable';
        seen[id] = ScannedBleDevice(id: id, name: name, rssi: -50);
      }
    } catch (_) {}

    final sub = FlutterBluePlus.scanResults.listen((results) {
      for (final r in results) {
        final id = r.device.remoteId.str;
        var name = r.advertisementData.advName.trim();
        if (name.isEmpty) {
          name = r.device.platformName.trim();
        }
        final isOmi = isLikelyOmiDevice(name, r.advertisementData.serviceUuids);
        if (name.isNotEmpty || isOmi) {
          final displayName = name.isNotEmpty ? name : (isOmi ? 'Omi Wearable' : 'BLE Device ($id)');
          final prev = seen[id];
          if (prev == null || r.rssi > prev.rssi) {
            seen[id] = ScannedBleDevice(id: id, name: displayName, rssi: r.rssi);
          }
        }
      }
    });

    try {
      await FlutterBluePlus.startScan(
        timeout: timeout,
        withServices: const [],
        androidUsesFineLocation: false,
      );
      await Future<void>.delayed(timeout);
    } finally {
      await FlutterBluePlus.stopScan();
      await sub.cancel();
    }

    final list = seen.values.toList()
      ..sort((a, b) {
        final aOmi = isLikelyOmiDevice(a.name, const []);
        final bOmi = isLikelyOmiDevice(b.name, const []);
        if (aOmi && !bOmi) return -1;
        if (!aOmi && bOmi) return 1;
        return b.rssi.compareTo(a.rssi);
      });
    return list;
  }

  Future<void> connect(String deviceId) async {
    await disconnect();
    final device = BluetoothDevice.fromId(deviceId);
    DiagnosticLogService.instance.info('OmiBle', 'Connecting to $deviceId (requested mtu=512)');
    await device.connect(license: License.nonprofit, autoConnect: false, mtu: 512);
    _negotiatedMtu = device.mtuNow;
    _services = await device.discoverServices();
    _device = device;
    DiagnosticLogService.instance.info(
      'OmiBle',
      'Connected to $deviceId (mtu=$_negotiatedMtu, services=${_services.length})',
    );
  }

  Future<void> disconnect() async {
    await _audioSub?.cancel();
    _audioSub = null;
    final d = _device;
    _device = null;
    _services = const [];
    _negotiatedMtu = null;
    if (d != null) {
      try {
        await d.disconnect();
      } catch (_) {}
    }
  }

  Stream<List<int>> audioPackets() {
    final device = _device;
    if (device == null) {
      return Stream.error(StateError('not connected'));
    }
    final char = _findChar(OmiUuids.audioService, OmiUuids.audioDataStream);
    if (char == null) {
      return Stream.error(StateError('audio characteristic not found'));
    }

    if (_audioSub == null) {
      scheduleMicrotask(() async {
        try {
          await char.setNotifyValue(true);
          DiagnosticLogService.instance.info(
            'OmiBle',
            'Enabled GATT notifications on audio characteristic (${char.uuid.str128})',
          );
          _audioSub = char.onValueReceived.listen(
            (value) {
              recordIncomingPacket(value);
              if (!_audioController.isClosed) {
                _audioController.add(List<int>.from(value));
              }
            },
            onError: (Object e, StackTrace st) {
              DiagnosticLogService.instance.error('OmiBle', 'Audio characteristic stream error', e, st);
              if (!_audioController.isClosed) {
                _audioController.addError(e, st);
              }
            },
            onDone: () {
              _audioSub = null;
              DiagnosticLogService.instance.warn(
                'OmiBle',
                'Audio characteristic notification stream closed (onDone, rawPkts=$_rawPacketCount)',
              );
            },
          );
          device.cancelWhenDisconnected(_audioSub!);
        } catch (e, st) {
          _audioSub = null;
          DiagnosticLogService.instance.error('OmiBle', 'Failed enabling audio notifications', e, st);
          if (!_audioController.isClosed) {
            _audioController.addError(e, st);
          }
        }
      });
    }
    return _audioController.stream;
  }

  Stream<List<int>> audioPayloads() =>
      audioPackets().map(stripOmiPacketHeader).where((p) => p.isNotEmpty);

  Future<int> readCodec() async {
    final char = _findChar(OmiUuids.audioService, OmiUuids.audioCodec);
    if (char == null) return -1;
    final data = await char.read();
    if (data.isEmpty) return -1;
    return data[0];
  }

  Future<int> readBatteryLevel() async {
    final char = _findChar(OmiUuids.batteryService, OmiUuids.batteryLevel);
    if (char == null) return -1;
    final data = await char.read();
    if (data.isEmpty) return -1;
    return data[0];
  }

  Future<String?> _readDisString(String charUuid) async {
    final char = _findChar(OmiUuids.deviceInfoService, charUuid);
    if (char == null) return null;
    try {
      final data = await char.read();
      return decodeBleUtf8String(data);
    } catch (_) {
      return null;
    }
  }

  /// Reads standard BLE Device Information Service (0x180A) characteristics
  /// best-effort. Missing or unreadable characteristics return `null` fields.
  Future<BleDeviceInformation> readDeviceInformation() async {
    final model = await _readDisString(OmiUuids.modelNumber);
    final firmware = await _readDisString(OmiUuids.firmwareRevision);
    final hardware = await _readDisString(OmiUuids.hardwareRevision);
    final manufacturer = await _readDisString(OmiUuids.manufacturerName);
    return BleDeviceInformation(
      modelNumber: model,
      firmwareRevision: firmware,
      hardwareRevision: hardware,
      manufacturerName: manufacturer,
    );
  }
}
