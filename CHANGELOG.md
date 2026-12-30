# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and [Common Changelog](https://common-changelog.org/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **MCP OAuth 2.1 AS (RFC 9728/8414/9207, PKCE `S256`, CIMD + Bounded DCR) & Embedded SEP-2640 Skill — Phase 3 (`service/mcp_oauth.go`, `service/mcp_skills.go`, `service/skills/omi-pixel/SKILL.md`, `service/web/assets/oauth-consent.{html,js}`)**: Upgraded to `github.com/ghchinoy/mcpkit@v0.5.0`; replaced local bearer outage middleware with `authutil.RequireBearerTokenDynamic` + `authutil.ErrTemporarilyUnavailable` (dynamic per-request RFC 9728 `resource_metadata` URLs on `401`, `503 + Retry-After` without `WWW-Authenticate` on Firestore outages); added RFC 9728 & RFC 8414 discovery endpoints, SSRF-safe `authutil.CIMDCache` client resolution + bounded 90-day RFC 7591 public-client registration (`POST /oauth/register` via `authutil.ValidatePublicClientRegistration`, IP rate-limited, stored in `mcp_oauth_clients/{client_id}`), strict-CSP Firebase Google Sign-In consent UI (`/oauth/authorize`), atomic Firestore-transactional authorization code (`omi_oc_...`) and rotating refresh token (`omi_ort_...`) exchange (`/oauth/token`) issuing RFC 8707 audience-bound opaque access tokens (`omi_oat_...`), and an embedded SEP-2640 `skill://omi-pixel/SKILL.md` Agent Skill via `mcpkit/skills` `[omi-pixel-6j1.4]`.
- **Read-Only MCP Ergonomics — Phase 1.5 (`service/mcp.go`, `service/mcp_test.go`)**: Eliminated MCP `2026-07-28` dual-emit bloat by returning concise 1-line human summaries in `content` alongside typed `structuredContent` (~50% raw wire reduction); added compact `format=lines` (default, consecutive same-speaker turn merging, ~3× fewer tokens), `format=markdown`, and `format=segments` plus a `max_chars` budget (`default 16,000`, `max 60,000`) on `get_session`; added `segment_index` jump offsets to `search_sessions` diarized transcript snippets; added budgeted batch `get_sessions` (up to 10 session IDs under a shared `max_total_chars` cap, `default 24,000`, `max 48,000`, with ACL-isolated per-item results); added deterministic `(created_at DESC, id DESC)` keyset `cursor`/`next_cursor` pagination and compact summary previews on `list_sessions` (`default limit 15`); sharpened `ServerOptions.Instructions` with tool-routing guidance; and hardened transient auth/allowlist store outages to return HTTP `503 Service Unavailable` + `Retry-After` rather than `401` `[omi-pixel-6j1.5]`.

## [0.7.0] - 2026-12-30

### Added
- **Opt-In Read-Only MCP Server (`service/mcp.go`, `infra/deploy.sh`)**: Mounted a stateless Streamable HTTP (`/mcp`) and legacy SSE (`/sse`) Model Context Protocol server via `github.com/ghchinoy/mcpkit@v0.4.1` gated behind `MCP_ENABLED=true` (off by default), protected by `netsec.OriginPolicy`, IP rate limiting (`TRUSTED_PROXY_HOPS`), 4 MiB body caps, panic recovery, and redacted structured Cloud Logging telemetry. Exposes read-only `omi:read` tools (`get_whoami`, `list_sessions` with status/date/shared filters, `search_sessions` with bounded server-side transcript search & snippets, `get_session` with paginated speaker-labeled turns) and the `omi://sessions/{id}/markdown` resource template `[omi-pixel-6j1.1, omi-pixel-6j1.2]`.
- **Per-User Scoped MCP Personal Access Tokens & Web UI Modal (`service/mcp_tokens.go`, `service/web/`)**: Added `omi_pat_...` Personal Access Tokens stored as SHA-256 hashes in Firestore `mcp_tokens/{hash}` (bounded 1–365 day TTL, max 20 active per user, strict `omi:read` scope, rejected on REST API routes, and allowlist-reverified on `/mcp`), Firebase-authenticated lifecycle endpoints (`/api/mcp/tokens`), and an accessible **MCP Access** Lustrous modal in the Web Review SPA with one-time secret reveal and automatic DOM scrubbing on close `[omi-pixel-6j1.2]`.
- **Upstream Stewardship Guidelines (`docs/developer-guide.md`, `AGENTS.md`)**: Documented separation between inbound `BasedHardware/omi` firmware/BLE readiness (`omi-pixel-dkd`) and outbound community stewardship values.

### Changed
- **Upgraded Go Backend Toolchain `1.26.12` → `1.27.5` (`service/go.mod`, `service/Dockerfile`)**: Updated module floor and container builder image (`golang:1.27-alpine`) for `mcpkit@v0.4.1` compatibility.

## [0.6.2] - 2026-12-29

### Added
- **Android Pixel Battery & Energy Benchmark CLI (`tools/omi-battery-bench.py`, `Makefile`)**: Zero-dependency Python 3 CLI (`make bench-battery`) capturing reproducible Android `dumpsys battery`, `dumpsys batterystats --checkin`, and per-UID power breakdowns (including system Bluetooth `UID 1002`), preferring Android's true on-battery `dc` coulomb counter across USB transitions and emitting GitHub-ready Markdown tables `[omi-pixel-dkd.2]`.

### Changed
- **Upgraded Vendored `@ghchinoy/lustrous-lit` `0.6.1` → `0.8.0` (`service/web/`)**: Re-vendored `lustrous-lit-0.8.0.bundle.js` (bundle shrank `719.4 KB → 642.9 KB`), updated live-verified jsDelivr SHA-384 SRI hashes, and verified all 45 Web SPA event listeners against `0.8.0` non-bubbling events.

### Performance & Reliability
- **Adaptive Live BLE Streaming Silence Gating & Batching (`app/`)**: Added 300 ms WebSocket PCM batching (`9600 B`), DC-removed AC-RMS silence gating with stationary adaptive noise-floor tracking (`floor * 2.2`, 300 ms pre-roll, 2 s speech hangover, lossless local WAV preserved), fast little-endian Opus PCM copy, and a 5 s `RecordingFileStore` flush interval — reducing Pixel 11 Pro `connected-silence` Wi-Fi TX by **62%** and packet rate by **70%** `[omi-pixel-g3u]`.
- **Single-Pass API JSON Decoding & Parallel Cold Startup (`app/`)**: Short-circuited `2xx` responses in `ApiClient.classifyHttpResponse` before error-body parsing, parallelized independent startup `init()` calls in `main.dart`, made stale foreground cleanup non-blocking, and lazy-loaded `libopus` (warmed asynchronously on BLE connect).
- **Hidden-Tab Poll Pause, Parallel Boot & Zero-Refetch Speaker Edits (`service/web/`, `service/`)**: Paused Web SPA processing polls when `document.hidden` (`visibilitychange` + `pagehide`), ran `/api/me` in parallel with initial `routeView()` fetches, and added `?include_segments=false` on `PATCH /api/sessions/{id}/speakers` so Web speaker renames / "Me" toggles skip reading unchanged Firestore segment documents.
- **Cancel Smart Diarization Goroutine on Primary Failure (`service/gemini.go`)**: Bound the parallel Smart diarization pass to a dedicated child `context.WithCancel` + `sync.WaitGroup` so early primary diarization errors cancel and drain the outbound Vertex AI request immediately.

## [0.6.1] - 2026-12-28

### Performance & Reliability
- **Lazy On-Demand WAV Preloading (`app/`)**: Removed eager `AudioPlayer.setUrl` preloading on `SessionDetailScreen` mount and background refreshes so viewing summaries/transcripts downloads zero audio bytes until the user taps Play, seeks the scrubber, or taps a transcript turn (`omi-pixel-64o`).
- **Lifecycle-Aware, Non-Overlapping Processing Polling (`app/`)**: Added `WidgetsBindingObserver` pause/resume lifecycle handling and an in-flight guard with post-completion one-shot timers on `SessionDetailScreen` so backgrounded views stop draining Pixel battery and slow responses never stack concurrent polls (`omi-pixel-64o`).
- **Non-Blocking BLE DIS Metadata Reads (`app/`)**: Moved sequential GATT Device Information Service (`0x180A`) reads and `SharedPreferences` last-device persistence off the critical path of `BleService.connect()`, guarded by connection generation counters (`omi-pixel-64o`).
- **Parallel Setup Bootstrap & Deduplicated Session Refresh (`app/`)**: Parallelized `/api/health` and `/api/client-config` requests in `AuthService.probeBackend` / `bootstrapFromBackend` via `Future.wait` and added `_refreshInFlight` coalescing + `_cacheGeneration` guards to `SessionManager.refreshSessions()` (`omi-pixel-64o`).
- **Keystroke-Free Web SPA Search Filtering (`service/web/`)**: Precomputed per-session search/date metadata and toggled the HTML `hidden` attribute on existing `.session-card` DOM nodes instead of rebuilding hundreds of Lit elements per keystroke, with duplicate clear/search event deduplication (`omi-pixel-fom`).

