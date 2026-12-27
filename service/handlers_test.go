package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/storage"
	"github.com/coder/websocket"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"omi-pixel-service/web"
)

func TestServerHealthAndSessions(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	gemini := NewGeminiClient(nil, "test-proj", "global", "gemini-3.5-transcribe", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
	liveProxy := NewLiveProxy(nil, "test-proj", "global", "gemini-3.5-transcribe-live")
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}

	server := NewServer(store, &NoopAudioStore{}, gemini, liveProxy, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	// 1. Test Health
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /api/health status = %d, want %d", rec.Code, http.StatusOK)
	}
	var healthResp map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&healthResp); err != nil {
		t.Fatalf("Decode(/api/health) error = %v", err)
	}
	if healthResp["version"] != Version {
		t.Errorf("GET /api/health version = %q, want %q", healthResp["version"], Version)
	}

	// 2. Test Create Session
	createReq := CreateSessionRequest{
		ID:        "test-session-123",
		DeviceID:  "omi-device-abc",
		Title:     "Team Architecture Discussion",
		Language:  "en",
		StartedAt: time.Now().UTC(),
	}
	body, _ := json.Marshal(createReq)
	req = httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/sessions status = %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}

	// 3. Test Save Segments
	saveSegReq := SaveSegmentsRequest{
		Title:   "Team Architecture Discussion",
		Summary: "Discussion about Omi-Pixel BLE and Gemini 3.5 diarization.",
		Segments: []Segment{
			{
				Speaker:   "Speaker 1",
				SpeakerID: 0,
				Text:      "Hello everyone, let's talk about the new streaming pipeline.",
				Start:     0.0,
				End:       3.5,
			},
			{
				Speaker:   "Speaker 2",
				SpeakerID: 1,
				Text:      "Sounds good, the Gemini 3.5 Transcribe Live integration works nicely.",
				Start:     3.8,
				End:       7.2,
			},
		},
	}
	body, _ = json.Marshal(saveSegReq)
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/test-session-123/segments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/sessions/test-session-123/segments status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	// 4. Test Get Session Detail
	req = httptest.NewRequest(http.MethodGet, "/api/sessions/test-session-123", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions/test-session-123 status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var detail SessionDetail
	if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
		t.Fatalf("Decode(/api/sessions/test-session-123) error = %v", err)
	}

	if len(detail.Segments) != 2 {
		t.Errorf("len(detail.Segments) = %d, want 2", len(detail.Segments))
	}
	if detail.Segments[0].Speaker != "Speaker 1" {
		t.Errorf("detail.Segments[0].Speaker = %q, want %q", detail.Segments[0].Speaker, "Speaker 1")
	}

	// 5. Test Web Dashboard Render
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET / status = %d, want %d", rec.Code, http.StatusOK)
	}
	webBody := rec.Body.String()
	for _, marker := range []string{
		`class="lustrous-root"`,
		`data-theme="system"`,
		`https://cdn.jsdelivr.net/npm/@ghchinoy/lustrous-lit@0.6.0/fonts/lustrous-fonts.css`,
		`https://cdn.jsdelivr.net/npm/@ghchinoy/lustrous-lit@0.6.0/dist/lustrous-theme.css`,
		`<link rel="modulepreload" href="/static/app.js" />`,
		`<link rel="modulepreload" href="/static/lustrous-lit-0.6.0.bundle.js" />`,
		`href="/static/app.css"`,
		`src="/static/app.js"`,
		`<lustrous-segmented-control`,
		`<lustrous-live-region`,
	} {
		if !bytes.Contains([]byte(webBody), []byte(marker)) {
			t.Errorf("GET / body missing Lustrous marker %q", marker)
		}
	}
	if bytes.Contains([]byte(webBody), []byte(`esm.sh/@ghchinoy/lustrous-lit@0.6.0/components/`)) ||
		bytes.Contains([]byte(webBody), []byte(`lustrous-lit@0.3.1`)) {
		t.Errorf("GET / body contains stale 0.3.1 or esm.sh subpath component imports")
	}

	req = httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /static/app.js status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"/static/lustrous-lit-0.6.0.bundle.js"`)) {
		t.Errorf("GET /static/app.js missing vendored Lustrous 0.6.0 bundle reference")
	}
	appJS := rec.Body.String()
	for _, marker := range []string{
		`<lustrous-box class="turn-card"`,
		`class="turn-speaker-btn"`,
		`class="turn-play-btn"`,
		`, rename speaker`,
		`aria-label="Play ' + timeRange + '"`,
		`<span>' + timeRange + '</span>`,
	} {
		if !strings.Contains(appJS, marker) {
			t.Errorf("GET /static/app.js missing sibling turn control marker %q", marker)
		}
	}
	if strings.Contains(appJS, `<lustrous-pressable class="turn-card"`) {
		t.Errorf("GET /static/app.js must not nest interactive turn controls inside <lustrous-pressable class=\"turn-card\">")
	}

	req = httptest.NewRequest(http.MethodGet, "/static/app.css", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /static/app.css status = %d, want %d", rec.Code, http.StatusOK)
	}
	appCSS := rec.Body.String()
	for _, marker := range []string{
		`.turn-play-btn`,
		`.turn-speaker-btn:focus-visible`,
		`.turn-play-btn:focus-visible`,
		`min-height: 24px;`,
	} {
		if !strings.Contains(appCSS, marker) {
			t.Errorf("GET /static/app.css missing turn button accessibility style %q", marker)
		}
	}

	// 6. Test Web Session Detail Render
	req = httptest.NewRequest(http.MethodGet, "/sessions/test-session-123", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /sessions/test-session-123 status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestAuthMiddlewareEnforcement(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, false) // Auth enabled, no mock certs
	if err == nil {
		// If auth client could initialize, test that unauthenticated request gets 401
		apiMux := http.NewServeMux()
		apiMux.HandleFunc("GET /api/test", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		handler := auth.Middleware(apiMux)

		req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("auth.Middleware(GET /api/test) status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	}
}

func TestBuildLiveSetupMessage(t *testing.T) {
	modelPath := "projects/test-p/locations/global/publishers/google/models/gemini-3.5-transcribe-live"

	// 1. Default / Verbatim with english
	msg := BuildLiveSetupMessage(modelPath, "verbatim", "en")
	setup, ok := msg["setup"].(map[string]any)
	if !ok {
		t.Fatalf("BuildLiveSetupMessage(%q, %q, %q) missing setup map: %v", modelPath, "verbatim", "en", msg)
	}
	transcription, ok := setup["inputAudioTranscription"].(map[string]any)
	if !ok {
		t.Fatalf("BuildLiveSetupMessage(%q, %q, %q) missing inputAudioTranscription map: %v", modelPath, "verbatim", "en", setup)
	}
	if transcription["mode"] != "VERBATIM" {
		t.Errorf("BuildLiveSetupMessage(%q, %q, %q) mode = %v, want %q", modelPath, "verbatim", "en", transcription["mode"], "VERBATIM")
	}
	langCodes, ok := transcription["languageCodes"].([]string)
	if !ok || len(langCodes) != 1 || langCodes[0] != "en-US" {
		t.Errorf("BuildLiveSetupMessage(%q, %q, %q) languageCodes = %v, want [en-US]", modelPath, "verbatim", "en", transcription["languageCodes"])
	}

	// 2. Smart mode with Spanish (must omit languageCodes to avoid Vertex AI closeCode=1007)
	msg = BuildLiveSetupMessage(modelPath, "smart", "es")
	setup = msg["setup"].(map[string]any)
	transcription = setup["inputAudioTranscription"].(map[string]any)
	if transcription["mode"] != "SMART" {
		t.Errorf("BuildLiveSetupMessage(%q, %q, %q) mode = %v, want %q", modelPath, "smart", "es", transcription["mode"], "SMART")
	}
	if _, exists := transcription["languageCodes"]; exists {
		t.Errorf("BuildLiveSetupMessage(%q, %q, %q) languageCodes = %v, want omitted", modelPath, "smart", "es", transcription["languageCodes"])
	}

	// 3. Unset mode and multi-language
	msg = BuildLiveSetupMessage(modelPath, "", "multi")
	setup = msg["setup"].(map[string]any)
	transcription = setup["inputAudioTranscription"].(map[string]any)
	if _, exists := transcription["mode"]; exists {
		t.Errorf("BuildLiveSetupMessage(%q, %q, %q) mode = %v, want omitted", modelPath, "", "multi", transcription["mode"])
	}
	if _, exists := transcription["languageCodes"]; exists {
		t.Errorf("BuildLiveSetupMessage(%q, %q, %q) languageCodes = %v, want omitted", modelPath, "", "multi", transcription["languageCodes"])
	}
}

func TestSessionIDValidationAndNoopAudioStoreCap(t *testing.T) {
	if !isValidSessionID("sess_12345-abc") {
		t.Errorf("isValidSessionID(%q) = false, want true", "sess_12345-abc")
	}
	for _, badID := range []string{"../etc/passwd", "sess/../../bad", ""} {
		if isValidSessionID(badID) {
			t.Errorf("isValidSessionID(%q) = true, want false", badID)
		}
	}

	audioStore := &NoopAudioStore{}
	ctx := t.Context()
	for i := 0; i < maxInMemoryAudioSessions+5; i++ {
		id := "sess_" + string(rune('a'+i))
		_, err := audioStore.UploadWAV(ctx, id, []byte("RIFF0000WAVEfmt "))
		if err != nil {
			t.Fatalf("NoopAudioStore.UploadWAV(%q) error = %v", id, err)
		}
	}
	if len(audioStore.files) != maxInMemoryAudioSessions {
		t.Errorf("len(audioStore.files) = %d, want %d", len(audioStore.files), maxInMemoryAudioSessions)
	}
}

func TestSaveSegments_FailedStatusOnZeroAudio(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator(test-proj, disabled=true) error = %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("web.ParseTemplates() error = %v", err)
	}
	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	// Create session initially in recording status
	createBody, _ := json.Marshal(CreateSessionRequest{
		ID:       "sess-zero-audio",
		DeviceID: "omi-1",
		Title:    "Empty Capture",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/sessions status = %d, want %d", rec.Code, http.StatusCreated)
	}

	// Finalize with 0 segments and status=failed
	failBody, _ := json.Marshal(SaveSegmentsRequest{
		Summary: "No audio was received from the Omi device.",
		Status:  StatusFailed,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess-zero-audio/segments", bytes.NewReader(failBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/sessions/sess-zero-audio/segments status = %d, want %d", rec.Code, http.StatusOK)
	}

	session, err := store.GetSession(ctx, "sess-zero-audio")
	if err != nil {
		t.Fatalf("store.GetSession(sess-zero-audio) error = %v", err)
	}
	if session.Status != StatusFailed {
		t.Errorf("session.Status = %q, want %q", session.Status, StatusFailed)
	}
	if session.FinishedAt == nil {
		t.Errorf("session.FinishedAt = nil, want non-nil timestamp")
	}
}

func TestUploadAudio_AsyncAccepted(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator(test-proj, disabled=true) error = %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("web.ParseTemplates() error = %v", err)
	}
	server := NewServer(store, audioStore, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	// Build minimal valid 44+ byte WAV payload
	wav := make([]byte, 128)
	copy(wav[0:4], "RIFF")
	copy(wav[8:12], "WAVE")

	req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-async-1/audio?async=true", bytes.NewReader(wav))
	req.Header.Set("Content-Type", "audio/wav")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST /api/sessions/sess-async-1/audio?async=true status = %d, want %d (body: %s)", rec.Code, http.StatusAccepted, rec.Body.String())
	}

	var detail SessionDetail
	if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
		t.Fatalf("Decode(202 response) error = %v", err)
	}
	if detail.Status != StatusProcessing {
		t.Errorf("202 response status = %q, want %q", detail.Status, StatusProcessing)
	}
	if !detail.HasAudio {
		t.Errorf("202 response has_audio = false, want true")
	}

	// Ensure background goroutine exits cleanly before test ends
	server.WaitForBackgroundJobs()
}

func TestResolveSummaryModel(t *testing.T) {
	tests := []struct {
		name      string
		requested string
		fallback  string
		want      string
	}{
		{name: "default_helium", requested: "gemini-helium", fallback: "gemini-4-hydrogen", want: "gemini-helium"},
		{name: "alternate_hydrogen", requested: "gemini-4-hydrogen", fallback: "gemini-helium", want: "gemini-4-hydrogen"},
		{name: "alternate_flash", requested: "gemini-3.8-flash", fallback: "gemini-helium", want: "gemini-3.8-flash"},
		{name: "empty_uses_fallback", requested: "", fallback: "gemini-helium", want: "gemini-helium"},
		{name: "disallowed_uses_fallback", requested: "gemini-untrusted-model", fallback: "gemini-helium", want: "gemini-helium"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveSummaryModel(tc.requested, tc.fallback)
			if got != tc.want {
				t.Errorf("ResolveSummaryModel(%q, %q) = %q, want %q", tc.requested, tc.fallback, got, tc.want)
			}
		})
	}

	if got := TitleThinkingLevel("gemini-helium"); got != "MINIMAL" {
		t.Errorf("TitleThinkingLevel(gemini-helium) = %q, want MINIMAL", got)
	}
	if got := TitleThinkingLevel("gemini-3.5-flash-lite"); got != "" {
		t.Errorf("TitleThinkingLevel(gemini-3.5-flash-lite) = %q, want empty", got)
	}
	if got := SummaryThinkingLevel("gemini-helium"); got != "MINIMAL" {
		t.Errorf("SummaryThinkingLevel(gemini-helium) = %q, want MINIMAL", got)
	}
	if got := SummaryThinkingLevel("gemini-4-hydrogen"); got != "LOW" {
		t.Errorf("SummaryThinkingLevel(gemini-4-hydrogen) = %q, want LOW", got)
	}
	if got := SummaryThinkingLevel("gemini-3.8-flash"); got != "LOW" {
		t.Errorf("SummaryThinkingLevel(gemini-3.8-flash) = %q, want LOW", got)
	}
}

func TestExtractBearerToken_RejectsQueryParam(t *testing.T) {
	reqWithHeader := httptest.NewRequest(http.MethodGet, "/api/live?session=sess_1", nil)
	reqWithHeader.Header.Set("Authorization", "Bearer jwt-header-token")
	if got := extractBearerToken(reqWithHeader); got != "jwt-header-token" {
		t.Errorf("extractBearerToken(Authorization header) = %q, want %q", got, "jwt-header-token")
	}

	reqWithQuery := httptest.NewRequest(http.MethodGet, "/api/live?session=sess_1&access_token=leaked-jwt", nil)
	if got := extractBearerToken(reqWithQuery); got != "" {
		t.Errorf("extractBearerToken(query access_token) = %q, want empty string", got)
	}
}

func TestDeleteSessionAndOrphanFallbackRecovery(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator(test-proj, disabled=true) error = %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("web.ParseTemplates() error = %v", err)
	}
	server := NewServer(store, audioStore, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	// 1. Seed a recording session and test LiveProxy orphan recovery with fallback PCM
	orphan := &Session{
		ID:       "sess_orphan_1",
		OwnerUID: "dev-user-uid",
		DeviceID: "omi-1",
		Title:    "Abandoned Recording",
		Status:   StatusRecording,
	}
	if err := store.SaveSession(ctx, orphan); err != nil {
		t.Fatalf("store.SaveSession(sess_orphan_1) error = %v", err)
	}

	lp := NewLiveProxy(nil, "test-proj", "global", "gemini-3.5-transcribe-live")
	lp.SetPersistence(store, audioStore)
	callerCtx := ContextWithCaller(ctx, "dev-user-uid", "dev-user@localhost", "admin")
	lp.recoverOrphanedSession(callerCtx, "sess_orphan_1", make([]byte, 32000)) // 1 second of 16kHz PCM

	recovered, err := store.GetSession(ctx, "sess_orphan_1")
	if err != nil {
		t.Fatalf("store.GetSession(sess_orphan_1) error = %v", err)
	}
	if recovered.Status != StatusFailed {
		t.Errorf("recovered.Status = %q, want %q", recovered.Status, StatusFailed)
	}
	if !recovered.HasAudio {
		t.Errorf("recovered.HasAudio = false, want true")
	}
	reader, wavSize, err := audioStore.DownloadWAV(ctx, "sess_orphan_1")
	if err != nil {
		t.Fatalf("audioStore.DownloadWAV(sess_orphan_1) error = %v", err)
	}
	_ = reader.Close()
	if wavSize != 44+32000 {
		t.Errorf("recovered WAV size = %d, want %d", wavSize, 44+32000)
	}

	// 2. Test DELETE /api/sessions/{id} removes session and WAV
	req := httptest.NewRequest(http.MethodDelete, "/api/sessions/sess_orphan_1", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/sessions/sess_orphan_1 status = %d, want %d", rec.Code, http.StatusOK)
	}

	if _, err := store.GetSession(ctx, "sess_orphan_1"); err == nil {
		t.Errorf("store.GetSession(sess_orphan_1) succeeded after delete, want error")
	}
	if _, _, err := audioStore.DownloadWAV(ctx, "sess_orphan_1"); err == nil {
		t.Errorf("audioStore.DownloadWAV(sess_orphan_1) succeeded after delete, want error")
	}
}

func TestNormalizeTranscriptionModeAndPersistence(t *testing.T) {
	if got := NormalizeTranscriptionMode("SMART"); got != "smart" {
		t.Errorf("NormalizeTranscriptionMode(%q) = %q, want %q", "SMART", got, "smart")
	}
	if got := NormalizeTranscriptionMode("verbatim"); got != "verbatim" {
		t.Errorf("NormalizeTranscriptionMode(%q) = %q, want %q", "verbatim", got, "verbatim")
	}
	if got := NormalizeTranscriptionMode(""); got != "verbatim" {
		t.Errorf("NormalizeTranscriptionMode(%q) = %q, want %q", "", got, "verbatim")
	}

	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator(test-proj, disabled=true) error = %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("web.ParseTemplates() error = %v", err)
	}
	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	body, _ := json.Marshal(CreateSessionRequest{
		ID:                "sess-smart-mode",
		DeviceID:          "omi-cv1",
		Title:             "Smart Mode Test",
		Language:          "en",
		TranscriptionMode: "smart",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/sessions status = %d, want %d", rec.Code, http.StatusCreated)
	}

	var created Session
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("Decode(POST /api/sessions) error = %v", err)
	}
	if created.TranscriptionMode != "smart" {
		t.Errorf("created.TranscriptionMode = %q, want %q", created.TranscriptionMode, "smart")
	}
}

func TestClientConfigEndpoint(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, false)
	if err != nil {
		// Auth client may not initialize without ADC; test with disabled authenticator
		auth, err = NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator(disabled=true) error = %v", err)
		}
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("web.ParseTemplates() error = %v", err)
	}
	cfg := web.WebConfig{
		ProjectID:         "demo-proj",
		APIKey:            "pub-api-key",
		AppID:             "1:123:web:abc",
		MessagingSenderID: "123",
		AuthDomain:        "demo-proj.firebaseapp.com",
		StorageBucket:     "demo-proj.firebasestorage.app",
		AuthDisabled:      false,
	}
	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, cfg)
	handler := server.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/client-config", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/client-config status = %d, want %d", rec.Code, http.StatusOK)
	}
	var got map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("Decode(/api/client-config) error = %v", err)
	}
	if got["project_id"] != "demo-proj" || got["api_key"] != "pub-api-key" || got["app_id"] != "1:123:web:abc" {
		t.Errorf("GET /api/client-config = %v, want demo-proj/pub-api-key/1:123:web:abc", got)
	}
}

func TestDuplicateUploadIdempotencyAndSiblingPreservation(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}
	server := NewServer(store, audioStore, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	wavA := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	sumA := sha256.Sum256(wavA)
	hashA := hex.EncodeToString(sumA[:])

	// Seed an already-completed session with wavA
	uriA, err := audioStore.UploadWAV(ctx, "sess_dup_base", wavA)
	if err != nil {
		t.Fatalf("UploadWAV failed: %v", err)
	}
	if err := store.SaveSession(ctx, &Session{
		ID:              "sess_dup_base",
		Title:           "Completed Talk",
		Status:          StatusCompleted,
		AudioURL:        uriA,
		AudioSHA256:     hashA,
		AudioBytes:      int64(len(wavA)),
		HasAudio:        true,
		DurationSeconds: 1.0,
		StartedAt:       time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}
	if err := store.SaveSegments(ctx, "sess_dup_base", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Original turn", Start: 0, End: 1},
	}); err != nil {
		t.Fatalf("SaveSegments failed: %v", err)
	}

	// 1. Re-uploading identical WAV hits idempotent fast-path (no Gemini needed, returns existing segments)
	req1 := httptest.NewRequest(http.MethodPost, "/api/sessions/sess_dup_base/audio", bytes.NewReader(wavA))
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("idempotent upload status = %d, want %d (body: %s)", rec1.Code, http.StatusOK, rec1.Body.String())
	}
	var detail1 SessionDetail
	if err := json.NewDecoder(rec1.Body).Decode(&detail1); err != nil {
		t.Fatalf("decode idempotent response: %v", err)
	}
	if detail1.ID != "sess_dup_base" || len(detail1.Segments) != 1 || detail1.Segments[0].Text != "Original turn" {
		t.Errorf("unexpected idempotent detail: %+v", detail1)
	}

	// 2. Uploading DIFFERENT WAV to the same completed session preserves both as a linked sibling
	pcmB := bytes.Repeat([]byte{0x01, 0x02}, 3200)
	wavB := buildPCM16WAV(pcmB, 16000, 1)
	req2 := httptest.NewRequest(http.MethodPost, "/api/sessions/sess_dup_base/audio?async=true", bytes.NewReader(wavB))
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusAccepted {
		t.Fatalf("sibling upload status = %d, want %d (body: %s)", rec2.Code, http.StatusAccepted, rec2.Body.String())
	}
	server.WaitForBackgroundJobs()

	var detail2 SessionDetail
	if err := json.NewDecoder(rec2.Body).Decode(&detail2); err != nil {
		t.Fatalf("decode sibling response: %v", err)
	}
	if detail2.ID == "sess_dup_base" || !strings.HasPrefix(detail2.ID, "sess_dup_base_dup_") {
		t.Errorf("sibling ID = %q, want prefix sess_dup_base_dup_", detail2.ID)
	}
	if detail2.DuplicateOf != "sess_dup_base" {
		t.Errorf("sibling DuplicateOf = %q, want sess_dup_base", detail2.DuplicateOf)
	}
	if detail2.AudioBytes != int64(len(wavB)) {
		t.Errorf("sibling AudioBytes = %d, want %d", detail2.AudioBytes, len(wavB))
	}

	// Original session audio must remain intact
	orig, err := store.GetSession(ctx, "sess_dup_base")
	if err != nil {
		t.Fatalf("GetSession(sess_dup_base) failed: %v", err)
	}
	if orig.AudioSHA256 != hashA {
		t.Errorf("original AudioSHA256 changed to %q, want %q", orig.AudioSHA256, hashA)
	}
}

func TestResolveDuplicateEndpoint(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}
	server := NewServer(store, audioStore, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	_, _ = audioStore.UploadWAV(ctx, "sess_a", wav)
	_, _ = audioStore.UploadWAV(ctx, "sess_b", wav)
	_ = store.SaveSession(ctx, &Session{ID: "sess_a", Title: "Take A", Status: StatusCompleted, HasAudio: true})
	_ = store.SaveSession(ctx, &Session{ID: "sess_b", Title: "Take B", Status: StatusCompleted, HasAudio: true, DuplicateOf: "sess_a"})

	// 1. Keep Both -> dismisses duplicate pair on both sessions and clears DuplicateOf
	keepBothBody := []byte(`{"keep_ids":["sess_a","sess_b"],"delete_ids":[]}`)
	req1 := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(keepBothBody))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("resolve-duplicate keep-both status = %d, want %d (body: %s)", rec1.Code, http.StatusOK, rec1.Body.String())
	}

	sa, _ := store.GetSession(ctx, "sess_a")
	sb, _ := store.GetSession(ctx, "sess_b")
	if !slices.Contains(sa.DuplicateDismissedIDs, "sess_b") || !slices.Contains(sb.DuplicateDismissedIDs, "sess_a") {
		t.Errorf("expected dismissed IDs recorded on both sessions, got a=%v b=%v", sa.DuplicateDismissedIDs, sb.DuplicateDismissedIDs)
	}
	if sb.DuplicateOf != "" {
		t.Errorf("expected DuplicateOf cleared on sess_b, got %q", sb.DuplicateOf)
	}

	// 2. Keep B / Delete A -> deletes sess_a and its WAV
	keepBBody := []byte(`{"keep_ids":["sess_b"],"delete_ids":["sess_a"]}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(keepBBody))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("resolve-duplicate keep-b status = %d, want %d", rec2.Code, http.StatusOK)
	}
	if _, err := store.GetSession(ctx, "sess_a"); err == nil {
		t.Errorf("expected sess_a deleted")
	}
	if _, _, err := audioStore.DownloadWAV(ctx, "sess_a"); err == nil {
		t.Errorf("expected sess_a WAV deleted")
	}
	if _, err := store.GetSession(ctx, "sess_b"); err != nil {
		t.Errorf("expected sess_b preserved, got err: %v", err)
	}
}

func TestLiveProxyWaitAndRecoverOrphanedSession(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	lp := NewLiveProxy(nil, "test-proj", "global", "gemini-3.5-transcribe-live")
	lp.SetPersistence(store, audioStore)
	lp.orphanGracePeriod = 20 * time.Millisecond

	_ = store.SaveSession(ctx, &Session{
		ID:        "sess_sync_orphan",
		OwnerUID:  "dev-user-uid",
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	})

	pcm := make([]byte, 32000) // 1s of 16kHz PCM
	callerCtx := ContextWithCaller(ctx, "dev-user-uid", "dev-user@localhost", "member")
	lp.waitAndRecoverOrphanedSession(callerCtx, "sess_sync_orphan", pcm)

	got, err := store.GetSession(ctx, "sess_sync_orphan")
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if got.Status != StatusFailed || !got.HasAudio || got.AudioSHA256 == "" || got.AudioBytes != int64(44+len(pcm)) {
		t.Errorf("unexpected recovered session: %+v", got)
	}
}

