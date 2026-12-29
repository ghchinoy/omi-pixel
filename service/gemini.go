package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultTitleModel is the default Vertex AI model used for concise session titles.
	DefaultTitleModel = "gemini-helium"
	// DefaultSummaryModel is the default Vertex AI model used for post-diarization summaries.
	DefaultSummaryModel = "gemini-helium"
)

var allowedSummaryModels = map[string]bool{
	"gemini-helium":     true,
	"gemini-4-hydrogen": true,
	"gemini-3.8-flash":  true,
}

// TitleThinkingLevel returns the Vertex AI thinkingLevel for title synthesis.
// gemini-helium uses MINIMAL (~830ms, 0 thinking tokens) while legacy models omit thinkingConfig.
func TitleThinkingLevel(model string) string {
	if strings.TrimSpace(model) == "gemini-helium" {
		return "MINIMAL"
	}
	return ""
}

// SummaryThinkingLevel returns the Vertex AI thinkingLevel for post-diarization summaries.
// gemini-helium uses MINIMAL (~1.3s, 0 thinking tokens) while Hydrogen and 3.x models use LOW.
func SummaryThinkingLevel(model string) string {
	if strings.TrimSpace(model) == "gemini-helium" {
		return "MINIMAL"
	}
	return "LOW"
}

// ResolveSummaryModel returns requested if it is on the allowlist, otherwise fallback.
func ResolveSummaryModel(requested, fallback string) string {
	clean := strings.TrimSpace(requested)
	if allowedSummaryModels[clean] {
		return clean
	}
	return fallback
}

// NormalizeTranscriptionMode normalizes a transcription mode string to "smart" or "verbatim".
func NormalizeTranscriptionMode(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), "smart") {
		return "smart"
	}
	return "verbatim"
}

type GeminiClient struct {
	vertexAuth         *VertexAuth
	projectID          string
	location           string
	transcribeLocation string
	transcribeModel    string
	titleModel         string
	summaryModel       string
	httpClient         *http.Client
}

func NewGeminiClient(auth *VertexAuth, projectID, location, transcribeModel, titleModel, summaryModel string) *GeminiClient {
	if location == "" {
		location = "global"
	}
	if transcribeModel == "" {
		transcribeModel = "gemini-transcribe-1"
	}
	if titleModel == "" {
		titleModel = DefaultTitleModel
	}
	if summaryModel == "" {
		summaryModel = DefaultSummaryModel
	}
	txLoc := location
	if UsesInteractionsAPI(transcribeModel) {
		txLoc = "us"
	}
	return &GeminiClient{
		vertexAuth:         auth,
		projectID:          projectID,
		location:           location,
		transcribeLocation: txLoc,
		transcribeModel:    transcribeModel,
		titleModel:         titleModel,
		summaryModel:       summaryModel,
		httpClient: &http.Client{
			Timeout: 240 * time.Second, // Long timeout for large audio files
		},
	}
}

// SetTranscribeLocation overrides the Vertex AI location used for transcription requests
// (e.g., "us" for Enterprise gemini-transcribe-1 Interactions API).
func (g *GeminiClient) SetTranscribeLocation(loc string) {
	if clean := strings.TrimSpace(loc); clean != "" {
		g.transcribeLocation = clean
	}
}

type DiarizedResult struct {
	Title           string    `json:"title"`
	Summary         string    `json:"summary"`
	SmartTranscript string    `json:"smart_transcript,omitempty"`
	Segments        []Segment `json:"segments"`
}

type vertexGenerateRequest struct {
	Contents         []vertexContent         `json:"contents"`
	GenerationConfig *vertexGenerationConfig `json:"generationConfig,omitempty"`
}

type vertexContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []vertexPart `json:"parts"`
}

type vertexPart struct {
	Text       string            `json:"text,omitempty"`
	InlineData *vertexInlineData `json:"inlineData,omitempty"`
	FileData   *vertexFileData   `json:"fileData,omitempty"`
}

type vertexInlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type vertexFileData struct {
	MimeType string `json:"mimeType"`
	FileURI  string `json:"fileUri"`
}

type vertexGenerationConfig struct {
	AudioTranscriptionConfig *vertexAudioTranscriptionConfig `json:"audioTranscriptionConfig,omitempty"`
}

