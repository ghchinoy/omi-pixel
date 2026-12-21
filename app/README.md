# Omi-Pixel Mobile Companion (`app/`)

Standalone Flutter mobile companion app for Google Pixel (Android) supporting **[Omi](https://www.omi.me/) wearable hardware (DevKit & CV1)** with native `libopus` decoding, Gemini Transcribe Live 1 WebSocket streaming, background WAV upload, and Lustrous Light/Auto/Dark themes.

> **Using the pre-built APK?** You do not need Flutter installed locally — download the latest signed universal APK from [GitHub Releases](https://github.com/ghchinoy/omi-pixel/releases/latest) and follow [docs/user-guide.md](../docs/user-guide.md#option-a-pre-built-universal-apk-zero-local-flutter-install).

## Prerequisites (Local Builds)

- **Flutter `3.50.1+`** / **Dart `3.14+`**
- **JDK `21`** & **Android SDK (`compileSdk 37`)**
- **`adb`** for USB or wireless Pixel sideloading

Run `make doctor-app` from the repository root to verify local build readiness.

## Common Commands (Run from Repository Root)

```bash
# Check Flutter, ADB, connected Pixel, and Firebase config readiness
make doctor-app

# Run static analysis and unit/widget tests
make analyze
make test

# Optional: configure local Firebase Android & Web keys (writes gitignored lib/firebase_options.local.dart)
make configure-firebase

# Run in debug mode on a connected Pixel (debug builds allow http://localhost:8080 via `make adb-reverse`)
make run-app

# Build and sideload a standalone release APK (release builds enforce https:// and wss://)
make install-apk
```

## Documentation

- [Project README](../README.md) — Overview, Quick Start, and architecture diagram
- [User Guide](../docs/user-guide.md) — End-to-end Cloud Run setup, Pixel install options, and troubleshooting
- [Developer Guide](../docs/developer-guide.md) — BLE GATT protocol, Flutter widget tree, and REST/WebSocket APIs
