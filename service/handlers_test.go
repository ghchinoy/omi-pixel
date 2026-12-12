package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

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
		`from "https://esm.sh/@ghchinoy/lustrous-lit@0.3.0"`,
		`<lustrous-segmented-control`,
		`<lustrous-live-region`,
	} {
		if !bytes.Contains([]byte(webBody), []byte(marker)) {
			t.Errorf("GET / body missing Lustrous marker %q", marker)
		}
	}
	if bytes.Contains([]byte(webBody), []byte(`esm.sh/@ghchinoy/lustrous-lit@0.3.0/components/`)) {
		t.Errorf("GET / body contains multiple esm.sh subpath component imports that cause duplicate customElements.define")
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
		{name: "default_hydrogen", requested: "gemini-4-hydrogen", fallback: "gemini-3.8-flash", want: "gemini-4-hydrogen"},
		{name: "alternate_flash", requested: "gemini-3.8-flash", fallback: "gemini-4-hydrogen", want: "gemini-3.8-flash"},
		{name: "empty_uses_fallback", requested: "", fallback: "gemini-4-hydrogen", want: "gemini-4-hydrogen"},
		{name: "disallowed_uses_fallback", requested: "gemini-untrusted-model", fallback: "gemini-4-hydrogen", want: "gemini-4-hydrogen"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveSummaryModel(tc.requested, tc.fallback)
			if got != tc.want {
				t.Errorf("ResolveSummaryModel(%q, %q) = %q, want %q", tc.requested, tc.fallback, got, tc.want)
			}
		})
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
		DeviceID: "omi-1",
		Title:    "Abandoned Recording",
		Status:   StatusRecording,
	}
	if err := store.SaveSession(ctx, orphan); err != nil {
		t.Fatalf("store.SaveSession(sess_orphan_1) error = %v", err)
	}

	lp := NewLiveProxy(nil, "test-proj", "global", "gemini-3.5-transcribe-live")
	lp.SetPersistence(store, audioStore)
	lp.recoverOrphanedSession(ctx, "sess_orphan_1", make([]byte, 32000)) // 1 second of 16kHz PCM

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
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	})

	pcm := make([]byte, 32000) // 1s of 16kHz PCM
	lp.waitAndRecoverOrphanedSession("sess_sync_orphan", pcm)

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

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", rec.Code, http.StatusOK)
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
			t.Errorf("GET / SPA template missing speaker roster accessibility marker %q", want)
		}
	}

	for _, unwanted := range []string{
		`<lustrous-button class="speaker-me-btn"`,
		`<button type="button" class="speaker-me-btn"`,
		`.speaker-me-btn {`,
	} {
		if strings.Contains(body, unwanted) {
			t.Errorf("GET / SPA template unexpectedly contains %q, want <lustrous-togglable-button>", unwanted)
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
	requiredMarkers := []string{
		`<lustrous-live-region id="app-live-region" region-role="status"></lustrous-live-region>`,
		`id="dup-dialog-content"`,
		`<lustrous-live-region id="dup-live-region" region-role="status"></lustrous-live-region>`,
		`function announceStatus(`,
		`function renderLoadingState(`,
		`function renderStatusBanner(`,
		`function activateView(`,
		`updateSessionCards({ announceSearch: false })`,
		`loadAudioPlayer(sessionId, token, { silent })`,
	}
	for _, marker := range requiredMarkers {
		if !strings.Contains(body, marker) {
			t.Errorf("GET / body missing live-region marker %q", marker)
		}
	}
	forbiddenMarkers := []string{
		`id="sr-live-polite"`,
		`id="sr-live-assertive"`,
		`id="dup-sr-live-polite"`,
		`id="dup-sr-live-assertive"`,
	}
	for _, marker := range forbiddenMarkers {
		if strings.Contains(body, marker) {
			t.Errorf("GET / body should not contain duplicate live-region marker %q", marker)
		}
	}
}