func TestUpdateSpeakersEndpointAndDynamicResolution(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}
	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	_ = store.SaveSession(ctx, &Session{
		ID:        "sess_speakers_1",
		Title:     "Team Sync",
		Status:    StatusCompleted,
		StartedAt: time.Now().UTC(),
	})
	_ = store.SaveSegments(ctx, "sess_speakers_1", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Hey everyone", Start: 0, End: 2},
		{Speaker: "Speaker 2", SpeakerID: 1, Text: "Hi there", Start: 2, End: 4},
	})

	// 1. Rename speaker 0 & 1 and mark speaker 0 as Me
	patchBody := []byte(`{"speaker_labels":{"0":"Hussain","1":"Alex"},"user_speaker_id":0}`)
	req1 := httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_speakers_1/speakers", bytes.NewReader(patchBody))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("PATCH /speakers status = %d, want %d (body: %s)", rec1.Code, http.StatusOK, rec1.Body.String())
	}

	var detail1 SessionDetail
	if err := json.NewDecoder(rec1.Body).Decode(&detail1); err != nil {
		t.Fatalf("decode PATCH response: %v", err)
	}
	if detail1.Segments[0].Speaker != "Hussain" || !detail1.Segments[0].IsUser {
		t.Errorf("seg[0] = %+v, want Speaker=Hussain IsUser=true", detail1.Segments[0])
	}
	if detail1.Segments[1].Speaker != "Alex" || detail1.Segments[1].IsUser {
		t.Errorf("seg[1] = %+v, want Speaker=Alex IsUser=false", detail1.Segments[1])
	}

	// 2. Clearing speaker 0 label + clear_user restores original "Speaker 1" reversibly
	clearBody := []byte(`{"speaker_labels":{"0":""},"clear_user":true}`)
	req2 := httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_speakers_1/speakers", bytes.NewReader(clearBody))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("PATCH /speakers clear status = %d, want %d", rec2.Code, http.StatusOK)
	}

	var detail2 SessionDetail
	if err := json.NewDecoder(rec2.Body).Decode(&detail2); err != nil {
		t.Fatalf("decode clear response: %v", err)
	}
	if detail2.Segments[0].Speaker != "Speaker 1" || detail2.UserSpeakerID != nil {
		t.Errorf("after clear: seg[0]=%+v user_speaker_id=%v, want Speaker 1 & nil", detail2.Segments[0], detail2.UserSpeakerID)
	}
	if detail2.Segments[1].Speaker != "Alex" {
		t.Errorf("expected Speaker 1 (id=1) to remain Alex, got %q", detail2.Segments[1].Speaker)
	}

	// 3. Invalid speaker_id key returns 400
	badReq := httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_speakers_1/speakers", bytes.NewReader([]byte(`{"speaker_labels":{"notanint":"Bob"}}`)))
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Errorf("invalid speaker_id status = %d, want %d", badRec.Code, http.StatusBadRequest)
	}
}

func TestGeminiTranscribe1EndpointsAndInteractionsParser(t *testing.T) {
	if !UsesInteractionsAPI("gemini-transcribe-1") {
		t.Errorf("UsesInteractionsAPI(gemini-transcribe-1) = false, want true")
	}
	if UsesInteractionsAPI("gemini-3.5-transcribe") {
		t.Errorf("UsesInteractionsAPI(gemini-3.5-transcribe) = true, want false")
	}

	gotInterURL := VertexInteractionsURL("my-proj", "us")
	wantInterURL := "https://aiplatform.us.rep.googleapis.com/v1beta1/projects/my-proj/locations/us/interactions"
	if gotInterURL != wantInterURL {
		t.Errorf("VertexInteractionsURL(my-proj, us) = %q, want %q", gotInterURL, wantInterURL)
	}

	gotLiveUS := VertexLiveWSURLForLocation("us")
	wantLiveUS := "wss://aiplatform.us.rep.googleapis.com/ws/google.cloud.aiplatform.v1beta1.LlmBidiService/BidiGenerateContent"
	if gotLiveUS != wantLiveUS {
		t.Errorf("VertexLiveWSURLForLocation(us) = %q, want %q", gotLiveUS, wantLiveUS)
	}

	gotLiveGlobal := VertexLiveWSURLForLocation("global")
	wantLiveGlobal := "wss://aiplatform.googleapis.com/ws/google.cloud.aiplatform.v1.LlmBidiService/BidiGenerateContent"
	if gotLiveGlobal != wantLiveGlobal {
		t.Errorf("VertexLiveWSURLForLocation(global) = %q, want %q", gotLiveGlobal, wantLiveGlobal)
	}

	sampleJSON := `{
		"status": "completed",
		"steps": [
			{
				"type": "model_output",
				"content": [
					{
						"type": "text",
						"text": "How are you doing today, Katie?",
						"annotations": [
							{"type": "word_info", "text": "How", "start_offset": "0.340s", "end_offset": "0.420s", "speaker": "spk:0"},
							{"type": "word_info", "text": "are", "start_offset": "0.420s", "end_offset": "0.500s", "speaker": "spk:0"},
							{"type": "word_info", "text": "Katie?", "start_offset": "1.060s", "end_offset": "1.400s", "speaker": "spk:0"}
						]
					},
					{
						"type": "text",
						"text": "Not too bad. How about you?",
						"annotations": [
							{"type": "word_info", "text": "Not", "start_offset": "1.500s", "end_offset": "1.700s", "speaker": "spk:1"},
							{"type": "word_info", "text": "bad.", "start_offset": "1.800s", "end_offset": "2.100s", "speaker": "spk:1"}
						]
					}
				]
			}
		]
	}`

	var parsed interactionsResponse
	if err := json.Unmarshal([]byte(sampleJSON), &parsed); err != nil {
		t.Fatalf("unmarshal sample interactions response: %v", err)
	}
	segs, plain := ParseInteractionsSegments(&parsed)
	if len(segs) != 2 {
		t.Fatalf("len(segs) = %d, want 2 (%+v)", len(segs), segs)
	}
	if segs[0].Speaker != "Speaker 1" || segs[0].SpeakerID != 0 || segs[0].Text != "How are you doing today, Katie?" || segs[0].Start != 0.34 || segs[0].End != 1.4 {
		t.Errorf("segs[0] = %+v, unexpected", segs[0])
	}
	if segs[1].Speaker != "Speaker 2" || segs[1].SpeakerID != 1 || segs[1].Text != "Not too bad. How about you?" || segs[1].Start != 1.5 || segs[1].End != 2.1 {
		t.Errorf("segs[1] = %+v, unexpected", segs[1])
	}
	if !strings.Contains(plain, "How are you doing today, Katie?") || !strings.Contains(plain, "Not too bad.") {
		t.Errorf("plain transcript = %q, missing expected turns", plain)
	}
}

func TestSessionOwnershipIsolationAcrossUsers(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	liveProxy := NewLiveProxy(nil, "test-proj", "global", "gemini-3.5-transcribe-live")
	liveProxy.SetPersistence(store, audioStore)
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("web.ParseTemplates() error = %v", err)
	}
	// Route through protectedRoutes() directly so we can inject distinct authenticated callers per request via ContextWithCaller.
	server := NewServer(store, audioStore, nil, liveProxy, nil, spaTmpl, web.DefaultWebConfig)
	handler := server.protectedRoutes()

	asCaller := func(req *http.Request, uid, email, role string) *http.Request {
		return req.WithContext(ContextWithCaller(req.Context(), uid, email, role))
	}

	// 1. User A creates sess_owner_a, saves segment with marker, and uploads WAV.
	createBody, _ := json.Marshal(CreateSessionRequest{
		ID:       "sess_owner_a",
		DeviceID: "omi-user-a",
		Title:    "Private Meeting A",
		Language: "en",
	})
	req := asCaller(httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(createBody)), "uid-a", "a@example.com", "member")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("User A POST /api/sessions status = %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	var created Session
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("Decode created session: %v", err)
	}
	if created.OwnerUID != "uid-a" {
		t.Fatalf("created.OwnerUID = %q, want %q", created.OwnerUID, "uid-a")
	}

	segBody, _ := json.Marshal(SaveSegmentsRequest{
		Title: "Private Meeting A",
		Segments: []Segment{
			{Speaker: "Speaker 1", SpeakerID: 0, Text: "inert-transcript-marker-user-a", Start: 0, End: 2},
		},
	})
	req = asCaller(httptest.NewRequest(http.MethodPost, "/api/sessions/sess_owner_a/segments", bytes.NewReader(segBody)), "uid-a", "a@example.com", "member")
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("User A POST /segments status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	wavA := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	audioURLA, err := audioStore.UploadWAV(ctx, "sess_owner_a", wavA)
	if err != nil {
		t.Fatalf("UploadWAV(sess_owner_a) error = %v", err)
	}
	if sessA, err := store.GetSession(ctx, "sess_owner_a"); err != nil {
		t.Fatalf("GetSession(sess_owner_a) error = %v", err)
	} else {
		sessA.AudioURL = audioURLA
		if err := store.SaveSession(ctx, sessA); err != nil {
			t.Fatalf("SaveSession(sess_owner_a) error = %v", err)
		}
	}

	// User B creates their own session to verify list isolation and resolve-duplicate atomicity.
	createB, _ := json.Marshal(CreateSessionRequest{ID: "sess_owner_b", Title: "Meeting B"})
	req = asCaller(httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(createB)), "uid-b", "b@example.com", "member")
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("User B POST /api/sessions status = %d, want %d", rec.Code, http.StatusCreated)
	}

	// 2. User B GET /api/sessions must NOT contain sess_owner_a (only sess_owner_b).
	req = asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions", nil), "uid-b", "b@example.com", "member")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("User B GET /api/sessions status = %d, want %d", rec.Code, http.StatusOK)
	}
	var listB []*Session
	if err := json.NewDecoder(rec.Body).Decode(&listB); err != nil {
		t.Fatalf("Decode User B list: %v", err)
	}
	for _, s := range listB {
		if s.ID == "sess_owner_a" {
			t.Errorf("User B GET /api/sessions leaked sess_owner_a")
		}
	}
	if len(listB) != 1 || listB[0].ID != "sess_owner_b" {
		t.Errorf("User B GET /api/sessions = %+v, want only [sess_owner_b]", listB)
	}

	// 3. User B single-session operations on sess_owner_a must return 404 for read/modify endpoints
	//    (preventing cross-user session ID enumeration) and 403 for create/upload/live overwrite endpoints.
	crossUserCases := []struct {
		name     string
		method   string
		path     string
		body     []byte
		wantCode int
		wantBody string
	}{
		{name: "get_session", method: http.MethodGet, path: "/api/sessions/sess_owner_a", wantCode: http.StatusNotFound, wantBody: "session not found"},
		{name: "download_audio", method: http.MethodGet, path: "/api/sessions/sess_owner_a/audio", wantCode: http.StatusNotFound, wantBody: "session not found"},
		{name: "patch_speakers", method: http.MethodPatch, path: "/api/sessions/sess_owner_a/speakers", body: []byte(`{"speaker_labels":{"0":"Mallory"}}`), wantCode: http.StatusNotFound, wantBody: "session not found"},
		{name: "delete_session", method: http.MethodDelete, path: "/api/sessions/sess_owner_a", wantCode: http.StatusNotFound, wantBody: "session not found"},
		{name: "reprocess_session", method: http.MethodPost, path: "/api/sessions/sess_owner_a/reprocess", wantCode: http.StatusNotFound, wantBody: "session not found"},
		{name: "upload_audio", method: http.MethodPost, path: "/api/sessions/sess_owner_a/audio?async=true", body: wavA, wantCode: http.StatusForbidden},
		{name: "save_segments", method: http.MethodPost, path: "/api/sessions/sess_owner_a/segments", body: []byte(`{"title":"Hijacked","segments":[{"text":"evil"}]}`), wantCode: http.StatusForbidden},
		{name: "create_overwrite", method: http.MethodPost, path: "/api/sessions", body: createBody, wantCode: http.StatusForbidden},
		{name: "live_ws_foreign_session", method: http.MethodGet, path: "/api/live?session=sess_owner_a", wantCode: http.StatusForbidden},
	}

	for _, tc := range crossUserCases {
		t.Run(tc.name, func(t *testing.T) {
			var rBody *bytes.Reader
			if tc.body != nil {
				rBody = bytes.NewReader(tc.body)
			} else {
				rBody = bytes.NewReader(nil)
			}
			r := asCaller(httptest.NewRequest(tc.method, tc.path, rBody), "uid-b", "b@example.com", "member")
			if tc.method == http.MethodPost || tc.method == http.MethodPatch {
				r.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != tc.wantCode {
				t.Errorf("%s %s by uid-b status = %d, want %d (body: %s)", tc.method, tc.path, w.Code, tc.wantCode, w.Body.String())
			}
			if tc.wantBody != "" && strings.TrimSpace(w.Body.String()) != tc.wantBody {
				t.Errorf("%s %s by uid-b body = %q, want %q", tc.method, tc.path, strings.TrimSpace(w.Body.String()), tc.wantBody)
			}
		})
	}

	// 4. User B resolve-duplicate referencing sess_owner_a in delete_ids OR keep_ids must return 404
	//    ("session not found") and must NOT delete User B's own sess_owner_b or User A's sess_owner_a.
	for _, payload := range []string{
		`{"keep_ids":["sess_owner_b"],"delete_ids":["sess_owner_a"]}`,
		`{"keep_ids":["sess_owner_a"],"delete_ids":["sess_owner_b"]}`,
	} {
		r := asCaller(httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader([]byte(payload))), "uid-b", "b@example.com", "member")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusNotFound {
			t.Errorf("resolve-duplicate(%s) by uid-b status = %d, want %d", payload, w.Code, http.StatusNotFound)
		}
		if strings.TrimSpace(w.Body.String()) != "session not found" {
			t.Errorf("resolve-duplicate(%s) by uid-b body = %q, want %q", payload, strings.TrimSpace(w.Body.String()), "session not found")
		}
	}
	if _, err := store.GetSession(ctx, "sess_owner_b"); err != nil {
		t.Errorf("sess_owner_b should not have been deleted by rejected resolve-duplicate: %v", err)
	}

	// 5. Even an admin account cannot read another user's owned session (returns uniform 404).
	req = asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_owner_a", nil), "uid-admin", "admin@example.com", "admin")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("admin GET /api/sessions/sess_owner_a status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if strings.TrimSpace(rec.Body.String()) != "session not found" {
		t.Errorf("admin GET /api/sessions/sess_owner_a body = %q, want %q", strings.TrimSpace(rec.Body.String()), "session not found")
	}

	// 6. Requests with empty caller UID must be rejected with 401 Unauthorized.
	req = httptest.NewRequest(http.MethodGet, "/api/sessions/sess_owner_a", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("empty caller UID GET /api/sessions/sess_owner_a status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	// 7. User A still gets 200 with original marker text and audio intact.
	req = asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_owner_a", nil), "uid-a", "a@example.com", "member")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("User A GET /api/sessions/sess_owner_a status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	var detailA SessionDetail
	if err := json.NewDecoder(rec.Body).Decode(&detailA); err != nil {
		t.Fatalf("Decode User A detail: %v", err)
	}
	if len(detailA.Segments) != 1 || detailA.Segments[0].Text != "inert-transcript-marker-user-a" {
		t.Errorf("User A segments = %+v, want inert-transcript-marker-user-a", detailA.Segments)
	}

	req = asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_owner_a/audio", nil), "uid-a", "a@example.com", "member")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("User A GET /api/sessions/sess_owner_a/audio status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestLegacySessionRestrictedToAdminsAndLiveOrphanOwnership(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	liveProxy := NewLiveProxy(nil, "test-proj", "global", "gemini-3.5-transcribe-live")
	liveProxy.SetPersistence(store, audioStore)
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("web.ParseTemplates() error = %v", err)
	}
	server := NewServer(store, audioStore, nil, liveProxy, nil, spaTmpl, web.DefaultWebConfig)
	handler := server.protectedRoutes()

	// Seed a legacy session with empty OwnerUID
	if err := store.SaveSession(ctx, &Session{
		ID:     "sess_legacy_1",
		Title:  "Pre-migration Session",
		Status: StatusCompleted,
	}); err != nil {
		t.Fatalf("SaveSession(sess_legacy_1) error = %v", err)
	}

	// Non-admin member is denied access to legacy session with uniform 404 (both GET and LIST)
	memberReq := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_legacy_1", nil)
	memberReq = memberReq.WithContext(ContextWithCaller(memberReq.Context(), "uid-member", "member@example.com", "member"))
	memberRec := httptest.NewRecorder()
	handler.ServeHTTP(memberRec, memberReq)
	if memberRec.Code != http.StatusNotFound {
		t.Errorf("member GET legacy session status = %d, want %d", memberRec.Code, http.StatusNotFound)
	}
	if strings.TrimSpace(memberRec.Body.String()) != "session not found" {
		t.Errorf("member GET legacy session body = %q, want %q", strings.TrimSpace(memberRec.Body.String()), "session not found")
	}

	memberListReq := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	memberListReq = memberListReq.WithContext(ContextWithCaller(memberListReq.Context(), "uid-member", "member@example.com", "member"))
	memberListRec := httptest.NewRecorder()
	handler.ServeHTTP(memberListRec, memberListReq)
	if memberListRec.Code != http.StatusOK {
		t.Fatalf("member GET /api/sessions status = %d, want %d", memberListRec.Code, http.StatusOK)
	}
	var memberList []*Session
	if err := json.NewDecoder(memberListRec.Body).Decode(&memberList); err != nil {
		t.Fatalf("Decode member list: %v", err)
	}
	if len(memberList) != 0 {
		t.Errorf("member GET /api/sessions leaked legacy sessions: %+v", memberList)
	}

	// Admin is allowed access to legacy session (both GET and LIST)
	adminReq := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_legacy_1", nil)
	adminReq = adminReq.WithContext(ContextWithCaller(adminReq.Context(), "uid-admin", "admin@example.com", "admin"))
	adminRec := httptest.NewRecorder()
	handler.ServeHTTP(adminRec, adminReq)
	if adminRec.Code != http.StatusOK {
		t.Errorf("admin GET legacy session status = %d, want %d", adminRec.Code, http.StatusOK)
	}

	adminListReq := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	adminListReq = adminListReq.WithContext(ContextWithCaller(adminListReq.Context(), "uid-admin", "admin@example.com", "admin"))
	adminListRec := httptest.NewRecorder()
	handler.ServeHTTP(adminListRec, adminListReq)
	if adminListRec.Code != http.StatusOK {
		t.Fatalf("admin GET /api/sessions status = %d, want %d", adminListRec.Code, http.StatusOK)
	}
	var adminList []*Session
	if err := json.NewDecoder(adminListRec.Body).Decode(&adminList); err != nil {
		t.Fatalf("Decode admin list: %v", err)
	}
	if len(adminList) != 1 || adminList[0].ID != "sess_legacy_1" {
		t.Errorf("admin GET /api/sessions = %+v, want [sess_legacy_1]", adminList)
	}

	// LiveProxy orphan recovery must reject cross-user caller and empty caller UID
	if err := store.SaveSession(ctx, &Session{
		ID:       "sess_live_a",
		OwnerUID: "uid-a",
		Status:   StatusRecording,
	}); err != nil {
		t.Fatalf("SaveSession(sess_live_a) error = %v", err)
	}
	pcm := make([]byte, 3200)

	// Cross-user attempt (uid-b) must not mutate sess_live_a or upload WAV
	liveProxy.recoverOrphanedSession(ContextWithCaller(ctx, "uid-b", "b@example.com", "member"), "sess_live_a", pcm)
	s, _ := store.GetSession(ctx, "sess_live_a")
	if s.Status != StatusRecording || s.HasAudio {
		t.Errorf("cross-user orphan recovery mutated session: %+v", s)
	}

	// Empty caller UID attempt must not mutate sess_live_a
	liveProxy.recoverOrphanedSession(ctx, "sess_live_a", pcm)
	s, _ = store.GetSession(ctx, "sess_live_a")
	if s.Status != StatusRecording || s.HasAudio {
		t.Errorf("empty-UID orphan recovery mutated session: %+v", s)
	}

	// Owner (uid-a) succeeds
	liveProxy.recoverOrphanedSession(ContextWithCaller(ctx, "uid-a", "a@example.com", "member"), "sess_live_a", pcm)
	s, _ = store.GetSession(ctx, "sess_live_a")
	if s.Status != StatusFailed || !s.HasAudio {
		t.Errorf("owner orphan recovery did not recover session: %+v", s)
	}
}

func TestMemoryStoreAllowlistFailClosed(t *testing.T) {
	ctx := t.Context()

	store := NewMemoryStore()
	for _, email := range []string{"anyone@example.com", "admin@example.com", "", "   "} {
		role, allowed, err := store.GetAuthorizedUserRole(ctx, email)
		if err != nil {
			t.Fatalf("GetAuthorizedUserRole(%q) unexpected error: %v", email, err)
		}
		if allowed || role != "" {
			t.Errorf("GetAuthorizedUserRole(%q) = (%q, %v), want (\"\", false) (fail closed by default)", email, role, allowed)
		}
		if isAuth, err := store.IsAuthorizedUser(ctx, email); err != nil || isAuth {
			t.Errorf("IsAuthorizedUser(%q) = (%v, %v), want (false, nil)", email, isAuth, err)
		}
	}

	// Zero-value MemoryStore must also fail closed without panicking
	var zeroStore MemoryStore
	if role, allowed, err := zeroStore.GetAuthorizedUserRole(ctx, "anyone@example.com"); err != nil || allowed || role != "" {
		t.Errorf("zero-value MemoryStore.GetAuthorizedUserRole = (%q, %v, %v), want (\"\", false, nil)", role, allowed, err)
	}

	// SetAuthorizedUser grants member role with case/whitespace normalization
	store.SetAuthorizedUser("  Allowed@Example.com ", true)
	if role, allowed, err := store.GetAuthorizedUserRole(ctx, "ALLOWED@EXAMPLE.COM"); err != nil || !allowed || role != "member" {
		t.Errorf("GetAuthorizedUserRole(allowed) = (%q, %v, %v), want (\"member\", true, nil)", role, allowed, err)
	}

	// SetUserRole grants explicit role
	store.SetUserRole("Boss@Example.com", "ADMIN")
	if role, allowed, err := store.GetAuthorizedUserRole(ctx, "boss@example.com"); err != nil || !allowed || role != "admin" {
		t.Errorf("GetAuthorizedUserRole(boss) = (%q, %v, %v), want (\"admin\", true, nil)", role, allowed, err)
	}

	// Revocation removes access
	store.SetAuthorizedUser("allowed@example.com", false)
	if role, allowed, err := store.GetAuthorizedUserRole(ctx, "allowed@example.com"); err != nil || allowed || role != "" {
		t.Errorf("GetAuthorizedUserRole(revoked) = (%q, %v, %v), want (\"\", false, nil)", role, allowed, err)
	}

	// Authenticator middleware with nil authClient fails closed without leaking internal errors
	auth := &Authenticator{
		store:    store,
		disabled: false,
		cache:    make(map[string]authCacheEntry),
	}
	protected := auth.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	req.Header.Set("Authorization", "Bearer secret-jwt-token")
	rec := httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("nil authClient status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if strings.Contains(rec.Body.String(), "firebase auth client is not initialized") || strings.Contains(rec.Body.String(), "secret-jwt-token") {
		t.Errorf("401 response leaked internal error details: %s", rec.Body.String())
	}
}

func TestSessionTranscriptSharing(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	liveProxy := NewLiveProxy(nil, "test-proj", "global", "gemini-3.5-transcribe-live")
	liveProxy.SetPersistence(store, audioStore)
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("web.ParseTemplates() error = %v", err)
	}
	server := NewServer(store, audioStore, nil, liveProxy, nil, spaTmpl, web.DefaultWebConfig)
	handler := server.protectedRoutes()

	asCaller := func(req *http.Request, uid, email, role string) *http.Request {
		return req.WithContext(ContextWithCaller(req.Context(), uid, email, role))
	}

	// User A creates a session with segments and WAV audio
	createBody, _ := json.Marshal(CreateSessionRequest{
		ID:    "sess_shared_1",
		Title: "Design Review",
	})
	req := asCaller(httptest.NewRequest(http.MethodPost, "/api/sessions", bytes.NewReader(createBody)), "uid-a", "a@example.com", "member")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("User A create status = %d, want %d", rec.Code, http.StatusCreated)
	}
	_ = store.SaveSegments(ctx, "sess_shared_1", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Shared transcript content", Start: 0, End: 2},
	})
	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	sharedAudioURL, err := audioStore.UploadWAV(ctx, "sess_shared_1", wav)
	if err != nil {
		t.Fatalf("UploadWAV failed: %v", err)
	}
	if sessShared, err := store.GetSession(ctx, "sess_shared_1"); err != nil {
		t.Fatalf("GetSession(sess_shared_1) failed: %v", err)
	} else {
		sessShared.AudioURL = sharedAudioURL
		if err := store.SaveSession(ctx, sessShared); err != nil {
			t.Fatalf("SaveSession(sess_shared_1) failed: %v", err)
		}
	}

	// Non-owner User B cannot share User A's session (uniform 404 since User B has no read access)
	shareReq := asCaller(
		httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_shared_1/sharing", bytes.NewReader([]byte(`{"shared_with":["b@example.com"]}`))),
		"uid-b", "b@example.com", "member",
	)
	shareReq.Header.Set("Content-Type", "application/json")
	shareRec := httptest.NewRecorder()
	handler.ServeHTTP(shareRec, shareReq)
	if shareRec.Code != http.StatusNotFound {
		t.Fatalf("non-owner PATCH /sharing status = %d, want %d", shareRec.Code, http.StatusNotFound)
	}
	if strings.TrimSpace(shareRec.Body.String()) != "session not found" {
		t.Fatalf("non-owner PATCH /sharing body = %q, want %q", strings.TrimSpace(shareRec.Body.String()), "session not found")
	}

	// Owner User A shares sess_shared_1 with User B (testing normalization, dedup, and omitting owner email)
	shareReq = asCaller(
		httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_shared_1/sharing", bytes.NewReader([]byte(`{"shared_with":["  B@Example.com ","b@example.com","a@example.com",""]}`))),
		"uid-a", "a@example.com", "member",
	)
	shareReq.Header.Set("Content-Type", "application/json")
	shareRec = httptest.NewRecorder()
	handler.ServeHTTP(shareRec, shareReq)
	if shareRec.Code != http.StatusOK {
		t.Fatalf("owner PATCH /sharing status = %d, want %d (body: %s)", shareRec.Code, http.StatusOK, shareRec.Body.String())
	}
	var updated Session
	if err := json.NewDecoder(shareRec.Body).Decode(&updated); err != nil {
		t.Fatalf("decode sharing response: %v", err)
	}
	if len(updated.SharedWith) != 1 || updated.SharedWith[0] != "b@example.com" {
		t.Fatalf("updated.SharedWith = %v, want [b@example.com]", updated.SharedWith)
	}

	// User B now sees sess_shared_1 in GET /api/sessions
	listReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions", nil), "uid-b", "b@example.com", "member")
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("User B GET /api/sessions status = %d, want %d", listRec.Code, http.StatusOK)
	}
	var listB []*Session
	if err := json.NewDecoder(listRec.Body).Decode(&listB); err != nil {
		t.Fatalf("decode User B list: %v", err)
	}
	if len(listB) != 1 || listB[0].ID != "sess_shared_1" {
		t.Errorf("User B GET /api/sessions = %+v, want [sess_shared_1]", listB)
	}

	// User B can read session detail and download audio
	getReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_shared_1", nil), "uid-b", "b@example.com", "member")
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("shared User B GET /api/sessions/sess_shared_1 status = %d, want %d", getRec.Code, http.StatusOK)
	}
	audioReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_shared_1/audio", nil), "uid-b", "b@example.com", "member")
	audioRec := httptest.NewRecorder()
	handler.ServeHTTP(audioRec, audioReq)
	if audioRec.Code != http.StatusOK {
		t.Fatalf("shared User B GET /audio status = %d, want %d", audioRec.Code, http.StatusOK)
	}

	// Shared viewer User B is read-only: all mutating/destructive operations must return 403
	mutatingCases := []struct {
		name   string
		method string
		path   string
		body   []byte
	}{
		{name: "delete", method: http.MethodDelete, path: "/api/sessions/sess_shared_1"},
		{name: "patch_speakers", method: http.MethodPatch, path: "/api/sessions/sess_shared_1/speakers", body: []byte(`{"speaker_labels":{"0":"Viewer"}}`)},
		{name: "patch_sharing", method: http.MethodPatch, path: "/api/sessions/sess_shared_1/sharing", body: []byte(`{"shared_with":[]}`)},
		{name: "reprocess", method: http.MethodPost, path: "/api/sessions/sess_shared_1/reprocess"},
		{name: "upload_audio", method: http.MethodPost, path: "/api/sessions/sess_shared_1/audio?async=true", body: wav},
		{name: "save_segments", method: http.MethodPost, path: "/api/sessions/sess_shared_1/segments", body: []byte(`{"segments":[{"text":"tamper"}]}`)},
		{name: "create_overwrite", method: http.MethodPost, path: "/api/sessions", body: createBody},
		{name: "resolve_duplicate", method: http.MethodPost, path: "/api/sessions/resolve-duplicate", body: []byte(`{"keep_ids":[],"delete_ids":["sess_shared_1"]}`)},
		{name: "live_ws", method: http.MethodGet, path: "/api/live?session=sess_shared_1"},
	}
	for _, tc := range mutatingCases {
		t.Run("shared_viewer_blocked_"+tc.name, func(t *testing.T) {
			r := asCaller(httptest.NewRequest(tc.method, tc.path, bytes.NewReader(tc.body)), "uid-b", "b@example.com", "member")
			if tc.method == http.MethodPost || tc.method == http.MethodPatch {
				r.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != http.StatusForbidden {
				t.Errorf("shared viewer %s %s status = %d, want %d (body: %s)", tc.method, tc.path, w.Code, http.StatusForbidden, w.Body.String())
			}
		})
	}

	// Unshared User C still cannot list or read sess_shared_1 (uniform 404)
	cGetReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_shared_1", nil), "uid-c", "c@example.com", "member")
	cGetRec := httptest.NewRecorder()
	handler.ServeHTTP(cGetRec, cGetReq)
	if cGetRec.Code != http.StatusNotFound {
		t.Errorf("unshared User C GET status = %d, want %d", cGetRec.Code, http.StatusNotFound)
	}
	if strings.TrimSpace(cGetRec.Body.String()) != "session not found" {
		t.Errorf("unshared User C GET body = %q, want %q", strings.TrimSpace(cGetRec.Body.String()), "session not found")
	}

	// Owner revokes sharing -> User B immediately loses access (uniform 404)
	revokeReq := asCaller(
		httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_shared_1/sharing", bytes.NewReader([]byte(`{"shared_with":[]}`))),
		"uid-a", "a@example.com", "member",
	)
	revokeReq.Header.Set("Content-Type", "application/json")
	revokeRec := httptest.NewRecorder()
	handler.ServeHTTP(revokeRec, revokeReq)
	if revokeRec.Code != http.StatusOK {
		t.Fatalf("owner revoke PATCH /sharing status = %d, want %d", revokeRec.Code, http.StatusOK)
	}

	bAfterReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_shared_1", nil), "uid-b", "b@example.com", "member")
	bAfterRec := httptest.NewRecorder()
	handler.ServeHTTP(bAfterRec, bAfterReq)
	if bAfterRec.Code != http.StatusNotFound {
		t.Errorf("revoked User B GET status = %d, want %d", bAfterRec.Code, http.StatusNotFound)
	}
	if strings.TrimSpace(bAfterRec.Body.String()) != "session not found" {
		t.Errorf("revoked User B GET body = %q, want %q", strings.TrimSpace(bAfterRec.Body.String()), "session not found")
	}

	// Malformed recipient entries in PATCH /sharing are rejected with 400
	for _, badBody := range []string{
		`{"shared_with":["not an email"]}`,
		`{"shared_with":["Alice <alice@example.com>"]}`,
		`{"shared_with":["missing-domain@"]}`,
		`{"shared_with":["@missing-local.com"]}`,
		`{"shared_with":["user@nodot"]}`,
		`{"shared_with":["bad/uid!"]}`,
	} {
		badReq := asCaller(
			httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_shared_1/sharing", bytes.NewReader([]byte(badBody))),
			"uid-a", "a@example.com", "member",
		)
		badReq.Header.Set("Content-Type", "application/json")
		badRec := httptest.NewRecorder()
		handler.ServeHTTP(badRec, badReq)
		if badRec.Code != http.StatusBadRequest {
			t.Errorf("PATCH /sharing with %s status = %d, want %d (body: %s)", badBody, badRec.Code, http.StatusBadRequest, badRec.Body.String())
		}
	}

	// Valid Firebase UID recipient is accepted with case preserved
	uidShareReq := asCaller(
		httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_shared_1/sharing", bytes.NewReader([]byte(`{"shared_with":["UidCase_123"]}`))),
		"uid-a", "a@example.com", "member",
	)
	uidShareReq.Header.Set("Content-Type", "application/json")
	uidShareRec := httptest.NewRecorder()
	handler.ServeHTTP(uidShareRec, uidShareReq)
	if uidShareRec.Code != http.StatusOK {
		t.Fatalf("PATCH /sharing with valid UID status = %d, want %d (body: %s)", uidShareRec.Code, http.StatusOK, uidShareRec.Body.String())
	}
	var uidUpdated Session
	if err := json.NewDecoder(uidShareRec.Body).Decode(&uidUpdated); err != nil {
		t.Fatalf("decode UID sharing response: %v", err)
	}
	if len(uidUpdated.SharedWith) != 1 || uidUpdated.SharedWith[0] != "UidCase_123" {
		t.Errorf("uidUpdated.SharedWith = %v, want [UidCase_123]", uidUpdated.SharedWith)
	}
}

