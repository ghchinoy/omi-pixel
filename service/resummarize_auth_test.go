package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"firebase.google.com/go/v4/auth"
	"omi-pixel-service/web"
)

type mockSummarizerClient struct {
	mu           sync.Mutex
	calls        int
	lastText     string
	lastModel    string
	title        string
	summary      string
	err          error
	diarizeCalls int
}

func (m *mockSummarizerClient) DiarizeAudio(context.Context, []byte, string, string, bool, string, string) (*DiarizedResult, error) {
	m.mu.Lock()
	m.diarizeCalls++
	m.mu.Unlock()
	return nil, errors.New("unexpected DiarizeAudio call")
}

func (m *mockSummarizerClient) SummarizeTranscript(_ context.Context, transcript string, summaryModelOverride string) (string, string, error) {
	m.mu.Lock()
	m.calls++
	m.lastText = transcript
	m.lastModel = summaryModelOverride
	title, summary, err := m.title, m.summary, m.err
	m.mu.Unlock()
	return title, summary, err
}

// mockDiarizerOnly implements Diarizer without TranscriptSummarizer.
type mockDiarizerOnly struct{}

func (*mockDiarizerOnly) DiarizeAudio(context.Context, []byte, string, string, bool, string, string) (*DiarizedResult, error) {
	return &DiarizedResult{}, nil
}

type failOnTouchAudioStore struct {
	*NoopAudioStore
	t *testing.T
}

func (f *failOnTouchAudioStore) DownloadWAV(context.Context, string) (io.ReadCloser, int64, error) {
	f.t.Error("resummarize must not call DownloadWAV")
	return nil, 0, errors.New("unexpected DownloadWAV")
}

func (f *failOnTouchAudioStore) StatWAV(context.Context, string) (int64, error) {
	f.t.Error("resummarize must not call StatWAV")
	return 0, errors.New("unexpected StatWAV")
}

