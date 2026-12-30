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
- **Backend Service (`service/`)**: Go HTTP & WebSocket service deployed on Google Cloud Run. Proxies live audio to Vertex AI Multimodal Live WebSocket (`us.rep` `v1beta1`) and performs Gemini Transcribe 1 batch diarization (`gemini-transcribe-1`) via the Vertex AI Enterprise Interactions API (`us.rep` `v1beta1`) with native speaker diarization, persists sessions to Firestore, serves a responsive Web Review UI, and optionally exposes a read-only MCP server (`/mcp` & `/sse` via `mcpkit`, `service/mcp.go`, `service/mcp_tokens.go`) gated by `MCP_ENABLED=true` with per-user SHA-256 Personal Access Tokens (`mcp_tokens`).
- **Infrastructure (`infra/`)**: Shell automation for GCP project enablement, Firestore provisioning, Artifact Registry, and Cloud Run deployment.

## Code Standards
- Keep dependencies lean and minimal.
- Mobile app uses standard Firebase Auth & Google Sign-In for access tokens; zero Firestore/Storage client SDKs on device.
- Go backend uses standard library HTTP routing, official `cloud.google.com/go/firestore`, `cloud.google.com/go/storage`, and `firebase.google.com/go/v4` SDKs.

## Upstream Stewardship (`BasedHardware/omi`)
- Separate **inbound operational watch** (tracking upstream firmware releases, OTA gates, and BLE GATT changes under beads epic `omi-pixel-dkd` for this repo) from **outbound community contributions** (see `docs/developer-guide.md` §9).
- Before commenting on or proposing work for any `BasedHardware/omi` issue, always check open PRs (`gh pr list --repo BasedHardware/omi --state open --search "<issue>"`) and the issue timeline API (`/repos/BasedHardware/omi/issues/<n>/timeline`) — `gh issue view` omits linked PR cross-references.
- Hold a high signal-to-noise bar: prioritize empirically verified **hardware/firmware/BLE** findings at the shared boundary, prefer hardware-QA offers or issue-first discussions over unsolicited PRs, and never present Omi-Pixel-only metrics as official Omi app numbers.

## Issue Tracking

This project uses **bd (beads)** for issue tracking (requires `bd >= 1.4.1` and `dolt >= 2.6.0`).
Run `bd prime` for workflow context, or install hooks (`bd hooks install`) for auto-injection.

**Quick reference:**
- `bd ready` - Find unblocked work
- `bd create "Title" --type task --priority 2` - Create issue
- `bd close <id>` - Complete work
- `bd dolt pull` / `bd dolt push` - Sync Dolt history via GitHub `refs/dolt/data`
- `bd export -o .beads/issues.jsonl` - Keep git-tracked JSONL aligned with Dolt

**Dolt (`refs/dolt/data`) Hygiene:**
- **Fresh clones:** Run `bd bootstrap` (never `bd init`) so the clone adopts the existing `refs/dolt/data` history instead of creating a divergent root (`no common ancestor`).
- **Sync discipline:** Pull (`bd dolt pull`) before editing on another clone; after a batch of writes, run `bd export -o .beads/issues.jsonl` before committing and `bd dolt push` to publish Dolt commits.
- **Schema upgrades:** Only **one** designated machine applies schema migrations (`bd migrate schema --force && bd migrate --force && bd dolt push`). All other clones upgrade `bd` and run `bd dolt pull` (never `--force` on a second clone).
- **Hook & working-tree safety:** Commit important untracked files before running git commands that trigger `bd` hooks, and export `BEADS_HOOK_TIMEOUT=120` in your shell profile. Never commit `.beads/dolt/`, `.beads/backup/`, `.beads/dolt-server.*`, or `.beads/.beads-credential-key`.
- **Lock contention recovery:** If `bd dolt start` reports `database "dolt" is locked by another dolt process`, stop only the `dolt sql-server` whose CWD is this repo's `.beads/dolt` (never blanket-kill across projects), remove `.beads/dolt-server.*`, and run `bd dolt start` immediately before any other `bd` command.
- **Expected `bd doctor` warning:** `Dolt Remote vs Git Origin` is expected while intentionally syncing Dolt via GitHub `refs/dolt/data`. Do not run `bd dolt remote remove origin` or set `dolt.local-only=true` unless migrating off `refs/dolt/data`.

For full workflow details: `bd prime`