func TestLegacySessionSharedWithNonAdmin(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	srv := NewServer(store, audioStore, nil, nil, nil, nil, web.DefaultWebConfig)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/sessions", srv.handleListSessions)
	mux.HandleFunc("GET /api/sessions/{id}", srv.handleGetSession)
	mux.HandleFunc("GET /api/sessions/{id}/audio", srv.handleDownloadAudio)
	mux.HandleFunc("PATCH /api/sessions/{id}/sharing", srv.handleUpdateSharing)
	mux.HandleFunc("DELETE /api/sessions/{id}", srv.handleDeleteSession)

	asCaller := func(req *http.Request, uid, email, role string) *http.Request {
		return req.WithContext(ContextWithCaller(req.Context(), uid, email, role))
	}

	// Seed a legacy un-backfilled session (empty OwnerUID) with segments and audio
	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	legacyAudioURL, err := audioStore.UploadWAV(ctx, "sess_legacy_shared", wav)
	if err != nil {
		t.Fatalf("UploadWAV failed: %v", err)
	}
	_ = store.SaveSession(ctx, &Session{
		ID:       "sess_legacy_shared",
		OwnerUID: "",
		Title:    "Legacy Recording",
		Status:   StatusCompleted,
		AudioURL: legacyAudioURL,
	})
	_ = store.SaveSegments(ctx, "sess_legacy_shared", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Legacy shared transcript", Start: 0, End: 2},
	})

	// Before sharing, non-admin member gets uniform 404
	preReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_legacy_shared", nil), "uid-member", "member@example.com", "member")
	preRec := httptest.NewRecorder()
	mux.ServeHTTP(preRec, preReq)
	if preRec.Code != http.StatusNotFound {
		t.Fatalf("unshared member GET legacy session status = %d, want %d", preRec.Code, http.StatusNotFound)
	}
	if strings.TrimSpace(preRec.Body.String()) != "session not found" {
		t.Fatalf("unshared member GET legacy session body = %q, want %q", strings.TrimSpace(preRec.Body.String()), "session not found")
	}

	// Admin shares legacy session with non-admin member via PATCH /api/sessions/{id}/sharing
	shareReq := asCaller(
		httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_legacy_shared/sharing", bytes.NewReader([]byte(`{"shared_with":["member@example.com"]}`))),
		"uid-admin", "admin@example.com", "admin",
	)
	shareReq.Header.Set("Content-Type", "application/json")
	shareRec := httptest.NewRecorder()
	mux.ServeHTTP(shareRec, shareReq)
	if shareRec.Code != http.StatusOK {
		t.Fatalf("admin PATCH /sharing on legacy session status = %d, want %d (body: %s)", shareRec.Code, http.StatusOK, shareRec.Body.String())
	}

	// Shared non-admin member can list, read detail, and download audio for the legacy session
	listReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions", nil), "uid-member", "member@example.com", "member")
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("shared member GET /api/sessions status = %d, want %d", listRec.Code, http.StatusOK)
	}
	var listed []*Session
	if err := json.NewDecoder(listRec.Body).Decode(&listed); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listed) != 1 || listed[0].ID != "sess_legacy_shared" {
		t.Errorf("shared member GET /api/sessions = %+v, want [sess_legacy_shared]", listed)
	}

	getReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_legacy_shared", nil), "uid-member", "member@example.com", "member")
	getRec := httptest.NewRecorder()
	mux.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Errorf("shared member GET legacy session status = %d, want %d (body: %s)", getRec.Code, http.StatusOK, getRec.Body.String())
	}

	audioReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_legacy_shared/audio", nil), "uid-member", "member@example.com", "member")
	audioRec := httptest.NewRecorder()
	mux.ServeHTTP(audioRec, audioReq)
	if audioRec.Code != http.StatusOK {
		t.Errorf("shared member GET legacy session audio status = %d, want %d", audioRec.Code, http.StatusOK)
	}

	// Shared non-admin member remains read-only (cannot delete or re-share legacy session)
	delReq := asCaller(httptest.NewRequest(http.MethodDelete, "/api/sessions/sess_legacy_shared", nil), "uid-member", "member@example.com", "member")
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusForbidden {
		t.Errorf("shared member DELETE legacy session status = %d, want %d", delRec.Code, http.StatusForbidden)
	}

	reshareReq := asCaller(
		httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_legacy_shared/sharing", bytes.NewReader([]byte(`{"shared_with":[]}`))),
		"uid-member", "member@example.com", "member",
	)
	reshareReq.Header.Set("Content-Type", "application/json")
	reshareRec := httptest.NewRecorder()
	mux.ServeHTTP(reshareRec, reshareReq)
	if reshareRec.Code != http.StatusForbidden {
		t.Errorf("shared member PATCH /sharing legacy session status = %d, want %d", reshareRec.Code, http.StatusForbidden)
	}

	// Unshared non-admin still gets uniform 404
	otherReq := asCaller(httptest.NewRequest(http.MethodGet, "/api/sessions/sess_legacy_shared", nil), "uid-other", "other@example.com", "member")
	otherRec := httptest.NewRecorder()
	mux.ServeHTTP(otherRec, otherReq)
	if otherRec.Code != http.StatusNotFound {
		t.Errorf("unshared non-admin GET legacy session status = %d, want %d", otherRec.Code, http.StatusNotFound)
	}
	if strings.TrimSpace(otherRec.Body.String()) != "session not found" {
		t.Errorf("unshared non-admin GET legacy session body = %q, want %q", strings.TrimSpace(otherRec.Body.String()), "session not found")
	}
}

func TestSpeakerRosterAccessibilityMarkup(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}

	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	req := httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /static/app.js status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, want := range []string{
		`class="speaker-save-btn"`,
		`aria-label="Save name for ' + escapeHtml(sp.displayName) + '"`,
		`<lustrous-togglable-button class="speaker-me-btn"`,
		`(sp.isUser ? ' selected' : '')`,
		`aria-label="Me for ' + escapeHtml(sp.displayName) + '"`,
		`<span aria-hidden="true"> ✓</span>`,
		`addEventListener("lustrous-change"`,
		`'.speaker-me-btn[data-speaker-id="' + speakerId + '"]'`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("GET /static/app.js missing speaker roster accessibility marker %q", want)
		}
	}

	cssReq := httptest.NewRequest(http.MethodGet, "/static/app.css", nil)
	cssRec := httptest.NewRecorder()
	handler.ServeHTTP(cssRec, cssReq)
	if cssRec.Code != http.StatusOK {
		t.Fatalf("GET /static/app.css status = %d, want %d", cssRec.Code, http.StatusOK)
	}
	combined := body + "\n" + cssRec.Body.String()
	for _, unwanted := range []string{
		`<lustrous-button class="speaker-me-btn"`,
		`<button type="button" class="speaker-me-btn"`,
		`.speaker-me-btn {`,
	} {
		if strings.Contains(combined, unwanted) {
			t.Errorf("SPA assets unexpectedly contain %q, want <lustrous-togglable-button>", unwanted)
		}
	}
}

func TestWebSPALiveRegionMarkup(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}

	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	htmlMarkers := []string{
		`<lustrous-live-region id="app-live-region" region-role="status"></lustrous-live-region>`,
		`id="dup-dialog-content"`,
		`<lustrous-live-region id="dup-live-region" region-role="status"></lustrous-live-region>`,
	}
	for _, marker := range htmlMarkers {
		if !strings.Contains(body, marker) {
			t.Errorf("GET / body missing live-region marker %q", marker)
		}
	}

	jsReq := httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
	jsRec := httptest.NewRecorder()
	handler.ServeHTTP(jsRec, jsReq)
	if jsRec.Code != http.StatusOK {
		t.Fatalf("GET /static/app.js status = %d, want %d", jsRec.Code, http.StatusOK)
	}
	jsBody := jsRec.Body.String()
	jsMarkers := []string{
		`function announceStatus(`,
		`function renderLoadingState(`,
		`function renderStatusBanner(`,
		`function activateView(`,
		`updateSessionCards({ announceSearch: false })`,
		`loadAudioPlayer(sessionId, token, { autoplay: true })`,
	}
	for _, marker := range jsMarkers {
		if !strings.Contains(jsBody, marker) {
			t.Errorf("GET /static/app.js missing live-region marker %q", marker)
		}
	}
	forbiddenMarkers := []string{
		`id="sr-live-polite"`,
		`id="sr-live-assertive"`,
		`id="dup-sr-live-polite"`,
		`id="dup-sr-live-assertive"`,
	}
	for _, marker := range forbiddenMarkers {
		if strings.Contains(body, marker) || strings.Contains(jsBody, marker) {
			t.Errorf("SPA assets should not contain duplicate live-region marker %q", marker)
		}
	}
}

func TestListSessionsOmitsSmartTranscriptAndPreservesDetail(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}

	now := time.Now().UTC()
	smartText := "We decided to move the design review to Thursday at 3:00 PM."
	legacySmartText := "Legacy smart transcript prose from before transcription_mode was recorded."

	seedSessions := []*Session{
		{
			ID:                "sess_smart_standard",
			OwnerUID:          "dev-user-uid",
			DeviceID:          "omi_cv1",
			Title:             "Standard Smart Session",
			Summary:           "Moved design review to Thursday.",
			Status:            StatusCompleted,
			Language:          "en",
			TranscriptionMode: "smart",
			SmartTranscript:   smartText,
			DurationSeconds:   42.0,
			StartedAt:         now.Add(-3 * time.Minute),
			CreatedAt:         now.Add(-3 * time.Minute),
		},
		{
			ID:                "sess_smart_legacy",
			OwnerUID:          "dev-user-uid",
			DeviceID:          "omi_devkit",
			Title:             "Legacy Smart Session",
			Summary:           "Legacy session without transcription_mode.",
			Status:            StatusCompleted,
			Language:          "en",
			TranscriptionMode: "",
			SmartTranscript:   legacySmartText,
			DurationSeconds:   65.0,
			StartedAt:         now.Add(-2 * time.Minute),
			CreatedAt:         now.Add(-2 * time.Minute),
		},
		{
			ID:                "sess_verbatim_plain",
			OwnerUID:          "dev-user-uid",
			DeviceID:          "omi_cv1",
			Title:             "Verbatim Session",
			Summary:           "Plain verbatim conversation.",
			Status:            StatusCompleted,
			Language:          "en",
			TranscriptionMode: "verbatim",
			SmartTranscript:   "   \n\t  ",
			DurationSeconds:   18.0,
			StartedAt:         now.Add(-1 * time.Minute),
			CreatedAt:         now.Add(-1 * time.Minute),
		},
	}
	for _, s := range seedSessions {
		if err := store.SaveSession(ctx, s); err != nil {
			t.Fatalf("SaveSession(%s) failed: %v", s.ID, err)
		}
	}
	if err := store.SaveSegments(ctx, "sess_smart_standard", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Let us meet Tuesday, wait, Thursday at 3 PM.", Start: 0, End: 5.2},
	}); err != nil {
		t.Fatalf("SaveSegments failed: %v", err)
	}

	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	// 1. GET /api/sessions must omit smart_transcript and expose has_smart_transcript
	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var rawItems []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rawItems); err != nil {
		t.Fatalf("Unmarshal raw /api/sessions failed: %v", err)
	}
	if len(rawItems) != 3 {
		t.Fatalf("len(rawItems) = %d, want 3", len(rawItems))
	}

	byID := make(map[string]map[string]any, len(rawItems))
	for _, item := range rawItems {
		id, _ := item["id"].(string)
		byID[id] = item
		if val, exists := item["smart_transcript"]; exists {
			t.Errorf("GET /api/sessions item %q unexpectedly included smart_transcript=%v", id, val)
		}
	}

	if got, _ := byID["sess_smart_standard"]["has_smart_transcript"].(bool); !got {
		t.Errorf("sess_smart_standard has_smart_transcript = %v, want true", byID["sess_smart_standard"]["has_smart_transcript"])
	}
	if got, _ := byID["sess_smart_legacy"]["has_smart_transcript"].(bool); !got {
		t.Errorf("sess_smart_legacy has_smart_transcript = %v, want true", byID["sess_smart_legacy"]["has_smart_transcript"])
	}
	if got, ok := byID["sess_verbatim_plain"]["has_smart_transcript"].(bool); !ok || got {
		t.Errorf("sess_verbatim_plain has_smart_transcript = %v (present=%v), want false", byID["sess_verbatim_plain"]["has_smart_transcript"], ok)
	}

	// 2. GET /api/sessions/{id} must still return the full smart_transcript unchanged (proving MemoryStore was not mutated)
	for id, wantTranscript := range map[string]string{
		"sess_smart_standard": smartText,
		"sess_smart_legacy":   legacySmartText,
	} {
		req = httptest.NewRequest(http.MethodGet, "/api/sessions/"+id, nil)
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/sessions/%s status = %d, want %d", id, rec.Code, http.StatusOK)
		}
		var detail SessionDetail
		if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
			t.Fatalf("Decode(/api/sessions/%s) failed: %v", id, err)
		}
		if detail.SmartTranscript != wantTranscript {
			t.Errorf("GET /api/sessions/%s smart_transcript = %q, want %q", id, detail.SmartTranscript, wantTranscript)
		}
		if !detail.HasSmartTranscript {
			t.Errorf("GET /api/sessions/%s has_smart_transcript = false, want true", id)
		}
		if id == "sess_smart_standard" && len(detail.Segments) != 1 {
			t.Errorf("GET /api/sessions/%s len(segments) = %d, want 1", id, len(detail.Segments))
		}
	}

	// 3. Web SPA list badge check must evaluate has_smart_transcript
	req = httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /static/app.js status = %d, want %d", rec.Code, http.StatusOK)
	}
	wantBadgeCheck := `s.transcription_mode === "smart" || Boolean(s.has_smart_transcript) || Boolean(s.smart_transcript)`
	if !strings.Contains(rec.Body.String(), wantBadgeCheck) {
		t.Errorf("GET /static/app.js missing updated SMART badge check %q", wantBadgeCheck)
	}
}

func TestListSessionsPayloadSizeRegression(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}

	const (
		sessionCount   = 50
		transcriptSize = 10240
		maxListBytes   = 40 * 1024
	)
	largeTranscript := strings.Repeat("a", transcriptSize)
	now := time.Now().UTC()

	baselineSessions := make([]*Session, 0, sessionCount)
	for i := 0; i < sessionCount; i++ {
		s := &Session{
			ID:                 "sess_bench_" + string(rune('a'+i/26)) + string(rune('a'+i%26)),
			OwnerUID:           "dev-user-uid",
			OwnerEmail:         "dev@example.com",
			DeviceID:           "omi_cv1_001",
			Title:              "Weekly Architecture & Product Sync",
			Summary:            "Reviewed API latency, payload budgets, and mobile cache serialization.",
			AudioURL:           "gs://bucket/audio/sess.wav",
			HasAudio:           true,
			Status:             StatusCompleted,
			Language:           "en",
			TranscriptionMode:  "smart",
			SmartTranscript:    largeTranscript,
			HasSmartTranscript: true,
			DurationSeconds:    900.0,
			StartedAt:          now.Add(-time.Duration(i) * time.Minute),
			CreatedAt:          now.Add(-time.Duration(i) * time.Minute),
		}
		if err := store.SaveSession(ctx, s); err != nil {
			t.Fatalf("SaveSession(%d) failed: %v", i, err)
		}
		baselineSessions = append(baselineSessions, s)
	}

	baselineBytes, err := json.Marshal(baselineSessions)
	if err != nil {
		t.Fatalf("Marshal baseline failed: %v", err)
	}

	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions status = %d, want %d", rec.Code, http.StatusOK)
	}

	listBytes := rec.Body.Len()
	reductionPct := (1.0 - float64(listBytes)/float64(len(baselineBytes))) * 100.0
	t.Logf("GET /api/sessions payload: %d bytes (baseline with smart_transcript: %d bytes, reduction: %.1f%%)", listBytes, len(baselineBytes), reductionPct)

	if len(baselineBytes) <= 500*1024 {
		t.Fatalf("baseline payload = %d bytes, expected > 500 KB", len(baselineBytes))
	}
	if listBytes > maxListBytes {
		t.Fatalf("GET /api/sessions payload = %d bytes, exceeds %d byte budget", listBytes, maxListBytes)
	}

	var decoded []Session
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("Unmarshal response failed: %v", err)
	}
	if len(decoded) != sessionCount {
		t.Fatalf("len(decoded) = %d, want %d", len(decoded), sessionCount)
	}
	for _, s := range decoded {
		if !s.HasSmartTranscript {
			t.Errorf("session %s has_smart_transcript = false, want true", s.ID)
		}
		if s.SmartTranscript != "" {
			t.Errorf("session %s unexpectedly included %d bytes of smart_transcript", s.ID, len(s.SmartTranscript))
		}
	}
}

type delayedStore struct {
	*MemoryStore

	getSessionDelay  time.Duration
	saveSessionDelay time.Duration
	getSegmentsDelay time.Duration

	getSessionErr  error
	saveSessionErr error
	getSegmentsErr error

	getSessionCalls       atomic.Int32
	saveSessionCalls      atomic.Int32
	getSegmentsCalls      atomic.Int32
	getSessionDetailCalls atomic.Int32
	segmentsCanceled      atomic.Bool

	inFlight    atomic.Int32
	maxInFlight atomic.Int32
}