type vertexAudioTranscriptionConfig struct {
	Diarization   bool     `json:"diarization"`
	WordTimestamp bool     `json:"wordTimestamp"`
	LanguageCodes []string `json:"languageCodes,omitempty"`
	Mode          string   `json:"mode,omitempty"`
}

type vertexGenerateResponse struct {
	Candidates []struct {
		Content struct {
			Role  string `json:"role"`
			Parts []struct {
				Text               string `json:"text"`
				AudioTranscription *struct {
					Text         string `json:"text"`
					SpeakerLabel string `json:"speakerLabel"`
					Words        []struct {
						Word        string `json:"word"`
						StartOffset string `json:"startOffset"`
						EndOffset   string `json:"endOffset"`
					} `json:"words"`
				} `json:"audioTranscription"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error,omitempty"`
}

// DiarizeAudio performs Vertex AI Gemini 3.5 Transcribe audio transcription & speaker diarization,
// accepting either a gcsURI (gs://bucket/path) or raw WAV bytes (inlineData fallback),
// followed by AI title (default: gemini-helium) and optional AI summary (default: gemini-helium).
// When transcriptionMode is "smart", a parallel standalone batch SMART pass runs alongside
// diarization (since Vertex AI mode=SMART is incompatible with diarization/wordTimestamp).
func (g *GeminiClient) DiarizeAudio(ctx context.Context, audioWavBytes []byte, gcsURI string, language string, generateSummary bool, summaryModelOverride string, transcriptionMode string) (*DiarizedResult, error) {
	if g.vertexAuth == nil {
		return nil, fmt.Errorf("vertex auth credentials not initialized")
	}
	if g.projectID == "" {
		return nil, fmt.Errorf("GOOGLE_CLOUD_PROJECT is not configured")
	}

	token, err := g.vertexAuth.Token(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain vertex oauth token: %w", err)
	}

	var langCodes []string
	cleanLang := strings.TrimSpace(language)
	if cleanLang == "" {
		langCodes = []string{"en-US"}
	} else if !strings.EqualFold(cleanLang, "multi") {
		langCodes = []string{mapLanguageToBCP47(cleanLang)}
	}

	useInteractions := UsesInteractionsAPI(g.transcribeModel)
	var interactionsAudio interactionsAudioInput
	var audioPart vertexPart
	if useInteractions {
		interactionsAudio = buildInteractionsAudioInput(gcsURI, audioWavBytes)
	} else {
		audioPart = buildAudioPart(gcsURI, audioWavBytes)
	}

	// Launch parallel standalone SMART pass when session was recorded in Smart mode.
	// Use a dedicated child context + WaitGroup so any early primary failure cancels
	// the outbound Vertex AI Smart request immediately without leaking a goroutine.
	type smartOut struct {
		text string
		err  error
	}
	var (
		smartCh chan smartOut
		smartWg sync.WaitGroup
	)
	smartCtx, cancelSmart := context.WithCancel(ctx)
	defer func() {
		cancelSmart()
		smartWg.Wait()
	}()
	if NormalizeTranscriptionMode(transcriptionMode) == "smart" {
		smartCh = make(chan smartOut, 1)
		smartWg.Add(1)
		go func() {
			defer smartWg.Done()
			var text string
			var sErr error
			if useInteractions {
				text, sErr = g.transcribeInteractionsSmart(smartCtx, token, interactionsAudio)
			} else {
				text, sErr = g.transcribeSmart(smartCtx, token, audioPart)
			}
			smartCh <- smartOut{text: text, err: sErr}
		}()
	}

	var segments []Segment
	var fullTranscript strings.Builder

	if useInteractions {
		var iErr error
		var plainText string
		segments, plainText, iErr = g.transcribeInteractions(ctx, token, interactionsAudio, langCodes)
		if iErr != nil {
			return nil, iErr
		}
		fullTranscript.WriteString(plainText)
	} else {
		reqBody := vertexGenerateRequest{
			Contents: []vertexContent{
				{
					Role:  "user",
					Parts: []vertexPart{audioPart},
				},
			},
			GenerationConfig: &vertexGenerationConfig{
				AudioTranscriptionConfig: &vertexAudioTranscriptionConfig{
					Diarization:   true,
					WordTimestamp: true,
					LanguageCodes: langCodes,
				},
			},
		}

		payloadBytes, err := json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal vertex request: %w", err)
		}

		endpoint := VertexBatchRESTURL(g.projectID, g.location, g.transcribeModel)

		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payloadBytes))
		if err != nil {
			return nil, fmt.Errorf("failed to create http request: %w", err)
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+token)

		resp, err := g.httpClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("vertex http request failed: %w", err)
		}
		defer func() { _ = resp.Body.Close() }()

		respBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read vertex response body: %w", err)
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("vertex api error (HTTP %d): %s", resp.StatusCode, string(respBytes))
		}

		var vResp vertexGenerateResponse
		if err := json.Unmarshal(respBytes, &vResp); err != nil {
			return nil, fmt.Errorf("failed to parse vertex json response: %w", err)
		}

		if vResp.Error != nil {
			return nil, fmt.Errorf("vertex error: %s (code %d)", vResp.Error.Message, vResp.Error.Code)
		}

		if len(vResp.Candidates) == 0 || len(vResp.Candidates[0].Content.Parts) == 0 {
			return nil, fmt.Errorf("no transcription candidates returned by vertex")
		}

		currentOffset := 0.0

		for _, part := range vResp.Candidates[0].Content.Parts {
			var text string
			var rawSpeaker string
			var startSec, endSec float64

			if part.AudioTranscription != nil {
				text = strings.TrimSpace(part.AudioTranscription.Text)
				rawSpeaker = part.AudioTranscription.SpeakerLabel

				words := part.AudioTranscription.Words
				if len(words) > 0 {
					startSec = ParseOffsetSeconds(words[0].StartOffset)
					endSec = ParseOffsetSeconds(words[len(words)-1].EndOffset)
					if endSec < startSec {
						endSec = startSec + 1.0
					}
					currentOffset = endSec
				} else {
					startSec = currentOffset
					endSec = currentOffset + 2.0
					currentOffset = endSec
				}
			}

			if text == "" {
				text = strings.TrimSpace(part.Text)
			}

			if text == "" {
				continue
			}

			speakerLabel, speakerID := ParseSpeakerLabel(rawSpeaker)

			segments = append(segments, Segment{
				Speaker:   speakerLabel,
				SpeakerID: speakerID,
				Text:      text,
				Start:     startSec,
				End:       endSec,
			})

			if fullTranscript.Len() > 0 {
				fullTranscript.WriteString(" ")
			}
			fullTranscript.WriteString(text)
		}
	}

	// Build speaker-labeled transcript text for title & summary generation
	var speakerFormatted strings.Builder
	for _, seg := range segments {
		fmt.Fprintf(&speakerFormatted, "%s: %s\n", seg.Speaker, seg.Text)
	}
	transcriptBody := strings.TrimSpace(speakerFormatted.String())

	// Collect parallel Smart transcript if requested
	smartTranscript := ""
	if smartCh != nil {
		res := <-smartCh
		if res.err != nil {
			log.Printf("[GeminiClient] Parallel Smart transcription pass failed: %v", res.err)
		} else {
			smartTranscript = strings.TrimSpace(res.text)
		}
	}

	// Prefer Smart-corrected prose as primary reference for title/summary when available
	synthesisSource := transcriptBody
	if smartTranscript != "" {
		synthesisSource = fmt.Sprintf("Cleaned Smart Transcript (final self-corrected wording):\n%s\n\nSpeaker-Labeled Transcript:\n%s", smartTranscript, transcriptBody)
	}

	// 1 & 2. Generate Title (default: gemini-helium) and optional Summary (default: gemini-helium) concurrently
	title := ""
	summary := ""
	effectiveSummaryModel := ResolveSummaryModel(summaryModelOverride, g.summaryModel)

	var synthWg sync.WaitGroup
	if synthesisSource != "" && g.titleModel != "" {
		synthWg.Add(1)
		go func() {
			defer synthWg.Done()
			t, err := g.generateText(ctx, g.titleModel, buildTitlePrompt(synthesisSource), TitleThinkingLevel(g.titleModel))
			if err != nil || t == "" {
				log.Printf("[GeminiClient] Title generation with %s failed: %v", g.titleModel, err)
				return
			}
			title = strings.Trim(t, `"'`)
		}()
	}

	if generateSummary && synthesisSource != "" && effectiveSummaryModel != "" {
		synthWg.Add(1)
		go func() {
			defer synthWg.Done()
			s, err := g.generateText(ctx, effectiveSummaryModel, buildSummaryPrompt(synthesisSource), SummaryThinkingLevel(effectiveSummaryModel))
			if err != nil || s == "" {
				log.Printf("[GeminiClient] Summary generation with %s failed: %v", effectiveSummaryModel, err)
				return
			}
			summary = s
		}()
	}

	synthWg.Wait()

	if title == "" {
		fallbackSource := fullTranscript.String()
		if smartTranscript != "" {
			fallbackSource = smartTranscript
		}
		title = deriveTitleFromTranscript(fallbackSource)
	}

	return &DiarizedResult{
		Title:           title,
		Summary:         summary,
		SmartTranscript: smartTranscript,
		Segments:        segments,
	}, nil
}

