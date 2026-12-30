# User Guide: Omi-Pixel on Google Pixel

This guide walks you through configuring, running, and deploying the Omi-Pixel companion app and Google Cloud Run backend for **[Omi](https://www.omi.me/)** wearable hardware (DevKit and CV1).

---

## 1. System Overview

Omi-Pixel connects your [Omi](https://www.omi.me/) wearable directly to your Google Pixel phone, streaming low-latency linear PCM audio to Google Cloud for real-time live transcription, non-blocking multi-speaker diarization, Smart self-corrected transcripts, and cloud persistence:

- **Live Streaming Pass**: `gemini-transcribe-live-1` (Vertex AI Enterprise Live WebSocket proxy on `us.rep` `v1beta1` over `Authorization: Bearer`) for instantaneous visual transcription in **Verbatim** or **Smart** (inline verbal self-corrections & disfluency cleanup) mode.
- **Batch Diarization & Smart Pass**: `gemini-transcribe-1` (Vertex AI Enterprise Interactions API on `us.rep` `v1beta1`) runs speaker separation (`Speaker 1`, `Speaker 2`, …) with word timestamps, plus a parallel standalone Smart-mode pass when recorded in Smart mode so you get both tap-to-seek speaker turns and clean self-corrected prose.
- **Metadata & Synthesis**: `gemini-helium` (`thinkingLevel: "MINIMAL"`) for concise titles and plain-text AI summaries (with `gemini-4-hydrogen` and `gemini-3.8-flash` selectable in Settings; see [docs/model-evaluation.md](model-evaluation.md)).
- **Resilient Local Persistence**: Decoded PCM chunks stream directly to on-device storage (`omi_recordings/`) under an Android `ForegroundService` (`connectedDevice`) with a durable retryable upload queue so recordings survive app switching, lock screens, and network drops.
- **Cloud Storage & Database**: Raw 16kHz WAV files persist in Google Cloud Storage (`gs://${GOOGLE_CLOUD_PROJECT}-omi-pixel-audio`) and structured transcripts live in Google Cloud Firestore (`omi-pixel`) behind your `authorized_users` allowlist.
- **Lustrous UI (Mobile & Web)**: Both the Flutter companion app and the Cloud Run Web Review SPA (`@ghchinoy/lustrous-lit`) support **Light (Mineral Slate)**, **Auto (System)**, and **Dark (Obsidian Slate)** themes.

---

## 2. Prerequisites & Cloud Setup

1. **Google Cloud SDK & Tooling**:
   - **Self-Hosting Backend + Pre-Built APK (Recommended)**: Only `gcloud` and standard shell tools (`curl`) are required — no local Go, Flutter, Dart, or `flutterfire` installation is needed because Cloud Run builds remotely via Cloud Build.
   - **Local Development / Building Mobile App from Source (Optional)**: Install Go `1.27.5+`, Flutter `3.50+` / Dart `3.14+`, and `adb` (for USB/wireless Pixel sideloading).
   ```bash
   gcloud auth login
   gcloud auth application-default login
   gcloud config set project your-gcp-project-id
   ```
2. **Firebase Configuration**:
   - `make setup` automatically enables `firebase.googleapis.com`, attaches Firebase to your GCP project, locates or creates a Firebase Web App, and writes `FIREBASE_API_KEY`, `FIREBASE_APP_ID`, and `FIREBASE_MESSAGING_SENDER_ID` into `infra/.env`.
   - Enable the **Google** sign-in provider once in Firebase Console (Build > Authentication > Sign-in method).
   - `make release` automatically adds your deployed Cloud Run hostname (`*.a.run.app`) to **Firebase Console > Authentication > Settings > Authorized domains** (or prints a clear fallback warning with the exact Console link if your IAM role restricts patching).
   - *(Optional — Local Flutter APK Builds Only)*: Run `make configure-firebase` to generate `app/lib/firebase_options.local.dart` and `app/android/app/google-services.json` for both `android` and `web` platforms.
3. **Hardware**: An [Omi](https://www.omi.me/) DevKit or CV1 wearable powered on and charged, and a Google Pixel phone with Developer Options / USB Debugging enabled.

---

## 3. Quick Start (Top-Level Makefile)

All common operations are automated via the root `Makefile`:

```bash
# 1. Provision GCP APIs, Service Account, Firestore DB, and GCS bucket
make setup

# 2. Authorize your Google account email in Firestore
make authorize EMAIL=you@gmail.com ADMIN=true

# 3. Start Go backend locally (with Firebase Auth active)
make run-local

# 4. In a separate terminal, forward port 8080 to your connected Pixel
make adb-reverse

# 5. Launch the Flutter companion app on your phone
make run-app
```

### Makefile Target Reference

Run `make help` at any time for a summary. All targets automatically load variables from `infra/.env` when present (and any variable can be overridden on the command line, e.g. `PORT=9090 make run-local`).

#### Local Development
| Target | Parameters / Env Vars | Description |
|---|---|---|
| `make help` | — | Prints grouped CLI help for all targets |
| `make run-local` | `PORT=8080`, `GOOGLE_CLOUD_PROJECT`, `FIRESTORE_DATABASE`, `GCS_BUCKET`, `FIREBASE_*` | Starts Go backend locally with Firebase Auth + Vertex AI ADC active |
| `make run-local-noauth` | `PORT=8080` | Starts Go backend locally in isolated offline mode (`AUTH_DISABLED=true`, in-memory stores; ignores `infra/.env` cloud vars) |
| `make adb-reverse` | `PORT=8080` | Forwards `tcp:<PORT>` from a USB-connected Pixel to your local dev server |
| `make run-app` | `FIREBASE_ANDROID_*` (from `infra/.env`) | Launches the Flutter companion app in debug mode on a connected Android device |
| `make configure-firebase` | `GOOGLE_CLOUD_PROJECT` | *(Optional, local mobile builds only)* Runs `flutterfire configure --platforms=android,web --out=lib/firebase_options.local.dart` inside `app/` and auto-syncs keys to `infra/.env` |
| `make sync-firebase-env` | — | Extracts Web & Android keys from `app/lib/firebase_options.local.dart` into `infra/.env` |

#### User Authorization
| Target | Parameters / Env Vars | Description |
|---|---|---|
| `make authorize` | `EMAIL=user@domain.com` `[ADMIN=true]` | Adds an email to Firestore `authorized_users` allowlist (example: `make authorize EMAIL=you@gmail.com ADMIN=true`) |
| `make deauthorize` | `EMAIL=user@domain.com` | Removes an email from Firestore `authorized_users` allowlist |

#### Cloud Infrastructure & Deployment
| Target | Parameters / Env Vars | Description |
|---|---|---|
| `make setup` | `infra/.env` (`GOOGLE_CLOUD_PROJECT`, `GCP_REGION`, `FIRESTORE_DATABASE`, `GCS_BUCKET`, `AUDIO_RETENTION_DAYS=0`, `IMAGE_KEEP_COUNT=3`) | Enables GCP & Firebase APIs, provisions Firebase Web App keys into `infra/.env`, creates `sa-omi-pixel` SA + IAM bindings, Firestore DB & composite indexes (`owner_uid + created_at`, `shared_with + created_at`), GCS bucket (with opt-in WAV lifecycle rule when `AUDIO_RETENTION_DAYS>0`), Artifact Registry `omi-pixel` repo with image cleanup policy, and seeds active user |
| `make preflight` | `infra/.env` | Read-only pre-deploy check: `gcloud`, GCP project, APIs (`firebase`, `cloudbuild`, `aiplatform`, etc.), Firestore & composite index readiness (`READY`), GCS, Artifact Registry (`omi-pixel`), Firebase Web keys, allowlist, SA (local `go` is optional) |
| `make deploy` | `infra/.env` (`SUMMARY_MODEL`, `FIREBASE_*`, `IMAGE_TAG`, etc.) | Builds `service/Dockerfile` via Cloud Build into the `omi-pixel` Artifact Registry repository, deploys that `--image` to Cloud Run (`--min-instances=0`), and registers the Cloud Run hostname in Firebase Authorized Domains |
| `make postflight` | `infra/.env` (or `./infra/postflight.sh --url https://...`) | Verifies live `/api/health`, `/`, `401` auth enforcement, Firestore, and GCS bindings |
| `make release` | `infra/.env` | Runs the full deployment pipeline in sequence: `preflight` → `deploy` → `postflight` |
| `make teardown` | `EXECUTE=true`, `DELETE_DATA=true`, `CONFIRM_PROJECT=<id>`, `TEARDOWN_ARGS` | Read-only dry-run preview of Omi-Pixel GCP resources by default. With `EXECUTE=true`, confirms `GOOGLE_CLOUD_PROJECT` and deletes Cloud Run, `omi-pixel` Artifact Registry repo, legacy `cloud-run-source-deploy` images, IAM bindings, and `sa-omi-pixel`. Preserves Firestore and GCS unless `DELETE_DATA=true` is passed; leaves shared GCP APIs enabled |

#### Quality, Build & Device Installation
| Target | Parameters / Env Vars | Description |
|---|---|---|
| `make test` | — | Runs Go backend unit tests (`go test -v ./...`) and Flutter unit/widget tests (`flutter test`) |
| `make analyze` | — | Runs Go static analysis (`go vet ./...`) and Flutter analyzer (`flutter analyze`) |
| `make doctor-app` | — | Verifies Flutter, ADB, connected Pixel devices, Firebase Android config, and signing readiness |
| `make check-omi-firmware` | `[FROM=3.0.18]`, `[MODEL=cv1\|dk2]`, `[JSON=1]` | Scans nearby Omi wearable over Mac BLE (`uv run tools/omi-firmware.py`), reads DIS `0x180A` firmware/model, and checks upstream `BasedHardware/omi` releases + step-up chains |
| `make fetch-omi-firmware` | `[FROM=3.0.18]`, `[MODEL=cv1\|dk2]`, `[NO_PUSH=1]` | Downloads required Omi OTA ZIP(s) into `.cache/omi-firmware/` and runs `adb push` to `/sdcard/Download/` on a connected Pixel for Nordic **nRF Connect Device Manager** flashing |
| `make build-apk` | `FIREBASE_ANDROID_*` (optional) | Builds standalone release Android APK (`app/build/app/outputs/flutter-apk/app-release.apk`) |
| `make install-apk` | `FIREBASE_ANDROID_*` (optional) | Runs `build-apk` and installs the release APK onto a connected Pixel via `adb install -r` |
| `make icons` | — | Regenerates Android/iOS/Web/macOS app launcher icons from `app/assets/icon/icon.png` |
| `make vendor-lustrous` | `LUSTROUS_VERSION=0.8.0` | Rebuilds the vendored `@ghchinoy/lustrous-lit` ES module bundle under `service/web/static/` via `service/web/vendor-lustrous.sh` |
| `make clean` | — | Runs `flutter clean` (clearing Gradle/Kotlin caches) and removes local Go binaries |

---

## 4. Deploying to Google Cloud Run (Zero-Flutter Path → Live Web SPA)

No local Flutter, Dart, or Go installation is required — only `gcloud` and `curl`.

1. **Create `infra/.env` (only 1 required edit)**:
   ```bash
   cp infra/.env.template infra/.env
   # Set GOOGLE_CLOUD_PROJECT=your-gcp-project-id
   # (GCS_BUCKET auto-derives as <GOOGLE_CLOUD_PROJECT>-omi-pixel-audio when left blank)
   # Optional retention controls:
   #   AUDIO_RETENTION_DAYS=0   (opt-in: set e.g. 90 to auto-delete sessions/*.wav after N days; 0 leaves existing bucket lifecycle untouched)
   #   IMAGE_KEEP_COUNT=3       (keep latest 3 container images in Artifact Registry)
   ```

2. **Provision Cloud & Firebase Resources and Allowlist Your Account**:
   ```bash
   make setup
   ```
   Enables required APIs (`run`, `firestore`, `storage`, `aiplatform`, `identitytoolkit`, `firebase`, `artifactregistry`, `cloudbuild`), creates the dedicated least-privilege service account `sa-omi-pixel`, provisions the Firestore `omi-pixel` database and GCS audio bucket (applying a lifecycle rule on `sessions/*.wav` when `AUDIO_RETENTION_DAYS > 0`), creates the `omi-pixel` Artifact Registry repository with an automatic cleanup policy keeping the latest `IMAGE_KEEP_COUNT` images, attaches Firebase to your project, locates or creates a Firebase Web App and writes `FIREBASE_API_KEY`, `FIREBASE_APP_ID`, and `FIREBASE_MESSAGING_SENDER_ID` into `infra/.env`, and authorizes your active `gcloud` email.

3. **Enable Google Sign-In (One-Time)**:
   - Enable the **Google** sign-in provider in Firebase Console: `https://console.firebase.google.com/project/<your-project-id>/authentication/providers`
   - *(Optional — Local Mobile Builds Only)*: If you plan to build the Android APK locally with Flutter instead of using the pre-built APK below, run `make configure-firebase` to also generate `app/lib/firebase_options.local.dart` and `app/android/app/google-services.json`.

4. **Run Preflight, Deploy, Authorize Domain & Verify**:
   ```bash
   make release
   ```
   `preflight` validates `gcloud`, APIs, Firestore, GCS, the `omi-pixel` Artifact Registry repository, allowlist, and Firebase Web keys before deploying (without requiring local `go` or `flutter`); `deploy` builds `service/Dockerfile` via Cloud Build into `${GCP_REGION}-docker.pkg.dev/${GOOGLE_CLOUD_PROJECT}/omi-pixel/${SERVICE_NAME}`, deploys that image to Cloud Run with `--min-instances=0`, forwards all model and Firebase Web settings, prints your live Cloud Run URL (`https://omi-pixel-service-xyz.a.run.app`), and automatically adds the Cloud Run hostname to Firebase Authorized Domains (printing a clear manual fallback link if IAM permissions disallow patching); `postflight` verifies `/api/health`, `/`, and `401` auth enforcement.

### Storage Retention & Idle Cost Expectations

- **Idle Compute (`$0.00/mo`)**: Cloud Run deploys with `--min-instances=0`, so you pay nothing for compute when no recordings or review requests are active.
- **Container Image Pruning (`IMAGE_KEEP_COUNT`, default `3`)**: `make deploy` pushes images to the dedicated `omi-pixel` Artifact Registry repository (instead of accumulating unpruned images in `cloud-run-source-deploy`). `make setup` attaches a cleanup policy that keeps only the latest `IMAGE_KEEP_COUNT` versions and deletes older versions automatically.
- **WAV Audio Retention (`AUDIO_RETENTION_DAYS`, default `0` — opt-in)**: Raw 16kHz 16-bit mono WAV files consume `~1.9 MB/min` in Cloud Storage (`sessions/{sessionID}/audio.wav`). By default (`AUDIO_RETENTION_DAYS=0`), `make setup` leaves existing bucket lifecycle rules untouched so personal recordings are never silently expired. To opt into automatic expiration, set a positive value (for example `AUDIO_RETENTION_DAYS=90`) in `infra/.env` and re-run `make setup`. To later clear existing bucket lifecycle rules, set `AUDIO_RETENTION_DAYS=0` and run `./infra/setup.sh --clear-audio-lifecycle`.
  - **Important**: Expiring WAV files in Cloud Storage removes audio playback for expired sessions, while **all Firestore transcripts, speaker turns, titles, and summaries remain intact and readable**.
- **Personal Free-Tier Fit**: With `--min-instances=0`, bounded container image count, and optional WAV retention, idle Firestore + Cloud Storage + Artifact Registry usage for personal self-hosting typically stays within Google Cloud Free Tier limits (active Vertex AI transcription/summarization calls are billed per usage).

### Teardown & Cleanup (`make teardown`)

When you are finished evaluating Omi-Pixel or want to remove it from your GCP project, use `make teardown` (backed by `infra/teardown.sh`, using only `bash` and `gcloud`):

```bash
# 1. Dry-run preview (default, read-only — lists every Omi-Pixel resource found without deleting anything)
make teardown

# 2. Delete compute, Artifact Registry images, IAM bindings, and sa-omi-pixel
#    Prompts you to type GOOGLE_CLOUD_PROJECT to confirm; preserves Firestore DB and GCS audio bucket
make teardown EXECUTE=true

# 3. Delete everything including the named Firestore database and GCS audio bucket
make teardown EXECUTE=true DELETE_DATA=true

# Non-interactive confirmation (CI or automation)
./infra/teardown.sh --execute --confirm-project your-gcp-project-id [--delete-data]
```

**Safety Guardrails**:
- **Dry-run by default**: Running `make teardown` with no flags never modifies your project.
- **Data preserved by default**: Firestore (`omi-pixel`) and Cloud Storage (`gs://${GCS_BUCKET}`) are kept intact unless you explicitly pass `DELETE_DATA=true` / `--delete-data`.
- **`(default)` Firestore protection**: Even if you override `FIRESTORE_DATABASE=(default)` and pass `--delete-data`, `infra/teardown.sh` refuses to delete the `(default)` Firestore database automatically.
- **Shared APIs left enabled**: Enabled GCP APIs (`run`, `artifactregistry`, `firestore`, `storage`, `identitytoolkit`, `firebase`, `aiplatform`, `cloudbuild`) are left enabled so teardown never breaks other workloads in the same GCP project.
- **Idempotent**: Re-running `make teardown` after a partial cleanup safely skips resources that are already absent.

---

## 5. Installing on Google Pixel

### Mobile Build Prerequisites (Fresh Standalone Clone)
`omi-pixel` is **100% standalone** — no sibling Omi repository is required.
- **Flutter `3.50+` / Dart `3.14+`**, **JDK 21**, and **Android SDK (`compileSdk 37`)**
- Optional: Run **`make doctor-app`** to verify your Flutter toolchain, connected Pixel ADB device, and Firebase config before building.
- **Firebase vs. Offline Mode**: `app/android/app/build.gradle.kts` conditionally applies the Google Services plugin only when `app/android/app/google-services.json` exists, so fresh clones can build and test offline (`make run-local-noauth`) immediately, then run `make configure-firebase` when ready for Google Sign-In.
- **Custom Release Signing / Bundle ID (Optional)**: Add `app/android/key.properties` to sign release APKs with your own keystore (otherwise debug signing is used automatically for personal sideloading), or pass `-PapplicationId=com.yourorg.omi_pixel` if using a custom Firebase package name.

### Option A: Pre-Built Universal APK (Zero Local Flutter Install)
1. Download `omi-pixel-vX.Y.Z.apk` from [GitHub Releases](https://github.com/ghchinoy/omi-pixel/releases), or build your own on a fork via the **CI & Release APK** GitHub Actions workflow:
   - **Tagged Releases (`v*`)**: Pushing a `v*` tag automatically creates (or updates) a GitHub Release with `omi-pixel-<tag>.apk` and `.sha256` after both backend and Flutter checks pass. Tagged releases require `ANDROID_KEYSTORE_B64` and `ANDROID_KEY_PROPERTIES` repository secrets so release APKs are never debug-signed.
   - **Unsigned Forks (`workflow_dispatch`)**: If you have not configured keystore secrets on your fork, trigger **CI & Release APK** manually via **Run workflow** (`workflow_dispatch`) and download the debug-signed APK from the run's **Artifacts** section.
2. Sideload onto your Pixel (`adb install -r omi-pixel-vX.Y.Z.apk` or open the `.apk` directly on-device).
   - **Official Release Signing Fingerprint** (used on all GitHub Releases from `v0.4.5+` for seamless in-place upgrades):
     - `SHA-256`: `CD:8D:13:2B:C2:2A:8E:80:07:DE:FF:CB:7C:B7:FC:60:86:84:EB:09:D1:C3:DC:53:D7:67:2C:3F:ED:4E:CC:88`
     - `SHA-1`: `0B:BA:7B:83:FC:E4:DC:E8:5E:DE:70:ED:8F:B9:A2:D0:71:C1:8B:FA`
   - *(Note: If upgrading from an earlier debug-signed APK such as `v0.4.4`, a `workflow_dispatch` unsigned fork artifact, or a local `make install-apk` build, uninstall the previous build once before installing a release-signed APK; subsequent GitHub Release APKs will upgrade in-place via `adb install -r`.)*
3. On first launch, follow the two-step **Setup Wizard** (or open **Settings** ⚙️ later): paste your deployed Cloud Run `https://` Service URL in Step 1 to verify `/api/health` and auto-bootstrap your project's public Firebase configuration from `GET /api/client-config`, then sign in with Google in Step 2 via Chrome Custom Tabs (zero Android SHA-1 setup required; Step 2 is automatically skipped when connecting to a `Local No-Auth Mode` server).

### Option B: Build & Sideload Locally (`make install-apk`)
To install the standalone release build onto your Pixel over USB:
```bash
make install-apk
```
*(After Flutter/Firebase plugin upgrades, run `make clean && make install-apk` to avoid stale Gradle Kotlin incremental caches.)*

### Option C: USB Tether (Live Debug Run)
1. Connect your Pixel via USB with USB Debugging enabled.
2. Run `make run-app`.

### Option D: Wireless ADB (Untethered)
1. On your Pixel: **Settings** > **Developer options** > **Wireless debugging** > **Pair device with pairing code**.
2. On your computer:
   ```bash
   adb pair <ip>:<pairing-port>
   adb connect <ip>:<port>
   make install-apk
   ```

---

## 6. App Usage & Workflow

1. **First Launch & Settings**:
   - On first launch, the **Setup Wizard** guides you through **Step 1 (Cloud Run Backend Service)** and **Step 2 (Google Sign-In)**, or lets you tap **Skip for offline BLE use** (which keeps a dismissible setup banner on `HomeScreen`).
   - In **Settings** ⚙️, **Cloud Run Backend Service** sits above **Google Account & Authentication**: enter your deployed Cloud Run `https://` URL first and tap **Save** / **Test Connection** to bootstrap Firebase (displays both App and Backend versions at the bottom of Settings). Release APKs enforce `https://` / `wss://`; cleartext `http://localhost:8080` via `make adb-reverse` is supported in debug builds (`make run-app`).
   - Configure **Summary Generation Model** (`Gemini Helium (Default)`, `Gemini 4 Hydrogen`, or `Gemini 3.8 Flash`), **Appearance** (`Light` / `Auto` / `Dark`), **Live Transcription Mode** (`Verbatim` or `Smart`), and **Spoken Language**.
   - Under **Background Recording Reliability**, if battery optimization is restricted, tap **Allow** to grant unrestricted background execution on Pixel.
   - Under **Omi Hardware Button Control**, keep **Start & Finish via Omi Button** enabled (default on) for hands-free control and tap **Test Haptic** when connected to feel the wearable buzz.
2. **Connect Wearable**:
   - Tap **Scan for Omi Device** and connect your Omi DevKit or CV1. Once paired, Omi-Pixel remembers the device and automatically reconnects on future launches.
3. **Start & Control Recording (Screen or Hardware Button)**:
   - **Quick-Switch Live Mode**: **Long-press** **Start Conversation** on `HomeScreen` to toggle directly between **Verbatim** and **Smart (Inline Self-Corrections)** without opening Settings.
   - **Hands-Free Omi Hardware Button**:
     - **Single tap** the Omi button while idle (and Pixel unlocked) to **start recording** — Omi confirms with **1× medium haptic buzz (50ms)**.
     - **Double tap** the Omi button while recording to **finish & diarize in the background** — Omi confirms with **2× short haptic buzzes (20ms × 2)** (works even while your Pixel is locked or in another app).
     - *(Note: holding the Omi button for 3+ seconds triggers Omi's firmware power-off; per Android background best practices, starting a new recording via the hardware button requires your Pixel to be unlocked and Omi-Pixel set to Unrestricted battery.)*
   - **Live Screen & Minimize**: Tap **Start Conversation** (or single-tap Omi while in the app) to open **Live Recording**. A green **Audio active** pill confirms live decoded PCM bytes/packets, transitioning calmly to **Listening (quiet)** during Omi CV1 hardware VAD silence pauses (while live WebSocket connections auto-reconnect and proactively rotate every 9 minutes). An ongoing `"Omi Recording Active"` Android notification keeps BLE & WebSocket streaming alive across app switches and lock screen. Tap the top-left `⌄` button (or press Back → **Minimize**) to return to `HomeScreen` while recording continues; tap the active **"Recording in Progress"** banner or the notification to return.
4. **Non-Blocking Finish & Background Diarization**:
   - Tap **Finish Recording & Diarize**. The WAV is saved immediately to on-device storage and you return to `HomeScreen` right away while diarization runs in the background (`DIARIZING` badge).
   - If the phone is offline or an upload fails, the WAV stays safely queued on device and appears in an amber **Retry Upload** banner until uploaded successfully (expired Firebase tokens are refreshed automatically on HTTP `401`).
5. **Review, Seek, Label, Share & Delete (Mobile & Web)**:
   - Open any completed conversation on Pixel or in the **Lustrous Web Review Dashboard** (your Cloud Run URL).
   - Sessions recorded in Smart mode display a **`SMART`** badge and a switcher between **Smart Transcript** (self-corrected prose) and **Diarized Turns** (tap any turn to seek the 16kHz WAV player).
   - In the Web Review Dashboard, use the collapsible **Speakers** roster to rename speakers or toggle **Me**, open **Compare & Resolve** when duplicate recordings are detected (with inline audio playback and **Keep A / Keep B / Keep Both**), and use **Share** to grant read-only transcript access to other allowlisted users.
   - Use **Copy** to export the summary + transcript(s) or **Delete** (with confirmation dialog) to permanently remove a session and its GCS WAV.

### Updating Omi Wearable Firmware (Standalone via Makefile + nRF Connect Device Manager)

Omi-Pixel displays your connected wearable's BLE Device Information Service (`0x180A`) readout (model, firmware revision, and hardware revision — e.g. `Omi CV 1 • FW 3.0.26 • HW 5.0`) on the Home device card and in Settings.

To check for and apply upstream `BasedHardware/omi` firmware updates **without** needing the official Omi cloud app or account:

1. **Install Nordic's updater app on your Pixel (one-time):**
   - Install **nRF Connect Device Manager** from Google Play (by **Nordic Semiconductor ASA**, package `no.nordicsemi.android.nrfconnectdevicemanager`). It natively handles Zephyr MCUmgr/SMP multi-image `manifest.json` OTA bundles (including dual-core nRF5340 app + `ipc_radio.bin` BLE radio updates).
2. **Disconnect Omi-Pixel briefly and check from your Mac:**
   ```bash
   # Scans your nearby Omi over Mac BLE and checks upstream releases + required step-ups
   make check-omi-firmware

   # Downloads the exact required OTA ZIP(s) and pushes them to /sdcard/Download/ on a USB-connected Pixel
   make fetch-omi-firmware
   ```
   *(Offline/explicit mode also works: `make check-omi-firmware FROM=3.0.18 MODEL=cv1` / `make fetch-omi-firmware FROM=3.0.18 MODEL=cv1`.)*
3. **Flash in order on your Pixel:**
   - Open **nRF Connect Device Manager** → select your Omi pendant → **Image** tab → select the pushed `.zip` from **Downloads** → **Start** (**Test and Confirm**).
   - If `fetch-omi-firmware` outputs a multi-step chain (for example `3.0.18 → 3.0.21 → 3.0.26` where `v3.0.21` is a **dual-core** app + BLE radio update), flash each ZIP in order and wait **~20–30 s after 100%** for the dual-core reboot before flashing the next step.
4. **Reconnect in Omi-Pixel:**
   - **Stale BLE pairing note:** Omi CV1 firmware `>= v3.0.19` removed BLE bond-key persistence. If macOS (`CBErrorDomain Code=14`) or Android rejects reconnection after upgrading across `v3.0.19`/`v3.0.21`, forget the old **`Omi`** entry in system Bluetooth settings and scan again (on `v3.0.26+`, the pendant advertises as **`Omi <4-hex>`**).
   - Note that CV1's MCUboot enforces downgrade prevention (`CONFIG_MCUBOOT_DOWNGRADE_PREVENTION=y`), so once upgraded over BLE you cannot downgrade to a lower `X.Y.Z` without SWD/J-Link.

---

## 7. Connecting AI Agents via MCP (Optional)

Omi-Pixel includes an opt-in, read-only **[Model Context Protocol (MCP)](https://modelcontextprotocol.io/)** server mounted directly inside the Go Cloud Run backend (`/mcp` for stateless Streamable HTTP and `/sse` for legacy SSE). It stays **off by default** (`MCP_ENABLED=false`) until you opt in.

### 1. Enable MCP on Cloud Run
Add `MCP_ENABLED=true` (and `TRUSTED_PROXY_HOPS=1` for Cloud Run behind Google Front End) to `infra/.env`, then deploy:
```bash
# In infra/.env:
MCP_ENABLED=true
TRUSTED_PROXY_HOPS=1

make release
```
For local offline testing without Firebase Auth, run `MCP_ENABLED=true make run-local-noauth` and connect to `http://localhost:8080/mcp`.

### 2. Connect via OAuth 2.1 (Recommended — Zero Copy-Paste)
Any OAuth 2.1 MCP client supporting **Client ID Metadata Documents (CIMD)** or **RFC 7591 Dynamic Client Registration (DCR)** (such as Agent Workbench, Claude, or MCP Inspector) can connect directly to `https://<your-service>/mcp`:
1. The client discovers `/.well-known/oauth-protected-resource/mcp` (RFC 9728) and `/.well-known/oauth-authorization-server` (RFC 8414), and either supplies an HTTPS CIMD URL or auto-registers as a public PKCE client via `POST /oauth/register` (90-day TTL).
2. Your browser opens `/oauth/authorize` showing the requesting client's name, verified host, and `omi:read` scope.
3. Sign in with your allowlisted Google account and click **Approve Read-Only Access**.
4. Omi-Pixel issues short-lived opaque access tokens (`omi_oat_...`, 1h) and single-use rotating refresh tokens (`omi_ort_...`, 30d) bound to your server's RFC 8707 resource URL.

### 3. Or Mint a Personal Access Token in the Web UI
For CLI or legacy clients that prefer a static Bearer header:
1. Open your deployed Web Review Dashboard (e.g., `https://<your-service>/`) and sign in with Google.
2. Click **MCP Access** in the top header bar.
3. Copy your **MCP Endpoint** URL (`https://<your-service>/mcp`).
4. Enter a label (e.g. `Agent Workbench`), choose an expiration (`7`, `30`, `90`, or `365` days), and click **Generate Token**.
5. Copy the `omi_pat_...` secret immediately—it is shown **only once** and scrubbed from the browser when the dialog closes.

```text
URL:     https://<your-service>/mcp
Header:  Authorization: Bearer omi_pat_<your-token>
```

### Exposed Read-Only Surface (`omi:read`)
| Type | Name / URI | Purpose |
|---|---|---|
| Tool | `get_whoami` | Returns caller UID, email, role, auth method (`oauth` / `pat` / `firebase`), token ID, scopes, and backend version |
| Tool | `list_sessions` | Lists caller's owned & shared sessions newest-first with optional `limit`, `status`, `include_shared`, `after`, `before`, and keyset `cursor` pagination (`next_cursor` / `has_more`) |
| Tool | `search_sessions` | Server-side search across titles, summaries, speaker labels, diarized segments, and Smart transcripts with excerpt snippets and `segment_index` offsets |
| Tool | `get_session` | Fetches session metadata, summary, speaker labels, and paginated diarized turns in compact `lines` (default, ~3× fewer tokens), `markdown`, or raw `segments` JSON format with `segment_offset`, `segment_limit`, and `max_chars` |
| Tool | `get_sessions` | Batch-fetches up to 10 sessions in a single call with a shared `max_total_chars` serialized response budget (`lines` default) |
| Resource | `omi://sessions/{id}/markdown` | Formatted `text/markdown` export matching the Web UI Markdown download |
| Skill (SEP-2640) | `skill://omi-pixel/SKILL.md` | Embedded Agent Skill (`skills/list`, `skills/get`, `resources/read`) with tool-routing & prompt-injection guidance |

### Security Model
- **Hashed & scoped:** Only `SHA-256(token)` is persisted in Firestore (`mcp_tokens`, `mcp_oauth_codes`, `mcp_oauth_tokens`), scoped strictly to `omi:read`. OAuth codes and refresh tokens are redeemed atomically inside Firestore transactions, and PATs can be revoked immediately in **MCP Access**.
- **Strict surface separation:** OAuth access tokens (`omi_oat_...`) and PATs (`omi_pat_...`) work **only** on `/mcp` and `/sse`—they are rejected (`401`) on REST API routes (`/api/sessions`, `/api/mcp/tokens`, etc.) and always re-verify the Firestore `authorized_users` allowlist and per-session ownership/sharing ACLs.
- **Outage safety:** Transient Firestore failures during token or allowlist checks return `HTTP 503 Service Unavailable` + `Retry-After` (never `401`) so OAuth clients keep valid tokens and retry.
- **No destructive MCP mutations:** Session deletion (`DELETE`) and sharing changes are intentionally excluded from MCP to mitigate indirect prompt injection from spoken transcripts.
- **Origin enforcement:** Browser-based MCP clients (such as a local MCP Inspector targeting Cloud Run) require adding their exact origin to `ALLOWED_ORIGINS` in `infra/.env`; native/CLI MCP clients work without changing `ALLOWED_ORIGINS`.

---

## 8. Troubleshooting

### Access Denied (403 Forbidden)
- Confirm your Google account email is on the allowlist:
  ```bash
  make authorize EMAIL=you@gmail.com
  ```
- Cloud Run caches the allowlist in memory for 60 seconds. Wait 60s or restart the service.

### Omi Wearable Not Discovered
- Ensure the Omi device is charged and not connected to another laptop or phone (Omi supports one active BLE link at a time).
- Verify **Bluetooth**, **Location**, and **Notifications** permissions are granted for Omi Pixel.

### Audio Recording Pauses When Screen Locks
- Open **Settings** inside Omi Pixel and tap **Allow** under **Background Recording Reliability**, or go to Android **Settings** > **Apps** > **Omi Pixel** > **App battery usage** and set it to **Unrestricted**.

### Omi Hardware Button Does Not Start Recording
- Confirm **Settings** > **Omi Hardware Button Control** > **Start & Finish via Omi Button** is enabled and shows `Connected: Button Ready`.
- Ensure your Pixel screen is **unlocked** (starting a new recording while locked is intentionally blocked for privacy & Android background compliance) and **App battery usage** is set to **Unrestricted**.

### Gradle Build Fails After Dependency Upgrade (`Unresolved reference`)
- Run `make clean && make install-apk` to clear stale incremental Kotlin caches under `app/build/`.
