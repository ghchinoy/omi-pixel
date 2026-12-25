enum DeviceCodec {
  pcm16(0, 'PCM 16-bit', 16000),
  pcm8(1, 'PCM 8-bit', 8000),
  opusDevKit(20, 'Opus (10ms / 100fps)', 16000),
  opusCV1(21, 'Opus FS320 (20ms / 50fps)', 16000),
  unknown(-1, 'Unknown', 16000);

  final int id;
  final String label;
  final int sampleRate;
  const DeviceCodec(this.id, this.label, this.sampleRate);

  static DeviceCodec fromId(int id) {
    for (var c in DeviceCodec.values) {
      if (c.id == id) return c;
    }
    return DeviceCodec.unknown;
  }

  bool get isOpus => this == opusDevKit || this == opusCV1;
}

class OmiDeviceInfo {
  final String id;
  final String name;
  final int rssi;
  final int batteryLevel;
  final DeviceCodec codec;
  final bool isConnected;
  final String? modelNumber;
  final String? firmwareRevision;
  final String? hardwareRevision;
  final String? manufacturerName;

  OmiDeviceInfo({
    required this.id,
    required this.name,
    this.rssi = 0,
    this.batteryLevel = -1,
    this.codec = DeviceCodec.opusDevKit,
    this.isConnected = false,
    this.modelNumber,
    this.firmwareRevision,
    this.hardwareRevision,
    this.manufacturerName,
  });

  /// Compact hardware & firmware readout from BLE Device Information Service
  /// (e.g. `Omi CV 1 • FW 3.0.18 • HW 5.0`), or `null` if unavailable.
  String? get hardwareSummary {
    final parts = <String>[];
    if (modelNumber != null && modelNumber!.trim().isNotEmpty) {
      parts.add(modelNumber!.trim());
    }
    if (firmwareRevision != null && firmwareRevision!.trim().isNotEmpty) {
      parts.add('FW ${firmwareRevision!.trim()}');
    }
    if (hardwareRevision != null && hardwareRevision!.trim().isNotEmpty) {
      parts.add('HW ${hardwareRevision!.trim()}');
    }
    return parts.isEmpty ? null : parts.join(' • ');
  }

  OmiDeviceInfo copyWith({
    int? rssi,
    int? batteryLevel,
    DeviceCodec? codec,
    bool? isConnected,
    String? modelNumber,
    String? firmwareRevision,
    String? hardwareRevision,
    String? manufacturerName,
  }) {
    return OmiDeviceInfo(
      id: id,
      name: name,
      rssi: rssi ?? this.rssi,
      batteryLevel: batteryLevel ?? this.batteryLevel,
      codec: codec ?? this.codec,
      isConnected: isConnected ?? this.isConnected,
      modelNumber: modelNumber ?? this.modelNumber,
      firmwareRevision: firmwareRevision ?? this.firmwareRevision,
      hardwareRevision: hardwareRevision ?? this.hardwareRevision,
      manufacturerName: manufacturerName ?? this.manufacturerName,
    );
  }
}