func newDelayedStore(getSessionDelay, saveSessionDelay, getSegmentsDelay time.Duration) *delayedStore {
	return &delayedStore{
		MemoryStore:      NewMemoryStore(),
		getSessionDelay:  getSessionDelay,
		saveSessionDelay: saveSessionDelay,
		getSegmentsDelay: getSegmentsDelay,
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (d *delayedStore) GetSession(ctx context.Context, id string) (*Session, error) {
	d.getSessionCalls.Add(1)
	cur := d.inFlight.Add(1)
	recordMaxAtomic(&d.maxInFlight, cur)
	defer d.inFlight.Add(-1)

	if err := sleepWithContext(ctx, d.getSessionDelay); err != nil {
		return nil, err
	}
	if d.getSessionErr != nil {
		return nil, d.getSessionErr
	}
	return d.MemoryStore.GetSession(ctx, id)
}

func (d *delayedStore) SaveSession(ctx context.Context, s *Session) error {
	d.saveSessionCalls.Add(1)
	cur := d.inFlight.Add(1)
	recordMaxAtomic(&d.maxInFlight, cur)
	defer d.inFlight.Add(-1)

	if err := sleepWithContext(ctx, d.saveSessionDelay); err != nil {
		return err
	}
	if d.saveSessionErr != nil {
		return d.saveSessionErr
	}
	return d.MemoryStore.SaveSession(ctx, s)
}

func (d *delayedStore) GetSegments(ctx context.Context, sessionID string) ([]Segment, error) {
	d.getSegmentsCalls.Add(1)
	cur := d.inFlight.Add(1)
	recordMaxAtomic(&d.maxInFlight, cur)
	defer d.inFlight.Add(-1)

	if err := sleepWithContext(ctx, d.getSegmentsDelay); err != nil {
		if errors.Is(err, context.Canceled) {
			d.segmentsCanceled.Store(true)
		}
		return nil, err
	}
	if d.getSegmentsErr != nil {
		return nil, d.getSegmentsErr
	}
	return d.MemoryStore.GetSegments(ctx, sessionID)
}

func (d *delayedStore) GetSessionDetail(ctx context.Context, id string) (*SessionDetail, error) {
	d.getSessionDetailCalls.Add(1)
	return loadSessionDetail(ctx, id, d.GetSession, d.GetSegments)
}

func TestHandleUpdateSpeakers_ParallelSaveAndSegments(t *testing.T) {
	const (
		getDelay  = 25 * time.Millisecond
		saveDelay = 60 * time.Millisecond
		segDelay  = 70 * time.Millisecond
	)

	ctx := t.Context()
	store := newDelayedStore(getDelay, saveDelay, segDelay)
	_ = store.MemoryStore.SaveSession(ctx, &Session{
		ID:       "sess_spk_parallel",
		OwnerUID: "dev-user-uid",
		Title:    "Speaker Test",
		Status:   StatusCompleted,
	})
	_ = store.MemoryStore.SaveSegments(ctx, "sess_spk_parallel", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Hello", Start: 0, End: 1.2},
		{Speaker: "Speaker 2", SpeakerID: 1, Text: "Hi there", Start: 1.5, End: 2.8},
	})

	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}
	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	body := `{"speaker_labels":{"0":"Alice","1":"Bob"},"user_speaker_id":1}`
	req := httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_spk_parallel/speakers", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	start := time.Now()
	handler.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH /speakers status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	if got := store.getSessionCalls.Load(); got != 1 {
		t.Errorf("GetSession calls = %d, want 1", got)
	}
	if got := store.getSessionDetailCalls.Load(); got != 0 {
		t.Errorf("GetSessionDetail calls = %d, want 0", got)
	}
	if got := store.saveSessionCalls.Load(); got != 1 {
		t.Errorf("SaveSession calls = %d, want 1", got)
	}
	if got := store.getSegmentsCalls.Load(); got != 1 {
		t.Errorf("GetSegments calls = %d, want 1", got)
	}
	if got := store.maxInFlight.Load(); got < 2 {
		t.Errorf("maxInFlight = %d, want >= 2 (SaveSession and GetSegments must run concurrently)", got)
	}
	serialSum := getDelay + saveDelay + segDelay
	if elapsed >= serialSum-15*time.Millisecond {
		t.Errorf("handleUpdateSpeakers elapsed = %v, want well below serial sum %v", elapsed, serialSum)
	}

	var detail SessionDetail
	if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if detail.SpeakerLabels["0"] != "Alice" || detail.SpeakerLabels["1"] != "Bob" {
		t.Errorf("SpeakerLabels = %v, want Alice/Bob", detail.SpeakerLabels)
	}
	if detail.UserSpeakerID == nil || *detail.UserSpeakerID != 1 {
		t.Errorf("UserSpeakerID = %v, want 1", detail.UserSpeakerID)
	}
	if len(detail.Segments) != 2 {
		t.Fatalf("len(Segments) = %d, want 2", len(detail.Segments))
	}
	if detail.Segments[0].Speaker != "Alice" || detail.Segments[0].IsUser {
		t.Errorf("segment[0] = %+v, want Speaker=Alice IsUser=false", detail.Segments[0])
	}
	if detail.Segments[1].Speaker != "Bob" || !detail.Segments[1].IsUser {
		t.Errorf("segment[1] = %+v, want Speaker=Bob IsUser=true", detail.Segments[1])
	}
}

func TestHandleUpdateSpeakers_ErrorPrecedence(t *testing.T) {
	t.Run("save_error_takes_precedence_and_cancels_segments", func(t *testing.T) {
		ctx := t.Context()
		store := newDelayedStore(0, 10*time.Millisecond, 250*time.Millisecond)
		store.saveSessionErr = errors.New("firestore write unavailable")
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:       "sess_spk_err1",
			OwnerUID: "dev-user-uid",
			Status:   StatusCompleted,
		})

		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, nil, web.DefaultWebConfig)
		handler := server.Routes()

		req := httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_spk_err1/speakers", strings.NewReader(`{"speaker_labels":{"0":"Alice"}}`))
		rec := httptest.NewRecorder()

		start := time.Now()
		handler.ServeHTTP(rec, req)
		elapsed := time.Since(start)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if !strings.Contains(rec.Body.String(), "failed to save speaker labels") {
			t.Errorf("body = %q, want substring %q", rec.Body.String(), "failed to save speaker labels")
		}
		if !store.segmentsCanceled.Load() {
			t.Errorf("expected GetSegments context to be canceled when SaveSession fails")
		}
		if elapsed >= 150*time.Millisecond {
			t.Errorf("elapsed = %v, expected fast cancellation well before 250ms segment delay", elapsed)
		}
	})

	t.Run("segments_error_not_masked_by_canceled_save", func(t *testing.T) {
		ctx := t.Context()
		store := newDelayedStore(0, 250*time.Millisecond, 10*time.Millisecond)
		store.getSegmentsErr = errors.New("segments read failed")
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:       "sess_spk_err2",
			OwnerUID: "dev-user-uid",
			Status:   StatusCompleted,
		})

		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, nil, web.DefaultWebConfig)
		handler := server.Routes()

		req := httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_spk_err2/speakers", strings.NewReader(`{"speaker_labels":{"0":"Alice"}}`))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if !strings.Contains(rec.Body.String(), "failed to load updated session") {
			t.Errorf("body = %q, want substring %q", rec.Body.String(), "failed to load updated session")
		}
	})
}

func TestHandleGetSession_ParallelReadsAndAuthCancel(t *testing.T) {
	t.Run("authorized_reads_run_in_parallel", func(t *testing.T) {
		const (
			getDelay = 60 * time.Millisecond
			segDelay = 70 * time.Millisecond
		)

		ctx := t.Context()
		store := newDelayedStore(getDelay, 0, segDelay)
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:            "sess_get_parallel",
			OwnerUID:      "dev-user-uid",
			Title:         "Parallel Read",
			Status:        StatusCompleted,
			SpeakerLabels: map[string]string{"0": "Alice"},
		})
		_ = store.MemoryStore.SaveSegments(ctx, "sess_get_parallel", []Segment{
			{Speaker: "Speaker 1", SpeakerID: 0, Text: "Hello", Start: 0, End: 1.0},
		})

		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, nil, web.DefaultWebConfig)
		handler := server.Routes()

		req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_get_parallel", nil)
		rec := httptest.NewRecorder()
		start := time.Now()
		handler.ServeHTTP(rec, req)
		elapsed := time.Since(start)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/sessions/sess_get_parallel status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
		}
		if got := store.maxInFlight.Load(); got < 2 {
			t.Errorf("maxInFlight = %d, want >= 2", got)
		}
		if elapsed >= getDelay+segDelay-15*time.Millisecond {
			t.Errorf("elapsed = %v, want well below serial sum %v", elapsed, getDelay+segDelay)
		}
		var detail SessionDetail
		if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if len(detail.Segments) != 1 || detail.Segments[0].Speaker != "Alice" {
			t.Errorf("unexpected segments: %+v", detail.Segments)
		}
	})

	t.Run("forbidden_cancels_segments", func(t *testing.T) {
		ctx := t.Context()
		store := newDelayedStore(10*time.Millisecond, 0, 250*time.Millisecond)
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:       "sess_get_forbidden",
			OwnerUID: "other-owner",
			Status:   StatusCompleted,
		})

		server := NewServer(store, &NoopAudioStore{}, nil, nil, nil, nil, web.DefaultWebConfig)
		mux := http.NewServeMux()
		mux.HandleFunc("GET /api/sessions/{id}", server.handleGetSession)

		req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_get_forbidden", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "intruder-uid", "intruder@example.com", "member"))
		rec := httptest.NewRecorder()

		start := time.Now()
		mux.ServeHTTP(rec, req)
		elapsed := time.Since(start)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
		if strings.TrimSpace(rec.Body.String()) != "session not found" {
			t.Errorf("body = %q, want %q", strings.TrimSpace(rec.Body.String()), "session not found")
		}
		if !store.segmentsCanceled.Load() {
			t.Errorf("expected GetSegments to be canceled on unauthorized session")
		}
		if elapsed >= 150*time.Millisecond {
			t.Errorf("elapsed = %v, expected fast cancellation", elapsed)
		}
	})
}

func TestFirestoreGetSessionDetail_ConcurrencyAndErrorPrecedence(t *testing.T) {
	t.Run("parallel_success_and_speaker_labels", func(t *testing.T) {
		const (
			sessionDelay  = 50 * time.Millisecond
			segmentsDelay = 60 * time.Millisecond
		)

		var inFlight, maxInFlight atomic.Int32
		userSpeaker := 0
		start := time.Now()
		detail, err := loadSessionDetail(
			t.Context(),
			"sess_detail_ok",
			func(ctx context.Context, id string) (*Session, error) {
				recordMaxAtomic(&maxInFlight, inFlight.Add(1))
				defer inFlight.Add(-1)
				if err := sleepWithContext(ctx, sessionDelay); err != nil {
					return nil, err
				}
				return &Session{
					ID:            id,
					Title:         "Detail OK",
					SpeakerLabels: map[string]string{"0": "Host"},
					UserSpeakerID: &userSpeaker,
				}, nil
			},
			func(ctx context.Context, _ string) ([]Segment, error) {
				recordMaxAtomic(&maxInFlight, inFlight.Add(1))
				defer inFlight.Add(-1)
				if err := sleepWithContext(ctx, segmentsDelay); err != nil {
					return nil, err
				}
				return []Segment{
					{Speaker: "Speaker 1", SpeakerID: 0, Text: "Welcome", Start: 0, End: 1.0},
				}, nil
			},
		)
		elapsed := time.Since(start)

		if err != nil {
			t.Fatalf("loadSessionDetail error = %v", err)
		}
		if maxInFlight.Load() < 2 {
			t.Errorf("maxInFlight = %d, want >= 2", maxInFlight.Load())
		}
		if elapsed >= sessionDelay+segmentsDelay-15*time.Millisecond {
			t.Errorf("elapsed = %v, want well below serial sum %v", elapsed, sessionDelay+segmentsDelay)
		}
		if len(detail.Segments) != 1 || detail.Segments[0].Speaker != "Host" || !detail.Segments[0].IsUser {
			t.Errorf("unexpected segments: %+v", detail.Segments)
		}
	})

	t.Run("session_error_precedes_segments_error_and_cancels", func(t *testing.T) {
		wantSessionErr := errors.New("session not found")
		segmentsErr := errors.New("segments failure")
		var segmentsCanceled atomic.Bool

		_, err := loadSessionDetail(
			t.Context(),
			"sess_missing",
			func(ctx context.Context, _ string) (*Session, error) {
				if err := sleepWithContext(ctx, 10*time.Millisecond); err != nil {
					return nil, err
				}
				return nil, wantSessionErr
			},
			func(ctx context.Context, _ string) ([]Segment, error) {
				if err := sleepWithContext(ctx, 200*time.Millisecond); err != nil {
					if errors.Is(err, context.Canceled) {
						segmentsCanceled.Store(true)
					}
					return nil, segmentsErr
				}
				return nil, segmentsErr
			},
		)

		if !errors.Is(err, wantSessionErr) {
			t.Errorf("err = %v, want %v", err, wantSessionErr)
		}
		if !segmentsCanceled.Load() {
			t.Errorf("expected segments goroutine context to be canceled")
		}
	})

	t.Run("segments_error_returned_when_session_canceled", func(t *testing.T) {
		wantSegmentsErr := errors.New("segments query failed")

		_, err := loadSessionDetail(
			t.Context(),
			"sess_seg_err",
			func(ctx context.Context, id string) (*Session, error) {
				if err := sleepWithContext(ctx, 200*time.Millisecond); err != nil {
					return nil, fmt.Errorf("failed to get session %s: %w", id, err)
				}
				return &Session{ID: id}, nil
			},
			func(_ context.Context, _ string) ([]Segment, error) {
				return nil, wantSegmentsErr
			},
		)

		if !errors.Is(err, wantSegmentsErr) {
			t.Errorf("err = %v, want %v", err, wantSegmentsErr)
		}
	})
}

func newFakeGCSStore(t testing.TB, handler http.HandlerFunc) (*GCSStore, *httptest.Server) {
	t.Helper()
	ts := httptest.NewServer(handler)
	client, err := storage.NewClient(
		context.Background(),
		option.WithHTTPClient(ts.Client()),
		option.WithEndpoint(ts.URL),
		option.WithoutAuthentication(),
	)
	if err != nil {
		ts.Close()
		t.Fatalf("storage.NewClient failed: %v", err)
	}
	return &GCSStore{client: client, bucket: "test-bucket"}, ts
}