func buildTitlePrompt(transcript string) string {
	return fmt.Sprintf("Read this conversation transcript and return ONLY a concise 3 to 6 word title summarizing the topic. No quotes, no intro.\n\n%s", transcript)
}

func buildSummaryPrompt(transcript string) string {
	return fmt.Sprintf("Provide a clear, concise 2 to 4 sentence summary of the key discussion points and takeaways from this conversation transcript. Plain text only, no markdown formatting or backticks.\n\n%s", transcript)
}

// SummarizeTranscript performs lightweight text-only title and summary synthesis on an
// existing transcript without touching audio or Cloud Storage.
// Title generation falls back to deriveTitleFromTranscript on failure; summary generation
// failure cancels any in-flight title request and returns an error.
func (g *GeminiClient) SummarizeTranscript(ctx context.Context, transcript string, summaryModelOverride string) (string, string, error) {
	if g == nil {
		return "", "", fmt.Errorf("gemini client is not configured")
	}
	if g.vertexAuth == nil {
		return "", "", fmt.Errorf("vertex auth credentials not initialized")
	}
	if g.projectID == "" {
		return "", "", fmt.Errorf("GOOGLE_CLOUD_PROJECT is not configured")
	}
	cleanTranscript := strings.TrimSpace(transcript)
	if cleanTranscript == "" {
		return "", "", fmt.Errorf("transcript is empty")
	}

	effectiveTitleModel := strings.TrimSpace(g.titleModel)
	if effectiveTitleModel == "" {
		effectiveTitleModel = DefaultTitleModel
	}
	effectiveSummaryModel := ResolveSummaryModel(summaryModelOverride, strings.TrimSpace(g.summaryModel))
	if effectiveSummaryModel == "" {
		effectiveSummaryModel = DefaultSummaryModel
	}

	synthCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		title      string
		summary    string
		summaryErr error
		wg         sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		t, err := g.generateText(synthCtx, effectiveTitleModel, buildTitlePrompt(cleanTranscript), TitleThinkingLevel(effectiveTitleModel))
		if err != nil || strings.TrimSpace(t) == "" {
			log.Printf("[GeminiClient] Resummarize title generation with %s failed: %v", effectiveTitleModel, err)
			return
		}
		title = strings.TrimSpace(strings.Trim(strings.TrimSpace(t), `"'`))
	}()

	go func() {
		defer wg.Done()
		s, err := g.generateText(synthCtx, effectiveSummaryModel, buildSummaryPrompt(cleanTranscript), SummaryThinkingLevel(effectiveSummaryModel))
		if err != nil {
			log.Printf("[GeminiClient] Resummarize summary generation with %s failed: %v", effectiveSummaryModel, err)
			summaryErr = err
			cancel()
			return
		}
		s = strings.TrimSpace(s)
		if s == "" {
			summaryErr = fmt.Errorf("empty summary returned by %s", effectiveSummaryModel)
			cancel()
			return
		}
		summary = s
	}()

	wg.Wait()

	if summaryErr != nil {
		return "", "", fmt.Errorf("summary generation with %s failed: %w", effectiveSummaryModel, summaryErr)
	}
	if title == "" {
		title = deriveTitleFromTranscript(cleanTranscript)
	}
	return title, summary, nil
}

