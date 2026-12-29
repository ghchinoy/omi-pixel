package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"omi-pixel-service/web"
	"golang.org/x/oauth2"
)

type perfRoundTripFunc func(*http.Request) (*http.Response, error)

func (f perfRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestDiarizeAudio_SmartModeCancelsGoroutineOnPrimaryFailure(t *testing.T) {
	var (
		smartStartedOnce sync.Once
		smartStarted     = make(chan struct{})
		smartCanceled    = make(chan struct{})
	)

	auth := &VertexAuth{
		tokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}),
	}
	client := NewGeminiClient(auth, "test-proj", "us", "gemini-transcribe-1", "", "")
	client.httpClient = &http.Client{
		Transport: perfRoundTripFunc(func(r *http.Request) (*http.Response, error) {
			body, _ := io.ReadAll(r.Body)
			bodyStr := string(body)

			// Distinguish the primary diarization request ("verbatim" / "diarization_mode")
			// from the parallel Smart pass ("type":"smart").
			if strings.Contains(bodyStr, `"verbatim"`) {
				// Wait briefly until the parallel Smart request is in-flight so we
				// deterministically prove DiarizeAudio cancels it on early return.
				select {
				case <-smartStarted:
				case <-time.After(500 * time.Millisecond):
				}
				return &http.Response{
					StatusCode: http.StatusInternalServerError,
					Header:     make(http.Header),
					Body:       io.NopCloser(bytes.NewBufferString(`{"error":{"message":"simulated primary failure"}}`)),
				}, nil
			}

			smartStartedOnce.Do(func() { close(smartStarted) })
			select {
			case <-r.Context().Done():
				close(smartCanceled)
				return nil, r.Context().Err()
			case <-time.After(5 * time.Second):
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       io.NopCloser(bytes.NewBufferString(`{"outputs":[{"type":"text","text":"late smart response"}]}`)),
				}, nil
			}
		}),
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	_, err := client.DiarizeAudio(ctx, []byte("RIFF-fake-wav"), "", "en", false, "", "smart")
	if err == nil {
		t.Fatal("DiarizeAudio succeeded, want primary error")
	}

	// DiarizeAudio waits for the canceled Smart goroutine before returning, so smartCanceled
	// must already be closed (zero leaked goroutines or outbound requests).
	select {
	case <-smartCanceled:
	default:
		t.Fatal("parallel Smart goroutine was not canceled and drained before DiarizeAudio returned")
	}
}

func TestHandleUpdateSpeakers_SkipSegmentsQueryParam(t *testing.T) {
	ctx := t.Context()
	store := newDelayedStore(0, 5*time.Millisecond, 50*time.Millisecond)
	if err := store.MemoryStore.SaveSession(ctx, &Session{
		ID:       "sess_spk_skip_segs",
		OwnerUID: "dev-user-uid",
		Status:   StatusCompleted,
		Title:    "Speaker Edit Perf",
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}
	if err := store.MemoryStore.SaveSegments(ctx, "sess_spk_skip_segs", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Hello", Start: 0, End: 1},
		{Speaker: "Speaker 2", SpeakerID: 1, Text: "World", Start: 1, End: 2},
	}); err != nil {
		t.Fatalf("SaveSegments: %v", err)
	}

	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates: %v", err)
	}
	server := NewServer(store, &NoopAudioStore{}, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	body := `{"speaker_labels":{"0":"Alice"},"user_speaker_id":0}`
	req := httptest.NewRequest(http.MethodPatch, "/api/sessions/sess_spk_skip_segs/speakers?include_segments=false", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH /speakers?include_segments=false status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if got := store.saveSessionCalls.Load(); got != 1 {
		t.Errorf("SaveSession calls = %d, want 1", got)
	}
	if got := store.getSegmentsCalls.Load(); got != 0 {
		t.Errorf("GetSegments calls = %d, want 0 when include_segments=false", got)
	}

	var updated Session
	if err := json.NewDecoder(rec.Body).Decode(&updated); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if updated.SpeakerLabels["0"] != "Alice" {
		t.Errorf("SpeakerLabels[0] = %q, want Alice", updated.SpeakerLabels["0"])
	}
	if updated.UserSpeakerID == nil || *updated.UserSpeakerID != 0 {
		t.Errorf("UserSpeakerID = %v, want 0", updated.UserSpeakerID)
	}
}