func TestGCSStoreDownloadWAV_SingleRequest(t *testing.T) {
	wavPayload := buildPCM16WAV(make([]byte, 640), 16000, 1)

	t.Run("single_request_returns_size_and_body", func(t *testing.T) {
		var reqCount atomic.Int32
		gcs, ts := newFakeGCSStore(t, func(w http.ResponseWriter, r *http.Request) {
			reqCount.Add(1)
			w.Header().Set("Content-Type", "audio/wav")
			w.Header().Set("Content-Length", strconv.Itoa(len(wavPayload)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(wavPayload)
		})
		defer ts.Close()
		defer func() { _ = gcs.Close() }()

		reader, size, err := gcs.DownloadWAV(t.Context(), "sess_wav_1")
		if err != nil {
			t.Fatalf("DownloadWAV error = %v", err)
		}
		data, readErr := io.ReadAll(reader)
		_ = reader.Close()
		if readErr != nil {
			t.Fatalf("ReadAll error = %v", readErr)
		}

		if got := reqCount.Load(); got != 1 {
			t.Errorf("HTTP request count = %d, want 1 (no extra obj.Attrs lookup)", got)
		}
		if size != int64(len(wavPayload)) {
			t.Errorf("size = %d, want %d", size, len(wavPayload))
		}
		if !bytes.Equal(data, wavPayload) {
			t.Errorf("downloaded payload length = %d, want %d", len(data), len(wavPayload))
		}
	})

	t.Run("not_found_wraps_err_object_not_exist", func(t *testing.T) {
		var reqCount atomic.Int32
		gcs, ts := newFakeGCSStore(t, func(w http.ResponseWriter, r *http.Request) {
			reqCount.Add(1)
			http.Error(w, "No such object", http.StatusNotFound)
		})
		defer ts.Close()
		defer func() { _ = gcs.Close() }()

		_, _, err := gcs.DownloadWAV(t.Context(), "sess_missing_wav")
		if err == nil {
			t.Fatalf("DownloadWAV expected error, got nil")
		}
		if got := reqCount.Load(); got != 1 {
			t.Errorf("HTTP request count = %d, want 1", got)
		}
		if !errors.Is(err, storage.ErrObjectNotExist) {
			t.Errorf("err = %v, want errors.Is(_, storage.ErrObjectNotExist)", err)
		}
		if !strings.Contains(err.Error(), "audio object not found") {
			t.Errorf("err = %q, want substring %q", err.Error(), "audio object not found")
		}
	})
}

func BenchmarkGetSessionDetail(b *testing.B) {
	const rtt = 25 * time.Millisecond
	ctx := context.Background()
	store := newDelayedStore(rtt, 0, rtt)
	_ = store.MemoryStore.SaveSession(ctx, &Session{
		ID:            "bench_detail",
		OwnerUID:      "dev-user-uid",
		Status:        StatusCompleted,
		SpeakerLabels: map[string]string{"0": "Alice"},
	})
	_ = store.MemoryStore.SaveSegments(ctx, "bench_detail", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Hello", Start: 0, End: 1.0},
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := store.GetSessionDetail(ctx, "bench_detail"); err != nil {
			b.Fatalf("GetSessionDetail failed: %v", err)
		}
	}
	b.StopTimer()
	totalRPCs := store.getSessionCalls.Load() + store.getSegmentsCalls.Load()
	b.ReportMetric(float64(totalRPCs)/float64(b.N), "rpcs/op")
}

func BenchmarkUpdateSpeakers(b *testing.B) {
	const rtt = 25 * time.Millisecond
	ctx := context.Background()
	store := newDelayedStore(rtt, rtt, rtt)
	_ = store.MemoryStore.SaveSession(ctx, &Session{
		ID:       "bench_speakers",
		OwnerUID: "dev-user-uid",
		Status:   StatusCompleted,
	})
	_ = store.MemoryStore.SaveSegments(ctx, "bench_speakers", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Hello", Start: 0, End: 1.0},
	})

	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		b.Fatalf("NewAuthenticator failed: %v", err)
	}
	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, nil, web.DefaultWebConfig)
	handler := server.Routes()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPatch, "/api/sessions/bench_speakers/speakers", strings.NewReader(`{"speaker_labels":{"0":"Alice"}}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("PATCH /speakers status = %d, want 200", rec.Code)
		}
	}
	b.StopTimer()
	totalRPCs := store.getSessionCalls.Load() + store.saveSessionCalls.Load() + store.getSegmentsCalls.Load()
	b.ReportMetric(float64(store.getSessionCalls.Load())/float64(b.N), "get_session/op")
	b.ReportMetric(float64(totalRPCs)/float64(b.N), "rpcs/op")
}

func BenchmarkDownloadWAV(b *testing.B) {
	const rtt = 25 * time.Millisecond
	wavPayload := buildPCM16WAV(make([]byte, 640), 16000, 1)
	var reqCount atomic.Int32

	gcs, ts := newFakeGCSStore(b, func(w http.ResponseWriter, r *http.Request) {
		reqCount.Add(1)
		time.Sleep(rtt)
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Content-Length", strconv.Itoa(len(wavPayload)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(wavPayload)
	})
	defer ts.Close()
	defer func() { _ = gcs.Close() }()

	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader, _, err := gcs.DownloadWAV(ctx, "bench_wav")
		if err != nil {
			b.Fatalf("DownloadWAV failed: %v", err)
		}
		_, _ = io.Copy(io.Discard, reader)
		_ = reader.Close()
	}
	b.StopTimer()
	b.ReportMetric(float64(reqCount.Load())/float64(b.N), "http_reqs/op")
}

func TestLiveProxyWaitAndRecoverAbortsWhenSupersededByReconnect(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
	lp.SetPersistence(store, audioStore)
	lp.orphanGracePeriod = 80 * time.Millisecond

	sessionID := "sess_reconnect_guard"
	if err := store.SaveSession(ctx, &Session{
		ID:        sessionID,
		OwnerUID:  "uid-owner",
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Connection 1 registers and then disconnects (e.g. proactive 9-min rotation or network drop).
	gen1 := lp.registerLiveSession(sessionID)
	lp.unregisterLiveSession(sessionID)

	// Connection 2 reconnects shortly after while Connection 1 is inside its orphan grace window.
	done := make(chan struct{})
	callerCtx := ContextWithCaller(ctx, "uid-owner", "owner@example.com", "member")
	go func() {
		defer close(done)
		lp.waitAndRecoverOrphanedSessionGen(callerCtx, sessionID, gen1, make([]byte, 32000))
	}()

	time.Sleep(15 * time.Millisecond)
	gen2 := lp.registerLiveSession(sessionID)
	if gen2 <= gen1 {
		t.Fatalf("expected gen2 > gen1, got gen1=%d gen2=%d", gen1, gen2)
	}
	<-done

	// Session must remain StatusRecording (NOT overwritten to StatusFailed by Connection 1).
	sess, err := store.GetSession(ctx, sessionID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if sess.Status != StatusRecording {
		t.Errorf("session status = %q, want %q (stale orphan recovery should abort on reconnect)", sess.Status, StatusRecording)
	}

	// Even after Connection 2 later disconnects, Connection 1's superseded generation must still report superseded.
	lp.unregisterLiveSession(sessionID)
	if !lp.isSessionActiveOrSuperseded(sessionID, gen1) {
		t.Errorf("expected gen1 (%d) to remain superseded after gen2 (%d)", gen1, gen2)
	}
	if lp.isSessionActiveOrSuperseded(sessionID, gen2) {
		t.Errorf("expected gen2 (%d) to be eligible for orphan recovery once unregistered", gen2)
	}
}

func buildMultipartWAVPayload(tb testing.TB, wav []byte, extraFields map[string]string) ([]byte, string) {
	tb.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range extraFields {
		if err := mw.WriteField(k, v); err != nil {
			tb.Fatalf("WriteField(%q) failed: %v", k, err)
		}
	}
	fw, err := mw.CreateFormFile("audio", "recording.wav")
	if err != nil {
		tb.Fatalf("CreateFormFile(audio) failed: %v", err)
	}
	if _, err := fw.Write(wav); err != nil {
		tb.Fatalf("Write(wav) failed: %v", err)
	}
	if err := mw.Close(); err != nil {
		tb.Fatalf("multipart.Writer.Close() failed: %v", err)
	}
	return buf.Bytes(), mw.FormDataContentType()
}

func TestHandleUploadAudio_MultipartStreaming(t *testing.T) {
	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	sum := sha256.Sum256(wav)
	wantHash := hex.EncodeToString(sum[:])

	newTestServer := func(t *testing.T) (*MemoryStore, http.Handler) {
		t.Helper()
		ctx := t.Context()
		store := NewMemoryStore()
		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		spaTmpl, err := web.ParseTemplates()
		if err != nil {
			t.Fatalf("ParseTemplates failed: %v", err)
		}
		gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
		gemini.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				_, _ = io.Copy(io.Discard, req.Body)
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			}),
		}
		server := NewServer(store, &stubAudioStore{}, gemini, nil, auth, spaTmpl, web.DefaultWebConfig)
		return store, server.Routes()
	}

	t.Run("valid_multipart_with_extra_parts", func(t *testing.T) {
		store, handler := newTestServer(t)
		body, contentType := buildMultipartWAVPayload(t, wav, map[string]string{
			"meta":   "ignored-value",
			"source": "pixel",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-mp-valid/audio?summary=false", bytes.NewReader(body))
		req.Header.Set("Content-Type", contentType)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		sess, err := store.GetSession(t.Context(), "sess-mp-valid")
		if err != nil {
			t.Fatalf("GetSession failed: %v", err)
		}
		if sess.AudioSHA256 != wantHash {
			t.Errorf("AudioSHA256 = %q, want %q", sess.AudioSHA256, wantHash)
		}
		if sess.AudioBytes != int64(len(wav)) {
			t.Errorf("AudioBytes = %d, want %d", sess.AudioBytes, len(wav))
		}
	})

	t.Run("missing_audio_part_returns_400", func(t *testing.T) {
		_, handler := newTestServer(t)
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("other", "value")
		_ = mw.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-mp-missing/audio", bytes.NewReader(buf.Bytes()))
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d (body: %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("malformed_multipart_header_returns_400", func(t *testing.T) {
		_, handler := newTestServer(t)
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-mp-badhdr/audio", strings.NewReader("not-multipart"))
		req.Header.Set("Content-Type", "multipart/form-data")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d (body: %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("oversized_multipart_returns_400", func(t *testing.T) {
		_, handler := newTestServer(t)
		pr, pw := io.Pipe()
		mw := multipart.NewWriter(pw)
		contentType := mw.FormDataContentType()

		go func() {
			defer func() { _ = pw.Close() }()
			fw, err := mw.CreateFormFile("audio", "huge.wav")
			if err != nil {
				return
			}
			chunk := make([]byte, 1<<20)
			written := 0
			target := maxAudioBodyBytes + (1 << 20)
			for written < target {
				n, err := fw.Write(chunk)
				if err != nil {
					return
				}
				written += n
			}
			_ = mw.Close()
		}()

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-mp-huge/audio", pr)
		req.Header.Set("Content-Type", contentType)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		_ = pr.Close()

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d (body: %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})
}

func TestHandleUploadAudio_GCSReleaseAndInlineFallback(t *testing.T) {
	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	wantB64 := base64.StdEncoding.EncodeToString(wav)

	tests := []struct {
		name       string
		audioStore AudioStore
		async      bool
		wantURI    string
		wantInline bool
	}{
		{
			name:       "gcs_sync_uses_uri_and_preserves_audio_bytes",
			audioStore: &stubAudioStore{},
			async:      false,
			wantURI:    "gs://test-bucket/sessions/sess-gcs-sync/audio.wav",
			wantInline: false,
		},
		{
			name:       "gcs_async_uses_uri_and_preserves_audio_bytes",
			audioStore: &stubAudioStore{},
			async:      true,
			wantURI:    "gs://test-bucket/sessions/sess-gcs-async/audio.wav",
			wantInline: false,
		},
		{
			name:       "noop_memory_uri_falls_back_to_inline",
			audioStore: &NoopAudioStore{},
			async:      false,
			wantURI:    "",
			wantInline: true,
		},
		{
			name:       "gcs_error_falls_back_to_inline",
			audioStore: &stubAudioStore{err: errors.New("gcs unavailable")},
			async:      false,
			wantURI:    "",
			wantInline: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			store := NewMemoryStore()
			auth, err := NewAuthenticator(ctx, "test-proj", store, true)
			if err != nil {
				t.Fatalf("NewAuthenticator failed: %v", err)
			}
			spaTmpl, err := web.ParseTemplates()
			if err != nil {
				t.Fatalf("ParseTemplates failed: %v", err)
			}

			var gotInput interactionsAudioInput
			var interactionsCalls atomic.Int32
			gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
			gemini.httpClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if !strings.Contains(req.URL.String(), "/interactions") {
						_, _ = io.Copy(io.Discard, req.Body)
						return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Test Title")), nil
					}
					interactionsCalls.Add(1)
					var decoded interactionsCreateRequest
					if err := json.NewDecoder(req.Body).Decode(&decoded); err != nil {
						return nil, fmt.Errorf("decode interactions request: %w", err)
					}
					if len(decoded.Input) > 0 {
						gotInput = decoded.Input[0]
					}
					return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
				}),
			}

			server := NewServer(store, tc.audioStore, gemini, nil, auth, spaTmpl, web.DefaultWebConfig)
			handler := server.Routes()

			sessID := "sess-gcs-sync"
			if tc.async {
				sessID = "sess-gcs-async"
			} else if tc.wantInline {
				sessID = "sess-inline-fallback"
			}
			path := "/api/sessions/" + sessID + "/audio?summary=false"
			if tc.async {
				path += "&async=true"
			}

			body, contentType := buildMultipartWAVPayload(t, wav, nil)
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
			req.Header.Set("Content-Type", contentType)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			wantStatus := http.StatusOK
			if tc.async {
				wantStatus = http.StatusAccepted
			}
			if rec.Code != wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, wantStatus, rec.Body.String())
			}
			if tc.async {
				server.WaitForBackgroundJobs()
			}

			if interactionsCalls.Load() != 1 {
				t.Fatalf("interactions calls = %d, want 1", interactionsCalls.Load())
			}
			if gotInput.URI != tc.wantURI {
				t.Errorf("interactions input URI = %q, want %q", gotInput.URI, tc.wantURI)
			}
			if tc.wantInline {
				if gotInput.Data != wantB64 {
					t.Errorf("interactions input Data len = %d, want base64 len %d", len(gotInput.Data), len(wantB64))
				}
			} else if gotInput.Data != "" {
				t.Errorf("interactions input Data = %d bytes, want empty when GCS URI is set", len(gotInput.Data))
			}

			sess, err := store.GetSession(ctx, sessID)
			if err != nil {
				t.Fatalf("GetSession(%q) failed: %v", sessID, err)
			}
			if sess.AudioBytes != int64(len(wav)) {
				t.Errorf("session.AudioBytes = %d, want %d", sess.AudioBytes, len(wav))
			}
		})
	}
}

func BenchmarkHandleUploadAudio_Multipart10MB(b *testing.B) {
	ctx := context.Background()
	wav := buildPCM16WAV(make([]byte, 10<<20), 16000, 1)
	mpBody, contentType := buildMultipartWAVPayload(b, wav, map[string]string{"source": "pixel"})

	runBench := func(b *testing.B, async bool) {
		store := NewMemoryStore()
		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			b.Fatalf("NewAuthenticator failed: %v", err)
		}
		spaTmpl, err := web.ParseTemplates()
		if err != nil {
			b.Fatalf("ParseTemplates failed: %v", err)
		}
		gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
		gemini.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				_, _ = io.Copy(io.Discard, req.Body)
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			}),
		}
		server := NewServer(store, &stubAudioStore{}, gemini, nil, auth, spaTmpl, web.DefaultWebConfig)
		handler := server.Routes()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sessID := fmt.Sprintf("bench-mp-%d", i)
			path := "/api/sessions/" + sessID + "/audio?summary=false"
			wantCode := http.StatusOK
			if async {
				path += "&async=true"
				wantCode = http.StatusAccepted
			}
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(mpBody))
			req.Header.Set("Content-Type", contentType)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != wantCode {
				b.Fatalf("POST /audio status = %d, want %d (body: %s)", rec.Code, wantCode, rec.Body.String())
			}
			if async {
				server.WaitForBackgroundJobs()
			}
		}
	}

	b.Run("SyncGCS", func(b *testing.B) { runBench(b, false) })
	b.Run("AsyncGCS", func(b *testing.B) { runBench(b, true) })
}

func TestValidateClientAudioFrame(t *testing.T) {
	tests := []struct {
		name         string
		msgType      websocket.MessageType
		payload      []byte
		wantErr      bool
		wantMimeType string
		wantPCM      string
	}{
		{
			name:         "valid_pcm_16000",
			msgType:      websocket.MessageText,
			payload:      []byte(`{"audio":"U0VOVElORUw=","mimeType":"audio/pcm;rate=16000"}`),
			wantMimeType: "audio/pcm;rate=16000",
			wantPCM:      "SENTINEL",
		},
		{
			name:         "valid_pcm_bare",
			msgType:      websocket.MessageText,
			payload:      []byte(`{"audio":"U0VOVElORUw=","mimeType":"audio/pcm"}`),
			wantMimeType: "audio/pcm",
			wantPCM:      "SENTINEL",
		},
		{
			name:         "valid_default_mime_when_empty",
			msgType:      websocket.MessageText,
			payload:      []byte(`{"audio":"U0VOVElORUw="}`),
			wantMimeType: "audio/pcm;rate=16000",
			wantPCM:      "SENTINEL",
		},
		{
			name:         "valid_mime_with_space_normalized",
			msgType:      websocket.MessageText,
			payload:      []byte(`{"audio":"U0VOVElORUw=","mimeType":"AUDIO/PCM; rate=16000"}`),
			wantMimeType: "audio/pcm;rate=16000",
			wantPCM:      "SENTINEL",
		},
		{
			name:    "reject_non_audio_json",
			msgType: websocket.MessageText,
			payload: []byte(`{"marker":"non-audio-passthrough-check"}`),
			wantErr: true,
		},
		{
			name:    "reject_unknown_field",
			msgType: websocket.MessageText,
			payload: []byte(`{"audio":"U0VOVElORUw=","mimeType":"audio/pcm;rate=16000","extra":"nope"}`),
			wantErr: true,
		},
		{
			name:    "reject_trailing_json",
			msgType: websocket.MessageText,
			payload: []byte(`{"audio":"U0VOVElORUw="}{"extra":1}`),
			wantErr: true,
		},
		{
			name:    "reject_non_pcm_mime_image_png",
			msgType: websocket.MessageText,
			payload: []byte(`{"audio":"AAAA","mimeType":"image/png"}`),
			wantErr: true,
		},
		{
			name:    "reject_disallowed_audio_wav",
			msgType: websocket.MessageText,
			payload: []byte(`{"audio":"AAAA","mimeType":"audio/wav"}`),
			wantErr: true,
		},
		{
			name:    "reject_empty_audio",
			msgType: websocket.MessageText,
			payload: []byte(`{"audio":"","mimeType":"audio/pcm;rate=16000"}`),
			wantErr: true,
		},
		{
			name:    "reject_json_null",
			msgType: websocket.MessageText,
			payload: []byte(`null`),
			wantErr: true,
		},
		{
			name:    "reject_invalid_base64",
			msgType: websocket.MessageText,
			payload: []byte(`{"audio":"!!!not-base64!!!","mimeType":"audio/pcm;rate=16000"}`),
			wantErr: true,
		},
		{
			name:    "reject_base64_with_newline",
			msgType: websocket.MessageText,
			payload: []byte("{\"audio\":\"AA\\nAA\",\"mimeType\":\"audio/pcm;rate=16000\"}"),
			wantErr: true,
		},
		{
			name:    "reject_binary_non_utf8_frame",
			msgType: websocket.MessageBinary,
			payload: []byte{0xff, 0xfe, 0x00, 0x01},
			wantErr: true,
		},
		{
			name:    "reject_non_utf8_text_payload",
			msgType: websocket.MessageText,
			payload: []byte{0xff, 0xfe},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, pcm, mimeType, err := validateClientAudioFrame(tc.msgType, tc.payload)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("validateClientAudioFrame(%s) succeeded (mime=%q, pcm=%d bytes), want error", tc.name, mimeType, len(pcm))
				}
				return
			}
			if err != nil {
				t.Fatalf("validateClientAudioFrame(%s) unexpected error: %v", tc.name, err)
			}
			if mimeType != tc.wantMimeType {
				t.Errorf("mimeType = %q, want %q", mimeType, tc.wantMimeType)
			}
			if string(pcm) != tc.wantPCM {
				t.Errorf("decoded PCM = %q, want %q", string(pcm), tc.wantPCM)
			}
		})
	}
}

func TestLiveProxyHandleWebSocket_ValidatesAudioFramesAndMimeType(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	var (
		upstreamMu     sync.Mutex
		upstreamFrames []string
	)
	upstreamCh := make(chan string, 16)

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer func() { _ = conn.Close(websocket.StatusNormalClosure, "done") }()

		// 1. Read initial setup message from LiveProxy.
		_, setupData, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		if !bytes.Contains(setupData, []byte(`"setup"`)) {
			return
		}
		// 2. Acknowledge setupComplete.
		if err := conn.Write(r.Context(), websocket.MessageText, []byte(`{"setupComplete":{"sessionId":"vertex-mock-sess"}}`)); err != nil {
			return
		}
		// 3. Record all subsequent frames forwarded by LiveProxy.
		for {
			_, data, err := conn.Read(r.Context())
			if err != nil {
				return
			}
			msg := string(data)
			upstreamMu.Lock()
			upstreamFrames = append(upstreamFrames, msg)
			upstreamMu.Unlock()
			upstreamCh <- msg
		}
	}))
	defer mockUpstream.Close()

	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	sessionID := "sess_live_validate"
	if err := store.SaveSession(ctx, &Session{
		ID:        sessionID,
		OwnerUID:  "dev-user-uid",
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	vertexAuth := &VertexAuth{
		tokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-vertex-token"}),
	}
	liveProxy := NewLiveProxy(vertexAuth, "test-proj", "us", "gemini-transcribe-live-1")
	liveProxy.upstreamURL = "ws" + strings.TrimPrefix(mockUpstream.URL, "http")
	liveProxy.SetPersistence(store, audioStore)
	liveProxy.orphanGracePeriod = 20 * time.Millisecond

	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}
	server := NewServer(store, audioStore, nil, liveProxy, auth, spaTmpl, web.DefaultWebConfig)
	handlerDone := make(chan struct{})
	baseHandler := server.Routes()
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/live" {
			defer close(handlerDone)
		}
		baseHandler.ServeHTTP(w, r)
	}))
	defer proxySrv.Close()

	wsURL := "ws" + strings.TrimPrefix(proxySrv.URL, "http") + "/api/live?session=" + sessionID
	clientConn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("websocket.Dial(%s) failed: %v", wsURL, err)
	}

	readClientEvent := func() ClientTranscriptEvent {
		t.Helper()
		_, data, err := clientConn.Read(ctx)
		if err != nil {
			t.Fatalf("clientConn.Read failed: %v", err)
		}
		var ev ClientTranscriptEvent
		if err := json.Unmarshal(data, &ev); err != nil {
			t.Fatalf("json.Unmarshal client event %q failed: %v", string(data), err)
		}
		return ev
	}

	// Wait for {"type":"ready"}.
	readyEv := readClientEvent()
	if readyEv.Type != "ready" {
		t.Fatalf("first client event type = %q, want %q (event=%+v)", readyEv.Type, "ready", readyEv)
	}

	// Send rejected frames: non-audio JSON, disallowed MIME, invalid base64, binary non-UTF8.
	injectedNonAudio := `{"marker":"non-audio-passthrough-check"}`
	injectedMime := `{"audio":"AAAA","mimeType":"image/png"}`
	invalidBase64 := `{"audio":"!!!not-base64!!!","mimeType":"audio/pcm;rate=16000"}`

	for _, bad := range []struct {
		name    string
		msgType websocket.MessageType
		data    []byte
	}{
		{name: "non_audio", msgType: websocket.MessageText, data: []byte(injectedNonAudio)},
		{name: "bad_mime", msgType: websocket.MessageText, data: []byte(injectedMime)},
		{name: "bad_base64", msgType: websocket.MessageText, data: []byte(invalidBase64)},
		{name: "binary_non_utf8", msgType: websocket.MessageBinary, data: []byte{0xff, 0xfe, 0x00, 0x01}},
	} {
		if err := clientConn.Write(ctx, bad.msgType, bad.data); err != nil {
			t.Fatalf("clientConn.Write(%s) failed: %v", bad.name, err)
		}
		ev := readClientEvent()
		if ev.Type != "error" || ev.Error == "" {
			t.Errorf("after %s frame: client event = %+v, want type=error with message", bad.name, ev)
		}
	}

	// Send valid PCM frames (explicit MIME and empty/default MIME).
	validSentinel := `{"audio":"U0VOVElORUw=","mimeType":"audio/pcm;rate=16000"}`
	validDefaultMime := `{"audio":"U0VOVElORUw="}`

	if err := clientConn.Write(ctx, websocket.MessageText, []byte(validSentinel)); err != nil {
		t.Fatalf("clientConn.Write(validSentinel) failed: %v", err)
	}
	if err := clientConn.Write(ctx, websocket.MessageText, []byte(validDefaultMime)); err != nil {
		t.Fatalf("clientConn.Write(validDefaultMime) failed: %v", err)
	}

	// Wait for the two valid frames to reach mock upstream.
	for i := 0; i < 2; i++ {
		select {
		case <-upstreamCh:
		case <-ctx.Done():
			t.Fatalf("timed out waiting for valid audio frame %d at mock upstream", i+1)
		}
	}

	// Close client connection and wait for HandleWebSocket + orphan recovery to finish.
	_ = clientConn.Close(websocket.StatusNormalClosure, "test done")
	select {
	case <-handlerDone:
	case <-ctx.Done():
		t.Fatalf("timed out waiting for LiveProxy handler to finish")
	}
	liveProxy.WaitForFallbackJobs()

	upstreamMu.Lock()
	gotFrames := append([]string(nil), upstreamFrames...)
	upstreamMu.Unlock()

	if len(gotFrames) != 2 {
		t.Fatalf("mock upstream received %d frames, want 2: %v", len(gotFrames), gotFrames)
	}

	for i, raw := range gotFrames {
		if strings.Contains(raw, "non-audio-passthrough-check") || strings.Contains(raw, "image/png") || strings.Contains(raw, "!!!not-base64!!!") {
			t.Errorf("upstream frame[%d] leaked rejected payload: %s", i, raw)
		}
		var parsed struct {
			RealtimeInput struct {
				MediaChunks []struct {
					MimeType string `json:"mimeType"`
					Data     string `json:"data"`
				} `json:"mediaChunks"`
			} `json:"realtimeInput"`
		}
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			t.Fatalf("unmarshal upstream frame[%d]: %v", i, err)
		}
		if len(parsed.RealtimeInput.MediaChunks) != 1 {
			t.Fatalf("upstream frame[%d] mediaChunks len = %d, want 1", i, len(parsed.RealtimeInput.MediaChunks))
		}
		chunk := parsed.RealtimeInput.MediaChunks[0]
		if chunk.Data != "U0VOVElORUw=" {
			t.Errorf("upstream frame[%d] data = %q, want %q", i, chunk.Data, "U0VOVElORUw=")
		}
		if chunk.MimeType != "audio/pcm;rate=16000" {
			t.Errorf("upstream frame[%d] mimeType = %q, want %q", i, chunk.MimeType, "audio/pcm;rate=16000")
		}
	}

	// Verify fallback PCM recovery captured only the two valid decoded sentinel frames ("SENTINEL" x2 = 16 bytes).
	reader, wavSize, err := audioStore.DownloadWAV(ctx, sessionID)
	if err != nil {
		t.Fatalf("audioStore.DownloadWAV(%s) failed: %v", sessionID, err)
	}
	_ = reader.Close()
	wantWAVSize := int64(44 + len("SENTINEL")*2)
	if wavSize != wantWAVSize {
		t.Errorf("recovered fallback WAV size = %d, want %d (rejected frames must not leak into fallback PCM)", wavSize, wantWAVSize)
	}
}

func buildEmptySegmentsPayload(n int) []byte {
	var b strings.Builder
	b.Grow(16 + n*3)
	b.WriteString(`{"segments":[`)
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{}`)
	}
	b.WriteString(`]}`)
	return []byte(b.String())
}

func TestSaveSegments_EnforcesSegmentLimit(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, nil, web.DefaultWebConfig)
	handler := server.Routes()

	// 1. Oversized payload for a non-existent session must be rejected without creating the session.
	oversized := buildEmptySegmentsPayload(maxSegmentsPerSession + 1)
	req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess_too_many_new/segments", bytes.NewReader(oversized))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("POST oversized segments status = %d, want %d (body: %s)", rec.Code, http.StatusRequestEntityTooLarge, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "too many segments") {
		t.Errorf("oversized error body = %q, want mention of %q", rec.Body.String(), "too many segments")
	}
	if _, err := store.GetSession(ctx, "sess_too_many_new"); err == nil {
		t.Errorf("expected session sess_too_many_new not to be created on oversized segments request")
	}

	// 2. Oversized payload for an existing session must be rejected without mutating metadata or segments.
	existingSess := &Session{
		ID:        "sess_too_many_existing",
		OwnerUID:  "dev-user-uid",
		Title:     "Original Title",
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	}
	if err := store.SaveSession(ctx, existingSess); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}
	if err := store.SaveSegments(ctx, existingSess.ID, []Segment{{Speaker: "Speaker 1", Text: "Keep me", Start: 0, End: 1}}); err != nil {
		t.Fatalf("SaveSegments failed: %v", err)
	}
	oversizedWithTitle := []byte(fmt.Sprintf(`{"title":"Mutated Title","segments":[%s]}`, strings.TrimSuffix(strings.Repeat("{},", maxSegmentsPerSession+1), ",")))
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess_too_many_existing/segments", bytes.NewReader(oversizedWithTitle))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("POST oversized segments (existing) status = %d, want %d (body: %s)", rec.Code, http.StatusRequestEntityTooLarge, rec.Body.String())
	}
	gotSess, err := store.GetSession(ctx, existingSess.ID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if gotSess.Title != "Original Title" || gotSess.Status != StatusRecording {
		t.Errorf("existing session mutated on oversized request: title=%q status=%q", gotSess.Title, gotSess.Status)
	}
	gotSegs, err := store.GetSegments(ctx, existingSess.ID)
	if err != nil {
		t.Fatalf("GetSegments failed: %v", err)
	}
	if len(gotSegs) != 1 || gotSegs[0].Text != "Keep me" {
		t.Errorf("existing segments mutated on oversized request: %+v", gotSegs)
	}

	// 3. Exact boundary (maxSegmentsPerSession) must be accepted.
	atLimit := buildEmptySegmentsPayload(maxSegmentsPerSession)
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess_at_limit/segments", bytes.NewReader(atLimit))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("POST segments at limit status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("Decode response failed: %v", err)
	}
	if gotCount, ok := resp["count"].(float64); !ok || int(gotCount) != maxSegmentsPerSession {
		t.Errorf("response count = %v, want %d", resp["count"], maxSegmentsPerSession)
	}
}

func TestStoreSaveSegments_EnforcesSegmentLimit(t *testing.T) {
	ctx := t.Context()
	tooMany := make([]Segment, maxSegmentsPerSession+1)

	mem := NewMemoryStore()
	if err := mem.SaveSegments(ctx, "sess_mem_limit", tooMany); !errors.Is(err, ErrTooManySegments) {
		t.Errorf("MemoryStore.SaveSegments(len=%d) err = %v, want ErrTooManySegments", len(tooMany), err)
	}
	if segs, err := mem.GetSegments(ctx, "sess_mem_limit"); err != nil || len(segs) != 0 {
		t.Errorf("MemoryStore.GetSegments after rejected write = (%d, %v), want (0, nil)", len(segs), err)
	}

	// FirestoreStore checks the segment count before touching f.client.
	fs := &FirestoreStore{}
	if err := fs.SaveSegments(ctx, "sess_fs_limit", tooMany); !errors.Is(err, ErrTooManySegments) {
		t.Errorf("FirestoreStore.SaveSegments(len=%d) err = %v, want ErrTooManySegments", len(tooMany), err)
	}
}

func TestRunDiarizationAndPersist_ExceedsSegmentLimit(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()

	// Build a mock Interactions API response with alternating speakers so DiarizeAudio
	// emits maxSegmentsPerSession+1 distinct segments.
	var ann strings.Builder
	ann.Grow((maxSegmentsPerSession + 1) * 90)
	for i := 0; i < maxSegmentsPerSession+1; i++ {
		if i > 0 {
			ann.WriteByte(',')
		}
		fmt.Fprintf(&ann, `{"type":"word_info","text":"w","start_offset":"%d.0s","end_offset":"%d.5s","speaker":"spk:%d"}`, i, i, i%2)
	}
	interactionsBody := fmt.Sprintf(`{"status":"completed","steps":[{"type":"model_output","content":[{"type":"text","text":"w","annotations":[%s]}]}]}`, ann.String())

	gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if strings.Contains(req.URL.String(), "/interactions") {
				return newJSONHTTPResponse(http.StatusOK, interactionsBody), nil
			}
			return nil, fmt.Errorf("unexpected URL: %s", req.URL.String())
		}),
	}

	server := NewServer(store, &NoopAudioStore{}, gemini, nil, nil, nil, web.DefaultWebConfig)
	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	session := &Session{
		ID:                "sess_diarize_too_many",
		Status:            StatusProcessing,
		Language:          "en",
		TranscriptionMode: "verbatim",
		StartedAt:         time.Now().UTC(),
	}

	detail, err := server.runDiarizationAndPersist(ctx, session, wav, "", false, "")
	if !errors.Is(err, ErrTooManySegments) {
		t.Fatalf("runDiarizationAndPersist err = %v, want ErrTooManySegments", err)
	}
	if detail != nil {
		t.Errorf("runDiarizationAndPersist detail = %+v, want nil", detail)
	}

	saved, err := store.GetSession(ctx, session.ID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if saved.Status != StatusFailed {
		t.Errorf("saved session status = %q, want %q", saved.Status, StatusFailed)
	}
	segs, err := store.GetSegments(ctx, session.ID)
	if err != nil {
		t.Fatalf("GetSegments failed: %v", err)
	}
	if len(segs) != 0 {
		t.Errorf("saved segments len = %d, want 0", len(segs))
	}
}