### UX & Accessibility
- **Server Default Summary Model Option (`app/`)**: Added `'auto'` (**Server Default (Recommended)**) as the default `SettingsService.summaryModel` so `ApiClient` omits `summary_model` unless the user selects an explicit override, respecting self-hosters' Cloud Run `SUMMARY_MODEL` configuration (`omi-pixel-64o`).
- **Duplicate Compare Modal Keyboard Focus (`service/web/`)**: Rendered `#dup-compare-dialog` content before `showModal()`, preserved focus inside the dialog across loading → loaded/error replacements, and restored focus to the triggering opener button on Close/`Escape` (WCAG 2.2 SC 2.4.3) (`omi-pixel-fom`).

## [0.6.0] - 2026-12-28

### Added
- **Web Transcript Sharing & Read-Only Viewer Mode (`service/web/`, `service/`)**: Added `GET /api/me` and an accessible `#share-session-dialog` built on `@ghchinoy/lustrous-lit@0.6.1` wired to `PATCH /api/sessions/{id}/sharing` with client-side email validation, duplicate/self-share guards, and allowlist guidance. Shared non-owner viewers see a `SHARED` badge and `Shared by <owner_email>` while write actions (Share, Delete, Reprocess, Refresh Summary, Duplicate Resolve, and speaker edits) are hidden and audio playback + transcript export remain available `[omi-pixel-79j]`.
- **One-Tap Markdown & Plain-Text Export / Share (`service/web/`, `app/`)**:
  - **Web Review SPA**: Added deterministic `formatSessionMarkdown` with **Copy Markdown** (clipboard + Lustrous snackbar) and **Download `.md`** (UTF-8 Blob download with safe filename and `URL.revokeObjectURL` cleanup) for both owners and shared viewers `[omi-pixel-4ca]`.
  - **Flutter Companion**: Added pure Dart `TranscriptExporter` (`toMarkdown` & `toPlainText`), a zero-dependency native Android `Intent.ACTION_SEND` share sheet via `MethodChannel('com.omi.pixel/share')` in `MainActivity.kt` (with clipboard fallback), and a 2.0×-text-scale-safe Export/Share bottom sheet (`>= 48dp` targets) on `SessionDetailScreen` `[omi-pixel-4ca]`.
- **Speaker-Aware AI Summary & Title Refresh (`service/`, `service/web/`)**: Added `POST /api/sessions/{id}/resummarize` and `GeminiClient.SummarizeTranscript` to re-run only the lightweight `gemini-helium` text title + summary step using resolved speaker names without re-diarizing audio, surfaced via **Refresh Summary with Names** in the Web SPA (highlighted after saving speaker labels) `[omi_pixel-z12.3]`.
- **Failed Diarization Cause Visibility & Mobile Retry (`service/web/`, `app/`)**: Surfaced backend-persisted sanitized `error_message` values in `#session-failed-banner` on the Web SPA and in a `Semantics(liveRegion: true)` `AccessibleStatusBanner` on Flutter `SessionDetailScreen` with a one-tap **Retry Diarization** action (or **Retry Upload** when a local pending WAV exists without server audio) `[omi-pixel-9rp]`.

### Performance & CI
- **Short-TTL Firebase Revocation Check Cache (`service/auth.go`)**: Kept local cryptographic `VerifyIDToken` verification on every request while caching remote Firebase revocation RPCs per `(uid, iat)` for 60 s by default (`AUTH_REVOCATION_CACHE_TTL`, bounded to 4,096 entries) `[omi-pixel-9rp]`.
- **Firestore `smart_transcript` List Projection (`service/store.go`)**: Persisted `has_smart_transcript` and applied canonical `.Select(sessionListProjectionFields...)` across all `FirestoreStore.ListSessions` queries (with legacy Smart-mode fallback and a struct-reflection test guard) so list polling never transfers inline `smart_transcript` blobs over the wire `[omi-pixel-9rp]`.
- **CI Infra, Tools & Dockerfile Validation (`.github/workflows/`, `Makefile`)**: Added the `infra-and-docker` GitHub Actions job (`bash -n`, `shellcheck -S warning`, `infra/` shell unit tests, `tools/test_omi_firmware.py`, and `docker build`) plus `make test-infra` and `make build-docker` targets `[omi-pixel-9rp]`.

## [0.5.8] - 2026-12-27

### Web Foundation & Lustrous Design System (`service/web/`)
- **Upgraded `@ghchinoy/lustrous-lit` `0.3.1` → `0.6.1`**: Re-vendored `service/web/static/lustrous-lit-0.6.1.bundle.js` with live-verified SHA-384 SRI hashes for CDN font/theme stylesheets, updated `vendor-lustrous.sh` and `Makefile` defaults to `0.6.1`, and migrated `#dup-close-btn` to `variant="on-surface-variant"` `[omi-pixel-km0]`.
- **Static Caching & Cold-Load Performance**: Added precomputed strong SHA-256 `ETag` + RFC 9110 `If-None-Match` (`304 Not Modified`) handling for embedded `/static/app.js` and `app.css` while preserving `Cache-Control: no-store` under `WEB_DEV_DIR`, added `defer` to Firebase compat SDK scripts, and added `<link rel="modulepreload">` for `/static/app.js` and the vendored Lustrous bundle `[omi-pixel-km0]`.
- **Web Accessibility Polish**: Fixed WCAG 2.5.3 Label in Name on `.turn-play-btn` (`Play 0.0s – 14.2s`) and prevented keyboard focus loss when triggering deferred audio load buttons (`aria-disabled`/`aria-busy` + explicit focus handoff) `[omi-pixel-km0]`.

### Flutter Companion Reliability, Performance & Accessibility (`app/`)
- **Non-Blocking Recording Startup & Pre-Connect PCM Ring Buffer**: Decoupled `SessionManager.startRecording()` from Firebase token refresh and WebSocket handshakes so on-device PCM capture starts immediately while `GeminiLiveService` buffers up to 320 KB (~10s) of pre-connect PCM in a bounded FIFO ring buffer and cancels cleanly on mid-handshake stop `[omi-pixel-acd]`.
- **Pooled Persistent HTTP Client**: Introduced shared `AppHttpClient.instance` and routed all `ApiClient` (including `MultipartRequest`), `AuthService`, and `SettingsScreen` HTTP traffic through it `[omi-pixel-acd]`.
- **Read-Only `Test Connection` Probe**: Added `AuthService.probeBackend(...)` so tapping **Test Connection** in Settings inspects `/api/health` and `/api/client-config` without signing out, mutating active Firebase state, or clearing cached sessions until **Save Settings** is tapped `[omi-pixel-acd]`.
- **Home Screen Virtualization & Touch-Target Accessibility**: Migrated `HomeScreen` to `CustomScrollView` + `SliverList.builder` with O(1) pending-upload map lookups, added a `>= 48dp` tap/TalkBack-accessible Live Mode switcher alongside long-press, and migrated the setup banner to `AccessibleStatusBanner` with `>= 48dp` targets and `>= 8dp` spacing at 1.0× and 2.0× text scaling `[omi-pixel-acd]`.

### Backend Streaming & Error Persistence (`service/`)
- **Temp-File Spooled WAV Uploads**: Added `StreamingAudioStore.UploadWAVReader` (`GCSStore` / `NoopAudioStore`) so `POST /api/sessions/{id}/audio` spools uploads to temp disk while streaming SHA-256 and skips passing raw bytes to Vertex AI when a `gs://` URI is present `[omi-pixel-du9]`.
- **Sanitized Diarization Error Persistence**: Added `Session.ErrorMessage` and `sanitizeDiarizationFailure(err)` so failed async diarization records a clean, non-leaky cause (cleared on reprocess/completion) `[omi-pixel-du9]`.