// transcribeSmart runs a standalone batch gemini-3.5-transcribe pass in mode=SMART
// (with diarization=false, wordTimestamp=false, and omitted languageCodes as required by Vertex AI).
// Interactions API request/response types for Enterprise gemini-transcribe-1.
type interactionsCreateRequest struct {
	Model            string                        `json:"model"`
	Input            []interactionsAudioInput      `json:"input"`
	Store            bool                          `json:"store"`
	GenerationConfig *interactionsGenerationConfig `json:"generation_config,omitempty"`
}

type interactionsAudioInput struct {
	Type     string `json:"type"`
	MimeType string `json:"mime_type"`
	URI      string `json:"uri,omitempty"`
	Data     string `json:"data,omitempty"`
}

type interactionsGenerationConfig struct {
	TranscriptionConfig *interactionsTranscriptionConfig `json:"transcription_config,omitempty"`
}

type interactionsTranscriptionConfig struct {
	LanguageCodes []string                   `json:"language_codes,omitempty"`
	Mode          *interactionsTranscribeMod `json:"mode,omitempty"`
}

type interactionsTranscribeMod struct {
	Type                   string   `json:"type"`
	DiarizationMode        string   `json:"diarization_mode,omitempty"`
	TimestampGranularities []string `json:"timestamp_granularities,omitempty"`
}