func waitForPendingWaiter(t *testing.T, lp *LiveProxy, sessionID string) {
	t.Helper()
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		lp.sessionMu.Lock()
		n := lp.pendingWaiters[sessionID]
		lp.sessionMu.Unlock()
		if n > 0 {
			return
		}
		time.Sleep(1 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for pending orphan waiter on session %s", sessionID)
}

func TestLiveProxyEventDrivenAbortOnReconnectAndRotation(t *testing.T) {
	ctx := t.Context()
	store := newDelayedStore(0, 0, 0)
	audioStore := &NoopAudioStore{}
	lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
	lp.SetPersistence(store, audioStore)
	lp.orphanGracePeriod = 5 * time.Second

	sessionID := "sess_event_reconnect"
	if err := store.MemoryStore.SaveSession(ctx, &Session{
		ID:        sessionID,
		OwnerUID:  "uid-owner",
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	var fallbackPCM bytes.Buffer
	appendFallbackPCM(&fallbackPCM, make([]byte, 32000))

	gen1 := lp.registerLiveSession(sessionID)
	lp.unregisterLiveSession(sessionID)

	callerCtx := ContextWithCaller(ctx, "uid-owner", "owner@example.com", "member")
	done := make(chan struct{})
	go func() {
		defer close(done)
		lp.runOrphanRecovery(callerCtx, sessionID, gen1, &fallbackPCM)
	}()
	waitForPendingWaiter(t, lp, sessionID)

	// Simulate 9-minute rotation / reconnect shortly after disconnect.
	abortStart := time.Now()
	gen2 := lp.registerLiveSession(sessionID)
	if gen2 <= gen1 {
		t.Fatalf("expected gen2 > gen1, got gen1=%d gen2=%d", gen1, gen2)
	}
	<-done
	lp.WaitForFallbackJobs()
	if elapsed := time.Since(abortStart); elapsed > 500*time.Millisecond {
		t.Errorf("runOrphanRecovery took %v after reconnect, want immediate abort", elapsed)
	}

	if got := store.getSessionCalls.Load(); got != 0 {
		t.Errorf("GetSession calls during reconnect grace abort = %d, want 0", got)
	}

	sess, err := store.MemoryStore.GetSession(ctx, sessionID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if sess.Status != StatusRecording || sess.HasAudio {
		t.Errorf("session mutated despite reconnect abort: %+v", sess)
	}

	lp.unregisterLiveSession(sessionID)
	lp.releaseSessionGen(sessionID, gen2)
}

func TestLiveProxyCancelPendingOrphanRecoveryOnUploadAndDelete(t *testing.T) {
	t.Run("UploadAudio", func(t *testing.T) {
		ctx := t.Context()
		store := newDelayedStore(0, 0, 0)
		audioStore := &NoopAudioStore{}
		lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
		lp.SetPersistence(store, audioStore)
		lp.orphanGracePeriod = 5 * time.Second

		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		server := NewServer(store, audioStore, nil, lp, auth, nil, web.DefaultWebConfig)
		handler := server.Routes()

		sessionID := "sess_upload_cancel"
		if err := store.MemoryStore.SaveSession(ctx, &Session{
			ID:        sessionID,
			OwnerUID:  "dev-user-uid",
			Status:    StatusRecording,
			StartedAt: time.Now().UTC(),
		}); err != nil {
			t.Fatalf("SaveSession failed: %v", err)
		}

		var fallbackPCM bytes.Buffer
		appendFallbackPCM(&fallbackPCM, make([]byte, 32000))
		gen := lp.registerLiveSession(sessionID)
		lp.unregisterLiveSession(sessionID)

		callerCtx := ContextWithCaller(ctx, "dev-user-uid", "dev-user@localhost", "admin")
		done := make(chan struct{})
		go func() {
			defer close(done)
			lp.runOrphanRecovery(callerCtx, sessionID, gen, &fallbackPCM)
		}()
		waitForPendingWaiter(t, lp, sessionID)

		// Upload audio from client during grace window.
		wav := buildPCM16WAV(make([]byte, 6400), 16000, 1)
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/"+sessionID+"/audio?async=true", bytes.NewReader(wav))
		req.Header.Set("Content-Type", "audio/wav")
		rec := httptest.NewRecorder()

		cancelStart := time.Now()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("POST /audio status = %d, want %d: %s", rec.Code, http.StatusAccepted, rec.Body.String())
		}

		<-done
		lp.WaitForFallbackJobs()
		if elapsed := time.Since(cancelStart); elapsed > 500*time.Millisecond {
			t.Errorf("orphan recovery took %v after upload, want immediate cancellation", elapsed)
		}
		server.WaitForBackgroundJobs()

		// Only the upload handler's single GetSession call should have been issued (0 from orphan recovery).
		if got := store.getSessionCalls.Load(); got != 1 {
			t.Errorf("GetSession calls = %d, want 1 (upload handler only, 0 from orphan recovery)", got)
		}
	})

	t.Run("DeleteSession", func(t *testing.T) {
		ctx := t.Context()
		store := newDelayedStore(0, 0, 0)
		audioStore := &NoopAudioStore{}
		lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
		lp.SetPersistence(store, audioStore)
		lp.orphanGracePeriod = 5 * time.Second

		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		server := NewServer(store, audioStore, nil, lp, auth, nil, web.DefaultWebConfig)
		handler := server.Routes()

		sessionID := "sess_delete_cancel"
		if err := store.MemoryStore.SaveSession(ctx, &Session{
			ID:        sessionID,
			OwnerUID:  "dev-user-uid",
			Status:    StatusRecording,
			StartedAt: time.Now().UTC(),
		}); err != nil {
			t.Fatalf("SaveSession failed: %v", err)
		}

		var fallbackPCM bytes.Buffer
		appendFallbackPCM(&fallbackPCM, make([]byte, 32000))
		gen := lp.registerLiveSession(sessionID)
		lp.unregisterLiveSession(sessionID)

		callerCtx := ContextWithCaller(ctx, "dev-user-uid", "dev-user@localhost", "admin")
		done := make(chan struct{})
		go func() {
			defer close(done)
			lp.runOrphanRecovery(callerCtx, sessionID, gen, &fallbackPCM)
		}()
		waitForPendingWaiter(t, lp, sessionID)

		req := httptest.NewRequest(http.MethodDelete, "/api/sessions/"+sessionID, nil)
		rec := httptest.NewRecorder()

		cancelStart := time.Now()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("DELETE /sessions/%s status = %d, want %d", sessionID, rec.Code, http.StatusOK)
		}

		<-done
		lp.WaitForFallbackJobs()
		if elapsed := time.Since(cancelStart); elapsed > 500*time.Millisecond {
			t.Errorf("orphan recovery took %v after delete, want immediate cancellation", elapsed)
		}
		if got := store.getSessionCalls.Load(); got != 1 {
			t.Errorf("GetSession calls = %d, want 1 (delete handler only, 0 from orphan recovery)", got)
		}
		if _, _, err := audioStore.DownloadWAV(ctx, sessionID); err == nil {
			t.Errorf("expected no WAV uploaded for deleted session")
		}
	})
}

func TestLiveProxySingleBufferWAVRecoveryAndSingleRead(t *testing.T) {
	ctx := t.Context()
	store := newDelayedStore(0, 0, 0)
	audioStore := &NoopAudioStore{}
	lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
	lp.SetPersistence(store, audioStore)
	lp.orphanGracePeriod = 20 * time.Millisecond

	sessionID := "sess_single_buf_orphan"
	if err := store.MemoryStore.SaveSession(ctx, &Session{
		ID:        sessionID,
		OwnerUID:  "uid-owner",
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	chunk1 := bytes.Repeat([]byte{0x12, 0x34}, 8000)
	chunk2 := bytes.Repeat([]byte{0x56, 0x78}, 8000)
	expectedPCM := append(append([]byte(nil), chunk1...), chunk2...)
	expectedWAV := buildPCM16WAV(expectedPCM, 16000, 1)

	var fallbackPCM bytes.Buffer
	appendFallbackPCM(&fallbackPCM, chunk1)
	appendFallbackPCM(&fallbackPCM, chunk2)
	if fallbackPCM.Len() != wavHeaderSize+len(expectedPCM) {
		t.Fatalf("fallbackPCM.Len() = %d, want %d", fallbackPCM.Len(), wavHeaderSize+len(expectedPCM))
	}

	gen := lp.registerLiveSession(sessionID)
	lp.unregisterLiveSession(sessionID)

	// Synchronous call mirrors HandleWebSocket keeping Cloud Run CPU allocated until upload & save finish.
	callerCtx := ContextWithCaller(ctx, "uid-owner", "owner@example.com", "member")
	lp.runOrphanRecovery(callerCtx, sessionID, gen, &fallbackPCM)
	if fallbackPCM.Len() != 0 {
		t.Errorf("fallbackPCM was not reset after ownership transfer: len=%d", fallbackPCM.Len())
	}

	// True orphan recovery must issue exactly 1 GetSession read total (no polling loop).
	if got := store.getSessionCalls.Load(); got != 1 {
		t.Errorf("GetSession calls for true orphan = %d, want 1", got)
	}

	sess, err := store.MemoryStore.GetSession(ctx, sessionID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if sess.Status != StatusFailed || !sess.HasAudio {
		t.Fatalf("unexpected recovered session: %+v", sess)
	}
	if sess.AudioBytes != int64(len(expectedWAV)) {
		t.Errorf("AudioBytes = %d, want %d", sess.AudioBytes, len(expectedWAV))
	}
	if sess.DurationSeconds != 1.0 {
		t.Errorf("DurationSeconds = %v, want 1.0", sess.DurationSeconds)
	}

	reader, _, err := audioStore.DownloadWAV(ctx, sessionID)
	if err != nil {
		t.Fatalf("DownloadWAV failed: %v", err)
	}
	gotWAV, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatalf("ReadAll WAV failed: %v", err)
	}
	if !bytes.Equal(gotWAV, expectedWAV) {
		t.Errorf("in-place assembled WAV does not match buildPCM16WAV output (got %d bytes, want %d bytes)", len(gotWAV), len(expectedWAV))
	}

	// Empty fallback buffer (no audio arrived) should transition to failed without uploading WAV.
	emptyID := "sess_empty_orphan"
	_ = store.MemoryStore.SaveSession(ctx, &Session{
		ID:        emptyID,
		OwnerUID:  "uid-owner",
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	})
	var emptyPCM bytes.Buffer
	emptyGen := lp.registerLiveSession(emptyID)
	lp.unregisterLiveSession(emptyID)
	lp.runOrphanRecovery(callerCtx, emptyID, emptyGen, &emptyPCM)

	emptySess, err := store.MemoryStore.GetSession(ctx, emptyID)
	if err != nil {
		t.Fatalf("GetSession(emptyID) failed: %v", err)
	}
	if emptySess.Status != StatusFailed || emptySess.HasAudio {
		t.Errorf("expected empty orphan to transition to failed without audio, got %+v", emptySess)
	}
}

func TestLiveProxyMonotonicGenerationGuardAcrossEarlyRelease(t *testing.T) {
	ctx := t.Context()
	store := newDelayedStore(0, 0, 0)
	audioStore := &NoopAudioStore{}
	lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
	lp.SetPersistence(store, audioStore)
	lp.orphanGracePeriod = 20 * time.Millisecond

	sessionID := "sess_monotonic_gen"
	if err := store.MemoryStore.SaveSession(ctx, &Session{
		ID:        sessionID,
		OwnerUID:  "uid-owner",
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Conn 1 registers (gen1) and unregisters before entering orphan recovery.
	gen1 := lp.registerLiveSession(sessionID)
	lp.unregisterLiveSession(sessionID)

	// Conn 2 registers (gen2 > gen1), fails early, unregisters, and releases sessionGen[sessionID].
	gen2 := lp.registerLiveSession(sessionID)
	if gen2 <= gen1 {
		t.Fatalf("expected gen2 > gen1, got gen1=%d gen2=%d", gen1, gen2)
	}
	lp.unregisterLiveSession(sessionID)
	lp.releaseSessionGen(sessionID, gen2)

	// Missing sessionGen[sessionID] must still treat gen1 as superseded so Conn 1 cannot run stale recovery.
	if !lp.isSessionActiveOrSuperseded(sessionID, gen1) {
		t.Fatalf("expected gen1 (%d) to be treated as superseded after sessionGen entry was released", gen1)
	}

	var fallbackPCM bytes.Buffer
	appendFallbackPCM(&fallbackPCM, make([]byte, 32000))
	callerCtx := ContextWithCaller(ctx, "uid-owner", "owner@example.com", "member")
	lp.runOrphanRecovery(callerCtx, sessionID, gen1, &fallbackPCM)

	if got := store.getSessionCalls.Load(); got != 0 {
		t.Errorf("GetSession calls from stale gen1 = %d, want 0", got)
	}
	sess, err := store.MemoryStore.GetSession(ctx, sessionID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if sess.Status != StatusRecording || sess.HasAudio {
		t.Errorf("session mutated by stale gen1 after early release of gen2: %+v", sess)
	}

	// Conn 3 must receive a strictly higher generation (never reusing gen1).
	gen3 := lp.registerLiveSession(sessionID)
	if gen3 <= gen2 {
		t.Fatalf("expected strictly monotonic gen3 > gen2, got gen1=%d gen2=%d gen3=%d", gen1, gen2, gen3)
	}
	lp.unregisterLiveSession(sessionID)
	lp.releaseSessionGen(sessionID, gen3)
}

func TestLiveProxyBoundedSessionGenMapGrowth(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
	lp.SetPersistence(store, &NoopAudioStore{})
	lp.orphanGracePeriod = 5 * time.Second

	callerCtx := ContextWithCaller(ctx, "uid-owner", "owner@example.com", "member")

	// 1. Normal disconnect -> cancel lifecycle must clean up sessionGen and orphanCancel completely.
	for i := 0; i < 50; i++ {
		id := fmt.Sprintf("sess_cleanup_%d", i)
		var buf bytes.Buffer
		appendFallbackPCM(&buf, make([]byte, 640))
		gen := lp.registerLiveSession(id)
		lp.unregisterLiveSession(id)
		done := make(chan struct{})
		go func(sessID string, sessGen uint64, b *bytes.Buffer) {
			defer close(done)
			lp.runOrphanRecovery(callerCtx, sessID, sessGen, b)
		}(id, gen, &buf)
		waitForPendingWaiter(t, lp, id)
		lp.CancelPendingOrphanRecovery(id)
		<-done
	}
	lp.WaitForFallbackJobs()

	lp.sessionMu.Lock()
	genCount := len(lp.sessionGen)
	activeCount := len(lp.activeConns)
	waiterCount := len(lp.pendingWaiters)
	cancelCount := len(lp.orphanCancel)
	lp.sessionMu.Unlock()
	if genCount != 0 || activeCount != 0 || waiterCount != 0 || cancelCount != 0 {
		t.Errorf("expected all session tracking maps empty after cleanup, got gen=%d active=%d waiters=%d cancel=%d",
			genCount, activeCount, waiterCount, cancelCount)
	}

	// 2. Early-return cleanup via releaseSessionGen.
	earlyGen := lp.registerLiveSession("sess_early_return")
	lp.unregisterLiveSession("sess_early_return")
	lp.releaseSessionGen("sess_early_return", earlyGen)
	lp.sessionMu.Lock()
	if len(lp.sessionGen) != 0 {
		t.Errorf("expected sessionGen empty after early release, got %d", len(lp.sessionGen))
	}
	lp.sessionMu.Unlock()

	// 3. Bounded entry cap fallback evicts idle entries while keeping active entries intact.
	lp.maxSessionGenEntries = 16
	active1 := "sess_active_keep_1"
	active2 := "sess_active_keep_2"
	lp.registerLiveSession(active1)
	lp.registerLiveSession(active2)

	for i := 0; i < 50; i++ {
		id := fmt.Sprintf("sess_idle_cap_%d", i)
		lp.registerLiveSession(id)
		lp.unregisterLiveSession(id)
	}

	lp.sessionMu.Lock()
	cappedCount := len(lp.sessionGen)
	_, hasActive1 := lp.sessionGen[active1]
	_, hasActive2 := lp.sessionGen[active2]
	lp.sessionMu.Unlock()

	if cappedCount > lp.maxSessionGenEntries {
		t.Errorf("sessionGen grew to %d entries, exceeds cap %d", cappedCount, lp.maxSessionGenEntries)
	}
	if !hasActive1 || !hasActive2 {
		t.Errorf("active sessions were evicted by cap fallback: active1=%v active2=%v", hasActive1, hasActive2)
	}
}

type discardAudioStore struct{}

func (discardAudioStore) UploadWAV(_ context.Context, sessionID string, _ []byte) (string, error) {
	return "gs://bench/" + sessionID + ".wav", nil
}
func (discardAudioStore) StatWAV(_ context.Context, _ string) (int64, error) {
	return 0, fmt.Errorf("not implemented")
}
func (discardAudioStore) DownloadWAV(_ context.Context, _ string) (io.ReadCloser, int64, error) {
	return nil, 0, fmt.Errorf("not implemented")
}
func (discardAudioStore) DownloadWAVRange(_ context.Context, _ string, _, _ int64) (io.ReadCloser, AudioRange, error) {
	return nil, AudioRange{}, fmt.Errorf("not implemented")
}
func (discardAudioStore) DeleteWAV(_ context.Context, _ string) error { return nil }
func (discardAudioStore) Close() error                                { return nil }

func BenchmarkLiveProxyDisconnect(b *testing.B) {
	prevLogOut := log.Writer()
	log.SetOutput(io.Discard)
	b.Cleanup(func() { log.SetOutput(prevLogOut) })

	ctx := context.Background()
	callerCtx := ContextWithCaller(ctx, "uid-owner", "owner@example.com", "member")
	rawBacking := make([]byte, wavHeaderSize+maxLiveFallbackPCMBytes)

	b.Run("OrphanRecovery", func(b *testing.B) {
		store := newDelayedStore(0, 0, 0)
		lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
		lp.SetPersistence(store, discardAudioStore{})
		lp.orphanGracePeriod = 1 * time.Millisecond

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			sessionID := fmt.Sprintf("bench_orphan_%d", i)
			_ = store.MemoryStore.SaveSession(ctx, &Session{
				ID:        sessionID,
				OwnerUID:  "uid-owner",
				Status:    StatusRecording,
				StartedAt: time.Now().UTC(),
			})
			clear(rawBacking[:wavHeaderSize])
			buf := bytes.NewBuffer(rawBacking)
			gen := lp.registerLiveSession(sessionID)
			lp.unregisterLiveSession(sessionID)
			b.StartTimer()

			lp.runOrphanRecovery(callerCtx, sessionID, gen, buf)
		}
		b.StopTimer()
		b.ReportMetric(float64(store.getSessionCalls.Load())/float64(b.N), "get_session/op")
	})

	b.Run("CancelledByUpload", func(b *testing.B) {
		store := newDelayedStore(0, 0, 0)
		lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
		lp.SetPersistence(store, &NoopAudioStore{})
		lp.orphanGracePeriod = 15 * time.Second

		var totalAbortNs int64
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			sessionID := fmt.Sprintf("bench_upload_%d", i)
			clear(rawBacking[:wavHeaderSize])
			buf := bytes.NewBuffer(rawBacking)
			gen := lp.registerLiveSession(sessionID)
			lp.unregisterLiveSession(sessionID)
			cancelCh, ok := lp.beginOrphanWait(sessionID, gen)
			if !ok {
				b.Fatalf("beginOrphanWait failed for %s", sessionID)
			}
			wavBuf := buf.Bytes()
			*buf = bytes.Buffer{}
			b.StartTimer()

			start := time.Now()
			lp.CancelPendingOrphanRecovery(sessionID)
			lp.waitAndRecoverOrphanedSessionWithCancel(callerCtx, sessionID, gen, wavBuf, true, cancelCh)
			totalAbortNs += time.Since(start).Nanoseconds()
		}
		b.StopTimer()
		b.ReportMetric(float64(totalAbortNs)/float64(b.N), "abort_ns/op")
		b.ReportMetric(float64(store.getSessionCalls.Load())/float64(b.N), "get_session/op")
	})

	b.Run("SupersededByReconnect", func(b *testing.B) {
		store := newDelayedStore(0, 0, 0)
		lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
		lp.SetPersistence(store, &NoopAudioStore{})
		lp.orphanGracePeriod = 15 * time.Second

		var totalAbortNs int64
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			sessionID := fmt.Sprintf("bench_reconnect_%d", i)
			clear(rawBacking[:wavHeaderSize])
			buf := bytes.NewBuffer(rawBacking)
			gen := lp.registerLiveSession(sessionID)
			lp.unregisterLiveSession(sessionID)
			gen2 := lp.registerLiveSession(sessionID)
			b.StartTimer()

			start := time.Now()
			lp.runOrphanRecovery(callerCtx, sessionID, gen, buf)
			totalAbortNs += time.Since(start).Nanoseconds()

			b.StopTimer()
			lp.unregisterLiveSession(sessionID)
			lp.releaseSessionGen(sessionID, gen2)
			b.StartTimer()
		}
		b.StopTimer()
		b.ReportMetric(float64(totalAbortNs)/float64(b.N), "abort_ns/op")
		b.ReportMetric(float64(store.getSessionCalls.Load())/float64(b.N), "get_session/op")
	})
}

func TestWebSPASecurityHeadersAndSRI(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}

	cfg := web.WebConfig{
		AuthDisabled: false,
		APIKey:       "test-api-key",
		ProjectID:    "test-proj",
		AuthDomain:   "auth.example.com",
	}
	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, cfg)
	handler := server.Routes()

	externalTagRe := regexp.MustCompile(`(?i)<(?:script|link)\b[^>]*\b(?:src|href)="https://[^"]+"[^>]*>`)
	cspNonceRe := regexp.MustCompile(`'nonce-([A-Za-z0-9_-]+)'`)
	rawURLBase64Re := regexp.MustCompile(`^[A-Za-z0-9_-]{22}$`)
	for range 32 {
		n, err := generateCSPNonce()
		if err != nil {
			t.Fatalf("generateCSPNonce() error = %v", err)
		}
		if !rawURLBase64Re.MatchString(n) {
			t.Fatalf("generateCSPNonce() = %q, want 22-char RawURLEncoding base64", n)
		}
	}

	var seenNonces []string
	for _, path := range []string{"/", "/sessions/test"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", path, rec.Code, http.StatusOK)
		}

		if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
			t.Errorf("GET %s X-Frame-Options = %q, want %q", path, got, "DENY")
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("GET %s X-Content-Type-Options = %q, want %q", path, got, "nosniff")
		}
		if got := rec.Header().Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
			t.Errorf("GET %s Referrer-Policy = %q, want %q", path, got, "strict-origin-when-cross-origin")
		}

		csp := rec.Header().Get("Content-Security-Policy")
		if csp == "" {
			t.Fatalf("GET %s missing Content-Security-Policy header", path)
		}
		for _, wantDirective := range []string{
			"frame-ancestors 'none'",
			"object-src 'none'",
			"base-uri 'self'",
			"media-src 'self' blob:",
			"https://www.gstatic.com",
			"https://cdn.jsdelivr.net",
			"https://*.googleapis.com",
			"https://auth.example.com",
		} {
			if !strings.Contains(csp, wantDirective) {
				t.Errorf("GET %s CSP missing %q; got %q", path, wantDirective, csp)
			}
		}
		if strings.Contains(csp, "esm.sh") {
			t.Errorf("GET %s CSP unexpectedly allows esm.sh: %q", path, csp)
		}

		nonceMatch := cspNonceRe.FindStringSubmatch(csp)
		if len(nonceMatch) < 2 {
			t.Fatalf("GET %s CSP missing script nonce: %q", path, csp)
		}
		nonce := nonceMatch[1]
		seenNonces = append(seenNonces, nonce)

		body := rec.Body.String()
		wantConfigTag := fmt.Sprintf(`<script nonce="%s">`, nonce)
		if !strings.Contains(body, wantConfigTag) {
			t.Errorf("GET %s body missing nonce-bound config script tag %q", path, wantConfigTag)
		}
		wantModuleTag := fmt.Sprintf(`<script type="module" src="/static/app.js" nonce="%s"></script>`, nonce)
		if !strings.Contains(body, wantModuleTag) {
			t.Errorf("GET %s body missing nonce-bound module script tag %q", path, wantModuleTag)
		}
		if strings.Contains(body, "esm.sh") {
			t.Errorf("GET %s body still references esm.sh", path)
		}

		externalTags := externalTagRe.FindAllString(body, -1)
		if len(externalTags) != 4 {
			t.Errorf("GET %s external https:// <script>/<link> tag count = %d, want 4 (%v)", path, len(externalTags), externalTags)
		}
		for _, tag := range externalTags {
			if !strings.Contains(tag, `integrity="sha384-`) {
				t.Errorf("GET %s external tag missing sha384 integrity attribute: %s", path, tag)
			}
			if !strings.Contains(tag, `crossorigin="anonymous"`) {
				t.Errorf("GET %s external tag missing crossorigin=\"anonymous\": %s", path, tag)
			}
			if strings.HasPrefix(strings.ToLower(tag), "<script") && !strings.Contains(tag, " defer ") {
				t.Errorf("GET %s external Firebase <script> tag must include defer to avoid render-blocking: %s", path, tag)
			}
		}
		for _, wantPreload := range []string{
			`<link rel="modulepreload" href="/static/app.js" />`,
			`<link rel="modulepreload" href="/static/lustrous-lit-0.6.0.bundle.js" />`,
		} {
			if !strings.Contains(body, wantPreload) {
				t.Errorf("GET %s body missing %q", path, wantPreload)
			}
		}
	}

	if len(seenNonces) == 2 && seenNonces[0] == seenNonces[1] {
		t.Errorf("expected distinct per-request CSP nonces, got identical %q", seenNonces[0])
	}

	// Verify vendored static bundle is served with JS MIME type and security headers.
	req := httptest.NewRequest(http.MethodGet, "/static/lustrous-lit-0.6.0.bundle.js", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /static/lustrous-lit-0.6.0.bundle.js status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "javascript") {
		t.Errorf("GET /static/lustrous-lit-0.6.0.bundle.js Content-Type = %q, want javascript", ct)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("static asset X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("static asset Cache-Control = %q, want %q", got, "public, max-age=31536000, immutable")
	}
	if rec.Body.Len() == 0 {
		t.Errorf("GET /static/lustrous-lit-0.6.0.bundle.js returned empty body")
	}

	// Verify embedded SPA assets (/static/app.css, /static/app.js) are served with proper MIME types,
	// no-cache, strong quoted SHA-256 ETag, and 304 Not Modified on matching If-None-Match.
	for _, tc := range []struct {
		path     string
		wantMime string
	}{
		{"/static/app.css", "text/css"},
		{"/static/app.js", "javascript"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", tc.path, rec.Code, http.StatusOK)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, tc.wantMime) {
			t.Errorf("GET %s Content-Type = %q, want substring %q", tc.path, ct, tc.wantMime)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("GET %s Cache-Control = %q, want %q", tc.path, got, "no-cache")
		}
		if rec.Body.Len() == 0 {
			t.Errorf("GET %s returned empty body", tc.path)
		}
		sum := sha256.Sum256(rec.Body.Bytes())
		wantETag := fmt.Sprintf(`"%x"`, sum)
		if got := rec.Header().Get("ETag"); got != wantETag {
			t.Errorf("GET %s ETag = %q, want %q", tc.path, got, wantETag)
		}

		// Conditional request with exact ETag returns 304 Not Modified with empty body.
		condReq := httptest.NewRequest(http.MethodGet, tc.path, nil)
		condReq.Header.Set("If-None-Match", wantETag)
		condRec := httptest.NewRecorder()
		handler.ServeHTTP(condRec, condReq)
		if condRec.Code != http.StatusNotModified {
			t.Errorf("GET %s with matching If-None-Match status = %d, want %d", tc.path, condRec.Code, http.StatusNotModified)
		}
		if condRec.Body.Len() != 0 {
			t.Errorf("GET %s 304 response body len = %d, want 0", tc.path, condRec.Body.Len())
		}
		if got := condRec.Header().Get("ETag"); got != wantETag {
			t.Errorf("GET %s 304 ETag = %q, want %q", tc.path, got, wantETag)
		}
		if got := condRec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("GET %s 304 Cache-Control = %q, want %q", tc.path, got, "no-cache")
		}
	}

	// Verify /static/ directory listing is disabled, raw templates are not exposed, and missing assets are not immutable-cached.
	for _, missingPath := range []string{"/static/", "/static/missing.js", "/static/index.html"} {
		req = httptest.NewRequest(http.MethodGet, missingPath, nil)
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", missingPath, rec.Code, http.StatusNotFound)
		}
		if cc := rec.Header().Get("Cache-Control"); strings.Contains(cc, "immutable") || cc != "" {
			t.Errorf("GET %s Cache-Control = %q, want empty (404s must not be immutable-cached)", missingPath, cc)
		}
	}

	// Verify API endpoints also receive base security headers.
	for _, apiPath := range []string{"/api/health", "/api/client-config"} {
		req := httptest.NewRequest(http.MethodGet, apiPath, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", apiPath, rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
			t.Errorf("GET %s X-Frame-Options = %q, want DENY", apiPath, got)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("GET %s X-Content-Type-Options = %q, want nosniff", apiPath, got)
		}
		if got := rec.Header().Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
			t.Errorf("GET %s Referrer-Policy = %q, want strict-origin-when-cross-origin", apiPath, got)
		}
	}

	// Verify malformed AuthDomain cannot inject CSP directives.
	maliciousCSP := buildSPACSP("testnonce", "evil.example.com; script-src 'unsafe-inline'")
	if strings.Contains(maliciousCSP, "evil.example.com") {
		t.Errorf("buildSPACSP interpolated malformed AuthDomain: %q", maliciousCSP)
	}
}

