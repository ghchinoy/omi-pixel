<!-- headroom:rtk-instructions -->
# RTK (Rust Token Killer) - Token-Optimized Commands

When running shell commands, **always prefix with `rtk`**. This reduces context
usage by 60-90% with zero behavior change. If rtk has no filter for a command,
it passes through unchanged — so it is always safe to use.

## Key Commands
```bash
# Git
rtk git status          rtk git diff            rtk git log

# Files & Search
rtk ls <path>           rtk read <file>         rtk grep <pattern>
rtk find <pattern>

# Build & Test
rtk cargo test          rtk go test ./...       rtk flutter test
rtk tsc                 rtk lint
```
<!-- /headroom:rtk-instructions -->

# Omi-Pixel Project Guidelines

## Overview
`omi-pixel` is a standalone, lightweight Flutter mobile companion app and Go Cloud Run backend for Omi hardware devices (DevKit & CV1) on Google Pixel (Android).

## Architecture
- **App (`app/`)**: Standalone Flutter app targeting Android (Pixel). Connects directly to Omi via BLE using a self-contained `flutter_blue_plus` GATT transport (`app/lib/services/omi_ble_protocol.dart`), decodes Opus audio to 16kHz PCM, streams live transcription via Cloud Run WebSocket proxy (`Authorization: Bearer`) to Gemini Transcribe Live 1 (`gemini-transcribe-live-1`), persists PCM/WAV to disk, and uploads recorded session WAVs in the background to Cloud Run.
- **Backend Service (`service/`)**: Go HTTP & WebSocket service deployed on Google Cloud Run. Proxies live audio to Vertex AI Multimodal Live WebSocket (`us.rep` `v1beta1`) and performs Gemini Transcribe 1 batch diarization (`gemini-transcribe-1`) via the Vertex AI Enterprise Interactions API (`us.rep` `v1beta1`) with native speaker diarization, persists sessions to Firestore, and serves a responsive Web Review UI.
- **Infrastructure (`infra/`)**: Shell automation for GCP project enablement, Firestore provisioning, Artifact Registry, and Cloud Run deployment.

## Code Standards
- Keep dependencies lean and minimal.
- Mobile app uses standard Firebase Auth & Google Sign-In for access tokens; zero Firestore/Storage client SDKs on device.
- Go backend uses standard library HTTP routing, official `cloud.google.com/go/firestore`, `cloud.google.com/go/storage`, and `firebase.google.com/go/v4` SDKs.

## Issue Tracking

This project uses **bd (beads)** for issue tracking.
Run `bd prime` for workflow context, or install hooks (`bd hooks install`) for auto-injection.

**Quick reference:**
- `bd ready` - Find unblocked work
- `bd create "Title" --type task --priority 2` - Create issue
- `bd close <id>` - Complete work
- `bd dolt push` - Push beads to remote

For full workflow details: `bd prime`
