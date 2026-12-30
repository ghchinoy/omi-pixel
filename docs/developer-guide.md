# Developer Guide: Omi-Pixel Architecture and Extension

This document covers the technical architecture, multi-pass speech-to-text pipeline, BLE audio framing contracts, durable local storage, and REST/WebSocket API specifications for the Omi-Pixel companion app and Go Cloud Run backend.

---

## 1. System Architecture

The Omi-Pixel system separates low-latency mobile wearable interaction from structured AI processing and cloud persistence.

<picture>
  <source media="(prefers-color-scheme: light)" srcset="diagrams/architecture-light.webp">
  <img src="diagrams/architecture.webp" alt="Omi-Pixel Architecture">
</picture>

The architecture contains three core tiers:

1. **Client Tier (Flutter on Android Pixel + Lustrous Theme)**: Connects to [Omi](https://www.omi.me/) wearable hardware via Bluetooth Low Energy (GATT), monitors connection state drops, strips 3-byte transport headers, decodes Opus audio into 16kHz linear PCM (`libopus`), streams PCM simultaneously to on-device disk storage (`RecordingFileStore`) and the Cloud Run Live WebSocket proxy (`/api/live` via `Authorization: Bearer`), keeps execution alive across app switches/lock screen via an Android `ForegroundService` (`connectedDevice`), and uploads finalized WAVs non-blockingly in the background with a durable retry queue.
2. **AI Provider Tier (Google Cloud Vertex AI — `us` Enterprise REP & `global` / ADC)**:
   - **Pass 1 (Streaming)**: `gemini-transcribe-live-1` via Vertex AI Enterprise Live WebSocket proxy (`wss://aiplatform.us.rep.googleapis.com/ws/google.cloud.aiplatform.v1beta1.LlmBidiService/BidiGenerateContent`, `Verbatim` or `Smart` inline self-correction mode).
   - **Pass 2 (Batch Diarization & Parallel Smart Pass)**: `gemini-transcribe-1` via the Vertex AI Enterprise Interactions API (`https://aiplatform.us.rep.googleapis.com/v1beta1/projects/{project}/locations/us/interactions`, `store: false`, `VerbatimTranscriptionMode` with `diarization_mode: "speaker"` and `timestamp_granularities: ["word"]`). When `transcription_mode == "smart"`, a parallel standalone Interactions call with `SmartTranscriptionMode` runs concurrently because Smart mode is mutually exclusive with diarization and word timestamps. (Legacy `gemini-3.5-transcribe` `:generateContent` remains supported via `GEMINI_MODEL` override.)
   - **Pass 3 (Title & Summary)**: `gemini-helium` (`thinkingLevel: "MINIMAL"`) for concise 3–6 word titles and plain-text summaries (with `gemini-4-hydrogen` and `gemini-3.8-flash` allowlisted via `summary_model` using `thinkingLevel: "LOW"`; see [docs/model-evaluation.md](model-evaluation.md)).
3. **Backend Tier (Go `1.27.5` / Alpine `3.24` on Cloud Run)**: Authenticates every protected endpoint via Firebase Admin SDK (`VerifyIDTokenAndCheckRevoked` with `email_verified` enforcement on `Authorization: Bearer` headers strictly) + Firestore `authorized_users` allowlist and per-session `owner_uid` / `shared_with` ACLs, relays `/api/live` WebSocket frames with strict PCM schema validation and event-driven single-buffer 32 MB fallback WAV orphan recovery, orchestrates diarization/Smart/summary passes, optionally serves a read-only MCP server (`/mcp` & `/sse` via `mcpkit`) with scoped per-user SHA-256 PATs, persists WAVs in GCS and documents/segments in Firestore (`omi-pixel`, via `BulkWriter` and bounded parallel indexed queries), and serves the Lustrous Web Review SPA (`@ghchinoy/lustrous-lit@0.8.0` vendored under `/static/` with per-request CSP nonces and SHA-384 SRI).

---

## 2. The Multi-Stage Pipeline

<picture>
  <source media="(prefers-color-scheme: light)" srcset="diagrams/dataflow-light.webp">
  <img src="diagrams/dataflow.webp" alt="Omi-Pixel Data Flow">
</picture>

```text
Pass 1 (Live UX):
Omi BLE Audio -> Opus Decode -> 16kHz PCM -> Cloud Run /api/live (Bearer) -> Vertex Live WS -> Verbatim / Smart Live Stream

Pass 2 (Crash-Safe Disk + Non-Blocking Diarization):
16kHz PCM -> RecordingFileStore (.pcm -> .wav + Pending Queue) -> Background POST /audio -> GCS WAV
          -> Vertex Gemini Transcribe 1 Interactions API (Diarized Turns [+ Parallel Smart Pass if mode=smart])

Pass 3 (Metadata & Synthesis):
[Smart Transcript +] Diarized Turns -> Gemini Helium (Title & Summary; default) -> Firestore Session
```

### Pass 1: Real-Time Stream
- The mobile app buffers ~100ms (3,200 bytes) of 16-bit 16kHz mono PCM while also streaming every chunk to `<ApplicationDocumentsDirectory>/omi_recordings/<sessionId>.pcm`.
- `GeminiLiveService` connects to `wss://<host>/api/live?lang=<lang>&mode=<mode>&session=<id>` with `Authorization: Bearer <FIREBASE_ID_TOKEN>` in the HTTP WebSocket upgrade header (never in the query string).
- `LiveProxy` relays audio chunks to Vertex `BidiGenerateContent` (omitting `languageCodes` when `mode=SMART` to avoid Vertex `closeCode=1007`), forwards clean JSON `{type: "transcript", text: "...", isFinal: bool, timestamp: float}` back to Pixel, and buffers up to 32 MB of PCM as a server-side orphan fallback.

### Pass 2 & 3: Non-Blocking Diarization, Smart Transcript, Title & Summary
- On `stopRecording()`, the mobile app closes `.pcm`, streams a 44-byte RIFF header + PCM into `<sessionId>.wav`, enqueues it in `pending_uploads.json`, returns immediately to `HomeScreen` (`status: processing`), and runs the HTTP upload in the background while keeping the Android foreground notification active until complete.
- `ApiClient.uploadAudioDetailed()` retries once with `forceRefresh: true` on HTTP `401`, and local WAVs remain on disk until HTTP `200`/`202` is received.
- On the Go backend, `POST /api/sessions/{id}/audio`:
  1. Persists WAV audio to `gs://<bucket>/sessions/{id}/audio.wav`.
  2. Supports optional `?async=true` returning `202 Accepted` with tracked `WaitGroup` graceful shutdown drain (default synchronous `200 OK` keeps Cloud Run request-based CPU 100% allocated with `--min-instances=0`).
  3. Runs `gemini-transcribe-1` diarization via the Interactions API (plus parallel standalone Smart pass if `transcription_mode == "smart"`).
  4. Synthesizes title (`gemini-helium`, `thinkingLevel: "MINIMAL"`) and plain-text summary (`gemini-helium` default with `MINIMAL`, or allowlisted `gemini-4-hydrogen` / `gemini-3.8-flash` with `LOW`), prioritizing the Smart-corrected wording when available.
  5. Writes session metadata (`title`, `summary`, `smart_transcript`, `transcription_mode`, `status: "completed"`) and segments to Firestore via `BulkWriter`.

---

## 3. BLE Protocol and Audio Codecs

The mobile app uses a self-contained Omi BLE GATT transport (`app/lib/services/omi_ble_protocol.dart`) built directly on `flutter_blue_plus` (zero external path dependencies, monitoring `BluetoothDevice.connectionState` for mid-recording disconnects).

### GATT Characteristics
- **Audio Service UUID**: `19b10000-e8f2-537e-4f6c-d104768a1214`
  - **Audio Stream Characteristic (Notify)**: `19b10001-e8f2-537e-4f6c-d104768a1214`
  - **Codec Characteristic (Read)**: `19b10002-e8f2-537e-4f6c-d104768a1214`
- **Button Service UUID**: `23ba7924-0000-1000-7450-346eac492e92`
  - **Button Trigger Characteristic (Read/Notify)**: `23ba7925-0000-1000-7450-346eac492e92` — 8-byte payload (`int[2]`), bytes `0..3` little-endian `uint32`: `1` = Single Tap (start recording when unlocked), `2` = Double Tap (finish & diarize), `3` = Long Tap (firmware power-off, ignored), `5` = Release (ignored).
- **Haptic Service UUID**: `cab1ab95-2ea5-4f4d-bb56-874b72cfc984`
  - **Haptic Trigger Characteristic (Write)**: `cab1ab96-2ea5-4f4d-bb56-874b72cfc984` — 1-byte level (`1` = 20ms, `2` = 50ms, `3` = 500ms). Used to buzz 1× on Start and 2× on Finish.
- **Battery Level (Read/Notify)**: `00002a19-0000-1000-8000-00805f9b34fb`

### Native Android Lock-Screen Guard
- `app/android/app/src/main/kotlin/com/ghchinoy/omi_pixel/MainActivity.kt` exposes `MethodChannel("com.ghchinoy.omi_pixel/device_state")` → `"isDeviceLocked"` (`KeyguardManager.isKeyguardLocked`) so `SessionManager.handleHardwareButtonEvent()` blocks starting new recordings from a locked device while still permitting double-tap Finish on an active recording.

### Codec Map

| Codec ID | Name | Hardware | Frame Duration | Sample Rate |
|---|---|---|---|---|
| `0` | PCM 16-bit | Generic | Uncompressed | 16,000 Hz |
| `1` | PCM 8-bit | Generic | Uncompressed | 8,000 Hz |
| `20` (`0x14`) | Opus Standard | [Omi](https://www.omi.me/) DevKit | 10 ms (160 samples) | 16,000 Hz |
| `21` (`0x15`) | Opus FS320 | [Omi](https://www.omi.me/) CV1 | 20 ms (320 samples) | 16,000 Hz |

### Audio Packet Stripping and Decoding
Every BLE notify packet begins with a 3-byte hardware header:
```text
[Byte 0: Seq LSB] [Byte 1: Seq MSB] [Byte 2: Flags] [Bytes 3..N: Compressed Audio]
```
`stripPacketHeader(packet)` removes the first 3 bytes; `AudioDecoder.instance.decodePayload()` decodes Opus via native `libopus` (`opus_dart` + `opus_flutter`) into 16-bit little-endian mono PCM at 16,000 Hz.

---

## 4. Module and File Map

### Mobile Companion (`app/`)
```text
app/lib/
├── firebase_options.dart          # --dart-define template (keys synced from gitignored firebase_options.local.dart)
├── main.dart                      # Bootstrap, LustrousTheme Light/Dark/System, /live route & notification tap handler
├── models/
│   ├── backend_access_status.dart # Typed auth/connectivity status (ok, unauthenticated, forbidden, networkError, serverError)
│   ├── device.dart                # OmiDeviceInfo and DeviceCodec definitions
│   ├── segment.dart               # Speaker turn segment model
│   └── session.dart               # Session model (status, transcriptionMode, hasSmartTranscript, smartTranscript, segments)
├── services/
│   ├── api_client.dart            # Authenticated HTTP client (401 single-retry token refresh, typed results, upload, reprocess, delete)
│   ├── audio_decoder.dart         # Native libopus wrapper & 44-byte RIFF WAV header/encoder
│   ├── auth_service.dart          # Firebase Auth, BackendAuthMode state, runtime /api/client-config bootstrap & Google Sign-In
│   ├── backend_url_validator.dart # Strict HTTPS/WSS URL validation with kDebugMode-only loopback fallback
│   ├── ble_service.dart           # BLE scan, auto-reconnect, battery & connectionState disconnect monitor
│   ├── diagnostic_log_service.dart # Disk-backed diagnostic ring buffer & Settings log viewer/export
│   ├── gemini_live_service.dart   # Authenticated WebSocket client (auto-reconnect, 9m rotation, 20s VAD silence keepalive)
│   ├── omi_ble_protocol.dart      # Self-contained Omi GATT UUIDs, 3-byte header strip & FBP transport
│   ├── recording_file_store.dart  # Buffered async disk PCM writes, WAV finalization, crash recovery & pending upload queue
│   ├── session_manager.dart       # Recording coordinator, ForegroundService, chunked LiveTranscriptSnapshot & background upload
│   └── settings_service.dart      # SharedPreferences (URL, theme, live mode, summary model, language)
├── theme/
│   ├── lustrous_feedback.dart     # WCAG-AA showLustrousSnackBar helper (semantic containers + action textColor)
│   └── lustrous_theme.dart        # Lustrous Light/Dark ThemeData, LustrousColors (subtleText/subtleIcon), destructiveButtonStyle
└── ui/
    ├── home_screen.dart           # BLE status, setup/allowlist banners, active-recording banner, long-press mode picker, sessions
    ├── live_screen.dart           # PopScope guard, minimize flow, audio health pill, virtualized ListView.builder transcript
    ├── login_screen.dart          # Google Sign-In screen
    ├── session_detail_screen.dart # Smart/Diarized switcher, WAV seek player (with error retry), AI Summary & delete
    ├── settings_screen.dart       # Cloud Run URL, Account, summary model, Light/Auto/Dark, battery exemption & diagnostics
    ├── setup_wizard_screen.dart   # Two-step first-launch wizard (Step 1 backend URL bootstrap, Step 2 Google Sign-In)
    └── widgets/                   # Reusable semantic widgets (AccessibleAudioScrubber, SelectableOptionCard, StepProgressPill, TranscriptSegmentTile)
```

### Go Backend (`service/`)
```text
service/
├── .dockerignore / .gcloudignore  # Build & Cloud Build upload exclusions
├── Dockerfile                     # Multi-stage Alpine 3.24 container build (Go 1.27, apk upgrade in both stages)
├── auth.go                        # Firebase Admin SDK Bearer-header verification & allowlist cache
├── gemini.go                      # Gemini Transcribe 1 (Interactions API diarized + parallel SMART), Helium / Hydrogen / 3.8 Flash
├── go.mod / go.sum                # Go 1.27.5 module floor (firestore, storage, firebase, coder/websocket, oauth2, mcpkit)
├── handlers.go                    # REST routes (/sessions, /audio, /reprocess, /speakers, /sharing, /resolve-duplicate, /segments, /mcp/tokens, /health)
├── handlers_test.go               # Go unit tests (routing, auth, ACLs, CSP/SRI, upload streaming, LiveProxy, orphan recovery)
├── live.go                        # Bidirectional /api/live proxy, PCM validation & event-driven 32 MB orphan WAV recovery
├── main.go                        # HTTP server config, MCP opt-in wiring, offline no-auth isolation & graceful SIGTERM drain
├── mcp.go                         # Opt-in read-only MCP server (/mcp & /sse via mcpkit): tools, Markdown resource & auth bridge
├── mcp_test.go                    # Streamable HTTP MCP end-to-end, ACL, scope, and OriginPolicy tests
├── mcp_tokens.go                  # Per-user SHA-256 hashed MCP Personal Access Tokens (Firestore/MemoryStore + /api/mcp/tokens REST)
├── mcp_tokens_test.go             # PAT lifecycle, revocation, expiry, surface separation, search_sessions & Markdown resource tests
├── resolve_duplicate_parallel_test.go # Bounded-concurrency duplicate resolution & BulkWriter delete tests
├── storage.go                     # GCS AudioStore & bounded NoopAudioStore (UploadWAV, DownloadWAV, DeleteWAV)
├── store.go                       # Store interface, FirestoreStore (parallel indexed ListSessions, BulkWriter) & MemoryStore
├── store_list_sessions_test.go    # Fake-gRPC indexed ListSessions & FailedPrecondition fallback tests
├── version.go                     # Build-time semantic Version string
└── web/
    ├── assets/                    # Split Web SPA sources (index.html, app.css, app.js) embedded via go:embed (live-reloadable via WEB_DEV_DIR)
    ├── assets.go                  # Embedded /static/ file handler (ETag + immutable caching)
    ├── static/                    # Vendored @ghchinoy/lustrous-lit@0.8.0 ES module bundle
    ├── templates.go               # SPA HTML template loader (Lustrous 0.8.0, CSP nonces, SRI, speaker roster, sharing, dup & MCP modals)
    ├── templates_test.go          # node:vm SPA regression suite (focus preservation, live regions, search, modals)
    └── vendor-lustrous.sh         # Reproducible bundle builder for `make vendor-lustrous`
```

### Infrastructure Automation (`infra/`)
```text
infra/
├── .env.template                  # Environment configuration template
├── authorize-user.sh              # Adds/removes emails in Firestore authorized_users allowlist
├── backfill-owner.sh              # Backfills owner_uid onto legacy omi_sessions docs before rollout
├── deploy.sh                      # Cloud Build (`gcloud builds submit` -> `omi-pixel` AR) + Cloud Run deploy + Firebase Authorized Domains
├── firestore.indexes.json         # Composite indexes for (owner_uid ASC, created_at DESC) & (shared_with CONTAINS, created_at DESC)
├── postflight.sh                  # Post-deployment health, auth, Firestore, and GCS verification
├── preflight.sh                   # Pre-deployment validation checks (APIs, composite indexes READY, AR repo, allowlist)
├── setup.sh                       # GCP/Firebase APIs, SA/IAM, Firestore DB/indexes, GCS lifecycle (opt-in), AR repo & cleanup policy
├── sync-firebase-env.sh           # Syncs Web & Android keys from firebase_options.local.dart into infra/.env
├── teardown.sh                    # Dry-run-default safe cleanup of Omi-Pixel GCP resources (`make teardown`)
└── test-sync-firebase-env.sh      # Shell test suite for sync-firebase-env.sh
```

> **Pre-Rollout Migration (`infra/backfill-owner.sh`)**: `FirestoreStore.ListSessions` runs parallel bounded indexed queries on `owner_uid` and `shared_with` (plus `owner_uid == ""` for admins) instead of scanning the full `omi_sessions` collection, with a graceful `codes.FailedPrecondition` fallback to a bounded `created_at DESC` scan (logging a warning) so upgrades stay zero-downtime if indexes are still `CREATING`. Because `Where("owner_uid", "==", "")` does not match legacy documents that omit `owner_uid` (`firestore:"owner_uid,omitempty"`), run `./infra/backfill-owner.sh --owner-uid <firebase-uid> [--owner-email <email>]` before deploying to environments with unmigrated legacy sessions, and ensure both composite indexes in `infra/firestore.indexes.json` are `READY` (`make setup && make preflight`).

---

## 5. Flutter Widget Tree & Reactive State Architecture

To keep the Pixel companion featherweight and dependency-minimal, `app/` avoids heavy external state-management frameworks (such as Riverpod, BLoC, or Provider). Instead, **singleton domain services** (`SessionManager`, `BleService`, `SettingsService`, `AuthService`) broadcast state via standard Dart `StreamController.broadcast()` streams and Flutter `ValueNotifier`s, consumed directly by `StreamBuilder` and `ValueListenableBuilder` widgets.

<picture>
  <source media="(prefers-color-scheme: light)" srcset="diagrams/widget-tree-light.webp">
  <img src="diagrams/widget-tree.webp" alt="Omi-Pixel Flutter Widget Tree and Reactive State Architecture">
</picture>

### Root Bootstrap & Global Navigation (`app/lib/main.dart`)
- **`OmiPixelApp`** wraps `MaterialApp` in a `ValueListenableBuilder<ThemeMode>` subscribed to `SettingsService.instance.themeModeNotifier`, toggling between `LustrousTheme.light()` (Mineral Slate) and `LustrousTheme.dark()` (Obsidian Slate) live with zero restart.
- **`appNavigatorKey`** (`GlobalKey<NavigatorState>`) and the `/live` named route allow two out-of-tree triggers to control navigation safely without duplicating screens (guarded by `LiveScreen.isActive`):
  1. **Android Foreground Notification Tap** (`FlutterForegroundTask.addTaskDataCallback` → `'open_live_recording'`) pushes `LiveScreen` when returning from another app.
  2. **Omi Hardware Button Events** (`SessionManager.hardwareButtonActionStream` → `'started'` / `'stopped'`) push `LiveScreen` when started in foreground or pop `LiveScreen` when finished via double-tap.

### Screen Responsibilities & Reactive Bindings
- **`HomeScreen` (`app/lib/ui/home_screen.dart`)**:
  - `_buildDeviceCard()` subscribes to `BleService.deviceStream` and `reconnectingStream`, launching `_ScanBottomSheetContent` for BLE discovery.
  - `_buildRecordingCta()` subscribes to `SessionManager.recordingStateStream` (switching between `"Start Conversation"` and the red `"Recording in Progress"` resume banner with live `durationStream` timer) and `SettingsService.liveModeNotifier` (supporting long-press to open the **Live Mode Picker** bottom sheet).
  - `_buildPendingUploadsCard()` merges `pendingUploadsStream` and `diarizingSessionsStream`, surfacing one-tap **Retry Upload** only for queued WAVs that are not actively uploading.
  - The session list subscribes to `sessionsStream` (with `SMART` + `DIARIZING` / `COMPLETED` / `FAILED` badges) and listens to `diarizationCompletedStream` to display an auto-dismissing completion SnackBar (`persist: false`).
- **`LiveScreen` (`app/lib/ui/live_screen.dart`)**:
  - Wrapped in `PopScope(canPop: false)` so Android back gestures open a 3-way dialog (**Stay** / **Minimize** / **Finish & Diarize**) instead of abandoning an active session; the AppBar `⌄` button minimizes directly to `HomeScreen` while recording continues.
  - Renders `warningStream` alerts, live `durationStream` timer, `audioHealthStream` pill (throttled to 2 Hz steady-state with calm **Listening (quiet)** state for Omi CV1 VAD silence pauses and 5s stall / BLE disconnect detection), and a virtualized `ListView.builder` subscribed to immutable `LiveTranscriptSnapshot` chunks with `<80px` bottom-proximity and active-drag auto-scroll gating.
  - Tapping **Finish Recording & Diarize** runs a non-blocking stop (`<100ms`), pops back to `HomeScreen`, and leaves the WAV uploading in the background.
- **`SessionDetailScreen` (`app/lib/ui/session_detail_screen.dart`)**:
  - Subscribes to `SessionManager.sessionsStream` (preserving loaded `smartTranscript` across lightweight list updates) and runs a 4-second polling `Timer` while `status == processing`, automatically updating title, summary, turns, and audio availability when background diarization finishes.
  - Integrates `just_audio`'s `AudioPlayer` (`playerStateStream`, `durationStream`, `positionStream`) with `AccessibleAudioScrubber`, inline playback error banner + **Retry** (force-refreshing the Firebase token), and `TranscriptSegmentTile` tap-to-seek speaker turns colored by `LustrousColors.speakerColorFor(speakerId)`.
  - When `smartTranscript` is present, displays a Material 3 `SegmentedButton` toggling between **Smart Transcript** (`SelectableText`) and **Diarized (N)** turns.
- **`SetupWizardScreen`, `SettingsScreen` & `LoginScreen` (`setup_wizard_screen.dart`, `settings_screen.dart`, `login_screen.dart`)**:
  - `SetupWizardScreen` guides first-launch configuration (Step 1: validate Cloud Run URL via `BackendUrlValidator` & auto-bootstrap `GET /api/client-config`; Step 2: Google Sign-In, auto-skipped in `Local No-Auth Mode`).
  - `SettingsScreen` places **Cloud Run Backend Service** above **Google Account & Authentication**, surfaces reactive `BackendAuthMode` updates, **Summary Generation Model** dropdown (`gemini-helium` default / `gemini-4-hydrogen` / `gemini-3.8-flash`), Lustrous **Light / Auto / Dark** `SegmentedButton`, Android battery-optimization exemption, **Omi Hardware Button Control** + **Test Haptic**, and on-device **Diagnostics & Logs**.

---

## 6. Backend REST & WebSocket API Specification

### Health Check
- **Endpoint**: `GET /api/health`
- **Auth**: Public
- **Response**: `200 OK`
  ```json
  { "service": "omi-pixel", "status": "ok", "version": "0.7.0" }
  ```

### Public Client Config (Universal APK Runtime Bootstrap)
- **Endpoint**: `GET /api/client-config`
- **Auth**: Public
- **Response**: `200 OK` — returns the non-secret public Firebase client configuration (`project_id`, `api_key`, `app_id`, `messaging_sender_id`, `auth_domain`, `storage_bucket`, `auth_disabled`) already rendered in the Web SPA, allowing pre-built universal APKs to initialize Firebase dynamically from the user's Cloud Run URL.

### Live Transcription WebSocket
- **Endpoint**: `GET /api/live?lang=en&mode=verbatim|smart&session=sess_12345678`
- **Auth**: Required via HTTP upgrade header **`Authorization: Bearer <FIREBASE_ID_TOKEN>`** (query-string `access_token` is rejected so JWTs never appear in request logs).
- **Protocol**: Client sends strictly validated JSON `{"audio":"<b64>","mimeType":"audio/pcm;rate=16000"}` frames; server streams sanitized `{"type":"ready"|"transcript"|"activity"|"error",...}` events. On disconnect without a client upload, `LiveProxy` runs event-driven orphan recovery synchronously inside `HandleWebSocket` (waking immediately on reconnect, 9-minute rotation, upload, or delete) and assembles up to 32 MB of buffered PCM in-place into a single-buffer GCS WAV.

### Create Session Metadata
- **Endpoint**: `POST /api/sessions`
- **Auth**: Required (`Authorization: Bearer <ID_TOKEN>`)
- **Request Body**:
  ```json
  {
    "id": "sess_12345678",
    "device_id": "omi_cv1",
    "title": "Team Sync",
    "language": "en",
    "transcription_mode": "smart",
    "started_at": "2026-11-23T10:00:00Z"
  }
  ```
- **Response**: `201 Created` with the initialized `Session` object.

### Upload Session Audio and Run Diarization
- **Endpoint**: `POST /api/sessions/{id}/audio?summary=true|false&summary_model=gemini-helium|gemini-4-hydrogen|gemini-3.8-flash&mode=verbatim|smart[&async=true]`
- **Auth**: Required (`Authorization: Bearer <ID_TOKEN>`)
- **Headers**: `Content-Type: multipart/form-data` (field `audio`) or `Content-Type: audio/wav` (50 MB max body).
- **Response**:
  - Default: `200 OK` with completed `SessionDetail` (`Session` metadata including optional `smart_transcript` + `segments` array).
  - With `async=true`: `202 Accepted` with `status: "processing"` immediately after GCS persistence while diarization completes in a tracked background goroutine.

### Reprocess Stored Audio
- **Endpoint**: `POST /api/sessions/{id}/reprocess?summary=true|false&summary_model=...&mode=...[&async=true]`
- **Auth**: Required (`Authorization: Bearer <ID_TOKEN>`)
- **Behavior**: Downloads existing `sessions/{id}/audio.wav` from `AudioStore` and re-runs diarization/Smart/summary without re-uploading from the phone.

### Download Session Audio
- **Endpoint**: `GET /api/sessions/{id}/audio`
- **Auth**: Required (`Authorization: Bearer <ID_TOKEN>`)
- **Response**: `200 OK` streaming `audio/wav` with `Accept-Ranges: bytes` and `Content-Length`.

### List / Get / Delete Sessions
- **`GET /api/sessions`**: `200 OK` — JSON array of the 50 most recent sessions readable by the caller (`owner_uid` or `shared_with` via bounded parallel indexed Firestore queries), omitting full `smart_transcript` text in favor of computed `has_smart_transcript`.
- **`GET /api/sessions/{id}`**: `200 OK` — full `SessionDetail` JSON (`Session` + resolved `segments`). Missing or unauthorized sessions return uniform `404 "session not found"` (shared read-only viewers receive `403 "forbidden"` on write endpoints); internal errors are sanitized and logged server-side.
- **`DELETE /api/sessions/{id}`**: `200 OK` — cancels any pending orphan recovery, deletes Firestore `segments` subcollection (`BulkWriter`, verified before deleting the parent doc), and removes the GCS WAV.

### Speaker Labeling, Read-Only Sharing & Duplicate Resolution
- **`PATCH /api/sessions/{id}/speakers`**: Updates `speaker_labels` (`map[string]string`) and optional `user_speaker_id` (`*int`) on the session document (reversibly resolved on read without rewriting segment docs).
- **`PATCH /api/sessions/{id}/sharing`**: Updates `shared_with` read-only collaborator emails/UIDs (owner/admin only).
- **`POST /api/sessions/resolve-duplicate`**: Accepts `{"keep_ids":[...],"delete_ids":[...]}` and executes bounded-concurrency ownership verification, deletes (`DeleteSession` strictly before `DeleteWAV`), and `duplicate_dismissed_ids` updates.

### Direct Segments / Status Update (Fallback & 0-Audio Finalization)
- **Endpoint**: `POST /api/sessions/{id}/segments` (capped at `10,000` segments; returns `413` above limit)
- **Auth**: Required (`Authorization: Bearer <ID_TOKEN>`)
- **Request Body**:
  ```json
  {
    "title": "Offline Conversation",
    "summary": "Imported transcript",
    "status": "completed",
    "segments": [
      { "speaker": "Speaker 1", "speaker_id": 0, "text": "Hello world", "start": 0.0, "end": 2.5 }
    ]
  }
  ```
  *(Pass `"status": "failed"` with empty `segments` to transition 0-audio captures cleanly out of `recording`.)*

### Read-Only MCP Server, OAuth 2.1 AS & SEP-2640 Skill (`MCP_ENABLED=true`)
- **Endpoints**: `POST /mcp` (Streamable HTTP, stateless for Cloud Run `--min-instances=0`) and `/sse` (legacy SSE), mounted via `github.com/ghchinoy/mcpkit@v0.5.0` when `MCP_ENABLED=true` (off by default).
- **OAuth 2.1 Authorization Server (`service/mcp_oauth.go`, `service/web/assets/oauth-consent.{html,js}`)**:
  - Discovery: `GET /.well-known/oauth-protected-resource` (plus `/mcp` and `/sse` aliases via `authutil.ProtectedResourceMetadataHandler`) and `GET /.well-known/oauth-authorization-server` (`authutil.AuthServerMetadataHandler`, advertising PKCE `S256`, RFC 9207 `iss`, CIMD, and bounded public-client RFC 7591 DCR at `/oauth/register`).
  - Client resolution: SSRF-safe `authutil.CIMDCache` for HTTPS URL `client_id`s, bounded 90-day RFC 7591 public-client registration (`POST /oauth/register` validated via `authutil.ValidatePublicClientRegistration` and stored in `mcp_oauth_clients/{client_id}`, IP rate-limited), plus optional static allowlist via `MCP_OAUTH_CLIENTS_JSON`.
  - Consent & Exchange: `GET/POST /oauth/authorize` (strict-CSP Firebase Google Sign-In consent enforcing `email_verified=true` + Firestore allowlist + `http.NewCrossOriginProtection()`) and `POST /oauth/token` (`authorization_code` + rotating `refresh_token`), redeeming codes and refresh tokens atomically inside Firestore transactions (`mcp_oauth_codes/{hash}`, `mcp_oauth_tokens/{hash}`).
- **Auth & Security Boundaries**:
  - Uses `authutil.RequireBearerTokenDynamic` accepting OAuth 2.1 access tokens (`omi_oat_...`, RFC 8707 audience-bound), Personal Access Tokens (`omi_pat_...`), or Firebase ID tokens via `Authorization: Bearer <token>`, always re-verified against the Firestore `authorized_users` allowlist and per-session `canReadSession` ACLs.
  - Transient Firestore outages return `HTTP 503 Service Unavailable` + `Retry-After` (omitting `WWW-Authenticate`) via `authutil.ErrTemporarilyUnavailable` so OAuth clients never discard valid credentials.
  - Protected by `mcpkit/netsec.OriginPolicy` (exact `ALLOWED_ORIGINS` allowlist; loopback allowed only when `AUTH_DISABLED=true`), `IPRateLimiter` (`TRUSTED_PROXY_HOPS=1` for Cloud Run behind Google Front End), 4 MiB body caps, and redacted structured telemetry.
  - **PAT Lifecycle REST API** (strictly Firebase-authenticated via Web UI **MCP Access** dialog; never callable with a PAT or OAuth token):
    - `GET /api/mcp/tokens` — list caller's active tokens (prefix & metadata only).
    - `POST /api/mcp/tokens` — mint a bounded-TTL `omi:read` PAT (`omi_pat_...`), returning the plaintext secret once and persisting only `SHA-256(token)` in Firestore `mcp_tokens/{hash}` (max 20 active tokens per user).
    - `DELETE /api/mcp/tokens/{id}` — immediately revoke a token owned by the caller.
- **Read-Only MCP Surface (`omi:read`)**:
  - Tools: `get_whoami`, `list_sessions` (compact projection + `status` / `include_shared` / `after` / `before` filters + deterministic `(created_at DESC, id DESC)` keyset `cursor`/`next_cursor` pagination), `search_sessions` (bounded server-side search across titles, summaries, speaker labels, and diarized/Smart transcripts returning `segment_index` jump offsets), `get_session` (compact `lines` default with consecutive same-speaker turn merging, `markdown`, or raw `segments` JSON bounded by `segment_limit` and `max_chars`), and `get_sessions` (batch up to 10 IDs with shared `max_total_chars` serialized budget and ACL-isolated per-item results). All tools emit concise 1-line `content` summaries alongside typed `structuredContent` to eliminate dual-emit overhead.
  - Resource Template: `omi://sessions/{id}/markdown` (`text/markdown`) — full formatted Markdown export with indistinguishable not-found responses on unauthorized IDs.
  - Embedded SEP-2640 Skill (`service/mcp_skills.go`, `service/skills/omi-pixel/SKILL.md`): registered via `mcpkit/skills`, exposing `skills/list`, `skills/get`, `resources/directory/read`, and `skill://omi-pixel/SKILL.md` with SHA-256 digests.
  - Destructive session mutations (`DELETE`) and sharing changes are intentionally excluded from MCP to mitigate indirect prompt injection from spoken transcripts.

---

## 7. Build and Verification Suite

```bash
# Run full Go + Flutter unit/widget tests
make test

# Run Go vet + Flutter analyze
make analyze

# Race detector & Go linter
cd service && go test -race ./... && golangci-lint run ./...

# Security vulnerability check (Go)
cd service && go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

### GitHub Actions CI & Release APK (`.github/workflows/ci-and-release-apk.yml`)
- Runs on every push/PR to `main`, manual `workflow_dispatch`, and `v*` tag push:
  - **`go-service`** (`contents: read`): `go vet`, `govulncheck`, `go test -race`, and `go build`.
  - **`flutter-android`** (`contents: read`): `flutter pub get`, `flutter analyze`, `flutter test`, and standalone `flutter build apk --release` (uploading `omi-pixel-<ref>.apk` + `.sha256` as workflow artifacts). On `v*` tags, the job fails fast if `ANDROID_KEYSTORE_B64` or `ANDROID_KEY_PROPERTIES` is missing, passes `-PrequireReleaseSigning=true` to Gradle, and verifies via `apksigner` / `keytool` that the APK is not signed with the Android debug certificate.
  - **`publish-release`** (`contents: write`, `v*` tags only, runs only after both `go-service` and `flutter-android` pass): downloads the APK and `.sha256` workflow artifacts, automatically creates the GitHub Release with `gh release create --generate-notes` when missing, or updates an existing release with `--clobber`.
- **Repository Secrets (for tagged releases and custom fork builds)**:
  - `ANDROID_KEYSTORE_B64` & `ANDROID_KEY_PROPERTIES`: **Required** for `v*` tag releases (persistent PKCS12 release keystore signing; `storeFile=release.keystore` resolves to `app/android/release.keystore` via `rootProject.file(...)`). Official `ghchinoy/omi-pixel` releases are signed with certificate SHA-256 `CD:8D:13:2B:C2:2A:8E:80:07:DE:FF:CB:7C:B7:FC:60:86:84:EB:09:D1:C3:DC:53:D7:67:2C:3F:ED:4E:CC:88` (verified in CI logs via `apksigner verify --print-certs`). Optional on PR, `main`, and `workflow_dispatch` runs — unsigned forks can trigger `workflow_dispatch` to download a debug-signed APK from the workflow run's **Artifacts** without configuring keystore secrets.
  - `GOOGLE_SERVICES_JSON_B64` or `FIREBASE_PROJECT_ID` / `FIREBASE_ANDROID_API_KEY` / `FIREBASE_ANDROID_APP_ID` / `FIREBASE_MESSAGING_SENDER_ID`: Optional baked Firebase config (omitting them builds a universal APK that bootstraps via `GET /api/client-config`).

---

## 8. Extension Points

1. **Custom Vocabulary & Speaker Merging**: Persist per-user custom vocabulary terms and reversible speaker-ID merge aliases in Firestore so frequent names/acronyms improve both batch diarization and live transcription, and over-split speakers can be merged cleanly in the Web Review SPA.
2. **Cloud Tasks Worker Queue**: If deploying with strict request-based CPU throttling and wanting server-side `202 Accepted` diarization detached from mobile HTTP timeouts, wire `handleUploadAudio?async=true` to enqueue an OIDC-authenticated Cloud Tasks HTTP job targeting `POST /api/sessions/{id}/reprocess`.
3. **Server-Side Full-Text Search & Export**: Add server-side search across `smart_transcript` and diarized segments (since `GET /api/sessions` intentionally omits `smart_transcript` for compact list payloads) plus Markdown/Obsidian export from the Web Review SPA.

---

## 9. Upstream Stewardship (`BasedHardware/omi`)

Omi-Pixel is an independent companion app and self-hosted Cloud Run stack built for [Omi](https://github.com/BasedHardware/omi) hardware (DevKit 2 & CV1). We intentionally separate **inbound operational tracking** from **outbound community stewardship**:

### Inbound Readiness (Continuous Improvement of Omi-Pixel)
- Upstream firmware releases, `KEY_VALUE_START` OTA step-up/bootloader gates, BLE GATT characteristic changes, and Opus audio protocol updates are tracked operationally under beads epic `omi-pixel-dkd` and mapped directly to Omi-Pixel's hardware touchpoints (`app/lib/services/omi_ble_protocol.dart`, `app/lib/services/audio_decoder.dart`, and `tools/omi-firmware.py`).

### Outbound Contribution Values (Giving Back Without Noise)
When our pragmatic day-to-day usage of Omi hardware uncovers something potentially useful upstream, we follow four guiding principles:

1. **Contribute at the shared boundary.** Focus upstream engagement on **hardware, Zephyr firmware, and BLE GATT protocol** findings where Omi-Pixel and the official Omi app run on the exact same silicon. Avoid projecting Omi-Pixel-specific app architecture or apples-to-oranges benchmarks onto upstream mobile issues unless clearly framed as independent methodology.
2. **Respect maintainer bandwidth and existing work.** Before commenting or proposing code, inspect open PRs and the GitHub issue timeline (not only `gh issue view`, which omits linked PR cross-references) so we never duplicate work already in review.
3. **Prefer evidence, hardware QA, and discussion over unsolicited PRs.** Lead with crisp real-hardware reproductions, physical CV1/Pixel test offers on active PRs, or issue-first discussions — and only open a PR when maintainer appetite and scope are clear.
4. **Keep a high signal-to-noise bar.** Only post when a finding is empirically verified on physical hardware and genuinely actionable for upstream right now. Quietly keeping an internal note is always better than adding noise to maintainer queues.