type interactionsWordAnnotation struct {
	Type        string `json:"type"`
	Text        string `json:"text"`
	StartOffset string `json:"start_offset"`
	EndOffset   string `json:"end_offset"`
	Speaker     string `json:"speaker"`
}

type interactionsContentItem struct {
	Type        string                       `json:"type"`
	Text        string                       `json:"text"`
	Annotations []interactionsWordAnnotation `json:"annotations,omitempty"`
}

type interactionsResponse struct {
	Status string `json:"status"`
	Steps  []struct {
		Type    string                    `json:"type"`
		Content []interactionsContentItem `json:"content"`
	} `json:"steps"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func buildInteractionsAudioInput(gcsURI string, audioWavBytes []byte) interactionsAudioInput {
	if gcsURI != "" && strings.HasPrefix(gcsURI, "gs://") {
		return interactionsAudioInput{
			Type:     "audio",
			MimeType: "audio/wav",
			URI:      gcsURI,
		}
	}
	return interactionsAudioInput{
		Type:     "audio",
		MimeType: "audio/wav",
		Data:     base64.StdEncoding.EncodeToString(audioWavBytes),
	}
}

func (g *GeminiClient) callInteractions(ctx context.Context, token string, reqBody interactionsCreateRequest) (*interactionsResponse, error) {
	pr, pw := io.Pipe()
	defer func() { _ = pr.Close() }()

	go func() {
		if encErr := json.NewEncoder(pw).Encode(reqBody); encErr != nil {
			_ = pw.CloseWithError(fmt.Errorf("failed to marshal interactions request: %w", encErr))
			return
		}
		_ = pw.Close()
	}()

	endpoint := VertexInteractionsURL(g.projectID, g.transcribeLocation)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, pr)
	if err != nil {
		return nil, fmt.Errorf("failed to create interactions http request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := g.httpClient.Do(httpReq)
	_ = pr.Close()
	if err != nil {
		return nil, fmt.Errorf("vertex interactions http request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read interactions response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("vertex interactions api error (HTTP %d): %s", resp.StatusCode, string(respBytes))
	}

	var iResp interactionsResponse
	if err := json.Unmarshal(respBytes, &iResp); err != nil {
		return nil, fmt.Errorf("failed to parse interactions json response: %w", err)
	}
	if iResp.Error != nil {
		return nil, fmt.Errorf("vertex interactions error: %s (code %d)", iResp.Error.Message, iResp.Error.Code)
	}
	if iResp.Status != "" && iResp.Status != "completed" {
		return nil, fmt.Errorf("vertex interactions did not complete (status=%q)", iResp.Status)
	}
	return &iResp, nil
}

// ParseInteractionsSegments converts a gemini-transcribe-1 Interactions API response
// into speaker-diarized Segments and the concatenated plain transcript.
func ParseInteractionsSegments(iResp *interactionsResponse) ([]Segment, string) {
	if iResp == nil {
		return nil, ""
	}
	var segments []Segment
	var fullTranscript strings.Builder
	currentOffset := 0.0

	for _, step := range iResp.Steps {
		if step.Type != "" && step.Type != "model_output" {
			continue
		}
		for _, item := range step.Content {
			var wordAnns []interactionsWordAnnotation
			for _, ann := range item.Annotations {
				if ann.Type == "word_info" {
					wordAnns = append(wordAnns, ann)
				}
			}

			if len(wordAnns) == 0 {
				text := strings.TrimSpace(item.Text)
				if text == "" {
					continue
				}
				startSec := currentOffset
				endSec := currentOffset + 2.0
				currentOffset = endSec
				segments = append(segments, Segment{
					Speaker:   "Speaker 1",
					SpeakerID: 0,
					Text:      text,
					Start:     startSec,
					End:       endSec,
				})
				if fullTranscript.Len() > 0 {
					fullTranscript.WriteString(" ")
				}
				fullTranscript.WriteString(text)
				continue
			}

			// Group contiguous word_info annotations by speaker
			type spkRun struct {
				rawSpeaker string
				words      []string
				startSec   float64
				endSec     float64
			}
			var runs []spkRun
			for _, w := range wordAnns {
				wText := strings.TrimSpace(w.Text)
				if wText == "" {
					continue
				}
				wStart := ParseOffsetSeconds(w.StartOffset)
				wEnd := ParseOffsetSeconds(w.EndOffset)
				if wEnd < wStart {
					wEnd = wStart + 0.2
				}
				if len(runs) > 0 && runs[len(runs)-1].rawSpeaker == w.Speaker {
					last := &runs[len(runs)-1]
					last.words = append(last.words, wText)
					if wEnd > last.endSec {
						last.endSec = wEnd
					}
				} else {
					runs = append(runs, spkRun{
						rawSpeaker: w.Speaker,
						words:      []string{wText},
						startSec:   wStart,
						endSec:     wEnd,
					})
				}
			}

			for idx, run := range runs {
				text := strings.Join(run.words, " ")
				// When the entire content item belongs to a single speaker, prefer item.Text
				// to preserve exact punctuation and spacing emitted by the model.
				if len(runs) == 1 && idx == 0 && strings.TrimSpace(item.Text) != "" {
					text = strings.TrimSpace(item.Text)
				}
				if text == "" {
					continue
				}
				speakerLabel, speakerID := ParseSpeakerLabel(run.rawSpeaker)
				if run.endSec > currentOffset {
					currentOffset = run.endSec
				}
				segments = append(segments, Segment{
					Speaker:   speakerLabel,
					SpeakerID: speakerID,
					Text:      text,
					Start:     run.startSec,
					End:       run.endSec,
				})
				if fullTranscript.Len() > 0 {
					fullTranscript.WriteString(" ")
				}
				fullTranscript.WriteString(text)
			}
		}
	}

	return segments, fullTranscript.String()
}

func (g *GeminiClient) transcribeInteractions(ctx context.Context, token string, audioInput interactionsAudioInput, langCodes []string) ([]Segment, string, error) {
	reqBody := interactionsCreateRequest{
		Model: g.transcribeModel,
		Input: []interactionsAudioInput{audioInput},
		Store: false,
		GenerationConfig: &interactionsGenerationConfig{
			TranscriptionConfig: &interactionsTranscriptionConfig{
				LanguageCodes: langCodes,
				Mode: &interactionsTranscribeMod{
					Type:                   "verbatim",
					DiarizationMode:        "speaker",
					TimestampGranularities: []string{"word"},
				},
			},
		},
	}

	iResp, err := g.callInteractions(ctx, token, reqBody)
	if err != nil {
		return nil, "", err
	}
	segments, plain := ParseInteractionsSegments(iResp)
	return segments, plain, nil
}

func (g *GeminiClient) transcribeInteractionsSmart(ctx context.Context, token string, audioInput interactionsAudioInput) (string, error) {
	reqBody := interactionsCreateRequest{
		Model: g.transcribeModel,
		Input: []interactionsAudioInput{audioInput},
		Store: false,
		GenerationConfig: &interactionsGenerationConfig{
			TranscriptionConfig: &interactionsTranscriptionConfig{
				Mode: &interactionsTranscribeMod{
					Type: "smart",
				},
			},
		},
	}

	iResp, err := g.callInteractions(ctx, token, reqBody)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for _, step := range iResp.Steps {
		if step.Type != "" && step.Type != "model_output" {
			continue
		}
		for _, item := range step.Content {
			t := strings.TrimSpace(item.Text)
			if t == "" {
				continue
			}
			if out.Len() > 0 {
				out.WriteString(" ")
			}
			out.WriteString(t)
		}
	}
	return out.String(), nil
}

func (g *GeminiClient) transcribeSmart(ctx context.Context, token string, audioPart vertexPart) (string, error) {
	reqBody := vertexGenerateRequest{
		Contents: []vertexContent{
			{
				Role:  "user",
				Parts: []vertexPart{audioPart},
			},
		},
		GenerationConfig: &vertexGenerationConfig{
			AudioTranscriptionConfig: &vertexAudioTranscriptionConfig{
				Diarization:   false,
				WordTimestamp: false,
				Mode:          "SMART",
			},
		},
	}

	payloadBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal smart transcribe request: %w", err)
	}

	endpoint := VertexBatchRESTURL(g.projectID, g.location, g.transcribeModel)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create smart transcribe http request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := g.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("vertex smart transcribe http request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read smart transcribe response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("vertex smart transcribe error (HTTP %d): %s", resp.StatusCode, string(respBytes))
	}

	var vResp vertexGenerateResponse
	if err := json.Unmarshal(respBytes, &vResp); err != nil {
		return "", fmt.Errorf("failed to parse smart transcribe response: %w", err)
	}
	if vResp.Error != nil {
		return "", fmt.Errorf("vertex smart transcribe error: %s (code %d)", vResp.Error.Message, vResp.Error.Code)
	}
	if len(vResp.Candidates) == 0 {
		return "", fmt.Errorf("no smart transcription candidates returned")
	}

	var sb strings.Builder
	for _, part := range vResp.Candidates[0].Content.Parts {
		text := ""
		if part.AudioTranscription != nil {
			text = strings.TrimSpace(part.AudioTranscription.Text)
		}
		if text == "" {
			text = strings.TrimSpace(part.Text)
		}
		if text == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteString(" ")
		}
		sb.WriteString(text)
	}
	return strings.TrimSpace(sb.String()), nil
}

func (g *GeminiClient) generateText(ctx context.Context, model, prompt, thinkingLevel string) (string, error) {
	if g.vertexAuth == nil || g.projectID == "" {
		return "", fmt.Errorf("vertex credentials not configured")
	}

	token, err := g.vertexAuth.Token(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to obtain vertex token: %w", err)
	}

	reqBody := map[string]any{
		"contents": []map[string]any{
			{
				"role": "user",
				"parts": []map[string]any{
					{"text": prompt},
				},
			},
		},
	}

	if thinkingLevel != "" {
		reqBody["generationConfig"] = map[string]any{
			"thinkingConfig": map[string]any{
				"thinkingLevel": thinkingLevel,
			},
		}
	}

	payloadBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	endpoint := VertexBatchRESTURL(g.projectID, g.location, model)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payloadBytes))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := g.httpClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("vertex text generation error (HTTP %d): %s", resp.StatusCode, string(respBytes))
	}

	var vResp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text    string `json:"text"`
					Thought bool   `json:"thought"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.Unmarshal(respBytes, &vResp); err != nil {
		return "", err
	}

	if len(vResp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates returned")
	}

	// Concatenate non-thought text parts (skipping internal reasoning parts when thinking is enabled)
	var sb strings.Builder
	for _, p := range vResp.Candidates[0].Content.Parts {
		if p.Thought {
			continue
		}
		if t := strings.TrimSpace(p.Text); t != "" {
			if sb.Len() > 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(t)
		}
	}

	return strings.TrimSpace(sb.String()), nil
}