### Infrastructure & Makefile Hygiene (`Makefile`, `infra/`)
- **Safe `.env` Loading & Override Precedence**: Added `infra/_env.sh` (`load_env_file` + `--make` emitter) across all `infra/*.sh` scripts to safely parse unquoted values like `FIRESTORE_DATABASE=(default)` without shell `source`/`eval`, enforced `CLI > shell env > infra/.env > defaults` Make precedence, isolated Android `DART_DEFINES` from Web Firebase keys, and added `infra/test-env-and-makefile.sh` `[omi-pixel-74h]`.

## [0.5.7] - 2026-12-25

### Performance & Models
- **Gemini Helium (`MINIMAL` Thinking) Default for Summaries & Titles (`service/`, `app/`, `infra/`)**: Promoted `gemini-helium` (`thinkingLevel: "MINIMAL"`) to `DefaultSummaryModel` and `DefaultTitleModel` (~3× faster than `gemini-4-hydrogen` at `1.32 s` mean latency with `0` thinking tokens and `0%` markdown violations), preserving `gemini-4-hydrogen` (`LOW`) and `gemini-3.8-flash` (`LOW`) in `Helium → Hydrogen → 3.x` preference order across backend allowlists and Flutter Settings `[omi-pixel-kcm]`.
- **Model Evaluation Playbook (`docs/model-evaluation.md`)**: Documented the capability-to-model matrix, per-capability hard quality gates, canonical 4-transcript evaluation protocol, and recorded Vertex AI benchmark baselines `[omi-pixel-kcm]`.

### Added
- **BLE Device Information Service (`0x180A`) Readout (`app/`)**: Added standard GATT DIS reads (`0x2A24` model, `0x2A26` firmware revision, `0x2A27` hardware revision, `0x2A29` manufacturer) on Omi connect, surfacing compact hardware/firmware summaries (e.g. `Omi CV 1 • FW 3.0.26 • HW 5.0`) on the Home device card, Settings screen, and diagnostic log exports `[omi-pixel-2hh]`.
- **Standalone Omi BLE Firmware CLI (`tools/`, `Makefile`, `docs/`)**: Added `tools/omi-firmware.py` (PEP 723 `uv run` + `bleak`), offline unit tests (`tools/test_omi_firmware.py`), `make check-omi-firmware`, `make fetch-omi-firmware`, and `tools/README.md` / `docs/user-guide.md` documenting upstream `KEY_VALUE_START` `minimum_firmware_required` step-up chains and Nordic **nRF Connect Device Manager** Android OTA flashing `[omi-pixel-lt0]`.

## [0.5.6] - 2026-12-22

