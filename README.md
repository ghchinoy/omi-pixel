# 🎙️ Omi-Pixel

[![Version](https://img.shields.io/badge/version-0.7.0-38bdf8?style=flat-square)](CHANGELOG.md)
[![Platform](https://img.shields.io/badge/platform-Google%20Pixel%20%7C%20Android-22c55e?style=flat-square)](#supported-hardware--audio-codecs)
[![Backend](https://img.shields.io/badge/backend-Go%201.27%20%7C%20Cloud%20Run-0284c7?style=flat-square)](#architecture)
[![AI](https://img.shields.io/badge/Vertex%20AI-Gemini%20Transcribe%201%20%2B%20Helium-6366f1?style=flat-square)](#why-omi-pixel)
[![MCP](https://img.shields.io/badge/MCP-Read--Only%20%2Fmcp-0ea5e9?style=flat-square)](docs/user-guide.md#7-connecting-ai-agents-via-mcp-optional)
[![License: MIT](https://img.shields.io/badge/license-MIT-94a3b8?style=flat-square)](LICENSE)

A standalone, self-hosted **Flutter companion app for Google Pixel** and **Go Cloud Run backend** for **[Omi](https://www.omi.me/) wearable hardware (DevKit & CV1)**—combining sub-second live speech streaming via **Gemini Transcribe Live 1** (Verbatim & Smart inline self-corrections) with non-blocking post-session multi-speaker diarization (**Gemini Transcribe 1** via Vertex AI Enterprise Interactions API), AI synthesis (**Gemini Helium**), synchronized 16kHz WAV playback, and an opt-in **read-only MCP server** (`/mcp`) for AI agents.

---

## ✨ Why Omi-Pixel?

- **🔒 100% Private, Self-Hosted Cloud**: Your raw audio and transcripts live exclusively in *your* Google Cloud project (Firestore + Cloud Storage) behind your personal Google account allowlist—zero third-party SaaS telemetry.
- **⚡ Two-Pass Gemini Transcribe 1 + Helium Pipeline**:
  - **Pass 1 (Real-Time UX)**: Streams 16kHz mono PCM over WebSocket (`Authorization: Bearer`) to `gemini-transcribe-live-1` (`us.rep` `v1beta1`) for instant verbatim or Smart (inline self-correction) transcription while you speak.
  - **Pass 2 (Non-Blocking Diarization & Synthesis)**: Persists the 16kHz WAV locally on disk, uploads in the background to Cloud Storage, separates speakers (`Speaker 1`, `Speaker 2`, …) with word timestamps via `gemini-transcribe-1` (Vertex AI Enterprise Interactions API on `us.rep`, plus a parallel Smart-corrected transcript pass when recorded in Smart mode), and synthesizes titles and takeaways via `gemini-helium` (`thinkingLevel: "MINIMAL"`, with `gemini-4-hydrogen` and `gemini-3.8-flash` selectable in Settings).
- **🔋 Resilient Pixel Companion**: Native `libopus` decoding (`Codec 20` & `Codec 21`), Android `ForegroundService` (`connectedDevice`) for lock-screen/app-switch recording, **hands-free Omi hardware button start/finish with haptic buzz confirmation**, BLE auto-reconnect, crash-safe disk PCM/WAV upload queue, and Lustrous Light/Auto/Dark themes.
- **⏯️ Tap-to-Seek Audio Review (Mobile & Web)**: Toggle between **Smart Transcript** and **Diarized Turns**, and tap any speaker turn card on your phone or in the Lustrous Web Review Dashboard to seek the 16kHz WAV player directly to that timestamp.
- **🤖 Opt-In Read-Only MCP Server (`/mcp`)**: Set `MCP_ENABLED=true` to expose your owned & shared transcripts to AI agents over stateless Streamable HTTP (`get_whoami`, `list_sessions` with keyset cursor pagination, `search_sessions` with `segment_index` snippets, `get_session` with compact `lines` / `markdown` / `segments` formats & `max_chars`, batch `get_sessions`, `omi://sessions/{id}/markdown`, and an embedded SEP-2640 `skill://omi-pixel/SKILL.md` Agent Skill), secured by **OAuth 2.1 + CIMD + Firebase Google Sign-In consent** (`/.well-known/oauth-*`, `/oauth/authorize`, `/oauth/token`) or per-user SHA-256 Personal Access Tokens (`omi_pat_...`), strict `omi:read` scope enforcement, and zero destructive MCP mutations.

> [!TIP]
> **Bounded Idle Costs & Easy Teardown**: The Go backend deploys to Google Cloud Run with `--min-instances=0`, so idle compute scales to zero (`$0.00/mo`). To keep idle storage bounded, `make setup` configures an Artifact Registry cleanup policy (`IMAGE_KEEP_COUNT=3` by default) and supports an opt-in Cloud Storage WAV lifecycle rule (`AUDIO_RETENTION_DAYS=0` by default; set a positive number of days such as `90` in `infra/.env` to auto-delete uncompressed 16kHz WAV recordings, `~1.9 MB/min`). Expiring WAV files removes audio playback for expired sessions while keeping Firestore transcripts readable. When evaluating Omi-Pixel, run `make teardown` anytime to preview and remove cloud resources cleanly.

---

## 📱 Mobile Companion & Web Review Showcase

### Pixel Companion App (Lustrous Design System • Light / Auto / Dark)

| 1. Connect & Quick-Switch Mode | 2. Live Smart Stream & Audio Health | 3. Diarized Turns & Tap-to-Seek |
| :---: | :---: | :---: |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/screenshots/mobile-home-light.webp"><img src="docs/screenshots/mobile-home.webp" width="260" alt="Omi Pixel Home Screen"></picture> | <picture><source media="(prefers-color-scheme: light)" srcset="docs/screenshots/mobile-live-light.webp"><img src="docs/screenshots/mobile-live.webp" width="260" alt="Omi Pixel Live Transcription"></picture> | <picture><source media="(prefers-color-scheme: light)" srcset="docs/screenshots/mobile-detail-light.webp"><img src="docs/screenshots/mobile-detail.webp" width="260" alt="Omi Pixel Diarized Detail"></picture> |
| *BLE status, battery, background `DIARIZING`, & hold-to-switch mode* | *Sub-second `gemini-transcribe-live-1` + live PCM health pill* | *Lustrous speaker badges, Gemini Helium summary, & WAV seek* |

<p align="center">
  <img src="docs/screenshots/live-demo.gif" width="320" alt="Omi Pixel Workflow Demo GIF">
</p>

### Built-In Web Review Dashboard (`@ghchinoy/lustrous-lit` on Cloud Run)

Every deployment serves a responsive **Lustrous Design System** Web Review SPA (`@ghchinoy/lustrous-lit@0.8.0` vendored under `/static/` with per-request CSP nonces and SHA-384 SRI; Light / Auto / Dark themes, live search, collapsible speaker roster, read-only session sharing, duplicate compare & resolve modal, modal delete, and **MCP Access** Personal Access Token management when `MCP_ENABLED=true`) protected by Firebase Google Sign-In and your Firestore `authorized_users` allowlist:

| Session History & Search | Synchronized WAV Player & Speaker Turns |
| :---: | :---: |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/screenshots/web-dashboard-light.webp"><img src="docs/screenshots/web-dashboard.webp" width="440" alt="Omi Pixel Web Review Dashboard"></picture> | <picture><source media="(prefers-color-scheme: light)" srcset="docs/screenshots/web-session-detail-light.webp"><img src="docs/screenshots/web-session-detail.webp" width="440" alt="Omi Pixel Web Session Detail"></picture> |

---

## 🎧 Supported Hardware & Audio Codecs

Built for **[Omi](https://www.omi.me/)** open-source wearable hardware (and compatible BLE audio devices):

| Wearable Device | BLE Codec ID | Encoding | Frame Size | Sample Rate | Status |
|---|---|---|---|---|---|
| **[Omi](https://www.omi.me/) DevKit 1 / DevKit 2** | `20` (`0x14`) | Opus Standard | 10 ms (160 samples) | 16,000 Hz | ✅ Supported |
| **[Omi](https://www.omi.me/) CV1 / Consumer** | `21` (`0x15`) | Opus FS320 | 20 ms (320 samples) | 16,000 Hz | ✅ Supported |
| **Generic BLE Audio** | `0` / `1` | Linear PCM (16-bit / 8-bit) | Uncompressed | 16,000 / 8,000 Hz | ✅ Supported |

---

## 🏗️ Architecture

<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/diagrams/architecture-light.webp">
  <img src="docs/diagrams/architecture.webp" alt="Omi-Pixel Architecture">
</picture>

---

## 🚀 Quick Start (Makefile)

### 1. Configure Environment (`infra/.env`)

```bash
cp infra/.env.template infra/.env
# Edit infra/.env with your GOOGLE_CLOUD_PROJECT
```

### 2. Provision & Deploy Backend (Zero Local Flutter or Go Required)

Only `gcloud` and standard shell tools (`curl`) are needed to deploy the backend and use the pre-built Android APK:

```bash
# Provision GCP APIs, Firebase Web App keys (auto-written to infra/.env), Service Account, Firestore DB, GCS Bucket, and your allowlist entry
make setup

# Enable Google Sign-In once in Firebase Console (link printed by `make setup`), then deploy to Cloud Run
# Automatically runs preflight -> Cloud Build deploy -> Firebase Authorized Domain registration -> postflight
make release

# Optional: authorize additional Google accounts in the Firestore allowlist
make authorize EMAIL=teammate@gmail.com

# Optional: preview (dry-run) or remove all Omi-Pixel cloud resources
make teardown
# make teardown EXECUTE=true                 # delete Cloud Run, Artifact Registry images, IAM, & SA (keeps Firestore & GCS)
# make teardown EXECUTE=true DELETE_DATA=true # also delete named Firestore DB & GCS audio bucket
```

### 3. Install Pre-Built Universal APK on Pixel (Zero Local Flutter Required)

Download the signed universal release APK (`omi-pixel-vX.Y.Z.apk`) directly from **[GitHub Releases](https://github.com/ghchinoy/omi-pixel/releases/latest)** and sideload it onto your Pixel (`adb install -r omi-pixel-vX.Y.Z.apk` or tap the `.apk` on-device). On first launch, the guided Setup Wizard verifies your Cloud Run `https://` URL via `/api/health`, auto-bootstraps Firebase from `GET /api/client-config`, and signs in with Google.

> [!NOTE]
> **Optional (Local Mobile Builds Only)**: Only run `make configure-firebase` (which generates gitignored `app/lib/firebase_options.local.dart` and `app/android/app/google-services.json` and syncs keys to `infra/.env`) if you plan to build the Flutter Android APK locally from source (`make build-apk` / `make run-app`). Self-hosters using the [pre-built universal APK](docs/user-guide.md#option-a-pre-built-universal-apk-zero-local-flutter-install) do not need Flutter, Dart, or Go installed locally.

For **local development** over USB (debug builds allow `http://localhost:8080` via `make adb-reverse`; release APKs enforce `https://`):

```bash
# Start Go backend locally (or `make run-local-noauth` for isolated zero-config offline mode with in-memory stores)
make run-local

# In a second terminal, forward port 8080 from your Pixel to your Mac
make adb-reverse

# Launch the Flutter companion app on your connected Pixel
make run-app
```

---

## 🛠️ Usage Workflow

1. **Guided First-Launch Setup**: On first launch (or anytime in **Settings** ⚙️), enter your deployed Cloud Run `https://` Service URL first (or `http://localhost:8080` in debug `make run-app` builds via `make adb-reverse`) to verify `/api/health` and auto-bootstrap Firebase from `GET /api/client-config`, then sign in with your authorized Google account (skipped automatically in `Local No-Auth Mode`).
2. **Connect Wearable**: Turn on your Omi device and tap **Scan for Omi Device**. Once paired, Omi-Pixel remembers your wearable ID and automatically reconnects on future launches.
3. **Record & Stream**: Tap **Start Conversation** (long-press to toggle **Verbatim** vs **Smart** mode). Speech is decoded from BLE Opus packets to 16kHz PCM and streamed to Gemini Transcribe Live 1 with automatic WebSocket reconnect, 9-minute session rotation, and a calm **Listening (quiet)** indicator during Omi VAD silence pauses.
4. **Diarize & Review**: Tap **Finish Recording & Diarize**. The full session WAV is uploaded to Cloud Storage, diarized by speaker on Vertex AI, summarized by Gemini Helium (default), and saved to Firestore.
5. **Listen, Label & Share**: Tap any speaker turn card on your phone or in the Web Review Dashboard to seek the 16kHz WAV player, rename speakers or toggle **Me**, compare/resolve duplicate uploads, or share read-only transcripts with allowlisted collaborators.

---

## 📚 Documentation

- **[User Guide](docs/user-guide.md)**: End-to-end GCP & Firebase setup, Pixel 11 installation options (USB, Sideload APK, Wireless ADB), read-only MCP client setup, and troubleshooting.
- **[Developer Guide](docs/developer-guide.md)**: Two-pass pipeline specification, BLE GATT characteristics, packet header framing, and REST/WebSocket API contracts.
- **[Model Evaluation & Quality Bars](docs/model-evaluation.md)**: Capability-to-model matrix, acceptance gates, evaluation protocol, and recorded Vertex AI benchmarks.
- **[Wearable Tools](tools/README.md)**: Standalone `omi-firmware.py` BLE firmware inspector & step-up OTA fetcher (`make check-omi-firmware` / `make fetch-omi-firmware`).
- **[Changelog](CHANGELOG.md)**: Release history and version notes.

---

## 🧪 Development & Testing

Run `make help` to view all 25 workflow targets (full target reference with parameters in [docs/user-guide.md](docs/user-guide.md#makefile-target-reference)).

```bash
# Check local Flutter, ADB, and Firebase mobile readiness
make doctor-app

# Check nearby Omi wearable firmware & fetch step-up OTA ZIPs for nRF Connect Device Manager
make check-omi-firmware
make fetch-omi-firmware

# Run Go backend + Flutter unit/widget tests
make test

# Run Go vet + Flutter static analysis
make analyze

# Build & sideload release APK onto connected Pixel
make install-apk
```

### Repository Layout

```text
omi-pixel/
├── app/                        # Flutter mobile companion (Android / Pixel)
│   ├── lib/                    # BLE auto-reconnect, libopus decoder, Live WS client, Material 3 UI
│   ├── android/                # Android manifest, BLE/foreground permissions
│   └── test/                   # Model serialization, WAV header, and widget tests
├── service/                    # Go Cloud Run backend service
│   ├── main.go                 # HTTP server & environment configuration
│   ├── live.go                 # Bidirectional Vertex AI Live WebSocket proxy (/api/live)
│   ├── gemini.go               # Gemini Transcribe 1 (Interactions API) diarization & Gemini Helium synthesis client
│   ├── auth.go                 # Firebase ID token verification & Firestore allowlist middleware
│   ├── mcp.go                  # Opt-in read-only MCP server (/mcp & /sse) via mcpkit v0.5.0
│   ├── mcp_oauth.go            # OAuth 2.1 AS (RFC 9728/8414/9207, PKCE S256, CIMD cache, Firebase consent)
│   ├── mcp_skills.go           # Embedded SEP-2640 Agent Skill (skills/omi-pixel/SKILL.md)
│   ├── mcp_tokens.go           # Per-user SHA-256 Personal Access Tokens (omi_pat_...) for MCP
│   ├── store.go                # Firestore persistence adapter with in-memory fallback
│   ├── storage.go              # Google Cloud Storage WAV store with in-memory fallback
│   └── web/                    # Server-rendered Web Review SPA, CSP/SRI assets & vendored lustrous-lit bundle
├── infra/                      # Cloud automation (setup, preflight, deploy, postflight, teardown, backfill-owner, authorize-user)
├── tools/                      # Standalone wearable & developer utilities (BLE Omi firmware CLI, Pixel battery benchmark)
└── docs/                       # User/Developer guides, Graphviz diagrams, & screenshots
```

---

## 📄 License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