func TestWebSPADevDirLiveReloadAndErrorHandling(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}

	devDir := t.TempDir()
	indexPath := filepath.Join(devDir, "index.html")
	cssPath := filepath.Join(devDir, "app.css")
	jsPath := filepath.Join(devDir, "app.js")

	if err := os.WriteFile(indexPath, []byte(`<!doctype html><html><body>v1-{{.CSPNonce}}</body></html>`), 0o600); err != nil {
		t.Fatalf("WriteFile(index.html) error = %v", err)
	}
	if err := os.WriteFile(cssPath, []byte(`body { color: red; }`), 0o600); err != nil {
		t.Fatalf("WriteFile(app.css) error = %v", err)
	}
	if err := os.WriteFile(jsPath, []byte(`console.log("v1");`), 0o600); err != nil {
		t.Fatalf("WriteFile(app.js) error = %v", err)
	}

	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.WebConfig{AuthDisabled: true})
	server.SetWebDevDir(devDir)
	handler := server.Routes()

	// 1. Initial load reads index.html and static assets from disk with Cache-Control: no-store.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("GET / Cache-Control = %q, want %q", got, "no-store")
	}
	if !strings.Contains(rec.Body.String(), "v1-") {
		t.Errorf("GET / body = %q, want v1- content from WEB_DEV_DIR", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/app.css", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "color: red") {
		t.Fatalf("GET /static/app.css status=%d body=%q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("GET /static/app.css Cache-Control = %q, want %q", got, "no-store")
	}
	if got := rec.Header().Get("ETag"); got != "" {
		t.Errorf("GET /static/app.css in dev mode ETag = %q, want empty", got)
	}

	// Vendored lustrous bundle still resolves from embedded staticFS when WEB_DEV_DIR is set.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/lustrous-lit-0.6.0.bundle.js", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /static/lustrous-lit-0.6.0.bundle.js status = %d, want %d", rec.Code, http.StatusOK)
	}

	// 2. Updating files on disk is immediately reflected without restarting the server.
	if err := os.WriteFile(indexPath, []byte(`<!doctype html><html><body>v2-live</body></html>`), 0o600); err != nil {
		t.Fatalf("WriteFile(index.html v2) error = %v", err)
	}
	if err := os.WriteFile(jsPath, []byte(`console.log("v2");`), 0o600); err != nil {
		t.Fatalf("WriteFile(app.js v2) error = %v", err)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "v2-live") {
		t.Fatalf("GET / after edit status=%d body=%q, want v2-live", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/static/app.js", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `console.log("v2")`) {
		t.Fatalf("GET /static/app.js after edit status=%d body=%q", rec.Code, rec.Body.String())
	}

	// 3. Broken template syntax returns HTTP 500 without panicking.
	if err := os.WriteFile(indexPath, []byte(`<!doctype html>{{if .AuthDisabled}`), 0o600); err != nil {
		t.Fatalf("WriteFile(broken index.html) error = %v", err)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("GET / with broken template status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	// 4. Missing template file returns HTTP 500 without panicking.
	if err := os.Remove(indexPath); err != nil {
		t.Fatalf("Remove(index.html) error = %v", err)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("GET / with missing template status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestUniformSessionNotFoundPreventsEnumeration(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	server := NewServer(store, audioStore, nil, nil, nil, nil, web.DefaultWebConfig)
	handler := server.protectedRoutes()

	if err := store.SaveSession(ctx, &Session{
		ID:         "sess_alice_private",
		OwnerUID:   "uid-alice",
		OwnerEmail: "alice@example.com",
		Title:      "Alice Private",
		Status:     StatusCompleted,
	}); err != nil {
		t.Fatalf("SaveSession(sess_alice_private) error = %v", err)
	}

	doReq := func(method, path string, body []byte) (int, string) {
		var rBody io.Reader
		if body != nil {
			rBody = bytes.NewReader(body)
		}
		req := httptest.NewRequest(method, path, rBody)
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-bob", "bob@example.com", "member"))
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, strings.TrimSpace(rec.Body.String())
	}

	cases := []struct {
		name        string
		method      string
		missingPath string
		foreignPath string
		missingBody []byte
		foreignBody []byte
	}{
		{
			name:        "GET_session",
			method:      http.MethodGet,
			missingPath: "/api/sessions/nonexistent_id",
			foreignPath: "/api/sessions/sess_alice_private",
		},
		{
			name:        "DELETE_session",
			method:      http.MethodDelete,
			missingPath: "/api/sessions/nonexistent_id",
			foreignPath: "/api/sessions/sess_alice_private",
		},
		{
			name:        "POST_reprocess",
			method:      http.MethodPost,
			missingPath: "/api/sessions/nonexistent_id/reprocess",
			foreignPath: "/api/sessions/sess_alice_private/reprocess",
		},
		{
			name:        "PATCH_speakers",
			method:      http.MethodPatch,
			missingPath: "/api/sessions/nonexistent_id/speakers",
			foreignPath: "/api/sessions/sess_alice_private/speakers",
			missingBody: []byte(`{"speaker_labels":{"0":"Bob"}}`),
			foreignBody: []byte(`{"speaker_labels":{"0":"Bob"}}`),
		},
		{
			name:        "PATCH_sharing",
			method:      http.MethodPatch,
			missingPath: "/api/sessions/nonexistent_id/sharing",
			foreignPath: "/api/sessions/sess_alice_private/sharing",
			missingBody: []byte(`{"shared_with":["bob@example.com"]}`),
			foreignBody: []byte(`{"shared_with":["bob@example.com"]}`),
		},
		{
			name:        "GET_audio",
			method:      http.MethodGet,
			missingPath: "/api/sessions/nonexistent_id/audio",
			foreignPath: "/api/sessions/sess_alice_private/audio",
		},
		{
			name:        "POST_resolve_duplicate_delete",
			method:      http.MethodPost,
			missingPath: "/api/sessions/resolve-duplicate",
			foreignPath: "/api/sessions/resolve-duplicate",
			missingBody: []byte(`{"keep_ids":[],"delete_ids":["nonexistent_id"]}`),
			foreignBody: []byte(`{"keep_ids":[],"delete_ids":["sess_alice_private"]}`),
		},
		{
			name:        "POST_resolve_duplicate_keep",
			method:      http.MethodPost,
			missingPath: "/api/sessions/resolve-duplicate",
			foreignPath: "/api/sessions/resolve-duplicate",
			missingBody: []byte(`{"keep_ids":["nonexistent_id"],"delete_ids":[]}`),
			foreignBody: []byte(`{"keep_ids":["sess_alice_private"],"delete_ids":[]}`),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			missingCode, missingBody := doReq(tc.method, tc.missingPath, tc.missingBody)
			foreignCode, foreignBody := doReq(tc.method, tc.foreignPath, tc.foreignBody)

			if missingCode != http.StatusNotFound || foreignCode != http.StatusNotFound {
				t.Errorf("codes: missing=%d foreign=%d, want both %d", missingCode, foreignCode, http.StatusNotFound)
			}
			if missingBody != "session not found" || foreignBody != "session not found" {
				t.Errorf("bodies: missing=%q foreign=%q, want both %q", missingBody, foreignBody, "session not found")
			}
		})
	}
}

type failingAudioStore struct {
	AudioStore
	downloadErr error
}

func (f *failingAudioStore) DownloadWAV(ctx context.Context, sessionID string) (io.ReadCloser, int64, error) {
	if f.downloadErr != nil {
		return nil, 0, f.downloadErr
	}
	return f.AudioStore.DownloadWAV(ctx, sessionID)
}

func (f *failingAudioStore) DownloadWAVRange(ctx context.Context, sessionID string, offset, length int64) (io.ReadCloser, AudioRange, error) {
	if f.downloadErr != nil {
		return nil, AudioRange{}, f.downloadErr
	}
	return f.AudioStore.DownloadWAVRange(ctx, sessionID, offset, length)
}

func TestHTTPErrorsSanitizedAndLoggedServerSide(t *testing.T) {
	ctx := t.Context()

	var logBuf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&logBuf)
	defer log.SetOutput(origOut)

	t.Run("missing_audio_and_unconfigured_gemini", func(t *testing.T) {
		logBuf.Reset()
		store := NewMemoryStore()
		audioStore := &NoopAudioStore{}
		server := NewServer(store, audioStore, nil, nil, nil, nil, web.DefaultWebConfig)
		handler := server.protectedRoutes()

		_ = store.SaveSession(ctx, &Session{
			ID:         "sess_alice_err",
			OwnerUID:   "uid-alice",
			OwnerEmail: "alice@example.com",
			Status:     StatusCompleted,
			AudioURL:   "memory://sessions/sess_alice_err/audio.wav",
		})

		// 1. GET /audio when missing from NoopAudioStore must return generic 404
		req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_alice_err/audio", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /audio status = %d, want %d", rec.Code, http.StatusNotFound)
		}
		if strings.Contains(rec.Body.String(), "audio not found in memory store") {
			t.Errorf("GET /audio leaked internal error: %q", rec.Body.String())
		}
		if strings.TrimSpace(rec.Body.String()) != "audio not found" {
			t.Errorf("GET /audio body = %q, want %q", strings.TrimSpace(rec.Body.String()), "audio not found")
		}

		// 2. POST /reprocess when audio missing must return generic 404
		req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess_alice_err/reprocess", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("POST /reprocess status = %d, want %d", rec.Code, http.StatusNotFound)
		}
		if strings.Contains(rec.Body.String(), "audio not found in memory store") {
			t.Errorf("POST /reprocess leaked internal error: %q", rec.Body.String())
		}

		// 3. POST /audio (sync) with nil GeminiClient must return generic 500
		req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess_alice_err/audio", bytes.NewReader(make([]byte, 44)))
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("POST /audio status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if strings.Contains(rec.Body.String(), "gemini client is not configured") {
			t.Errorf("POST /audio leaked internal error: %q", rec.Body.String())
		}
		if strings.TrimSpace(rec.Body.String()) != "diarization failed" {
			t.Errorf("POST /audio body = %q, want %q", strings.TrimSpace(rec.Body.String()), "diarization failed")
		}

		// 4. POST /reprocess (sync) with nil GeminiClient must return generic 500
		_, _ = audioStore.UploadWAV(ctx, "sess_alice_err", make([]byte, 44))
		req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess_alice_err/reprocess", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("POST /reprocess (nil gemini) status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if strings.Contains(rec.Body.String(), "gemini client is not configured") {
			t.Errorf("POST /reprocess leaked internal error: %q", rec.Body.String())
		}

		logs := logBuf.String()
		if !strings.Contains(logs, "audio not found in memory store") || !strings.Contains(logs, "gemini client is not configured") {
			t.Errorf("expected server logs to record underlying errors, got: %s", logs)
		}
	})

	t.Run("backend_store_and_gcs_errors_return_500_without_leaking", func(t *testing.T) {
		logBuf.Reset()
		store := newDelayedStore(0, 0, 0)
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:         "sess_backend_err",
			OwnerUID:   "uid-alice",
			OwnerEmail: "alice@example.com",
			Status:     StatusCompleted,
			AudioURL:   "gs://secret-prod-bucket/sessions/sess_backend_err/audio.wav",
		})
		audioErr := errors.New("failed creating reader for sessions/sess_backend_err/audio.wav: gs://secret-prod-bucket permission denied")
		audioStore := &failingAudioStore{AudioStore: &NoopAudioStore{}, downloadErr: audioErr}
		server := NewServer(store, audioStore, nil, nil, nil, nil, web.DefaultWebConfig)
		handler := server.protectedRoutes()

		// 1. Backend AudioStore failure -> 500 without bucket/object details
		req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_backend_err/audio", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("GET /audio backend error status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if strings.Contains(rec.Body.String(), "secret-prod-bucket") {
			t.Errorf("GET /audio leaked GCS error: %q", rec.Body.String())
		}

		// 2. Backend Store.SaveSession failure on PATCH /sharing -> 500 without Firestore details
		store.saveSessionErr = errors.New("rpc error: code = Unavailable desc = projects/prod-proj-123/databases/(default)/documents/omi_sessions")
		req = httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_backend_err/sharing", strings.NewReader(`{"shared_with":["bob@example.com"]}`))
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
		req.Header.Set("Content-Type", "application/json")
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("PATCH /sharing backend error status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if strings.Contains(rec.Body.String(), "prod-proj-123") || strings.Contains(rec.Body.String(), "omi_sessions") {
			t.Errorf("PATCH /sharing leaked Firestore error: %q", rec.Body.String())
		}

		// 3. Backend Store.GetSession failure -> 500 (not 404) without Firestore details
		store.getSessionErr = errors.New("failed to get session from firestore: rpc error: code = Internal desc = projects/prod-proj-123")
		req = httptest.NewRequest(http.MethodGet, "/api/sessions/sess_backend_err", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("GET /sessions backend error status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if strings.Contains(rec.Body.String(), "prod-proj-123") {
			t.Errorf("GET /sessions leaked Firestore error: %q", rec.Body.String())
		}

		logs := logBuf.String()
		if !strings.Contains(logs, "secret-prod-bucket") || !strings.Contains(logs, "prod-proj-123") {
			t.Errorf("expected server logs to capture backend errors, got: %s", logs)
		}
	})
}

func TestLiveProxyGetSessionFailClosedAndErrorSanitization(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	var logBuf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&logBuf)
	defer log.SetOutput(origOut)

	t.Run("non_not_found_get_session_fails_closed_with_500", func(t *testing.T) {
		logBuf.Reset()
		store := newDelayedStore(0, 0, 0)
		store.getSessionErr = errors.New("rpc error: code = Unavailable desc = projects/prod-secret-proj/databases/(default)/documents/omi_sessions")

		lp := NewLiveProxy(nil, "test-proj", "us", "gemini-transcribe-live-1")
		lp.SetPersistence(store, &NoopAudioStore{})

		req := httptest.NewRequest(http.MethodGet, "/api/live?session=sess_live_err", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
		rec := httptest.NewRecorder()
		lp.HandleWebSocket(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("HandleWebSocket status = %d, want %d (body=%q)", rec.Code, http.StatusInternalServerError, rec.Body.String())
		}
		if strings.TrimSpace(rec.Body.String()) != "internal server error" {
			t.Errorf("HandleWebSocket body = %q, want %q", strings.TrimSpace(rec.Body.String()), "internal server error")
		}
		if strings.Contains(rec.Body.String(), "prod-secret-proj") {
			t.Errorf("HandleWebSocket leaked internal error: %q", rec.Body.String())
		}
		if !strings.Contains(logBuf.String(), "prod-secret-proj") {
			t.Errorf("expected server logs to record backend error, got: %s", logBuf.String())
		}
	})

	t.Run("not_found_session_proceeds_and_sanitizes_unconfigured_vertex_error", func(t *testing.T) {
		logBuf.Reset()
		store := NewMemoryStore()
		lp := NewLiveProxy(nil, "", "us", "gemini-transcribe-live-1")
		lp.SetPersistence(store, &NoopAudioStore{})

		req := httptest.NewRequest(http.MethodGet, "/api/live?session=sess_new_not_yet_saved", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
		rec := httptest.NewRecorder()
		lp.HandleWebSocket(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("HandleWebSocket status = %d, want %d (body=%q)", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "GOOGLE_CLOUD_PROJECT") {
			t.Errorf("HandleWebSocket leaked internal env var name: %q", rec.Body.String())
		}
		if strings.TrimSpace(rec.Body.String()) != "live transcription service unavailable" {
			t.Errorf("HandleWebSocket body = %q, want %q", strings.TrimSpace(rec.Body.String()), "live transcription service unavailable")
		}
	})

	t.Run("upstream_dial_failure_sanitizes_ws_error_and_logs_details", func(t *testing.T) {
		logBuf.Reset()
		store := NewMemoryStore()
		vertexAuth := &VertexAuth{
			tokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-vertex-token"}),
		}
		lp := NewLiveProxy(vertexAuth, "test-proj", "us", "gemini-transcribe-live-1")
		// Point upstream at a closed local port to trigger deterministic dial failure.
		deadSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		deadURL := "ws" + strings.TrimPrefix(deadSrv.URL, "http") + "/secret-internal-upstream"
		deadSrv.Close()
		lp.upstreamURL = deadURL
		lp.SetPersistence(store, &NoopAudioStore{})

		proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r = r.WithContext(ContextWithCaller(r.Context(), "uid-alice", "alice@example.com", "member"))
			lp.HandleWebSocket(w, r)
		}))
		defer proxySrv.Close()

		wsURL := "ws" + strings.TrimPrefix(proxySrv.URL, "http") + "/api/live?session=sess_dial_fail"
		clientConn, _, err := websocket.Dial(ctx, wsURL, nil)
		if err != nil {
			t.Fatalf("websocket.Dial failed: %v", err)
		}
		defer func() { _ = clientConn.Close(websocket.StatusNormalClosure, "done") }()

		_, data, err := clientConn.Read(ctx)
		if err != nil {
			t.Fatalf("clientConn.Read failed: %v", err)
		}
		_ = clientConn.Close(websocket.StatusNormalClosure, "done")
		proxySrv.Close()

		var ev ClientTranscriptEvent
		if err := json.Unmarshal(data, &ev); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		if ev.Type != "error" || ev.Error != "Failed to connect to Vertex Live API" {
			t.Errorf("client error event = %+v, want sanitized dial error", ev)
		}
		if strings.Contains(ev.Error, "secret-internal-upstream") || strings.Contains(ev.Error, "connection refused") {
			t.Errorf("client error event leaked upstream dial details: %q", ev.Error)
		}
		if !strings.Contains(logBuf.String(), "secret-internal-upstream") {
			t.Errorf("expected server logs to contain upstream URL/error, got: %s", logBuf.String())
		}
	})
}

type spyDownloadAudioStore struct {
	AudioStore
	downloadCalls int
}

func (s *spyDownloadAudioStore) DownloadWAV(ctx context.Context, sessionID string) (io.ReadCloser, int64, error) {
	s.downloadCalls++
	return s.AudioStore.DownloadWAV(ctx, sessionID)
}

func TestHandleDownloadAudioSkipsStoreWhenHasAudioFalse(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	backing := &NoopAudioStore{}
	spy := &spyDownloadAudioStore{AudioStore: backing}
	server := NewServer(store, spy, nil, nil, nil, nil, web.DefaultWebConfig)
	handler := server.protectedRoutes()

	// 1. Session without audio (AudioURL == "" -> HasAudio == false) must return 404 without calling DownloadWAV.
	_ = store.SaveSession(ctx, &Session{
		ID:         "sess_no_audio",
		OwnerUID:   "uid-alice",
		OwnerEmail: "alice@example.com",
		Status:     StatusCompleted,
	})

	req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_no_audio/audio", nil)
	req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /audio (HasAudio=false) status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if strings.TrimSpace(rec.Body.String()) != "audio not found" {
		t.Errorf("GET /audio (HasAudio=false) body = %q, want %q", strings.TrimSpace(rec.Body.String()), "audio not found")
	}
	if spy.downloadCalls != 0 {
		t.Errorf("DownloadWAV calls = %d, want 0 when HasAudio is false", spy.downloadCalls)
	}

	// 2. Session with audio (AudioURL != "" -> HasAudio == true) calls DownloadWAV once and streams 200.
	wav := buildPCM16WAV(make([]byte, 1600), 16000, 1)
	wavURL, err := backing.UploadWAV(ctx, "sess_with_audio", wav)
	if err != nil {
		t.Fatalf("UploadWAV failed: %v", err)
	}
	_ = store.SaveSession(ctx, &Session{
		ID:         "sess_with_audio",
		OwnerUID:   "uid-alice",
		OwnerEmail: "alice@example.com",
		Status:     StatusCompleted,
		AudioURL:   wavURL,
	})

	req = httptest.NewRequest(http.MethodGet, "/api/sessions/sess_with_audio/audio", nil)
	req = req.WithContext(ContextWithCaller(req.Context(), "uid-alice", "alice@example.com", "member"))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /audio (HasAudio=true) status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if spy.downloadCalls != 1 {
		t.Errorf("DownloadWAV calls = %d, want 1 when HasAudio is true", spy.downloadCalls)
	}
	if rec.Body.Len() != len(wav) {
		t.Errorf("GET /audio body length = %d, want %d", rec.Body.Len(), len(wav))
	}
}

type reprocessSpyAudioStore struct {
	payload       []byte
	statSize      int64
	hasStatSize   bool
	statErr       error
	downloadErr   error
	statCalls     atomic.Int64
	downloadCalls atomic.Int64
}

func (s *reprocessSpyAudioStore) UploadWAV(_ context.Context, sessionID string, wavBytes []byte) (string, error) {
	s.payload = append([]byte(nil), wavBytes...)
	return fmt.Sprintf("gs://test-bucket/sessions/%s/audio.wav", sessionID), nil
}

func (s *reprocessSpyAudioStore) StatWAV(_ context.Context, _ string) (int64, error) {
	s.statCalls.Add(1)
	if s.statErr != nil {
		return 0, s.statErr
	}
	if s.hasStatSize {
		return s.statSize, nil
	}
	return int64(len(s.payload)), nil
}

func (s *reprocessSpyAudioStore) DownloadWAV(_ context.Context, _ string) (io.ReadCloser, int64, error) {
	s.downloadCalls.Add(1)
	if s.downloadErr != nil {
		return nil, 0, s.downloadErr
	}
	return io.NopCloser(bytes.NewReader(s.payload)), int64(len(s.payload)), nil
}

func (s *reprocessSpyAudioStore) DownloadWAVRange(_ context.Context, _ string, _, _ int64) (io.ReadCloser, AudioRange, error) {
	return nil, AudioRange{}, ErrAudioNotFound
}

func (s *reprocessSpyAudioStore) DeleteWAV(_ context.Context, _ string) error { return nil }
func (s *reprocessSpyAudioStore) Close() error                                { return nil }

func BenchmarkHandleReprocessSessionGCS(b *testing.B) {
	prevLogOut := log.Writer()
	log.SetOutput(io.Discard)
	b.Cleanup(func() { log.SetOutput(prevLogOut) })

	ctx := context.Background()
	store := NewMemoryStore()
	payload := buildPCM16WAV(make([]byte, 10<<20), 16000, 1) // ~10 MB WAV
	spy := &reprocessSpyAudioStore{payload: payload}

	if err := store.SaveSession(ctx, &Session{
		ID:         "bench_reprocess_gcs",
		OwnerUID:   "dev-user-uid",
		OwnerEmail: "dev-user@localhost",
		Status:     StatusCompleted,
		HasAudio:   true,
		AudioURL:   "gs://test-bucket/sessions/bench_reprocess_gcs/audio.wav",
		AudioBytes: int64(len(payload)),
	}); err != nil {
		b.Fatalf("SaveSession failed: %v", err)
	}

	gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			_, _ = io.Copy(io.Discard, req.Body)
			return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
		}),
	}

	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		b.Fatalf("NewAuthenticator failed: %v", err)
	}
	server := NewServer(store, spy, gemini, nil, auth, nil, web.DefaultWebConfig)
	handler := server.Routes()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/bench_reprocess_gcs/reprocess?async=true&summary=false", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			b.Fatalf("POST /reprocess?async=true status = %d, want 202 (body: %s)", rec.Code, rec.Body.String())
		}
	}
	b.StopTimer()
	server.WaitForBackgroundJobs()
	b.ReportMetric(float64(spy.downloadCalls.Load())/float64(b.N), "downloads/op")
	b.ReportMetric(float64(spy.statCalls.Load())/float64(b.N), "stats/op")
}

