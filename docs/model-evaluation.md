# Vertex AI Model Roles, Quality Bars & Evaluation Playbook

This document is the canonical reference for **which Vertex AI model serves each capability** in Omi-Pixel, the **quality bars and acceptance criteria** each capability must meet, and the **recorded benchmark baselines** used to evaluate candidate model upgrades or new capabilities.

---

## 1. Capability-to-Model Matrix

| Capability | Current Default | Approved Alternates (Preference Order) | Vertex Endpoint & API | Thinking Config | Primary Code Touchpoints |
|---|---|---|---|---|---|
| **Live Streaming Transcription** | `gemini-transcribe-live-1` | *(none)* | `us-aiplatform.googleapis.com` (`us.rep`, `v1beta1` Multimodal Live WS) | N/A | `service/live.go`, `service/vertex_auth.go` |
| **Batch Diarization & Smart Pass** | `gemini-transcribe-1` | *(none)* | `us-aiplatform.googleapis.com` (`us.rep`, `v1beta1` Interactions API) | N/A | `service/gemini.go` (`DiarizeAudio`) |
| **Session Title Synthesis** | `gemini-helium` | `gemini-3.5-flash-lite` *(legacy env override)* | `aiplatform.googleapis.com` (`global`, `v1` `generateContent`) | `MINIMAL` *(omitted for legacy)* | `service/gemini.go` (`DefaultTitleModel`, `TitleThinkingLevel`) |
| **Post-Diarization Summary** | `gemini-helium` | 1. `gemini-4-hydrogen`<br>2. `gemini-3.8-flash` | `aiplatform.googleapis.com` (`global`, `v1` `generateContent`) | `MINIMAL` (`gemini-helium`)<br>`LOW` (Hydrogen / 3.x) | `service/gemini.go` (`DefaultSummaryModel`, `allowedSummaryModels`, `SummaryThinkingLevel`), `app/lib/services/settings_service.dart`, `app/lib/ui/settings_screen.dart` |

### Planned / Future Capabilities (Design Quality Bars Ahead of Implementation)
- **Speaker Name Inference (`omi_pixel-z12.4`)**: High-precision structured JSON extraction from diarized turns (`{speaker_id, suggested_name, confidence, evidence_quote}`); must prefer abstaining (`confidence < 0.8`) over guessing.
- **Post-Transcript Analysis Presets (`omi-pixel-bpl`)**: User-selectable presets (e.g., concise summary, action items, meeting decisions, tags); requires deterministic plain-text or strict JSON schema adherence with p50 latency `<= 3.0 s`.
- **Custom Vocabulary Adaptation (`omi-pixel-7mc`)**: Evaluate native speech-adaptation / phrase hints in `gemini-transcribe-1` and `gemini-transcribe-live-1` before falling back to post-pass LLM correction.

---

## 2. Per-Capability Quality Bars & Acceptance Criteria

Every model promotion or new capability spike must satisfy **all hard gates** for its capability before changing defaults:

### A. Live Streaming Transcription (`gemini-transcribe-live-1`)
- **Latency:** First interim token `< 1.0 s` after speech onset over Cloud Run WebSocket proxy.
- **Continuity:** Clean 9-minute proactive session rotation and VAD quiet-period handling (no spurious hallucinated text during Omi CV1 hardware silence).
- **Mode fidelity:** Distinct **Verbatim** (literal) vs **Smart** (inline disfluency/self-correction cleanup) output.

### B. Batch Diarization & Smart Transcript (`gemini-transcribe-1`)
- **GCS URI support:** Accepts `gs://` 16 kHz mono WAV URI directly via Interactions API without downloading audio bytes into Cloud Run RAM (`StatWAV` pre-check).
- **Speaker separation & timestamps:** Produces valid speaker IDs (`Speaker 1`, `Speaker 2`, …) and monotonic word-level `start_offset` / `end_offset` for tap-to-seek playback.
- **Parallel Smart pass:** When `mode=smart`, completes concurrently with diarization and returns clean prose without dropping substantive decisions or self-corrections.

### C. Session Title Synthesis (`DefaultTitleModel`)
- **Word budget:** Strictly **3 to 6 words**, no surrounding quotes, no preamble (`"Title:"`).
- **Specificity:** Names concrete subjects/artifacts from the conversation (e.g., `"Cloud Run and Web Share Release"` rather than `"Upcoming Release and Feature Planning"`).
- **Latency & cost:** p50 **`<= 1.2 s`** (finishes well inside the concurrent summary pass so it adds **0 ms** to end-to-end wall-clock time) and **`0` thinking tokens**.