func TestHandleGetMe(t *testing.T) {
	t.Run("admin user returns admin role and is_admin true", func(t *testing.T) {
		store := NewMemoryStore()
		store.SetUserRole("admin@example.com", "admin")
		verifier := &mockTokenVerifier{
			fn: func(_ context.Context, _ string) (*auth.Token, error) {
				return &auth.Token{
					UID: "uid-admin",
					Claims: map[string]any{
						"email":          "Admin@Example.com",
						"email_verified": true,
					},
				}, nil
			},
		}
		authenticator := newTestAuthenticator(verifier, store)
		srv := NewServer(store, &NoopAudioStore{}, nil, nil, authenticator, nil, web.DefaultWebConfig)

		req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		req.Header.Set("Authorization", "Bearer admin-token")
		rec := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		var got struct {
			UID          string `json:"uid"`
			Email        string `json:"email"`
			Role         string `json:"role"`
			IsAdmin      bool   `json:"is_admin"`
			AuthDisabled bool   `json:"auth_disabled"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode /api/me: %v", err)
		}
		if got.UID != "uid-admin" || got.Email != "admin@example.com" || got.Role != "admin" || !got.IsAdmin || got.AuthDisabled {
			t.Errorf("GET /api/me = %+v, want {uid-admin admin@example.com admin true false}", got)
		}
	})

	t.Run("member user returns member role and is_admin false", func(t *testing.T) {
		store := NewMemoryStore()
		store.SetUserRole("member@example.com", "member")
		verifier := &mockTokenVerifier{
			fn: func(_ context.Context, _ string) (*auth.Token, error) {
				return &auth.Token{
					UID: "uid-member",
					Claims: map[string]any{
						"email":          "member@example.com",
						"email_verified": true,
					},
				}, nil
			},
		}
		authenticator := newTestAuthenticator(verifier, store)
		srv := NewServer(store, &NoopAudioStore{}, nil, nil, authenticator, nil, web.DefaultWebConfig)

		req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		req.Header.Set("Authorization", "Bearer member-token")
		rec := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		var got struct {
			UID          string `json:"uid"`
			Email        string `json:"email"`
			Role         string `json:"role"`
			IsAdmin      bool   `json:"is_admin"`
			AuthDisabled bool   `json:"auth_disabled"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode /api/me: %v", err)
		}
		if got.UID != "uid-member" || got.Email != "member@example.com" || got.Role != "member" || got.IsAdmin || got.AuthDisabled {
			t.Errorf("GET /api/me = %+v, want {uid-member member@example.com member false false}", got)
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		store := NewMemoryStore()
		verifier := &mockTokenVerifier{
			fn: func(_ context.Context, _ string) (*auth.Token, error) {
				return nil, errors.New("bad token")
			},
		}
		authenticator := newTestAuthenticator(verifier, store)
		srv := NewServer(store, &NoopAudioStore{}, nil, nil, authenticator, nil, web.DefaultWebConfig)

		req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		rec := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
		}
	})

	t.Run("auth_disabled true returns dev admin identity", func(t *testing.T) {
		store := NewMemoryStore()
		authenticator, err := NewAuthenticator(t.Context(), "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator: %v", err)
		}
		srv := NewServer(store, &NoopAudioStore{}, nil, nil, authenticator, nil, web.WebConfig{AuthDisabled: true})

		req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		rec := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		var got struct {
			UID          string `json:"uid"`
			Email        string `json:"email"`
			Role         string `json:"role"`
			IsAdmin      bool   `json:"is_admin"`
			AuthDisabled bool   `json:"auth_disabled"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode /api/me: %v", err)
		}
		if got.UID != "dev-user-uid" || got.Email != "dev-user@localhost" || got.Role != "admin" || !got.IsAdmin || !got.AuthDisabled {
			t.Errorf("GET /api/me = %+v, want {dev-user-uid dev-user@localhost admin true true}", got)
		}
	})

	t.Run("nil auth fails closed with 500", func(t *testing.T) {
		srv := NewServer(NewMemoryStore(), &NoopAudioStore{}, nil, nil, nil, nil, web.DefaultWebConfig)
		req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		rec := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestHandleResummarizeSession(t *testing.T) {
	ctx := t.Context()

	t.Run("owner resummarizes labeled speaker transcript without touching audio", func(t *testing.T) {
		store := NewMemoryStore()
		sess := &Session{
			ID:         "sess-labeled",
			OwnerUID:   "owner-1",
			OwnerEmail: "owner@example.com",
			Title:      "Old Generic Title",
			Summary:    "Speaker 1 and Speaker 2 talked.",
			Status:     StatusCompleted,
			SpeakerLabels: map[string]string{
				"0": "Alex",
				"1": "Jordan",
			},
			StartedAt: time.Now().UTC(),
		}
		if err := store.SaveSession(ctx, sess); err != nil {
			t.Fatalf("SaveSession: %v", err)
		}
		if err := store.SaveSegments(ctx, sess.ID, []Segment{
			{Speaker: "Speaker 1", SpeakerID: 0, Text: "Let's finalize the Q4 roadmap.", Start: 0, End: 2.5},
			{Speaker: "Speaker 2", SpeakerID: 1, Text: "Agreed, I will own the mobile launch.", Start: 2.5, End: 5.0},
		}); err != nil {
			t.Fatalf("SaveSegments: %v", err)
		}

		mockSum := &mockSummarizerClient{
			title:   "Q4 Roadmap & Mobile Launch",
			summary: "Alex and Jordan finalized the Q4 roadmap, with Jordan owning the mobile launch.",
		}
		audioStore := &failOnTouchAudioStore{NoopAudioStore: &NoopAudioStore{}, t: t}
		srv := NewServer(store, audioStore, mockSum, nil, nil, nil, web.DefaultWebConfig)

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-labeled/resummarize", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "owner-1", "owner@example.com", "member"))
		rec := httptest.NewRecorder()
		srv.protectedRoutes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}

		wantTranscript := "Alex: Let's finalize the Q4 roadmap.\nJordan: Agreed, I will own the mobile launch."
		if mockSum.calls != 1 {
			t.Fatalf("SummarizeTranscript calls = %d, want 1", mockSum.calls)
		}
		if mockSum.lastText != wantTranscript {
			t.Errorf("transcript passed to SummarizeTranscript =\n%q\nwant:\n%q", mockSum.lastText, wantTranscript)
		}
		if mockSum.lastModel != "" {
			t.Errorf("summaryModelOverride = %q, want empty", mockSum.lastModel)
		}

		var detail SessionDetail
		if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if detail.Title != mockSum.title || detail.Summary != mockSum.summary {
			t.Errorf("response title/summary = (%q, %q), want (%q, %q)", detail.Title, detail.Summary, mockSum.title, mockSum.summary)
		}
		if len(detail.Segments) != 2 || detail.Segments[0].Speaker != "Alex" || detail.Segments[1].Speaker != "Jordan" {
			t.Errorf("response segments not labeled: %+v", detail.Segments)
		}

		// Verify persisted in store
		persisted, err := store.GetSession(ctx, sess.ID)
		if err != nil {
			t.Fatalf("GetSession: %v", err)
		}
		if persisted.Title != mockSum.title || persisted.Summary != mockSum.summary {
			t.Errorf("persisted title/summary = (%q, %q), want (%q, %q)", persisted.Title, persisted.Summary, mockSum.title, mockSum.summary)
		}
	})

	t.Run("smart-mode session without segments falls back to SmartTranscript", func(t *testing.T) {
		store := NewMemoryStore()
		sess := &Session{
			ID:                "sess-smart",
			OwnerUID:          "owner-1",
			OwnerEmail:        "owner@example.com",
			Status:            StatusCompleted,
			TranscriptionMode: "smart",
			SmartTranscript:   "We decided to ship the updated transcription pipeline on Friday.",
			StartedAt:         time.Now().UTC(),
		}
		_ = store.SaveSession(ctx, sess)

		mockSum := &mockSummarizerClient{
			title:   "Friday Pipeline Release",
			summary: "The team decided to ship the updated transcription pipeline on Friday.",
		}
		srv := NewServer(store, &NoopAudioStore{}, mockSum, nil, nil, nil, web.DefaultWebConfig)

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-smart/resummarize", strings.NewReader(""))
		req = req.WithContext(ContextWithCaller(req.Context(), "owner-1", "owner@example.com", "member"))
		rec := httptest.NewRecorder()
		srv.protectedRoutes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if mockSum.lastText != sess.SmartTranscript {
			t.Errorf("transcript = %q, want %q", mockSum.lastText, sess.SmartTranscript)
		}
	})

	t.Run("summary_model override via JSON body and query param", func(t *testing.T) {
		store := NewMemoryStore()
		sess := &Session{
			ID:              "sess-model",
			OwnerUID:        "owner-1",
			OwnerEmail:      "owner@example.com",
			Status:          StatusCompleted,
			SmartTranscript: "Quick sync on model benchmarks.",
			StartedAt:       time.Now().UTC(),
		}
		_ = store.SaveSession(ctx, sess)

		mockSum := &mockSummarizerClient{title: "Model Benchmarks", summary: "Reviewed model benchmarks."}
		srv := NewServer(store, &NoopAudioStore{}, mockSum, nil, nil, nil, web.DefaultWebConfig)

		// 1. JSON body override
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-model/resummarize", strings.NewReader(`{"summary_model":"gemini-4-hydrogen"}`))
		req = req.WithContext(ContextWithCaller(req.Context(), "owner-1", "owner@example.com", "member"))
		rec := httptest.NewRecorder()
		srv.protectedRoutes().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("body override status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
		}
		if mockSum.lastModel != "gemini-4-hydrogen" {
			t.Errorf("body override model = %q, want %q", mockSum.lastModel, "gemini-4-hydrogen")
		}

		// 2. Query param override
		req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess-model/resummarize?summary_model=gemini-3.8-flash", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "owner-1", "owner@example.com", "member"))
		rec = httptest.NewRecorder()
		srv.protectedRoutes().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("query override status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
		}
		if mockSum.lastModel != "gemini-3.8-flash" {
			t.Errorf("query override model = %q, want %q", mockSum.lastModel, "gemini-3.8-flash")
		}

		// 3. Unlisted model resolves to empty string (client default fallback)
		req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess-model/resummarize", strings.NewReader(`{"summary_model":"not-an-allowed-model"}`))
		req = req.WithContext(ContextWithCaller(req.Context(), "owner-1", "owner@example.com", "member"))
		rec = httptest.NewRecorder()
		srv.protectedRoutes().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("unlisted model status = %d, want 200", rec.Code)
		}
		if mockSum.lastModel != "" {
			t.Errorf("unlisted model resolved to %q, want empty", mockSum.lastModel)
		}

		// 4. Malformed JSON returns 400
		req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess-model/resummarize", strings.NewReader(`{invalid`))
		req = req.WithContext(ContextWithCaller(req.Context(), "owner-1", "owner@example.com", "member"))
		rec = httptest.NewRecorder()
		srv.protectedRoutes().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("malformed JSON status = %d, want 400", rec.Code)
		}
	})

	t.Run("shared read-only viewer gets 403 and unrelated user gets 404", func(t *testing.T) {
		store := NewMemoryStore()
		sess := &Session{
			ID:              "sess-shared",
			OwnerUID:        "owner-1",
			OwnerEmail:      "owner@example.com",
			SharedWith:      []string{"viewer@example.com"},
			Status:          StatusCompleted,
			SmartTranscript: "Private notes shared read-only.",
			StartedAt:       time.Now().UTC(),
		}
		_ = store.SaveSession(ctx, sess)

		mockSum := &mockSummarizerClient{title: "T", summary: "S"}
		srv := NewServer(store, &NoopAudioStore{}, mockSum, nil, nil, nil, web.DefaultWebConfig)

		// Shared viewer -> 403 Forbidden
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-shared/resummarize", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "viewer-uid", "viewer@example.com", "member"))
		rec := httptest.NewRecorder()
		srv.protectedRoutes().ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("shared viewer status = %d, want %d (body: %s)", rec.Code, http.StatusForbidden, rec.Body.String())
		}

		// Unrelated user -> 404 Not Found
		req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess-shared/resummarize", nil)
		req = req.WithContext(ContextWithCaller(req.Context(), "stranger-uid", "stranger@example.com", "member"))
		rec = httptest.NewRecorder()
		srv.protectedRoutes().ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("unrelated user status = %d, want %d (body: %s)", rec.Code, http.StatusNotFound, rec.Body.String())
		}

		if mockSum.calls != 0 {
			t.Errorf("SummarizeTranscript called %d times on unauthorized requests, want 0", mockSum.calls)
		}
	})

	t.Run("status and transcript validation errors", func(t *testing.T) {
		store := NewMemoryStore()
		_ = store.SaveSession(ctx, &Session{ID: "sess-rec", OwnerUID: "owner-1", Status: StatusRecording, StartedAt: time.Now().UTC()})
		_ = store.SaveSession(ctx, &Session{ID: "sess-proc", OwnerUID: "owner-1", Status: StatusProcessing, StartedAt: time.Now().UTC()})
		_ = store.SaveSession(ctx, &Session{ID: "sess-fail", OwnerUID: "owner-1", Status: StatusFailed, StartedAt: time.Now().UTC()})
		_ = store.SaveSession(ctx, &Session{ID: "sess-empty", OwnerUID: "owner-1", Status: StatusCompleted, StartedAt: time.Now().UTC()})

		mockSum := &mockSummarizerClient{title: "T", summary: "S"}
		srv := NewServer(store, &NoopAudioStore{}, mockSum, nil, nil, nil, web.DefaultWebConfig)

		cases := []struct {
			id       string
			wantCode int
			wantBody string
		}{
			{"sess-rec", http.StatusConflict, "recording or processing"},
			{"sess-proc", http.StatusConflict, "recording or processing"},
			{"sess-fail", http.StatusBadRequest, "failed"},
			{"sess-empty", http.StatusBadRequest, "session has no transcript to summarize"},
		}
		for _, tc := range cases {
			req := httptest.NewRequest(http.MethodPost, "/api/sessions/"+tc.id+"/resummarize", nil)
			req = req.WithContext(ContextWithCaller(req.Context(), "owner-1", "owner@example.com", "member"))
			rec := httptest.NewRecorder()
			srv.protectedRoutes().ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Errorf("%s status = %d, want %d (body: %s)", tc.id, rec.Code, tc.wantCode, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("%s body = %q, want substring %q", tc.id, rec.Body.String(), tc.wantBody)
			}
		}
	})

	t.Run("nil or unsupported summarizer returns 503", func(t *testing.T) {
		store := NewMemoryStore()
		_ = store.SaveSession(ctx, &Session{
			ID:              "sess-ok",
			OwnerUID:        "owner-1",
			Status:          StatusCompleted,
			SmartTranscript: "Some transcript text.",
			StartedAt:       time.Now().UTC(),
		})

		for _, tc := range []struct {
			name   string
			gemini Diarizer
		}{
			{"nil gemini", nil},
			{"typed nil GeminiClient", (*GeminiClient)(nil)},
			{"diarizer without TranscriptSummarizer", &mockDiarizerOnly{}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				srv := NewServer(store, &NoopAudioStore{}, tc.gemini, nil, nil, nil, web.DefaultWebConfig)
				req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-ok/resummarize", nil)
				req = req.WithContext(ContextWithCaller(req.Context(), "owner-1", "owner@example.com", "member"))
				rec := httptest.NewRecorder()
				srv.protectedRoutes().ServeHTTP(rec, req)
				if rec.Code != http.StatusServiceUnavailable {
					t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
				}
			})
		}
	})
}

func TestGeminiClient_SummarizeTranscript(t *testing.T) {
	t.Run("generates title and summary concurrently with model override", func(t *testing.T) {
		var mu sync.Mutex
		var seenURLs []string
		var seenThinking []string

		client := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-helium", "gemini-helium")
		client.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				bodyBytes, _ := io.ReadAll(req.Body)
				var payload struct {
					Contents []struct {
						Parts []struct {
							Text string `json:"text"`
						} `json:"parts"`
					} `json:"contents"`
					GenerationConfig struct {
						ThinkingConfig struct {
							ThinkingLevel string `json:"thinkingLevel"`
						} `json:"thinkingConfig"`
					} `json:"generationConfig"`
				}
				_ = json.Unmarshal(bodyBytes, &payload)

				mu.Lock()
				seenURLs = append(seenURLs, req.URL.Path)
				seenThinking = append(seenThinking, payload.GenerationConfig.ThinkingConfig.ThinkingLevel)
				mu.Unlock()

				prompt := ""
				if len(payload.Contents) > 0 && len(payload.Contents[0].Parts) > 0 {
					prompt = payload.Contents[0].Parts[0].Text
				}
				if strings.Contains(prompt, "3 to 6 word title") {
					return newJSONHTTPResponse(http.StatusOK, `{"candidates":[{"content":{"parts":[{"text":"\"Sprint Review Notes\""}]}}]}`), nil
				}
				return newJSONHTTPResponse(http.StatusOK, `{"candidates":[{"content":{"parts":[{"text":"Alex and Jordan aligned on sprint deliverables."}]}}]}`), nil
			}),
		}

		title, summary, err := client.SummarizeTranscript(t.Context(), "Alex: Let's review the sprint.\nJordan: Sounds good.", "gemini-4-hydrogen")
		if err != nil {
			t.Fatalf("SummarizeTranscript error = %v", err)
		}
		if title != "Sprint Review Notes" {
			t.Errorf("title = %q, want %q", title, "Sprint Review Notes")
		}
		if summary != "Alex and Jordan aligned on sprint deliverables." {
			t.Errorf("summary = %q, want expected summary", summary)
		}

		joinedURLs := strings.Join(seenURLs, " ")
		if !strings.Contains(joinedURLs, "models/gemini-helium:generateContent") {
			t.Errorf("expected title model gemini-helium in URLs %v", seenURLs)
		}
		if !strings.Contains(joinedURLs, "models/gemini-4-hydrogen:generateContent") {
			t.Errorf("expected summary override gemini-4-hydrogen in URLs %v", seenURLs)
		}
		joinedThinking := strings.Join(seenThinking, ",")
		if !strings.Contains(joinedThinking, "MINIMAL") || !strings.Contains(joinedThinking, "LOW") {
			t.Errorf("expected MINIMAL and LOW thinking levels, got %v", seenThinking)
		}
	})

	t.Run("title failure falls back to deriveTitleFromTranscript while summary succeeds", func(t *testing.T) {
		client := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-helium", "gemini-helium")
		client.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				bodyBytes, _ := io.ReadAll(req.Body)
				if strings.Contains(string(bodyBytes), "3 to 6 word title") {
					return newJSONHTTPResponse(http.StatusInternalServerError, `{"error":"title failed"}`), nil
				}
				return newJSONHTTPResponse(http.StatusOK, `{"candidates":[{"content":{"parts":[{"text":"Concise summary."}]}}]}`), nil
			}),
		}

		title, summary, err := client.SummarizeTranscript(t.Context(), "Alex: Budget review for next quarter starts now", "")
		if err != nil {
			t.Fatalf("SummarizeTranscript error = %v", err)
		}
		if summary != "Concise summary." {
			t.Errorf("summary = %q, want %q", summary, "Concise summary.")
		}
		if !strings.HasPrefix(title, "Alex: Budget review for next quarter") {
			t.Errorf("fallback title = %q, want prefix from transcript", title)
		}
	})

	t.Run("summary failure returns error", func(t *testing.T) {
		client := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-helium", "gemini-helium")
		client.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				bodyBytes, _ := io.ReadAll(req.Body)
				if strings.Contains(string(bodyBytes), "3 to 6 word title") {
					return newJSONHTTPResponse(http.StatusOK, `{"candidates":[{"content":{"parts":[{"text":"Some Title"}]}}]}`), nil
				}
				return newJSONHTTPResponse(http.StatusServiceUnavailable, `{"error":"overloaded"}`), nil
			}),
		}

		_, _, err := client.SummarizeTranscript(t.Context(), "Alex: Hello", "")
		if err == nil {
			t.Fatal("SummarizeTranscript succeeded on summary failure, want error")
		}
	})
}

// mockLocalTokenVerifier implements both idTokenVerifier and localIDTokenVerifier.
type mockLocalTokenVerifier struct {
	localFn   func(ctx context.Context, idToken string) (*auth.Token, error)
	revokedFn func(ctx context.Context, idToken string) (*auth.Token, error)

	localCalls   atomic.Int64
	revokedCalls atomic.Int64
}

func (m *mockLocalTokenVerifier) VerifyIDToken(ctx context.Context, idToken string) (*auth.Token, error) {
	m.localCalls.Add(1)
	return m.localFn(ctx, idToken)
}

func (m *mockLocalTokenVerifier) VerifyIDTokenAndCheckRevoked(ctx context.Context, idToken string) (*auth.Token, error) {
	m.revokedCalls.Add(1)
	return m.revokedFn(ctx, idToken)
}

func TestParseRevocationCacheTTL(t *testing.T) {
	cases := []struct {
		raw  string
		want time.Duration
	}{
		{"", 60 * time.Second},
		{"30s", 30 * time.Second},
		{"0s", 0},
		{"-5s", 0},
		{"10m", 5 * time.Minute},
		{"not-a-duration", 60 * time.Second},
	}
	for _, tc := range cases {
		if got := parseRevocationCacheTTL(tc.raw); got != tc.want {
			t.Errorf("parseRevocationCacheTTL(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestAuthenticator_RevocationCache(t *testing.T) {
	t.Run("caches revocation check within TTL and refreshes on expiry", func(t *testing.T) {
		currentTime := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
		var timeMu sync.Mutex
		nowFn := func() time.Time {
			timeMu.Lock()
			defer timeMu.Unlock()
			return currentTime
		}
		advance := func(d time.Duration) {
			timeMu.Lock()
			currentTime = currentTime.Add(d)
			timeMu.Unlock()
		}

		makeToken := func(uid string, iat int64) *auth.Token {
			return &auth.Token{
				UID:      uid,
				IssuedAt: iat,
				Claims: map[string]any{
					"email":          uid + "@example.com",
					"email_verified": true,
				},
			}
		}

		var localReject atomic.Bool
		verifier := &mockLocalTokenVerifier{
			localFn: func(_ context.Context, idToken string) (*auth.Token, error) {
				if localReject.Load() {
					return nil, errors.New("token expired")
				}
				switch idToken {
				case "tok-u1-iat100":
					return makeToken("uid-1", 100), nil
				case "tok-u1-iat200":
					return makeToken("uid-1", 200), nil
				case "tok-u2-iat100":
					return makeToken("uid-2", 100), nil
				default:
					return nil, errors.New("unknown token")
				}
			},
			revokedFn: func(_ context.Context, idToken string) (*auth.Token, error) {
				switch idToken {
				case "tok-u1-iat100":
					return makeToken("uid-1", 100), nil
				case "tok-u1-iat200":
					return makeToken("uid-1", 200), nil
				case "tok-u2-iat100":
					return makeToken("uid-2", 100), nil
				default:
					return nil, errors.New("unknown token")
				}
			},
		}

		a := &Authenticator{
			authClient:         verifier,
			store:              NewMemoryStore(),
			cache:              make(map[string]authCacheEntry),
			revocationCache:    make(map[string]time.Time),
			revocationCacheTTL: 60 * time.Second,
			nowFunc:            nowFn,
		}

		// 3 calls with same (uid-1, iat=100) within TTL -> 3 local checks, 1 revocation RPC
		for i := range 3 {
			email, uid, err := a.VerifyToken(t.Context(), "tok-u1-iat100")
			if err != nil {
				t.Fatalf("call %d VerifyToken error = %v", i, err)
			}
			if email != "uid-1@example.com" || uid != "uid-1" {
				t.Fatalf("call %d got (%q, %q)", i, email, uid)
			}
			advance(10 * time.Second)
		}
		if got := verifier.localCalls.Load(); got != 3 {
			t.Errorf("VerifyIDToken calls = %d, want 3", got)
		}
		if got := verifier.revokedCalls.Load(); got != 1 {
			t.Errorf("VerifyIDTokenAndCheckRevoked calls = %d, want 1", got)
		}

		// Invalid/expired JWT must be rejected immediately by local VerifyIDToken even while cached!
		localReject.Store(true)
		if _, _, err := a.VerifyToken(t.Context(), "tok-u1-iat100"); !errors.Is(err, errInvalidToken) {
			t.Fatalf("expired token error = %v, want %v", err, errInvalidToken)
		}
		if got := verifier.revokedCalls.Load(); got != 1 {
			t.Errorf("revocation RPC should not run when local check fails; got %d, want 1", got)
		}
		localReject.Store(false)

		// Different iat misses cache cleanly
		if _, _, err := a.VerifyToken(t.Context(), "tok-u1-iat200"); err != nil {
			t.Fatalf("different iat error = %v", err)
		}
		if got := verifier.revokedCalls.Load(); got != 2 {
			t.Errorf("after new iat, VerifyIDTokenAndCheckRevoked calls = %d, want 2", got)
		}

		// Different uid with same iat misses cache cleanly
		if _, _, err := a.VerifyToken(t.Context(), "tok-u2-iat100"); err != nil {
			t.Fatalf("different uid error = %v", err)
		}
		if got := verifier.revokedCalls.Load(); got != 3 {
			t.Errorf("after new uid, VerifyIDTokenAndCheckRevoked calls = %d, want 3", got)
		}

		// Advance past TTL for (uid-1, iat=100) (already advanced 30s, advance 35s more -> 65s > 60s)
		advance(35 * time.Second)
		if _, _, err := a.VerifyToken(t.Context(), "tok-u1-iat100"); err != nil {
			t.Fatalf("post-TTL refresh error = %v", err)
		}
		if got := verifier.revokedCalls.Load(); got != 4 {
			t.Errorf("after TTL expiry, VerifyIDTokenAndCheckRevoked calls = %d, want 4", got)
		}
	})

	t.Run("real Firebase Auth SDK revocation error after TTL expiry returns errTokenRevoked and does not cache", func(t *testing.T) {
		const projectID = "test-omi-revcache"
		nowUnix := time.Now().Unix()

		var (
			mu         sync.Mutex
			validSince = nowUnix - 3600
			rpcCalls   atomic.Int64
		)

		emulator := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rpcCalls.Add(1)
			mu.Lock()
			vs := validSince
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"users": []map[string]any{
					{
						"localId":    "uid-cache-test",
						"email":      "cached@example.com",
						"disabled":   false,
						"validSince": strconv.FormatInt(vs, 10),
					},
				},
			})
		}))
		defer emulator.Close()

		t.Setenv("FIREBASE_AUTH_EMULATOR_HOST", strings.TrimPrefix(emulator.URL, "http://"))
		t.Setenv("AUTH_REVOCATION_CACHE_TTL", "30s")

		authenticator, err := NewAuthenticator(t.Context(), projectID, NewMemoryStore(), false)
		if err != nil {
			t.Fatalf("NewAuthenticator: %v", err)
		}
		if authenticator.revocationCacheTTL != 30*time.Second {
			t.Fatalf("revocationCacheTTL = %v, want 30s", authenticator.revocationCacheTTL)
		}

		// In emulator mode, Firebase SDK's VerifyIDToken itself calls the emulator; wrap the
		// real auth client so local VerifyIDToken behaves like production (local JWT check only)
		// while VerifyIDTokenAndCheckRevoked uses the real SDK + emulator to emit genuine
		// auth.IsIDTokenRevoked errors.
		realClient := authenticator.authClient
		wrapped := &mockLocalTokenVerifier{
			localFn: func(_ context.Context, _ string) (*auth.Token, error) {
				return &auth.Token{
					UID:      "uid-cache-test",
					IssuedAt: nowUnix - 60,
					Claims: map[string]any{
						"email":          "cached@example.com",
						"email_verified": true,
					},
				}, nil
			},
			revokedFn: realClient.VerifyIDTokenAndCheckRevoked,
		}
		authenticator.authClient = wrapped

		fakeNow := time.Now()
		var clockMu sync.Mutex
		authenticator.nowFunc = func() time.Time {
			clockMu.Lock()
			defer clockMu.Unlock()
			return fakeNow
		}

		jwt := buildUnsignedEmulatorJWT(t, map[string]any{
			"iss":            "https://securetoken.google.com/" + projectID,
			"aud":            projectID,
			"sub":            "uid-cache-test",
			"user_id":        "uid-cache-test",
			"iat":            nowUnix - 60,
			"exp":            nowUnix + 3600,
			"auth_time":      nowUnix - 60,
			"email":          "cached@example.com",
			"email_verified": true,
		})

		// First call: hits emulator once and caches
		if _, _, err := authenticator.VerifyToken(t.Context(), jwt); err != nil {
			t.Fatalf("1st VerifyToken error = %v", err)
		}
		if got := rpcCalls.Load(); got != 1 {
			t.Fatalf("emulator RPC calls after 1st verify = %d, want 1", got)
		}

		// Second call within 30s TTL: zero emulator RPCs, local check still runs
		if _, _, err := authenticator.VerifyToken(t.Context(), jwt); err != nil {
			t.Fatalf("2nd VerifyToken error = %v", err)
		}
		if got := wrapped.localCalls.Load(); got != 2 {
			t.Fatalf("VerifyIDToken calls after 2nd verify = %d, want 2", got)
		}
		if got := rpcCalls.Load(); got != 1 {
			t.Fatalf("emulator RPC calls after 2nd verify = %d, want 1", got)
		}

		// Revoke user on emulator and advance past 30s TTL
		mu.Lock()
		validSince = nowUnix + 3600
		mu.Unlock()
		clockMu.Lock()
		fakeNow = fakeNow.Add(31 * time.Second)
		clockMu.Unlock()

		// Third call: TTL expired -> hits emulator -> returns errTokenRevoked
		if _, _, err := authenticator.VerifyToken(t.Context(), jwt); !errors.Is(err, errTokenRevoked) {
			t.Fatalf("3rd VerifyToken after revocation error = %v, want %v", err, errTokenRevoked)
		}
		if got := rpcCalls.Load(); got != 2 {
			t.Fatalf("emulator RPC calls after revocation = %d, want 2", got)
		}

		// Fourth call immediately after: must NOT be cached, hits emulator again and stays revoked
		if _, _, err := authenticator.VerifyToken(t.Context(), jwt); !errors.Is(err, errTokenRevoked) {
			t.Fatalf("4th VerifyToken error = %v, want %v", err, errTokenRevoked)
		}
		if got := rpcCalls.Load(); got != 3 {
			t.Fatalf("emulator RPC calls after 4th verify = %d, want 3", got)
		}
	})

	t.Run("TTL zero disables revocation cache", func(t *testing.T) {
		verifier := &mockLocalTokenVerifier{
			localFn: func(_ context.Context, _ string) (*auth.Token, error) {
				t.Error("VerifyIDToken fast path should not run when TTL is 0")
				return nil, nil
			},
			revokedFn: func(_ context.Context, _ string) (*auth.Token, error) {
				return &auth.Token{
					UID:      "uid-0",
					IssuedAt: 100,
					Claims:   map[string]any{"email": "a@example.com", "email_verified": true},
				}, nil
			},
		}
		a := &Authenticator{
			authClient:         verifier,
			store:              NewMemoryStore(),
			revocationCacheTTL: 0,
		}
		for range 3 {
			if _, _, err := a.VerifyToken(t.Context(), "tok"); err != nil {
				t.Fatalf("VerifyToken error = %v", err)
			}
		}
		if got := verifier.revokedCalls.Load(); got != 3 {
			t.Errorf("VerifyIDTokenAndCheckRevoked calls = %d, want 3", got)
		}
	})

	t.Run("concurrent calls are race-free and cache stays bounded", func(t *testing.T) {
		verifier := &mockLocalTokenVerifier{
			localFn: func(_ context.Context, idToken string) (*auth.Token, error) {
				return &auth.Token{
					UID:      idToken,
					IssuedAt: 1000,
					Claims: map[string]any{
						"email":          idToken + "@example.com",
						"email_verified": true,
					},
				}, nil
			},
			revokedFn: func(_ context.Context, idToken string) (*auth.Token, error) {
				return &auth.Token{
					UID:      idToken,
					IssuedAt: 1000,
					Claims: map[string]any{
						"email":          idToken + "@example.com",
						"email_verified": true,
					},
				}, nil
			},
		}

		a := &Authenticator{
			authClient:         verifier,
			store:              NewMemoryStore(),
			revocationCache:    make(map[string]time.Time),
			revocationCacheTTL: 60 * time.Second,
		}

		var wg sync.WaitGroup
		for g := range 16 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				tok := fmt.Sprintf("uid-%d", id%4)
				for range 25 {
					email, uid, err := a.VerifyToken(t.Context(), tok)
					if err != nil {
						t.Errorf("concurrent VerifyToken(%s) error = %v", tok, err)
						return
					}
					if uid != tok || email != tok+"@example.com" {
						t.Errorf("unexpected identity (%q, %q) for %s", email, uid, tok)
						return
					}
				}
			}(g)
		}
		wg.Wait()

		// Test bounded cache overflow eviction
		now := time.Now()
		for i := range maxRevocationCacheEntries + 10 {
			a.putRevocationCache(fmt.Sprintf("overflow-%d:1", i), now.Add(time.Minute))
		}
		a.revocationMu.RLock()
		size := len(a.revocationCache)
		a.revocationMu.RUnlock()
		if size > maxRevocationCacheEntries {
			t.Errorf("revocationCache size = %d, exceeds cap %d", size, maxRevocationCacheEntries)
		}
	})
}