func TestGCSStoreStatWAV(t *testing.T) {
	t.Run("returns_object_size_without_body_download", func(t *testing.T) {
		var reqCount atomic.Int32
		gcs, ts := newFakeGCSStore(t, func(w http.ResponseWriter, r *http.Request) {
			reqCount.Add(1)
			if r.URL.Query().Get("alt") == "media" {
				t.Errorf("StatWAV unexpectedly requested media download: %s", r.URL.String())
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"name":"sessions/sess_stat_1/audio.wav","size":"2097152"}`))
		})
		defer ts.Close()
		defer func() { _ = gcs.Close() }()

		size, err := gcs.StatWAV(t.Context(), "sess_stat_1")
		if err != nil {
			t.Fatalf("StatWAV error = %v", err)
		}
		if size != 2097152 {
			t.Errorf("StatWAV size = %d, want 2097152", size)
		}
		if got := reqCount.Load(); got != 1 {
			t.Errorf("HTTP request count = %d, want 1", got)
		}
	})

	t.Run("not_found_wraps_err_audio_not_found", func(t *testing.T) {
		var reqCount atomic.Int32
		gcs, ts := newFakeGCSStore(t, func(w http.ResponseWriter, r *http.Request) {
			reqCount.Add(1)
			http.Error(w, "No such object", http.StatusNotFound)
		})
		defer ts.Close()
		defer func() { _ = gcs.Close() }()

		_, err := gcs.StatWAV(t.Context(), "sess_missing_stat")
		if err == nil {
			t.Fatalf("StatWAV expected error, got nil")
		}
		if got := reqCount.Load(); got != 1 {
			t.Errorf("HTTP request count = %d, want 1", got)
		}
		if !errors.Is(err, ErrAudioNotFound) {
			t.Errorf("err = %v, want errors.Is(_, ErrAudioNotFound)", err)
		}
		if !errors.Is(err, storage.ErrObjectNotExist) {
			t.Errorf("err = %v, want errors.Is(_, storage.ErrObjectNotExist)", err)
		}
	})

	t.Run("uninitialized_store_returns_error", func(t *testing.T) {
		var nilStore *GCSStore
		if _, err := nilStore.StatWAV(t.Context(), "sess_1"); err == nil {
			t.Errorf("(*GCSStore)(nil).StatWAV expected error, got nil")
		}
		emptyStore := &GCSStore{}
		if _, err := emptyStore.StatWAV(t.Context(), "sess_1"); err == nil {
			t.Errorf("(&GCSStore{}).StatWAV expected error, got nil")
		}
	})
}

func TestNoopAudioStoreStatWAV(t *testing.T) {
	ctx := t.Context()
	store := &NoopAudioStore{}

	if _, err := store.StatWAV(ctx, "missing"); !errors.Is(err, ErrAudioNotFound) {
		t.Fatalf("StatWAV(missing) err = %v, want ErrAudioNotFound", err)
	}

	wav := buildPCM16WAV(make([]byte, 1600), 16000, 1)
	if _, err := store.UploadWAV(ctx, "sess_mem_stat", wav); err != nil {
		t.Fatalf("UploadWAV failed: %v", err)
	}
	size, err := store.StatWAV(ctx, "sess_mem_stat")
	if err != nil {
		t.Fatalf("StatWAV(sess_mem_stat) error = %v", err)
	}
	if size != int64(len(wav)) {
		t.Errorf("StatWAV size = %d, want %d", size, len(wav))
	}
}

func TestHandleReprocessSession_SkipsGCSDownload(t *testing.T) {
	multiMBWAV := buildPCM16WAV(make([]byte, 2<<20), 16000, 1) // ~2 MB WAV

	newReprocessHarness := func(t *testing.T, spy *reprocessSpyAudioStore, session *Session) (*Server, http.Handler, *[]byte, *sync.Mutex) {
		t.Helper()
		ctx := t.Context()
		store := NewMemoryStore()
		if err := store.SaveSession(ctx, session); err != nil {
			t.Fatalf("SaveSession failed: %v", err)
		}

		var mu sync.Mutex
		var capturedReqBody []byte
		gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
		gemini.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				body, _ := io.ReadAll(req.Body)
				if strings.Contains(req.URL.Path, "interactions") {
					mu.Lock()
					capturedReqBody = body
					mu.Unlock()
				}
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			}),
		}

		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		server := NewServer(store, spy, gemini, nil, auth, nil, web.DefaultWebConfig)
		return server, server.Routes(), &capturedReqBody, &mu
	}

	assertGeminiUsedGCSURI := func(t *testing.T, reqBody []byte, wantURI string) {
		t.Helper()
		var payload struct {
			Input []struct {
				Type string `json:"type"`
				URI  string `json:"uri"`
				Data string `json:"data"`
			} `json:"input"`
		}
		if err := json.Unmarshal(reqBody, &payload); err != nil {
			t.Fatalf("failed to unmarshal Gemini request body: %v", err)
		}
		foundAudio := false
		for _, item := range payload.Input {
			if item.Type == "audio" {
				foundAudio = true
				if item.URI != wantURI {
					t.Errorf("Gemini audio input URI = %q, want %q", item.URI, wantURI)
				}
				if item.Data != "" {
					t.Errorf("Gemini audio input Data length = %d, want 0 (nil audioBytes)", len(item.Data))
				}
			}
		}
		if !foundAudio {
			t.Errorf("Gemini request body missing audio input item: %s", string(reqBody))
		}
	}

	t.Run("gcs_sync_uses_stat_and_skips_download", func(t *testing.T) {
		const wantURI = "gs://test-bucket/sessions/sess_gcs_sync/audio.wav"
		spy := &reprocessSpyAudioStore{payload: multiMBWAV}
		_, handler, captured, mu := newReprocessHarness(t, spy, &Session{
			ID:         "sess_gcs_sync",
			OwnerUID:   "dev-user-uid",
			Status:     StatusCompleted,
			HasAudio:   true,
			AudioURL:   wantURI,
			AudioBytes: int64(len(multiMBWAV)),
		})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess_gcs_sync/reprocess?summary=false", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("POST /reprocess status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
		}
		if got := spy.statCalls.Load(); got != 1 {
			t.Errorf("StatWAV calls = %d, want 1", got)
		}
		if got := spy.downloadCalls.Load(); got != 0 {
			t.Errorf("DownloadWAV calls = %d, want 0", got)
		}
		mu.Lock()
		body := append([]byte(nil), (*captured)...)
		mu.Unlock()
		assertGeminiUsedGCSURI(t, body, wantURI)
	})

	t.Run("gcs_async_uses_stat_and_skips_download", func(t *testing.T) {
		const wantURI = "gs://test-bucket/sessions/sess_gcs_async/audio.wav"
		spy := &reprocessSpyAudioStore{payload: multiMBWAV}
		server, handler, captured, mu := newReprocessHarness(t, spy, &Session{
			ID:         "sess_gcs_async",
			OwnerUID:   "dev-user-uid",
			Status:     StatusCompleted,
			HasAudio:   true,
			AudioURL:   wantURI,
			AudioBytes: int64(len(multiMBWAV)),
		})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess_gcs_async/reprocess?async=true&summary=false", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		server.WaitForBackgroundJobs()

		if rec.Code != http.StatusAccepted {
			t.Fatalf("POST /reprocess?async=true status = %d, want 202 (body: %s)", rec.Code, rec.Body.String())
		}
		if got := spy.statCalls.Load(); got != 1 {
			t.Errorf("StatWAV calls = %d, want 1", got)
		}
		if got := spy.downloadCalls.Load(); got != 0 {
			t.Errorf("DownloadWAV calls = %d, want 0", got)
		}
		mu.Lock()
		body := append([]byte(nil), (*captured)...)
		mu.Unlock()
		assertGeminiUsedGCSURI(t, body, wantURI)
	})

	t.Run("gcs_missing_object_returns_404", func(t *testing.T) {
		spy := &reprocessSpyAudioStore{
			statErr: fmt.Errorf("%w: audio object not found: %w", ErrAudioNotFound, storage.ErrObjectNotExist),
		}
		_, handler, _, _ := newReprocessHarness(t, spy, &Session{
			ID:       "sess_gcs_404",
			OwnerUID: "dev-user-uid",
			Status:   StatusCompleted,
			HasAudio: true,
			AudioURL: "gs://test-bucket/sessions/sess_gcs_404/audio.wav",
		})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess_gcs_404/reprocess", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("POST /reprocess missing GCS status = %d, want 404 (body: %s)", rec.Code, rec.Body.String())
		}
		if strings.TrimSpace(rec.Body.String()) != "audio not found" {
			t.Errorf("body = %q, want %q", strings.TrimSpace(rec.Body.String()), "audio not found")
		}
		if got := spy.statCalls.Load(); got != 1 {
			t.Errorf("StatWAV calls = %d, want 1", got)
		}
		if got := spy.downloadCalls.Load(); got != 0 {
			t.Errorf("DownloadWAV calls = %d, want 0", got)
		}
	})

	t.Run("gcs_backend_stat_error_returns_500_sanitized", func(t *testing.T) {
		spy := &reprocessSpyAudioStore{
			statErr: errors.New("failed fetching attrs for sessions/sess_gcs_err/audio.wav: gs://secret-bucket permission denied"),
		}
		_, handler, _, _ := newReprocessHarness(t, spy, &Session{
			ID:       "sess_gcs_err",
			OwnerUID: "dev-user-uid",
			Status:   StatusCompleted,
			HasAudio: true,
			AudioURL: "gs://secret-bucket/sessions/sess_gcs_err/audio.wav",
		})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess_gcs_err/reprocess", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("POST /reprocess stat error status = %d, want 500 (body: %s)", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "secret-bucket") {
			t.Errorf("response body leaked internal GCS details: %q", rec.Body.String())
		}
		if got := spy.statCalls.Load(); got != 1 {
			t.Errorf("StatWAV calls = %d, want 1", got)
		}
		if got := spy.downloadCalls.Load(); got != 0 {
			t.Errorf("DownloadWAV calls = %d, want 0", got)
		}
	})

	t.Run("gcs_object_under_44_bytes_returns_500", func(t *testing.T) {
		spy := &reprocessSpyAudioStore{
			statSize:    43,
			hasStatSize: true,
		}
		_, handler, _, _ := newReprocessHarness(t, spy, &Session{
			ID:       "sess_gcs_small",
			OwnerUID: "dev-user-uid",
			Status:   StatusCompleted,
			HasAudio: true,
			AudioURL: "gs://test-bucket/sessions/sess_gcs_small/audio.wav",
		})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess_gcs_small/reprocess", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("POST /reprocess small GCS object status = %d, want 500 (body: %s)", rec.Code, rec.Body.String())
		}
		if strings.TrimSpace(rec.Body.String()) != "stored audio is invalid or unreadable" {
			t.Errorf("body = %q, want %q", strings.TrimSpace(rec.Body.String()), "stored audio is invalid or unreadable")
		}
		if got := spy.statCalls.Load(); got != 1 {
			t.Errorf("StatWAV calls = %d, want 1", got)
		}
		if got := spy.downloadCalls.Load(); got != 0 {
			t.Errorf("DownloadWAV calls = %d, want 0", got)
		}
	})

	t.Run("memory_session_still_calls_download_wav", func(t *testing.T) {
		smallWAV := buildPCM16WAV(make([]byte, 3200), 16000, 1)
		spy := &reprocessSpyAudioStore{payload: smallWAV}
		_, handler, captured, mu := newReprocessHarness(t, spy, &Session{
			ID:         "sess_mem_reprocess",
			OwnerUID:   "dev-user-uid",
			Status:     StatusCompleted,
			HasAudio:   true,
			AudioURL:   "memory://sessions/sess_mem_reprocess/audio.wav",
			AudioBytes: int64(len(smallWAV)),
		})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess_mem_reprocess/reprocess?summary=false", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("POST /reprocess memory session status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
		}
		if got := spy.downloadCalls.Load(); got != 1 {
			t.Errorf("DownloadWAV calls = %d, want 1", got)
		}
		if got := spy.statCalls.Load(); got != 0 {
			t.Errorf("StatWAV calls = %d, want 0", got)
		}
		mu.Lock()
		body := append([]byte(nil), (*captured)...)
		mu.Unlock()
		var payload struct {
			Input []struct {
				Type string `json:"type"`
				URI  string `json:"uri"`
				Data string `json:"data"`
			} `json:"input"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("failed to unmarshal Gemini request body: %v", err)
		}
		foundInline := false
		for _, item := range payload.Input {
			if item.Type == "audio" {
				if item.URI != "" {
					t.Errorf("memory session unexpectedly sent URI %q", item.URI)
				}
				if item.Data == "" {
					t.Errorf("memory session expected inline base64 audio data, got empty")
				} else {
					foundInline = true
				}
			}
		}
		if !foundInline {
			t.Errorf("memory session missing inline audio input in Gemini request")
		}
	})
}

func TestParseAllowedOrigins(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "empty",
			raw:  "",
			want: nil,
		},
		{
			name: "whitespace_and_commas_only",
			raw:  " ,  , ",
			want: nil,
		},
		{
			name: "wildcard_rejected",
			raw:  "*",
			want: nil,
		},
		{
			name: "glob_and_invalid_entries_ignored",
			raw:  "*, https://*.example.com, ftp://files.example.com, https://example.com/path, https://user:pass@example.com, https://valid.example:8443/",
			want: []string{"https://valid.example:8443"},
		},
		{
			name: "normalizes_case_trailing_slash_and_deduplicates",
			raw:  " HTTPS://App.Example.COM/ , http://localhost:3000, https://app.example.com, http://[::1]:5173 ",
			want: []string{"https://app.example.com", "http://localhost:3000", "http://[::1]:5173"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseAllowedOrigins(tc.raw)
			if !slices.Equal(got, tc.want) {
				t.Errorf("parseAllowedOrigins(%q) = %v, want %v", tc.raw, got, tc.want)
			}
		})
	}
}

func TestHTTPOriginAllowlist(t *testing.T) {
	newTestHandler := func(t *testing.T, allowedRaw string) http.Handler {
		t.Helper()
		store := NewMemoryStore()
		auth, err := NewAuthenticator(t.Context(), "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, nil, web.DefaultWebConfig)
		server.SetAllowedOrigins(parseAllowedOrigins(allowedRaw))
		return server.Routes()
	}

	t.Run("default_deny_omits_acao_on_get_and_rejects_untrusted_options", func(t *testing.T) {
		handler := newTestHandler(t, "")

		getReq := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		getReq.Header.Set("Origin", "https://untrusted.example")
		getRec := httptest.NewRecorder()
		handler.ServeHTTP(getRec, getReq)

		if getRec.Code != http.StatusOK {
			t.Fatalf("GET /api/sessions status = %d, want 200", getRec.Code)
		}
		if got := getRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("GET /api/sessions Access-Control-Allow-Origin = %q, want empty", got)
		}
		if got := getRec.Header().Get("Vary"); strings.Contains(got, "Origin") {
			t.Errorf("GET /api/sessions Vary = %q, want no Origin when disallowed", got)
		}

		optReq := httptest.NewRequest(http.MethodOptions, "/api/sessions", nil)
		optReq.Header.Set("Origin", "https://untrusted.example")
		optRec := httptest.NewRecorder()
		handler.ServeHTTP(optRec, optReq)

		if optRec.Code != http.StatusForbidden {
			t.Fatalf("OPTIONS /api/sessions status = %d, want %d", optRec.Code, http.StatusForbidden)
		}
		if got := optRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("OPTIONS /api/sessions Access-Control-Allow-Origin = %q, want empty", got)
		}
	})

	t.Run("wildcard_env_does_not_allow_untrusted_origin", func(t *testing.T) {
		handler := newTestHandler(t, "*")

		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Origin", "https://untrusted.example")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Access-Control-Allow-Origin with ALLOWED_ORIGINS=* = %q, want empty", got)
		}

		optReq := httptest.NewRequest(http.MethodOptions, "/api/sessions", nil)
		optReq.Header.Set("Origin", "https://untrusted.example")
		optRec := httptest.NewRecorder()
		handler.ServeHTTP(optRec, optReq)

		if optRec.Code != http.StatusForbidden {
			t.Fatalf("OPTIONS with ALLOWED_ORIGINS=* status = %d, want %d", optRec.Code, http.StatusForbidden)
		}
	})

	t.Run("configured_allowed_origin_receives_exact_acao_and_vary_origin", func(t *testing.T) {
		handler := newTestHandler(t, "https://trusted.example, http://localhost:3000")

		getReq := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		getReq.Header.Set("Origin", "https://trusted.example")
		getRec := httptest.NewRecorder()
		handler.ServeHTTP(getRec, getReq)

		if getRec.Code != http.StatusOK {
			t.Fatalf("GET /api/sessions status = %d, want 200", getRec.Code)
		}
		if got := getRec.Header().Get("Access-Control-Allow-Origin"); got != "https://trusted.example" {
			t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "https://trusted.example")
		}
		if got := getRec.Header().Get("Vary"); !strings.Contains(got, "Origin") {
			t.Errorf("Vary = %q, want to contain Origin", got)
		}

		optReq := httptest.NewRequest(http.MethodOptions, "/api/sessions", nil)
		optReq.Header.Set("Origin", "http://localhost:3000")
		optRec := httptest.NewRecorder()
		handler.ServeHTTP(optRec, optReq)

		if optRec.Code != http.StatusOK {
			t.Fatalf("OPTIONS /api/sessions status = %d, want 200", optRec.Code)
		}
		if got := optRec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
			t.Errorf("OPTIONS Access-Control-Allow-Origin = %q, want %q", got, "http://localhost:3000")
		}
		if got := optRec.Header().Get("Vary"); !strings.Contains(got, "Origin") {
			t.Errorf("OPTIONS Vary = %q, want to contain Origin", got)
		}

		// Untrusted origin is still denied even when other origins are allowlisted,
		// and Vary: Origin is still emitted so caches vary by Origin.
		badReq := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		badReq.Header.Set("Origin", "https://untrusted.example")
		badRec := httptest.NewRecorder()
		handler.ServeHTTP(badRec, badReq)
		if got := badRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("untrusted origin Access-Control-Allow-Origin = %q, want empty", got)
		}
		if !hasVaryToken(badRec.Header(), "Origin") {
			t.Errorf("untrusted origin Vary = %v, want Origin when ALLOWED_ORIGINS is non-empty", badRec.Header().Values("Vary"))
		}
	})

	t.Run("same_origin_and_originless_requests_succeed", func(t *testing.T) {
		handler := newTestHandler(t, "")

		// Native Flutter request without Origin header.
		nativeReq := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		nativeRec := httptest.NewRecorder()
		handler.ServeHTTP(nativeRec, nativeReq)
		if nativeRec.Code != http.StatusOK {
			t.Fatalf("Origin-less GET /api/sessions status = %d, want 200", nativeRec.Code)
		}
		if got := nativeRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Origin-less Access-Control-Allow-Origin = %q, want empty", got)
		}

		// Same-origin Web SPA request.
		sameOriginReq := httptest.NewRequest(http.MethodGet, "https://omi.example.com/api/sessions", nil)
		sameOriginReq.Header.Set("Origin", "https://omi.example.com")
		sameOriginRec := httptest.NewRecorder()
		handler.ServeHTTP(sameOriginRec, sameOriginReq)
		if sameOriginRec.Code != http.StatusOK {
			t.Fatalf("Same-origin GET /api/sessions status = %d, want 200", sameOriginRec.Code)
		}
		if got := sameOriginRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Same-origin Access-Control-Allow-Origin = %q, want empty without ALLOWED_ORIGINS", got)
		}

		// Same-origin OPTIONS preflight succeeds when ALLOWED_ORIGINS is unset.
		sameOriginOpt := httptest.NewRequest(http.MethodOptions, "https://omi.example.com/api/sessions", nil)
		sameOriginOpt.Header.Set("Origin", "https://omi.example.com")
		sameOriginOptRec := httptest.NewRecorder()
		handler.ServeHTTP(sameOriginOptRec, sameOriginOpt)
		if sameOriginOptRec.Code != http.StatusOK {
			t.Fatalf("Same-origin OPTIONS /api/sessions status = %d, want 200", sameOriginOptRec.Code)
		}

		// Cloud Run TLS-terminated same-origin OPTIONS (r.TLS == nil, X-Forwarded-Proto: https).
		cloudRunOpt := httptest.NewRequest(http.MethodOptions, "http://omi-svc.run.app/api/sessions", nil)
		cloudRunOpt.Header.Set("X-Forwarded-Proto", "https")
		cloudRunOpt.Header.Set("Origin", "https://omi-svc.run.app")
		cloudRunOptRec := httptest.NewRecorder()
		handler.ServeHTTP(cloudRunOptRec, cloudRunOpt)
		if cloudRunOptRec.Code != http.StatusOK {
			t.Fatalf("Cloud Run same-origin OPTIONS status = %d, want 200", cloudRunOptRec.Code)
		}

		// Scheme-downgraded OPTIONS behind Cloud Run TLS termination is rejected with 403.
		downgradedOpt := httptest.NewRequest(http.MethodOptions, "http://omi-svc.run.app/api/sessions", nil)
		downgradedOpt.Header.Set("X-Forwarded-Proto", "https")
		downgradedOpt.Header.Set("Origin", "http://omi-svc.run.app")
		downgradedOptRec := httptest.NewRecorder()
		handler.ServeHTTP(downgradedOptRec, downgradedOpt)
		if downgradedOptRec.Code != http.StatusForbidden {
			t.Fatalf("Cloud Run scheme-downgraded OPTIONS status = %d, want 403", downgradedOptRec.Code)
		}
	})
}

func TestIsSameOriginRequest(t *testing.T) {
	cases := []struct {
		name           string
		target         string
		forwardedProto string
		origin         string
		want           bool
	}{
		{
			name:           "cloud_run_tls_terminated_allows_https",
			target:         "http://omi-pixel.run.app/api/live",
			forwardedProto: "https",
			origin:         "https://omi-pixel.run.app",
			want:           true,
		},
		{
			name:           "cloud_run_tls_terminated_rejects_http_downgrade",
			target:         "http://omi-pixel.run.app/api/live",
			forwardedProto: "https",
			origin:         "http://omi-pixel.run.app",
			want:           false,
		},
		{
			name:           "cloud_run_multi_hop_xfp_uses_first_token",
			target:         "http://omi-pixel.run.app/api/live",
			forwardedProto: "https, http",
			origin:         "https://omi-pixel.run.app",
			want:           true,
		},
		{
			name:           "cloud_run_multi_hop_xfp_rejects_http_downgrade",
			target:         "http://omi-pixel.run.app/api/live",
			forwardedProto: "https, http",
			origin:         "http://omi-pixel.run.app",
			want:           false,
		},
		{
			name:           "normalizes_default_https_port_443",
			target:         "http://omi-pixel.run.app:443/api/live",
			forwardedProto: "https",
			origin:         "https://omi-pixel.run.app",
			want:           true,
		},
		{
			name:           "normalizes_default_https_port_on_origin",
			target:         "http://omi-pixel.run.app/api/live",
			forwardedProto: "https",
			origin:         "https://omi-pixel.run.app:443",
			want:           true,
		},
		{
			name:   "normalizes_default_http_port_80",
			target: "http://localhost:80/api/live",
			origin: "http://localhost",
			want:   true,
		},
		{
			name:           "rejects_non_default_port_mismatch",
			target:         "http://omi-pixel.run.app/api/live",
			forwardedProto: "https",
			origin:         "https://omi-pixel.run.app:8443",
			want:           false,
		},
		{
			name:   "direct_tls_allows_https",
			target: "https://omi-pixel.example.com/api/live",
			origin: "https://omi-pixel.example.com",
			want:   true,
		},
		{
			name:   "direct_tls_rejects_http",
			target: "https://omi-pixel.example.com/api/live",
			origin: "http://omi-pixel.example.com",
			want:   false,
		},
		{
			name:           "ipv6_normalizes_default_https_port",
			target:         "http://[::1]:443/api/live",
			forwardedProto: "https",
			origin:         "https://[::1]",
			want:           true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			if tc.forwardedProto != "" {
				req.Header.Set("X-Forwarded-Proto", tc.forwardedProto)
			}
			if got := isSameOriginRequest(req, tc.origin); got != tc.want {
				t.Errorf("isSameOriginRequest(target=%q, XFP=%q, origin=%q) = %v, want %v",
					tc.target, tc.forwardedProto, tc.origin, got, tc.want)
			}
		})
	}
}

func TestLiveWebSocketOriginAllowlist(t *testing.T) {
	ctx := t.Context()

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer func() { _ = conn.Close(websocket.StatusNormalClosure, "done") }()
		_, _, err = conn.Read(r.Context())
		if err != nil {
			return
		}
		_ = conn.Write(r.Context(), websocket.MessageText, []byte(`{"setupComplete":{"sessionId":"vertex-origin-test"}}`))
		_, _, _ = conn.Read(r.Context())
	}))
	defer mockUpstream.Close()

	newProxyServer := func(t *testing.T, allowedRaw string) *httptest.Server {
		t.Helper()
		store := NewMemoryStore()
		audioStore := &NoopAudioStore{}
		vertexAuth := &VertexAuth{
			tokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-vertex-token"}),
		}
		liveProxy := NewLiveProxy(vertexAuth, "test-proj", "us", "gemini-transcribe-live-1")
		liveProxy.upstreamURL = "ws" + strings.TrimPrefix(mockUpstream.URL, "http")
		liveProxy.SetPersistence(store, audioStore)
		allowed := parseAllowedOrigins(allowedRaw)
		liveProxy.SetAllowedOrigins(allowed)

		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		server := NewServer(store, audioStore, nil, liveProxy, auth, nil, web.DefaultWebConfig)
		server.SetAllowedOrigins(allowed)
		srv := httptest.NewServer(server.Routes())
		t.Cleanup(srv.Close)
		return srv
	}

	dialWS := func(srv *httptest.Server, origin string) (*websocket.Conn, *http.Response, error) {
		wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/live"
		var opts *websocket.DialOptions
		if origin != "" {
			opts = &websocket.DialOptions{
				HTTPHeader: http.Header{"Origin": []string{origin}},
			}
		}
		dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		return websocket.Dial(dialCtx, wsURL, opts)
	}

	t.Run("untrusted_origin_rejected_with_403", func(t *testing.T) {
		srv := newProxyServer(t, "")
		conn, resp, err := dialWS(srv, "https://untrusted.example")
		if err == nil {
			_ = conn.Close(websocket.StatusNormalClosure, "unexpected")
			t.Fatalf("expected WebSocket dial from untrusted origin to fail, but succeeded")
		}
		if resp == nil || resp.StatusCode != http.StatusForbidden {
			status := 0
			if resp != nil {
				status = resp.StatusCode
			}
			t.Fatalf("untrusted origin WebSocket status = %d, want %d (err=%v)", status, http.StatusForbidden, err)
		}
	})

	t.Run("wildcard_env_still_rejects_untrusted_origin_with_403", func(t *testing.T) {
		srv := newProxyServer(t, "*")
		conn, resp, err := dialWS(srv, "https://untrusted.example")
		if err == nil {
			_ = conn.Close(websocket.StatusNormalClosure, "unexpected")
			t.Fatalf("expected WebSocket dial with ALLOWED_ORIGINS=* to fail, but succeeded")
		}
		if resp == nil || resp.StatusCode != http.StatusForbidden {
			status := 0
			if resp != nil {
				status = resp.StatusCode
			}
			t.Fatalf("ALLOWED_ORIGINS=* WebSocket status = %d, want %d (err=%v)", status, http.StatusForbidden, err)
		}
	})

	t.Run("allowed_origin_succeeds_and_scheme_mismatch_rejected", func(t *testing.T) {
		srv := newProxyServer(t, "https://trusted.example")

		conn, _, err := dialWS(srv, "https://trusted.example")
		if err != nil {
			t.Fatalf("expected allowed origin WebSocket dial to succeed, got err: %v", err)
		}
		_ = conn.Close(websocket.StatusNormalClosure, "ok")

		// Scheme mismatch must fail with 403.
		badConn, resp, err := dialWS(srv, "http://trusted.example")
		if err == nil {
			_ = badConn.Close(websocket.StatusNormalClosure, "unexpected")
			t.Fatalf("expected scheme-mismatched origin to fail, but succeeded")
		}
		if resp == nil || resp.StatusCode != http.StatusForbidden {
			status := 0
			if resp != nil {
				status = resp.StatusCode
			}
			t.Fatalf("scheme-mismatched origin status = %d, want %d (err=%v)", status, http.StatusForbidden, err)
		}
	})

	t.Run("same_origin_succeeds_without_allowed_origins", func(t *testing.T) {
		srv := newProxyServer(t, "")
		conn, _, err := dialWS(srv, srv.URL)
		if err != nil {
			t.Fatalf("expected same-origin WebSocket dial (%s) to succeed, got err: %v", srv.URL, err)
		}
		_ = conn.Close(websocket.StatusNormalClosure, "ok")
	})

	t.Run("originless_native_client_succeeds_without_allowed_origins", func(t *testing.T) {
		srv := newProxyServer(t, "")
		conn, _, err := dialWS(srv, "")
		if err != nil {
			t.Fatalf("expected Origin-less native WebSocket dial to succeed, got err: %v", err)
		}
		_ = conn.Close(websocket.StatusNormalClosure, "ok")
	})

	t.Run("cloud_run_tls_terminated_ws_allows_https_and_rejects_http_downgrade", func(t *testing.T) {
		srv := newProxyServer(t, "")
		wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/live"
		host := strings.TrimPrefix(srv.URL, "http://")

		dialWithXFP := func(origin string) (*websocket.Conn, *http.Response, error) {
			dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			return websocket.Dial(dialCtx, wsURL, &websocket.DialOptions{
				HTTPHeader: http.Header{
					"Origin":            []string{origin},
					"X-Forwarded-Proto": []string{"https"},
				},
			})
		}

		// https://<host> is allowed behind Cloud Run TLS termination.
		conn, _, err := dialWithXFP("https://" + host)
		if err != nil {
			t.Fatalf("expected https://%s WebSocket dial behind X-Forwarded-Proto: https to succeed, got err: %v", host, err)
		}
		_ = conn.Close(websocket.StatusNormalClosure, "ok")

		// Scheme-downgraded http://<host> is rejected with 403 Forbidden.
		badConn, resp, err := dialWithXFP("http://" + host)
		if err == nil {
			_ = badConn.Close(websocket.StatusNormalClosure, "unexpected")
			t.Fatalf("expected scheme-downgraded http://%s WebSocket dial to fail, but succeeded", host)
		}
		if resp == nil || resp.StatusCode != http.StatusForbidden {
			status := 0
			if resp != nil {
				status = resp.StatusCode
			}
			t.Fatalf("scheme-downgraded WS status = %d, want %d (err=%v)", status, http.StatusForbidden, err)
		}
	})
}