### Performance
- **Scoped Flutter Playback Updates & Virtualized Turns (`app/`)**: Replaced full-screen `setState` on 5 Hz `positionStream` ticks in `SessionDetailScreen` with `_positionSecNotifier` and `_activeSegmentIndicesNotifier` (`ValueNotifier`), switched transcript turns to `CustomScrollView` + `SliverList.builder`, and fixed stacked `_posSub` listeners (#48).
- **O(1) In-Place WAV Header Reservation & Non-Blocking Startup (`app/`)**: Reserved the 44-byte RIFF header in `<sessionId>.wav.part` at recording start, patched it in place on stop/recovery without copying PCM bytes, retained backward-compatible v0.5.5 `.pcm` crash recovery, and moved orphan recovery to run non-blocking at startup (#49).
- **Split Flutter Session Cache (`app/`)**: Replaced monolithic `SharedPreferences` full-history serialization with a lightweight `sessions_index.json` metadata index plus per-session `sessions/<sanitized_id>.json` detail files under `omi_session_cache/`, with one-time legacy migration serialized safely against `clearCachedSessions()` (#51).

### Accessibility & UX
- **Web Review SPA Embedded Static Split & Dev Live-Reload (`service/web/`)**: Extracted the inline SPA into `go:embed`-backed `service/web/assets/{index.html,app.css,app.js}` with opt-in `WEB_DEV_DIR` live-reload, `no-cache`/`no-store` caching on unversioned assets, offline Lustrous theme/snackbar fallbacks, and an offline missing-`firebase` guard in `signInWithGoogle()` (#50, #52).
- **Web Review WCAG 2.2 Accessibility Sweep (`service/web/`)**:
  - Added a focus-revealed skip link (`Skip to main content`) and `<nav aria-label="Primary">` wrapping `<lustrous-link id="nav-sessions-btn" href="/">` with Shadow DOM `aria-current="page"` sync (#61).
  - Replaced nested `<lustrous-pressable>` turn cards with non-interactive `<lustrous-box>` containers and sibling `.turn-speaker-btn` / `.turn-play-btn` controls with live `aria-label` updates (#54).
  - Upgraded speaker name input border/placeholder/label contrast (`>= 4.5:1` / `>= 3:1`) with explicit `<label for=...>` pairing (#56).
  - Fixed dangling `#dup-compare-dialog` `aria-labelledby` across loading/error/loaded states and added descriptive `aria-label`s to audio players and duplicate compare buttons (#57).
  - Constrained `.code-snippet` width and enabled flex wrapping on session card headers and badge rows for 320px viewport reflow (#53, #59).
- **Flutter Companion WCAG 2.2 Accessibility Sweep (`app/`)**:
  - Switched `LiveScreen` audio health pill states to paired opaque `LustrousColors` container tokens (`>= 5.2:1` Light & Dark) (#55).
  - Introduced `SemanticSectionHeading` (`Semantics(header: true)`) across `HomeScreen`, `LoginScreen`, `SessionDetailScreen`, `SettingsScreen`, and `SetupWizardScreen` (#58).
  - Introduced scalable `LustrousActionButton`, 48dp `FilledButtonThemeData` minimums, scrollable `LoginScreen`, and 200% text-scale reflow guards (#60).
  - Introduced `AccessibleStatusBanner` with disciplined `Semantics(liveRegion: true)` and bound URL validation errors directly to `InputDecoration.errorText` (#62).

### CI & Maintenance
- **Release APK Signing Regex & CI Benchmark Stability (`.github/workflows/`, `app/test/`)**: Updated `apksigner` certificate DN regex to accept `V2 Signer: certificate DN:` on `v*` release tags and relaxed the O(1) WAV benchmark wall-clock ceiling from 50 ms to 500 ms while preserving strict 44-byte assertions.

## [0.5.5] - 2026-12-21

### Performance
- **HTTP `Range` Seeking & `ETag` Caching for Audio (`service/`)**: Added `AudioStore.DownloadWAVRange` (`GCSStore` via `NewRangeReader` and `NoopAudioStore`), RFC 9110 single byte-range parsing (`206 Partial Content`, `416 Range Not Satisfiable`), strong `ETag` (`AudioSHA256`) + `If-None-Match` (`304 Not Modified`), `Cache-Control: private, max-age=3600, must-revalidate`, `Vary: Authorization`, and CORS `Range`/`If-None-Match`/`Accept-Ranges`/`Content-Range`/`ETag` headers (#45).
- **Deferred Web WAV Loading & Blob URL Lifecycle (`service/web/`, `service/`)**: Added an early `!session.HasAudio` 404 guard in `handleDownloadAudio`, switched the Web Review SPA and Duplicate Compare modal to lazy-load WAV audio on user click/seek, deduplicated identical-hash (`sameHash`) compare pairs into a single fetch, revoked Blob URLs and aborted in-flight fetches across navigation/`popstate`/`pagehide`/reprocess/modal close, and replaced inline `style="display:none;"` attributes with the HTML `hidden` attribute (#44).
- **Metadata-Only GCS Reprocess Check (`service/`)**: Added `AudioStore.StatWAV` (`GCSStore.Attrs` / `NoopAudioStore`) so `POST /api/sessions/{id}/reprocess` validates `gs://` audio without downloading up to 50 MB into Cloud Run memory (#42).

### Security
- **Configurable HTTP & WebSocket Origin Allowlist (`service/`, `infra/`)**: Replaced wildcard CORS (`*`) and `InsecureSkipVerify: true` WebSocket upgrades with strict same-origin matching (scheme-aware behind Cloud Run `X-Forwarded-Proto: https`) plus optional `ALLOWED_ORIGINS` allowlist while keeping native `Origin`-less Android Pixel WebSocket clients working; preserved multi-value `Vary: Origin` + `Vary: Authorization` headers and updated `infra/deploy.sh` to forward `ALLOWED_ORIGINS` via a `^@^` delimiter (#46).
- **In-Process Concurrency Semaphores & Duplicate Resolution Caps (`service/`, `infra/`)**: Added non-blocking semaphores for async diarization (`MAX_ASYNC_JOBS=4`, returning `429` + `Retry-After: 5` before reading audio) and live WebSockets (`MAX_LIVE_SESSIONS=6`, with same-session reconnect/rotation orphan-wait cancellation to avoid self-lockout), plus `MAX_RESOLVE_DUPLICATE_IDS=50` array caps and O(N) dismissed-ID deduplication (#47).
- **Bucket-Scoped Cloud Storage IAM & Non-Root Container (`infra/`, `service/`)**: Narrowed `sa-omi-pixel` from project-wide `roles/storage.objectAdmin` to bucket-level `roles/storage.objectUser` on `gs://${GCS_BUCKET}` (with automatic revocation of the legacy project binding in `infra/setup.sh`) and switched `service/Dockerfile` to run as non-root `USER app` on Alpine 3.24 (#41).
- **Disabled Android Auto Backup & Device Transfer (`app/`)**: Set `android:allowBackup="false"`, `tools:replace="android:allowBackup"`, `backup_rules.xml`, and API 31+ `data_extraction_rules.xml` excluding all domains from cloud backups and device-to-device transfers (#43).

### Documentation
- **v0.5.4/v0.5.5 Documentation Alignment**: Updated `README.md`, `app/README.md`, `docs/user-guide.md`, and `docs/developer-guide.md` for all 23 `Makefile` targets, direct pre-built APK links, Setup Wizard URL-first onboarding, HTTPS/WSS debug-only loopback rules, and new REST API contracts `[omi-pixel-0z6]`.

## [0.5.4] - 2026-12-21

### Security
- **Web SPA Security Headers, Per-Request CSP Nonce, SRI & Vendored Lustrous Bundle (`service/web/`)**: Added `withSecurityHeaders` (`X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`), per-request `RawURLEncoding` CSP nonce + `Content-Security-Policy` header (keeping Firebase `signInWithPopup` and Lit Shadow DOM working), live-verified SHA-384 Subresource Integrity (`integrity` + `crossorigin="anonymous"`) on all external CDN `<link>`/`<script>` tags, and a `go:embed`-vendored `@ghchinoy/lustrous-lit@0.3.1` ES module bundle served from `/static/` with `fs.Stat`-gated immutable caching and reproducible `service/web/vendor-lustrous.sh` / `make vendor-lustrous` tooling (#32).
- **Centralized Session Access Checks & Error Sanitization (`service/`)**: Introduced `checkReadableSession`, `loadReadableSession`, `checkModifiableSession`, and `loadModifiableSession` with uniform `404 "session not found"` anti-enumeration, closed 3 fail-open `GetSession` auth paths in HTTP handlers plus the `LiveProxy.HandleWebSocket` `GetSession` path, and sanitized all internal Firestore, GCS, Gemini, and Vertex Live error details from HTTP & WebSocket error responses while retaining full server-side logs (#37, #40).
- **HTTPS/WSS Transport Enforcement with Debug-Only Loopback Fallback (`app/`)**: Added `BackendUrlValidator` enforcing `https://` / `wss://` for all remote backend URLs across `SettingsService`, `ApiClient`, `AuthService`, `GeminiLiveService`, `SessionDetailScreen`, `SetupWizardScreen`, `SettingsScreen`, and `HomeScreen`, moved Android cleartext loopback rules (`localhost`, `127.0.0.1`, `::1`, `10.0.2.2`) into `app/android/app/src/debug/res/xml/network_security_config.xml`, and gated the Setup Wizard localhost hint on `kDebugMode` (#36).
- **Least-Privilege CI & Enforced Tag Release Signing (`.github/workflows/`)**: Split tag release publishing into a dedicated `publish-release` job (`contents: write`), dropped write permissions from `flutter-android` PR/push CI, and enforced release keystore signing on `v*` tags across CI, Gradle (`-PrequireReleaseSigning=true`), and `apksigner` checks (#39).

### Performance
- **Parallel Indexed Firestore `ListSessions` with Zero-Downtime Fallback (`service/`, `infra/`)**: Replaced full-collection scans in `FirestoreStore.ListSessions` with bounded parallel indexed queries across `owner_uid` and `shared_with` (with graceful `codes.FailedPrecondition` fallback to a bounded `created_at DESC` scan while indexes build), added `(shared_with CONTAINS, created_at DESC)` index provisioning to `infra/setup.sh`, and added composite index readiness verification to `infra/preflight.sh` (#34).
- **Bounded-Concurrency Duplicate Resolution (`service/`)**: Parallelized `handleResolveDuplicate` Phase 1 session reads and Phase 2 per-ID deletes (`DeleteSession` strictly before `DeleteWAV`) / keeps under an 8-worker pool with gRPC `codes.Canceled` handling and verified segment `BulkWriter` deletion before parent document deletion in `FirestoreStore.DeleteSession` (#38).

### Added & Fixed
- **Accessible `LustrousTheme` Tokens & Shared Feedback Helpers (`app/`)**: Added `subtleText`/`subtleIcon` tokens, `LustrousTheme.destructiveButtonStyle` (including disabled-state contrast), `showLustrousSnackBar` (with automatic semantic `SnackBarAction` contrast), and `LiveStatusDot` (honoring `disableAnimationsOf`), replacing all remaining hardcoded Material colors (#30).
- **Web SPA Accessibility & Modal Error Fixes (`service/web/`)**: Restored Shadow DOM keyboard focus after saving speaker renames via `Enter` or **Save** (`updateComplete`-aware without stealing in-flight focus changes) (#29) and rendered duplicate resolution errors inside `#dup-dialog-error` above `.dup-actions` so errors are never hidden behind the top-layer `<dialog>` backdrop (#35).
- **Infrastructure Teardown, Lifecycle Policies & Local FlutterFire Isolation (`infra/`, `Makefile`)**: Added dry-run-default `infra/teardown.sh` (`make teardown`), explicit `gcloud builds submit` + Artifact Registry image retention (`IMAGE_KEEP_COUNT=3`) and opt-in `AUDIO_RETENTION_DAYS=0` GCS lifecycle management in `infra/setup.sh` (#33), and updated `make configure-firebase` to write to gitignored `app/lib/firebase_options.local.dart` with `infra/test-sync-firebase-env.sh` (#31).

## [0.5.3] - 2026-12-20

### Added
- **Typed Auth Errors & Allowlist Banners (`app/`)**: Added `BackendAccessStatus` (`ok`, `unauthenticated`, `forbidden`, `networkError`, `serverError`) with single-retry HTTP 401 token refresh in `ApiClient`, surfaced actionable allowlist / sign-in banners on `HomeScreen`, `LiveScreen`, and `SetupWizardScreen`, decoupled `AuthService` → `SessionManager` cache invalidation via a listener registry, wired the AppBar Settings button to refresh sessions on return, and made the empty-state builder reactive to backend URL and auth-mode changes (#26).
- **Audio Playback Error Surface & Localhost Cleartext Config (`app/`)**: Added Android `network_security_config.xml` permitting cleartext strictly for `localhost` / `127.0.0.1` (`base-config cleartextTrafficPermitted="false"`), logged `SessionDetailScreen` audio load failures to `DiagnosticLogService`, and added an inline error banner with a **Retry** button that forces a Firebase token refresh (`forceRefresh: true`) (#16).
- **Reusable Semantic Flutter Widgets & Accessible Tooltips (`app/`)**: Extracted `AccessibleAudioScrubber`, `SelectableOptionCard`, `StepProgressPill`, and `TranscriptSegmentTile` under `app/lib/ui/widgets` with TalkBack-friendly semantics (#21), added explicit tooltips across all `IconButton` controls (`Refresh conversations`, `Play/Pause/Replay audio`, `Save/Saving settings`), and added a Dart-aware `accessibility_guard_test.dart` ensuring every `IconButton` in `lib/ui/` provides a non-empty `tooltip:` (#25).

### Performance
- **Virtualized Chunked Live Transcripts (`app/`)**: Replaced O(N²) full-string live transcript concatenation with immutable `LiveTranscriptSnapshot` lists in `SessionManager` and a virtualized `ListView.builder` on `LiveScreen` with `<80px` bottom-proximity and active-drag auto-scroll gating (#18).
- **Streaming Multipart Uploads & Event-Driven Orphan Recovery (`service/`)**: Replaced `ParseMultipartForm` buffering with streaming `MultipartReader` and eliminated duplicate base64/memory copies when GCS URIs are available (#24); upgraded `LiveProxy` orphan recovery to event-driven cancellation (waking immediately on reconnect, 9-minute rotation, upload, or delete), single-buffer in-place 44-byte WAV header assembly, and monotonic `nextGen++` session generation guards (#27).
- **Web SPA Focus Preservation & Snapshot Diffing (`service/web/`)**: Upgraded to `@ghchinoy/lustrous-lit@0.3.1` with `<h1 class="brand-heading">` semantics (#15), added DOM snapshot diffing and Shadow DOM / speaker roster focus preservation across 5-second silent polls, and skipped redundant snapshot serialization on search keystrokes (#22, #28).

### Security
- **Backend Input & Offline Hardening (`service/`)**: Enforced a `10,000`-segment cap across `POST /api/sessions/{id}/segments`, `Store.SaveSegments`, and `runDiarizationAndPersist` (#19); strictly validated client JSON audio frames and `audio/pcm` MIME types in `LiveProxy` before forwarding to Vertex AI (#20); and isolated `AUTH_DISABLED=true` offline runs from `FIREBASE_*` env leakage and placeholder GCP project/bucket IDs (#23).
- **Release Log Privacy (`app/`)**: Suppressed `debugPrint` output in release builds (`kReleaseMode`) and removed sensitive transcript text, email addresses, and token snippets from Flutter logs (#17).

## [0.5.2] - 2026-12-17

### Added
- **Guided First-Launch Setup Wizard & Reactive Auth Bootstrap**: Added a two-step first-launch `SetupWizardScreen` (Step 1: verify `/api/health` & auto-bootstrap `GET /api/client-config`; Step 2: Google Sign-In, automatically skipped in `Local No-Auth Mode`, with `Skip for offline BLE use` and a dismissible `HomeScreen` setup banner), introduced `BackendAuthMode` (`unconfigured`, `localNoAuth`, `firebaseConfigured`, `configurationError`) with reactive `authModeNotifier` updates in `SettingsScreen` and `LoginScreen`, added runtime backend switching across Firebase projects (preserving baked-in native Android `DefaultFirebaseOptions` when the backend `projectId` matches and preserving prior auth state when offline), and moved **Cloud Run Backend Service** above **Google Account & Authentication** in Settings (#14).
- **Zero-Flutter / Zero-Go Self-Hosting Automation**: Updated `infra/setup.sh` to enable `firebase.googleapis.com`, idempotently attach Firebase to the GCP project, locate or create a Firebase Web App, and auto-write `FIREBASE_API_KEY`, `FIREBASE_APP_ID`, and `FIREBASE_MESSAGING_SENDER_ID` into `infra/.env` using only `gcloud`, `curl`, and POSIX `awk`; updated `infra/deploy.sh` to automatically register the deployed Cloud Run hostname in Firebase Authorized Domains (with a graceful manual-fallback warning if IAM restricts patching); relaxed missing local `go` from `[FAIL]` to `[WARN]` in `infra/preflight.sh`; and updated `Makefile`, `README.md`, and `docs/user-guide.md` (#13).

## [0.5.1] - 2026-12-13

### Added
- **Live Transcription Auto-Reconnect, Session Rotation & VAD Keepalive**: Added `LiveTranscriptionState` (`disabled`, `connecting`, `connected`, `reconnecting`, `paused`) to `GeminiLiveService` and `SessionManager` with exponential-backoff WebSocket auto-reconnect (`1s → 30s`), proactive 9-minute session rotation before Vertex AI's ~10-minute Live ceiling, 20-second zero-PCM silence keepalive frames during Omi VAD quiet stretches, a reassuring `LiveScreen` reconnect/pause banner, and per-session connection generation guards + isolated upload/Firestore timeouts in `LiveProxy` orphan recovery `[omi_pixel-2ly]`.
- **Calm `Listening (quiet)` Omi VAD Idle Pill**: Distinguished normal BLE-connected Omi CV1 hardware VAD silence suppression (`RecordingAudioHealth.quiet`) from real connection faults (`stalled`), rendering a calm neutral **`Listening (quiet)`** pill on `LiveScreen` with zero false-alarm orange `SnackBar` toasts or sticky warning banners and auto-clearing transient warnings on recovery `[omi-pixel-739, omi_pixel-716]`.
- **Per-User Ownership & Read-Only Transcript Sharing ACLs**: Added `owner_uid`, `owner_email`, and `shared_with` to `Session`, split read (`canReadSession`) vs write (`canModifySession`) enforcement across all HTTP handlers and `LiveProxy` WebSocket/orphan recovery, added `PATCH /api/sessions/{id}/sharing` with email/UID validation, preserved admin visibility for legacy docs, and added idempotent `infra/backfill-owner.sh` (#2).
- **Web Review SPA `@ghchinoy/lustrous-lit@0.3.0` & Accessibility Polish**: Upgraded to `@ghchinoy/lustrous-lit@0.3.0` (`user-bubble` turns, shimmer, compact badges, `<lustrous-live-region>`, `<lustrous-togglable-button>`), centralized per-route `document.title`, `navigationToken` stale-response guards, heading focus, non-destructive silent polling, speaker roster button labels + Shadow DOM focus preservation, and unified document + modal-scoped `<lustrous-live-region>` status announcements (#3, #4, #6).

### Security
- **Fail-Closed Auth, Verified Email & Revocation Checks**: Hardened `initStoreAndAuth`, `Server.Routes()`, and `MemoryStore` to fail closed instead of silently disabling auth or allowing all users on initialization errors (#8), upgraded token validation to `VerifyIDTokenAndCheckRevoked` requiring `email_verified == true` and non-empty `email` with client-safe sentinel errors (#9), and bumped `service/go.mod` to Go `1.26.12` + `golang.org/x/net v0.64.0` to clear `govulncheck` CVEs.

### Performance
- **Flutter Recording CPU & Disk I/O**: Throttled steady-state `audioHealthStream` emissions from 50 Hz to 2 Hz and scoped `LiveScreen` builders (#1); replaced 50 Hz synchronous `writeFromSync`/`flushSync` disk writes in `RecordingFileStore` with a 16 KB `BytesBuilder` + serialized async drain loop and periodic durability flushes (#5).
- **Go Backend Latency & List Payload**: Parallelized title + summary synthesis LLM calls and coalesced pre-GCS `SaveSession` (#7); parallelized `GetSession`+`GetSegments` and `SaveSession`+`GetSegments` in `handleGetSession`, `handleUpdateSpeakers`, and `GetSessionDetail`, and dropped the redundant `obj.Attrs()` RTT in `GCSStore.DownloadWAV` (#11); omitted `smart_transcript` from `GET /api/sessions` via computed `has_smart_transcript` (>90% list payload reduction + compact Flutter `SharedPreferences` cache) (#12).
- **Web SPA Search Responsiveness**: Cached `findDuplicatePairs` results per fetch/poll and hoisted `Date.parse` + dismissed-ID `Set` into an O(N) pre-pass, eliminating O(N²) duplicate scans on every search keystroke, backed by a new `node:vm` SPA regression test suite (#10).

## [0.5.0] - 2026-12-12

### Added
- **Gemini Transcribe 1 & Live 1 Migration (Enterprise Interactions API + `us.rep`)**: Upgraded default transcription models from `gemini-3.5-transcribe*` to **`gemini-transcribe-1`** (Vertex AI Enterprise Interactions API on `https://aiplatform.us.rep.googleapis.com/v1beta1/projects/{project}/locations/us/interactions` with `store: false`, `VerbatimTranscriptionMode` speaker diarization + word timestamps, and `SmartTranscriptionMode`) and **`gemini-transcribe-live-1`** (`wss://aiplatform.us.rep.googleapis.com/ws/...v1beta1...`), adding `TRANSCRIBE_LOCATION=us` while preserving `GOOGLE_CLOUD_LOCATION=global` for title/summary models and backwards-compatible fallback for `gemini-3.5-transcribe` `[omi-pixel-b15]`.
- **Speaker Identification & Labeling (`PATCH /api/sessions/{id}/speakers` & Web UI Roster)**: Added `speaker_labels` (`map[string]string`) and `user_speaker_id` (`*int`) to `Session` with dynamic resolution in `GetSessionDetail` (reversible without rewriting Firestore segment docs), plus a collapsible **Speakers** roster panel on the Web Review Session Detail view (auto-expanded when any speaker is unlabeled, collapsed once all are labeled) with turn counts, talk time, inline renaming, **Me** toggle, clickable turn badges, and live Copy Transcript updates `[omi_pixel-z12.1, omi_pixel-z12.2, omi_pixel-z12.8]`.
- **Duplicate Upload Detection & Side-by-Side Resolution**: Added `audio_sha256`, `audio_bytes`, `duplicate_of`, and `duplicate_dismissed_ids` to `Session`, idempotent exact-retry handling and non-destructive sibling preservation on `POST /api/sessions/{id}/audio`, `POST /api/sessions/resolve-duplicate`, and a Web Review SPA duplicate detection banner + native `<dialog>` **Compare & Resolve** modal with duration/size diffs, transcript previews, inline audio playback, and **Keep A / Keep B / Keep Both** actions `[omi-pixel-7uw, omi-pixel-a1l]`.
- **On-Device Diagnostic Logging & Upload Telemetry**: Added disk-backed `DiagnosticLogService` ring buffer (`Settings → Diagnostics & Logs` viewer/Copy/Share) with BLE sequence gap/wrap telemetry, Opus decode error stats, app lifecycle tracking, 30s recording heartbeats, and persistent `ApiClient` / `SessionManager` upload telemetry `[omi_pixel-imp]`.

### Fixed
- **Flutter Upload Retry Race & Timeout Hardening**: Coalesced concurrent background/manual uploads per `sessionId` via `SessionManager._inFlightUploads`, added pre-retry backend reconciliation for sessions that already completed diarization after a client timeout, and added a 3-minute timeout to `http.Response.fromStream()` `[omi-pixel-fxl]`.
- **Cloud Run `LiveProxy` Orphaned-Session Fallback Recovery**: Moved the orphan grace-period check and fallback WAV upload inside the active `HandleWebSocket` request lifecycle (after closing WebSocket connections, with early exit polling) so Cloud Run keeps CPU allocated until GCS upload and Firestore save complete `[omi-pixel-tfa]`.
- **Android Logcat Ring-Buffer Preservation**: Set `FlutterBluePlus.setLogLevel(LogLevel.warning, color: false)` in `BleService.init()` so 50 Hz BLE audio notifications no longer wrap Android's `main` logcat buffer every ~2 minutes `[omi-pixel-7u0]`.

### Changed
- **CI Security & Dependency Freshness**: Added `govulncheck` to `.github/workflows/ci-and-release-apk.yml`, switched APK signing checks to `apksigner` v2 verification, and refreshed Go indirect (`go.opentelemetry.io/otel* v1.48.0`, `golang.org/x/crypto v0.60.0`) and Flutter minor/patch dependencies.

## [0.4.4] - 2026-11-24

### Changed
- **Flutter 3.50.1 Stable, AGP 9.3.1 / Gradle 9.5.0 & `package:material_ui` Migration**: Upgraded local & CI Flutter toolchains to `3.50.1` (`Dart 3.14.0`), upgraded Android Gradle Plugin (`8.11.1` → `9.3.1`), Gradle wrapper (`8.14.2` → `9.5.0`), Kotlin Gradle Plugin (`2.4.20`), and GitHub Actions JDK (`17` → `21`), added an `afterEvaluate` subproject `compileSdk` floor (`36`) for legacy plugins (`opus_flutter_android`) under AGP 9 AAR metadata checks, and migrated all 9 `package:flutter/material.dart` imports to `package:material_ui/material_ui.dart` (`material_ui: ^1.1.0`) with zero strict analyzer issues and smaller release APKs (`62.9 MB`) `[omi-pixel-4pd]`.

## [0.4.3] - 2026-11-23

### Added
- **Universal Pre-Built APK & Runtime Firebase Bootstrap**: Added public `GET /api/client-config` on the Go backend returning non-secret public Firebase client config, runtime `FirebaseOptions` discovery + persistence in `AuthService.configureFromBackend()` (triggered automatically by **Settings → Test Connection**), and browser OAuth fallback via `FirebaseAuth.signInWithProvider(GoogleAuthProvider())` so a single pre-built GitHub Release APK works against any self-hosted Cloud Run backend with zero local Flutter install or Android SHA-1 setup `[omi-pixel-gnq, omi-pixel-88n]`.
- **GitHub Actions CI & Automated Release APK Builds**: Added `.github/workflows/ci-and-release-apk.yml` (Node 24 action majors, pinned Flutter `3.47.9` matching AGP 8.11 / Gradle 8.14) running Go `vet`/`-race`/build and Flutter `analyze`/`test`/standalone release APK build on every push, PR, manual `workflow_dispatch`, and `v*` tag release — automatically attaching `omi-pixel-vX.Y.Z.apk` and `.sha256` checksums to GitHub Releases `[omi-pixel-08o]`.
- **Standalone Flutter Onboarding & `make doctor-app`**: Replaced the sibling `../../omi` path dependency with a self-contained `OmiBleTransport` (`app/lib/services/omi_ble_protocol.dart`) over `flutter_blue_plus`, made `com.google.gms.google-services` conditional in `app/android/app/build.gradle.kts`, added optional `app/android/key.properties` release signing + `-PapplicationId` override, added `make doctor-app`, and switched `app/lib/firebase_options.dart` to a clean `--dart-define` template `[omi-pixel-661]`.
- **Cloud Run & Web SPA Onboarding Automation**: Added `infra/sync-firebase-env.sh` (`make sync-firebase-env`, auto-chained into `make configure-firebase`) to extract Web & Android Firebase keys from `firebase_options.dart` into `infra/.env`, and hardened `infra/preflight.sh` to validate `cloudbuild`, `aiplatform`, `firestore`, `storage` APIs and Firebase Web keys before deploy `[omi-pixel-3ad]`.
- **Flutter Widget Tree Diagrams (Dark & Light)**: Added `docs/diagrams/flutter-widget-tree.dot` / `-light.dot` (`.webp` assets) and Developer Guide Section 5 documenting the Flutter companion widget hierarchy and service bindings `[omi-pixel-lfu]`.

### Changed
- **Expanded Makefile Target Reference**: Audited all 21 `.PHONY` targets, added `make clean` to `make help`, organized `docs/user-guide.md` into 4 categorized tables with parameters and examples, and documented the pre-built universal APK install flow in `README.md`, `docs/user-guide.md`, and `docs/developer-guide.md` `[omi-pixel-aj3]`.

## [0.4.2] - 2026-11-23

### Added
- **Hands-Free Omi Hardware Button & Haptic Control**: Subscribed to the Omi BLE Button GATT service (`23ba7924` / `23ba7925`) and Haptic GATT service (`cab1ab95` / `cab1ab96`) with native Android `KeyguardManager.isKeyguardLocked` lock-screen protection (`MainActivity.kt`) and 1.5s debounce. Single-tap when idle (Pixel unlocked) starts recording with a 1× 50ms haptic buzz; double-tap while recording finishes & diarizes in the background with 2× 20ms buzzes (works even while locked). Added a permanent Settings toggle, **Test Haptic** button, live `deviceStream` updates, and clear Android background/unlock disclosure `[omi-pixel-8nh, omi-pixel-gka]`.
- **Mineral Slate Light Mode Diagrams**: Added `docs/diagrams/architecture-light.dot` / `.webp` and `docs/diagrams/dataflow-light.dot` / `.webp` (plus updated dark diagrams for hardware button & haptic GATT) and wired adaptive `<picture>` `prefers-color-scheme` sources in `README.md` and `docs/developer-guide.md`.

### Changed
- **Updated User & Developer Guides**: Added hands-free Omi hardware button instructions, Android lock/background disclosure, troubleshooting, and Button/Haptic GATT protocol documentation to `docs/user-guide.md` and `docs/developer-guide.md`.

## [0.4.1] - 2026-11-23

### Added
- **Smart-Mode Corrected Transcript Persistence & View Switcher**: Added `transcription_mode` and `smart_transcript` to `Session` (Firestore + JSON API + Flutter model), launched a parallel standalone batch `SMART` pass (`diarization=false, wordTimestamp=false, mode="SMART"`) alongside batch diarization when recorded in Smart mode (feeding corrected wording into title & `gemini-4-hydrogen` summaries), and added cobalt **`SMART`** badges plus a **Smart Transcript** ↔ **Diarized Turns** segmented view switcher in both the Web Review SPA and Flutter `SessionDetailScreen` `[omi-pixel-dcy, omi-pixel-60o]`.
- **Refreshed Lustrous Dark & Light Mode Visuals**: Captured updated v0.4 Obsidian Slate dark and Mineral Slate light `.webp` screenshots for the Web Review SPA and Pixel app (plus regenerated `live-demo.gif`) and wired adaptive `<picture>` `prefers-color-scheme` sources in `README.md` `[omi-pixel-5nm, omi-pixel-8np]`.

### Changed
- **Documentation & Omi Hardware Links**: Updated `docs/user-guide.md` and `docs/developer-guide.md` for v0.4+ architecture (ForegroundService, disk PCM/WAV queue, non-blocking diarization, Bearer-header `/api/live`, orphan recovery, Smart mode, and Lustrous UI), added links to [Omi](https://www.omi.me/) in `README.md`, and shortened the Web search placeholder to `"Search sessions…"` `[omi-pixel-fso, omi-pixel-5d6]`.

## [0.4.0] - 2026-11-23

### Added
- **Lustrous Web Review SPA (`@ghchinoy/lustrous-lit@0.2.0`)**: Migrated `service/web/templates.go` to the Lustrous Design System via pinned CDN (`jsDelivr` CSS + bundled OFL-1.1 Google Sans Flex/Code fonts + single `esm.sh` root bundle), featuring a persisted Light/Auto/Dark `<lustrous-segmented-control>` theme switcher, focus-preserving `<lustrous-search-bar>` session filter, `<lustrous-pressable>` cards, semantic `<lustrous-badge>` statuses, 6 WCAG 2.1 AA dual-theme categorical speaker pills, `<lustrous-banner>` processing/summary/retry states, modal `<lustrous-dialog>` delete confirmation, and `<lustrous-snackbar>` toasts `[omi-pixel-0xm.1, omi-pixel-0xm.2]`.
- **Lustrous Flutter Theme & Light/Auto/Dark Mode**: Added `app/lib/theme/lustrous_theme.dart` (`LustrousTheme.light()` Mineral Slate, `LustrousTheme.dark()` Obsidian Slate, and `LustrousColors` `ThemeExtension` with semantic containers and 6 WCAG-AA speaker color pairs), a live Light/Auto/Dark switcher in `SettingsScreen`, and replaced hardcoded colors across all 5 mobile screens `[omi-pixel-0xm.3, omi-pixel-0xm.4]`.
- **Long-Press Verbatim ↔ Smart Mode Switcher**: Long-pressing `"Start Conversation"` on `HomeScreen` now opens a bottom sheet to quick-switch between **Verbatim** and **Smart (Inline Self-Corrections)** with haptic feedback and a live mode indicator beneath the CTA `[omi-pixel-0xm.5]`.

### Changed
- **Refreshed Architecture & Dataflow Diagrams**: Updated `docs/diagrams/architecture.dot` and `docs/diagrams/dataflow.dot` with the Lustrous Obsidian Slate palette and v0.4.0 pipeline (ForegroundService, disk PCM/WAV upload queue, Bearer-header `/api/live`, orphan PCM recovery, Gemini 4 Hydrogen default summary, and Lustrous Web/Mobile UI) and regenerated `.webp` assets `[omi-pixel-0wl]`.

### Fixed
- **Narrow-Screen HomeScreen Overflow**: Wrapped and shortened the Start Conversation mode caption (`Mode: Verbatim/Smart • Hold to switch`), constrained HomeScreen header/device rows with ellipsis, and made the live mode bottom sheet scrollable for zero overflow at 360dp width `[omi-pixel-qhm]`.

## [0.3.4] - 2026-11-23

### Added
- **Gemini 4 Hydrogen Summary Model & Settings Selector**: Switched default `SUMMARY_MODEL` to `gemini-4-hydrogen` (`thinkingLevel: LOW` with plain-text guidance), added a **Summary Generation Model** selector in `SettingsScreen` (`Gemini 4 Hydrogen (Default)` / `Gemini 3.8 Flash (Faster)`), and added server-side allowlist validation (`ResolveSummaryModel`) for optional `?summary_model=...` overrides on upload and reprocess endpoints `[omi-pixel-m6s, omi-pixel-na4]`.
- **LiveProxy Orphan PCM Recovery & Session Deletion**: Added a 32 MB-capped fallback PCM buffer in `LiveProxy` that recovers interrupted recordings to GCS WAV and transitions abandoned sessions out of `recording`, plus authenticated `DELETE /api/sessions/{id}` (deleting Firestore doc, segments subcollection via `BulkWriter`, and GCS WAV) exposed in both the Web Review SPA and Flutter `SessionDetailScreen` `[omi_pixel-zhl]`.

### Fixed
- **Auto-Dismiss Diarization SnackBars**: Set `persist: false` and `clearSnackBars()` on action SnackBars in `LiveScreen` and `HomeScreen` so background diarization notifications auto-dismiss cleanly after 5 seconds instead of staying pinned.

### Security
- **Eliminated Firebase JWT Leak in `/api/live` Query String**: Moved Firebase ID token authentication on `/api/live` from `?access_token=<jwt>` to the `Authorization: Bearer` WebSocket upgrade header in `GeminiLiveService` and removed query-string token acceptance in `service/auth.go` so JWTs are never logged in Cloud Run HTTP request logs `[omi_pixel-p4l]`.

## [0.3.3] - 2026-11-23

### Added
- **Non-Blocking Background Diarization & Auto-Refresh**: Stopping a recording now finalizes the local WAV and returns immediately to `HomeScreen` while audio uploads and diarizes in the background (keeping the Android foreground notification active until complete). Added live `DIARIZING` badges, completion SnackBar with `"View"` action, auto-polling in `SessionDetailScreen` and the Web Review SPA, optional `?async=true` (`202 Accepted` with graceful shutdown drain) on `POST /api/sessions/{id}/audio`, and `POST /api/sessions/{id}/reprocess` for retrying stored GCS audio `[omi-pixel-6hb.2, omi-pixel-6hb.3]`.
- **Disk-Backed PCM/WAV Persistence & Retryable Upload Queue**: Added `RecordingFileStore` to stream decoded PCM chunks directly to `<ApplicationDocumentsDirectory>/omi_recordings` (removing unbounded RAM buffering), finalize durable WAVs on stop, recover orphaned `.pcm` files on startup, keep WAVs on disk until HTTP `200`/`202`, and expose one-tap **Retry Upload** banners in `HomeScreen` and `SessionDetailScreen` `[omi_pixel-2er]`.
- **Active vs. Idle Recording UX, Minimize Flow & Battery Check**: Updated `HomeScreen` to show an active **"Recording in Progress"** banner with live timer and **"Return to Live Recording"** CTA while recording, added a **Minimize (keep recording)** flow in `LiveScreen`, wired Android notification taps directly back to `LiveScreen` (`/live`), and added an Android battery-optimization status check in `SettingsScreen` `[omi-pixel-6hb.1]`.

### Fixed
- **LiveScreen Back Guard, BLE Disconnect Detection & 0-Audio Finalization**: Wrapped `LiveScreen` in `PopScope(canPop: false)` with a 3-way dialog (`Stay` / `Minimize` / `Finish & Diarize`), added `BluetoothDevice.connectionState` disconnect monitoring + live PCM audio health/stall pill in `LiveScreen`, and updated 0-audio `stopRecording()` to persist live segments (`completed`) or mark `failed` via `POST /api/sessions/{id}/segments` so Firestore never stays stuck in `status='recording'` `[omi_pixel-a85]`.
- **Expired Token Upload Recovery**: Added automatic single retry with `forceRefresh: true` on HTTP `401` in `ApiClient.uploadAudioDetailed()` so expired Firebase ID tokens do not cause audio loss after long recordings `[omi_pixel-2er]`.

## [0.3.2] - 2026-11-23

### Fixed
- **Android Background Recording Foreground Service**: Registered `com.pravera.flutter_foreground_task.service.ForegroundService` (`connectedDevice|microphone`, `exported="false"`) in `AndroidManifest.xml`, started the service explicitly with `ForegroundServiceTypes.connectedDevice` at runtime (holding WakeLock + WifiLock without requiring phone `RECORD_AUDIO` for BLE capture), requested notification permission on startup, and surfaced foreground service startup failures via `SessionManager.warningStream` and an inline warning banner in `LiveScreen` instead of swallowing errors `[omi_pixel-2yv]`.

## [0.3.1] - 2026-11-23

### Changed
- **Android Build Toolchain**: Upgraded Kotlin Gradle plugin to `2.4.21` and Android `compileSdk` to `37`.
- **Go & Flutter Dependency Freshness**: Upgraded Go backend modules (`cloud.google.com/go/storage v1.71.0`, `firebase.google.com/go/v4 v4.23.0`, `golang.org/x/oauth2 v0.38.0`, `google.golang.org/api v0.316.0`, `golang.org/x/crypto v0.59.0`, `golang.org/x/net v0.63.0`), Web SPA Firebase JS SDK (`13.4.0`), and Flutter companion dependencies (`firebase_core ^5.2.0`, `firebase_auth ^7.1.0`, `flutter_blue_plus ^2.3.15`).
- **Firestore Segment Persistence & Go Code Health**: Migrated `FirestoreStore.SaveSegments` from deprecated `WriteBatch` to `BulkWriter`, resolved all `golangci-lint` (`errcheck`/`staticcheck`) issues, and modernized Go idioms (`any`, `%q` formatting, and Google Go test failure formatting).

### Security
- **Go Stdlib & Container Hardening**: Raised `service/go.mod` floor from `go 1.26.0` to `go 1.26.10` to enforce patched stdlib resolution under `GOTOOLCHAIN=auto`, upgraded `service/Dockerfile` runtime from `alpine:3.21` to `alpine:3.24` with `apk upgrade --no-cache` in both stages, and added `service/.gcloudignore` for clean Cloud Build source uploads.

## [0.3.0] - 2026-11-01

### Added
- **Settings Version Display & `install-apk` Target**: Added app and Cloud Run backend version readout (`App v0.3.0+3 • Backend v0.3.0`) to `SettingsScreen` and added `make install-apk` target to `Makefile`.

### Changed
- **Vertex AI GA Gemini Models**: Upgraded defaults from preview/deprecated models to latest Vertex AI GA releases (`gemini-3.5-transcribe-live`, `gemini-3.5-transcribe`, and `gemini-3.8-flash`).
- **Dependency Security Upgrades**: Upgraded Go backend to Go 1.26.0 and latest Cloud/Firebase/gRPC/crypto packages, Web SPA Firebase JS SDK to `13.1.0`, and Flutter app dependencies (`firebase_core ^5.1.0`, `firebase_auth ^7.0.1`, `google_sign_in ^7.2.0`, `flutter_blue_plus ^2.3.14`, `flutter_foreground_task ^11.0.3`, `permission_handler ^13.0.2`, `intl ^0.20.3`).
- **Backend Security & Reliability Hardening**: Added session ID validation, `http.MaxBytesReader` request limits, Firestore `SaveSegments` batch chunking, 1MB WebSocket read limits, bounded `NoopAudioStore` FIFO eviction, and filtered out internal `thought` parts in `GeminiClient.generateText`.

### Fixed
- **Device Local Timezone Display**: Converted RFC3339 UTC timestamps (`started_at`, `finished_at`, `created_at`) to local device time via `.toLocal()` in `Session.fromJson` and UI formatters so conversation times render in local time instead of UTC.
- **Multi-Language Auto-Detection in Batch Diarization**: Omitted `languageCodes` when `language == "multi"` in `DiarizeAudio` so Gemini 3.5 Transcribe auto-detects across 85+ spoken languages.
- **BLE Scan Permission Race**: Awaited `requestPermissions()` before starting BLE scan stream in `BleService.scanDevicesStream`.

## [0.2.0] - 2026-08-29

### Added
- **Live Transcription Mode**: Added selector in Flutter app Settings (`Verbatim` vs `Smart`) to toggle real-time disfluency and filler-word removal on Gemini 3.5 Transcribe Live.
- **Live WebSocket Mode & Language Codes**: Updated Cloud Run Go live proxy (`/api/live`) to parse `mode` and `lang` query parameters and inject `inputAudioTranscription` configuration into Vertex AI setup frames.
- **BLE Device Retention & Auto-Reconnect**: Stored last paired Omi Bluetooth device ID and name in local storage (`SharedPreferences`) to enable automatic background reconnection on app launch with home screen visual feedback.
- **Unified Versioning**: Introduced unified semantic versioning across mobile app (`0.2.0+2` in `pubspec.yaml`), Go backend (`service/version.go`, Docker `-ldflags` build injection), and `/api/health` status response.

### Fixed
- **Diarized Turns in Session Detail**: Resolved missing speaker segments in Flutter app by re-fetching full `SessionDetail` via `GET /api/sessions/{id}` upon opening and updating local session cache.
- **Language Code Passthrough**: Fixed live proxy WebSocket setup to map and forward BCP-47 `languageCodes` in the Vertex AI live setup frame.

### Removed
- **Legacy API Key Gate**: Removed obsolete client-side `geminiApiKey` check on conversation start in favor of Cloud Run ADC authentication.

## [0.1.0] - 2026-08-29

_Initial release._

### Added
- Flutter companion app (`app/`) for Google Pixel 11 with BLE Opus audio streaming and decoding.
- Cloud Run Go backend (`service/`) with Vertex AI Live WebSocket proxy (`gemini-3.5-transcribe-live-preview`), batch diarization (`gemini-3.5-transcribe-preview`), title generation (`gemini-3.5-flash-lite`), and summary synthesis (`gemini-3.7-flash`).
- Firebase Authentication with Firestore `authorized_users` allowlist middleware and authenticated Single Page Application (SPA) web review dashboard.
- Google Cloud Storage session audio persistence and streaming playback endpoint (`GET /api/sessions/{id}/audio`).
- Audio playback cards with turn tap-to-seek synchronization on both mobile and web clients.
- Infrastructure automation scripts (`infra/`) and top-level `Makefile`.

[Unreleased]: https://github.com/ghchinoy/omi-pixel/compare/v0.7.0...HEAD
[0.7.0]: https://github.com/ghchinoy/omi-pixel/compare/v0.6.2...v0.7.0
[0.6.2]: https://github.com/ghchinoy/omi-pixel/compare/v0.6.1...v0.6.2
[0.6.1]: https://github.com/ghchinoy/omi-pixel/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/ghchinoy/omi-pixel/compare/v0.5.8...v0.6.0
[0.5.8]: https://github.com/ghchinoy/omi-pixel/compare/v0.5.7...v0.5.8
[0.5.7]: https://github.com/ghchinoy/omi-pixel/compare/v0.5.6...v0.5.7
[0.5.6]: https://github.com/ghchinoy/omi-pixel/compare/v0.5.5...v0.5.6
[0.5.5]: https://github.com/ghchinoy/omi-pixel/compare/v0.5.4...v0.5.5
[0.5.4]: https://github.com/ghchinoy/omi-pixel/compare/v0.5.3...v0.5.4
[0.5.3]: https://github.com/ghchinoy/omi-pixel/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/ghchinoy/omi-pixel/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/ghchinoy/omi-pixel/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/ghchinoy/omi-pixel/compare/v0.4.4...v0.5.0
[0.4.4]: https://github.com/ghchinoy/omi-pixel/compare/v0.4.3...v0.4.4
[0.4.3]: https://github.com/ghchinoy/omi-pixel/compare/v0.4.2...v0.4.3
[0.4.2]: https://github.com/ghchinoy/omi-pixel/compare/v0.4.1...v0.4.2
[0.4.1]: https://github.com/ghchinoy/omi-pixel/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/ghchinoy/omi-pixel/compare/v0.3.4...v0.4.0
[0.3.4]: https://github.com/ghchinoy/omi-pixel/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/ghchinoy/omi-pixel/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/ghchinoy/omi-pixel/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/ghchinoy/omi-pixel/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/ghchinoy/omi-pixel/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/ghchinoy/omi-pixel/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/ghchinoy/omi-pixel/releases/tag/v0.1.0