func buildAudioPart(gcsURI string, audioWavBytes []byte) vertexPart {
	if gcsURI != "" {
		return vertexPart{
			FileData: &vertexFileData{
				MimeType: "audio/wav",
				FileURI:  gcsURI,
			},
		}
	}
	return vertexPart{
		InlineData: &vertexInlineData{
			MimeType: "audio/wav",
			Data:     base64.StdEncoding.EncodeToString(audioWavBytes),
		},
	}
}

func deriveTitleFromTranscript(text string) string {
	cleaned := strings.TrimSpace(text)
	if cleaned == "" {
		return "Recorded Session"
	}

	words := strings.Fields(cleaned)
	if len(words) <= 7 {
		return cleaned
	}
	return strings.Join(words[:7], " ") + "..."
}

func mapLanguageToBCP47(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "en", "english":
		return "en-US"
	case "es", "spanish":
		return "es-ES"
	case "fr", "french":
		return "fr-FR"
	case "de", "german":
		return "de-DE"
	case "ja", "japanese":
		return "ja-JP"
	case "zh", "chinese":
		return "cmn-Hans-CN"
	case "it", "italian":
		return "it-IT"
	case "pt", "portuguese":
		return "pt-BR"
	case "hi", "hindi":
		return "hi-IN"
	default:
		return "en-US"
	}
}