### D. Post-Diarization Summary (`DefaultSummaryModel`)
- **Format discipline (Hard Gate):** **0% markdown violations** across the eval suite (no `**bold**`, bullets `-`/`*`, headings `#`, or backticks `` ` ``) — summaries render as plain text in both Flutter and the Web SPA.
- **Length discipline:** **2 to 4 sentences**; short/fragmentary clips (`< 25` words) must be summarized cleanly in 1–2 sentences without fabricating extra takeaways.
- **Factual & self-correction fidelity (Hard Gate):**
  - Honors spoken self-corrections (e.g., *"Walgreens, actually make that CVS"* → reports CVS).
  - Filters out off-topic tangents while retaining concrete decisions, owners, deadlines, and technical version/behavior details.
  - Prioritizes `Cleaned Smart Transcript` wording when present alongside speaker turns.
- **Latency & token budget:** Mean latency **`<= 2.5 s`** on `global` endpoint; thinking tokens minimized (`0` preferred when quality holds, explicit `thinkingLevel` always set so model defaults cannot silently inflate latency/cost).
- **Backward compatibility:** Existing user selections in `SettingsService.supportedSummaryModels` (`gemini-4-hydrogen`, `gemini-3.8-flash`) remain allowlisted in `service/gemini.go` and ordered newest-to-oldest (**Helium → Hydrogen → 3.x**).

---

## 3. Canonical Evaluation Protocol

When a new Vertex AI model becomes available, benchmark it against the current default using **4 canonical transcript shapes** (2 runs each = 8 calls per model configuration) with the exact prompts from `service/gemini.go`:

1. **`1_short_memo` (~60–80 words):** Solo voice memo with filler words and an explicit mid-sentence self-correction (tests self-correction fidelity).
2. **`2_smart_tech_sync` (~250–350 words):** Combined `Cleaned Smart Transcript` + `Speaker-Labeled Transcript` (exact `synthesisSource` format) with named owners, metrics, and deadlines (tests Smart+speaker synthesis).
3. **`3_three_speaker_meeting` (~400–650 words):** Multi-speaker discussion containing an explicit off-topic tangent, technical version numbers, two locked action items, and one deferred item (tests noise filtering & detail retention).
4. **`4_tiny_fragment` (~15–25 words):** Brief microphone/audio check with no substantive decisions (tests anti-hallucination & anti-padding discipline).

Record:
- **Endpoint availability** (`global` vs regional `us-central1` / `us`)
- **Latency** (min / p50 / mean / max ms)
- **Token breakdown** (`promptTokenCount`, `candidatesTokenCount`, `thoughtsTokenCount`)
- **Hard-gate compliance** (markdown violation count, sentence count range, word count for titles)
- **Side-by-side qualitative inspection** of all 4 outputs

---

## 4. Recorded Benchmark Baselines

### 2026-12-25 — `gemini-helium` vs `gemini-4-hydrogen` / `gemini-3.8-flash` / `gemini-3.5-flash-lite` (`omi-pixel-kcm`)

- **Project / Endpoint:** `generative-bazaar-001` on `global` (`aiplatform.googleapis.com/v1`; `us-central1` returned HTTP 404 for `gemini-helium`).
- **Outcome:** **Promoted `gemini-helium` (`thinkingLevel: "MINIMAL"`)** to both `DefaultSummaryModel` and `DefaultTitleModel`. Kept `gemini-4-hydrogen` (`LOW`) and `gemini-3.8-flash` (`LOW`) as selectable summary alternates.

#### Summary Results (4 canonical cases)

| Model & `thinkingLevel` | Mean | p50 | Min – Max | Avg Out Tok | Avg Thought Tok | MD Violations | Sentences |
|---|---:|---:|---|---:|---:|:---:|:---:|
| **`gemini-helium` (`MINIMAL`)** | **1.32 s** | **1.20 s** | 1.12 – 1.76 s | 97.5 | **0** | **0** | 2–4 |
| `gemini-helium` (`LOW`) | 2.49 s | 2.58 s | 1.09 – 4.97 s | 100.1 | 237.4 | 0 | 2–4 |
| `gemini-3.8-flash` (`LOW`) | 2.46 s | 2.27 s | 1.82 – 4.57 s | 82.2 | 0 | 0 | 3–4 |
| `gemini-4-hydrogen` (`LOW`) | 3.87 s | 3.34 s | 2.70 – 6.62 s | 92.5 | 468.4 | 0 | 2–4 |
| `gemini-helium` *(omitted)* | 5.01 s | 4.40 s | 2.75 – 8.36 s | 110.0 | 659.0 | 0 | 3–4 |

#### Title Results

| Model & `thinkingLevel` | Latency | Avg Thought Tok | Qualitative Verdict |
|---|---:|---:|---|
| `gemini-3.5-flash-lite` *(omitted)* | `~0.81 s` | 0 | Fast, occasionally generic (`"Upcoming Release and Feature Planning"`) |
| **`gemini-helium` (`MINIMAL`)** | **`~0.83 s`** | **0** | Same latency, 0 thinking tokens, notably sharper (`"Cloud Run and Web Share Release"`, `"Lapel Microphone Audio Test"`) |
| `gemini-helium` *(omitted)* | `~3.82 s` | 530.5 | Unnecessary reasoning overhead — always pass `MINIMAL` |
