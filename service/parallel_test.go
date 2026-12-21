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
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/oauth2"
	"omi-pixel-service/web"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newTestVertexAuth() *VertexAuth {
	return &VertexAuth{
		tokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-token"}),
	}
}

func newJSONHTTPResponse(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func mockInteractionsDiarizeJSON() string {
	return `{
		"status": "completed",
		"steps": [{
			"type": "model_output",
			"content": [{
				"type": "text",
				"text": "Hello team, let us review the launch plan today.",
				"annotations": [
					{"type": "word_info", "text": "Hello", "start_offset": "0.0s", "end_offset": "0.5s", "speaker": "spk:0"},
					{"type": "word_info", "text": "team,", "start_offset": "0.5s", "end_offset": "1.0s", "speaker": "spk:0"},
					{"type": "word_info", "text": "let", "start_offset": "1.0s", "end_offset": "1.3s", "speaker": "spk:0"},
					{"type": "word_info", "text": "us", "start_offset": "1.3s", "end_offset": "1.6s", "speaker": "spk:0"},
					{"type": "word_info", "text": "review", "start_offset": "1.6s", "end_offset": "2.0s", "speaker": "spk:0"},
					{"type": "word_info", "text": "the", "start_offset": "2.0s", "end_offset": "2.2s", "speaker": "spk:0"},
					{"type": "word_info", "text": "launch", "start_offset": "2.2s", "end_offset": "2.6s", "speaker": "spk:0"},
					{"type": "word_info", "text": "plan", "start_offset": "2.6s", "end_offset": "3.0s", "speaker": "spk:0"},
					{"type": "word_info", "text": "today.", "start_offset": "3.0s", "end_offset": "3.5s", "speaker": "spk:0"}
				]
			}]
		}]
	}`
}

func mockGenerateTextJSON(text string) string {
	b, _ := json.Marshal(map[string]any{
		"candidates": []map[string]any{
			{
				"content": map[string]any{
					"parts": []map[string]any{
						{"text": text},
					},
				},
			},
		},
	})
	return string(b)
}

func recordMaxAtomic(maxVal *atomic.Int32, current int32) {
	for {
		prev := maxVal.Load()
		if current <= prev {
			return
		}
		if maxVal.CompareAndSwap(prev, current) {
			return
		}
	}
}

func TestDiarizeAudio_ParallelSynthesis(t *testing.T) {
	const (
		titleDelay   = 60 * time.Millisecond
		summaryDelay = 80 * time.Millisecond
	)

	var (
		inFlight    atomic.Int32
		maxInFlight atomic.Int32
		titleCalls  atomic.Int32
		sumCalls    atomic.Int32
	)

	gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			url := req.URL.String()
			switch {
			case strings.Contains(url, "/interactions"):
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			case strings.Contains(url, "gemini-3.5-flash-lite"):
				titleCalls.Add(1)
				cur := inFlight.Add(1)
				recordMaxAtomic(&maxInFlight, cur)
				time.Sleep(titleDelay)
				inFlight.Add(-1)
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Launch Plan Review")), nil
			case strings.Contains(url, "gemini-4-hydrogen"):
				sumCalls.Add(1)
				cur := inFlight.Add(1)
				recordMaxAtomic(&maxInFlight, cur)
				time.Sleep(summaryDelay)
				inFlight.Add(-1)
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("The team met to review the upcoming launch plan.")), nil
			default:
				return nil, fmt.Errorf("unexpected request URL: %s", url)
			}
		}),
	}

	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	start := time.Now()
	res, err := gemini.DiarizeAudio(t.Context(), wav, "", "en", true, "", "verbatim")
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("DiarizeAudio failed: %v", err)
	}

	if titleCalls.Load() != 1 || sumCalls.Load() != 1 {
		t.Fatalf("expected 1 title call and 1 summary call, got title=%d summary=%d", titleCalls.Load(), sumCalls.Load())
	}
	if res.Title != "Launch Plan Review" {
		t.Errorf("Title = %q, want %q", res.Title, "Launch Plan Review")
	}
	if res.Summary != "The team met to review the upcoming launch plan." {
		t.Errorf("Summary = %q, want generated summary", res.Summary)
	}
	if maxInFlight.Load() < 2 {
		t.Errorf("max concurrent synthesis requests = %d, want >= 2 (title and summary must overlap in flight)", maxInFlight.Load())
	}
	serialSum := titleDelay + summaryDelay
	if elapsed >= serialSum-15*time.Millisecond {
		t.Errorf("DiarizeAudio synthesis elapsed = %v, want well below serial sum %v", elapsed, serialSum)
	}
}

func TestDiarizeAudio_IndependentSynthesisFallback(t *testing.T) {
	t.Run("title_failure_keeps_summary_and_fallback_title", func(t *testing.T) {
		gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
		gemini.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				url := req.URL.String()
				switch {
				case strings.Contains(url, "/interactions"):
					return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
				case strings.Contains(url, "gemini-3.5-flash-lite"):
					return newJSONHTTPResponse(http.StatusInternalServerError, `{"error":"title boom"}`), nil
				case strings.Contains(url, "gemini-4-hydrogen"):
					time.Sleep(25 * time.Millisecond)
					return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Summary still succeeded despite title failure.")), nil
				default:
					return nil, fmt.Errorf("unexpected URL: %s", url)
				}
			}),
		}

		wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
		res, err := gemini.DiarizeAudio(t.Context(), wav, "", "en", true, "", "verbatim")
		if err != nil {
			t.Fatalf("DiarizeAudio failed: %v", err)
		}

		wantFallback := deriveTitleFromTranscript("Hello team, let us review the launch plan today.")
		if res.Title != wantFallback {
			t.Errorf("Title = %q, want fallback %q", res.Title, wantFallback)
		}
		if res.Summary != "Summary still succeeded despite title failure." {
			t.Errorf("Summary = %q, want generated summary", res.Summary)
		}
	})

	t.Run("summary_failure_keeps_title_and_empty_summary", func(t *testing.T) {
		gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
		gemini.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				url := req.URL.String()
				switch {
				case strings.Contains(url, "/interactions"):
					return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
				case strings.Contains(url, "gemini-3.5-flash-lite"):
					time.Sleep(25 * time.Millisecond)
					return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON(`"Launch Plan Review"`)), nil
				case strings.Contains(url, "gemini-4-hydrogen"):
					return newJSONHTTPResponse(http.StatusInternalServerError, `{"error":"summary boom"}`), nil
				default:
					return nil, fmt.Errorf("unexpected URL: %s", url)
				}
			}),
		}

		wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
		res, err := gemini.DiarizeAudio(t.Context(), wav, "", "en", true, "", "verbatim")
		if err != nil {
			t.Fatalf("DiarizeAudio failed: %v", err)
		}

		if res.Title != "Launch Plan Review" {
			t.Errorf("Title = %q, want %q", res.Title, "Launch Plan Review")
		}
		if res.Summary != "" {
			t.Errorf("Summary = %q, want empty string", res.Summary)
		}
	})
}

type instrumentedStore struct {
	*MemoryStore

	mu                sync.Mutex
	saveSessionCalls  int
	saveSegmentsCalls int
	savedSnapshots    []Session

	saveSessionDelay  time.Duration
	saveSegmentsDelay time.Duration

	inFlight    atomic.Int32
	maxInFlight atomic.Int32
}

func newInstrumentedStore(saveSessionDelay, saveSegmentsDelay time.Duration) *instrumentedStore {
	return &instrumentedStore{
		MemoryStore:       NewMemoryStore(),
		saveSessionDelay:  saveSessionDelay,
		saveSegmentsDelay: saveSegmentsDelay,
	}
}

func (s *instrumentedStore) SaveSession(ctx context.Context, session *Session) error {
	cur := s.inFlight.Add(1)
	recordMaxAtomic(&s.maxInFlight, cur)
	if s.saveSessionDelay > 0 {
		time.Sleep(s.saveSessionDelay)
	}
	err := s.MemoryStore.SaveSession(ctx, session)
	s.inFlight.Add(-1)

	s.mu.Lock()
	s.saveSessionCalls++
	s.savedSnapshots = append(s.savedSnapshots, *session)
	s.mu.Unlock()
	return err
}

func (s *instrumentedStore) SaveSegments(ctx context.Context, sessionID string, segs []Segment) error {
	cur := s.inFlight.Add(1)
	recordMaxAtomic(&s.maxInFlight, cur)
	if s.saveSegmentsDelay > 0 {
		time.Sleep(s.saveSegmentsDelay)
	}
	err := s.MemoryStore.SaveSegments(ctx, sessionID, segs)
	s.inFlight.Add(-1)

	s.mu.Lock()
	s.saveSegmentsCalls++
	s.mu.Unlock()
	return err
}

func (s *instrumentedStore) SaveSessionCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveSessionCalls
}

func (s *instrumentedStore) Snapshots() []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Session, len(s.savedSnapshots))
	copy(out, s.savedSnapshots)
	return out
}

type stubAudioStore struct {
	delay time.Duration
	uri   string
	err   error
}

func (a *stubAudioStore) UploadWAV(_ context.Context, sessionID string, _ []byte) (string, error) {
	if a.delay > 0 {
		time.Sleep(a.delay)
	}
	if a.err != nil {
		return "", a.err
	}
	if a.uri != "" {
		return a.uri, nil
	}
	return fmt.Sprintf("gs://test-bucket/sessions/%s/audio.wav", sessionID), nil
}

func (a *stubAudioStore) StatWAV(_ context.Context, _ string) (int64, error) {
	return 0, errors.New("not implemented")
}

func (a *stubAudioStore) DownloadWAV(_ context.Context, _ string) (io.ReadCloser, int64, error) {
	return nil, 0, errors.New("not implemented")
}

func (a *stubAudioStore) DownloadWAVRange(_ context.Context, _ string, _, _ int64) (io.ReadCloser, AudioRange, error) {
	return nil, AudioRange{}, errors.New("not implemented")
}

func (a *stubAudioStore) DeleteWAV(_ context.Context, _ string) error { return nil }
func (a *stubAudioStore) Close() error                                { return nil }

func TestHandleUploadAudio_CoalescedSaveSession(t *testing.T) {
	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	sum := sha256.Sum256(wav)
	wantHash := hex.EncodeToString(sum[:])

	tests := []struct {
		name        string
		audioStore  AudioStore
		wantHasAudio bool
		wantAudioURL string
	}{
		{
			name:        "upload_wav_success",
			audioStore:  &stubAudioStore{},
			wantHasAudio: true,
			wantAudioURL: "gs://test-bucket/sessions/sess-coalesce-ok/audio.wav",
		},
		{
			name:        "upload_wav_failure_fallback",
			audioStore:  &stubAudioStore{err: errors.New("gcs unavailable")},
			wantHasAudio: false,
			wantAudioURL: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			store := newInstrumentedStore(0, 0)
			auth, err := NewAuthenticator(ctx, "test-proj", store, true)
			if err != nil {
				t.Fatalf("NewAuthenticator failed: %v", err)
			}
			spaTmpl, err := web.ParseTemplates()
			if err != nil {
				t.Fatalf("ParseTemplates failed: %v", err)
			}

			var preDiarizeSaveCount atomic.Int32
			gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
			gemini.httpClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					url := req.URL.String()
					switch {
					case strings.Contains(url, "/interactions"):
						preDiarizeSaveCount.CompareAndSwap(0, int32(store.SaveSessionCount()))
						return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
					case strings.Contains(url, "gemini-3.5-flash-lite"):
						return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Coalesced Title")), nil
					case strings.Contains(url, "gemini-4-hydrogen"):
						return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Coalesced summary.")), nil
					default:
						return nil, fmt.Errorf("unexpected URL: %s", url)
					}
				}),
			}

			server := NewServer(store, tc.audioStore, gemini, nil, auth, spaTmpl, web.DefaultWebConfig)
			handler := server.Routes()

			sessID := "sess-coalesce-ok"
			if !tc.wantHasAudio {
				sessID = "sess-coalesce-fail"
			}
			req := httptest.NewRequest(http.MethodPost, "/api/sessions/"+sessID+"/audio?mode=smart&summary=true", bytes.NewReader(wav))
			req.Header.Set("Content-Type", "audio/wav")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("POST /audio status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
			}

			if got := preDiarizeSaveCount.Load(); got != 1 {
				t.Errorf("SaveSession calls before diarization = %d, want 1", got)
			}

			snapshots := store.Snapshots()
			if len(snapshots) == 0 {
				t.Fatalf("expected at least 1 SaveSession snapshot")
			}
			first := snapshots[0]
			if first.Status != StatusProcessing {
				t.Errorf("first SaveSession Status = %q, want %q", first.Status, StatusProcessing)
			}
			if first.AudioSHA256 != wantHash {
				t.Errorf("first SaveSession AudioSHA256 = %q, want %q", first.AudioSHA256, wantHash)
			}
			if first.AudioBytes != int64(len(wav)) {
				t.Errorf("first SaveSession AudioBytes = %d, want %d", first.AudioBytes, len(wav))
			}
			if first.TranscriptionMode != "smart" {
				t.Errorf("first SaveSession TranscriptionMode = %q, want %q", first.TranscriptionMode, "smart")
			}
			if first.HasAudio != tc.wantHasAudio {
				t.Errorf("first SaveSession HasAudio = %v, want %v", first.HasAudio, tc.wantHasAudio)
			}
			if first.AudioURL != tc.wantAudioURL {
				t.Errorf("first SaveSession AudioURL = %q, want %q", first.AudioURL, tc.wantAudioURL)
			}
		})
	}
}

func TestRunDiarizationAndPersist_ParallelPersistence(t *testing.T) {
	const (
		saveSessionDelay  = 60 * time.Millisecond
		saveSegmentsDelay = 80 * time.Millisecond
	)

	ctx := t.Context()
	store := newInstrumentedStore(saveSessionDelay, saveSegmentsDelay)
	gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			url := req.URL.String()
			switch {
			case strings.Contains(url, "/interactions"):
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			case strings.Contains(url, "gemini-3.5-flash-lite"):
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Parallel Persist Title")), nil
			case strings.Contains(url, "gemini-4-hydrogen"):
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Parallel persist summary.")), nil
			default:
				return nil, fmt.Errorf("unexpected URL: %s", url)
			}
		}),
	}

	server := NewServer(store, &NoopAudioStore{}, gemini, nil, nil, nil, web.DefaultWebConfig)
	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	session := &Session{
		ID:                "sess-parallel-persist",
		Status:            StatusProcessing,
		Language:          "en",
		TranscriptionMode: "verbatim",
		StartedAt:         time.Now().UTC(),
	}

	start := time.Now()
	detail, err := server.runDiarizationAndPersist(ctx, session, wav, "", true, "")
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("runDiarizationAndPersist failed: %v", err)
	}

	if detail.Status != StatusCompleted || detail.Title != "Parallel Persist Title" || len(detail.Segments) != 1 {
		t.Errorf("unexpected detail: %+v", detail)
	}
	if store.maxInFlight.Load() < 2 {
		t.Errorf("max concurrent persistence writes = %d, want >= 2 (SaveSession and SaveSegments must overlap)", store.maxInFlight.Load())
	}
	serialSum := saveSessionDelay + saveSegmentsDelay
	if elapsed >= serialSum-15*time.Millisecond {
		t.Errorf("runDiarizationAndPersist elapsed = %v, want well below serial persistence sum %v", elapsed, serialSum)
	}

	savedDetail, err := store.GetSessionDetail(ctx, "sess-parallel-persist")
	if err != nil {
		t.Fatalf("GetSessionDetail failed: %v", err)
	}
	if savedDetail.Status != StatusCompleted || len(savedDetail.Segments) != 1 {
		t.Errorf("persisted detail mismatch: %+v", savedDetail)
	}
}

func BenchmarkDiarizeAudioSynthesis(b *testing.B) {
	const (
		titleDelay   = 20 * time.Millisecond
		summaryDelay = 25 * time.Millisecond
	)

	gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			url := req.URL.String()
			switch {
			case strings.Contains(url, "/interactions"):
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			case strings.Contains(url, "gemini-3.5-flash-lite"):
				time.Sleep(titleDelay)
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Launch Plan Review")), nil
			case strings.Contains(url, "gemini-4-hydrogen"):
				time.Sleep(summaryDelay)
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("The team reviewed the launch plan.")), nil
			default:
				return nil, fmt.Errorf("unexpected URL: %s", url)
			}
		}),
	}

	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := gemini.DiarizeAudio(ctx, wav, "", "en", true, "", "verbatim"); err != nil {
			b.Fatalf("DiarizeAudio failed: %v", err)
		}
	}
}

func BenchmarkUploadAndPersist(b *testing.B) {
	const (
		uploadDelay       = 10 * time.Millisecond
		titleDelay        = 20 * time.Millisecond
		summaryDelay      = 25 * time.Millisecond
		saveSessionDelay  = 15 * time.Millisecond
		saveSegmentsDelay = 20 * time.Millisecond
	)

	ctx := context.Background()
	store := newInstrumentedStore(saveSessionDelay, saveSegmentsDelay)
	audioStore := &stubAudioStore{delay: uploadDelay}
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		b.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		b.Fatalf("ParseTemplates failed: %v", err)
	}

	gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			url := req.URL.String()
			switch {
			case strings.Contains(url, "/interactions"):
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			case strings.Contains(url, "gemini-3.5-flash-lite"):
				time.Sleep(titleDelay)
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Launch Plan Review")), nil
			case strings.Contains(url, "gemini-4-hydrogen"):
				time.Sleep(summaryDelay)
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("The team reviewed the launch plan.")), nil
			default:
				return nil, fmt.Errorf("unexpected URL: %s", url)
			}
		}),
	}

	server := NewServer(store, audioStore, gemini, nil, auth, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()
	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sessID := fmt.Sprintf("bench-sess-%d", i)
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/"+sessID+"/audio?summary=true", bytes.NewReader(wav))
		req.Header.Set("Content-Type", "audio/wav")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("POST /audio status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(store.SaveSessionCount())/float64(b.N), "save_sessions/op")
}

func TestDiarizeAudio_SmartInlineInteractionsStreaming(t *testing.T) {
	t.Run("streams_valid_json_for_verbatim_and_smart", func(t *testing.T) {
		wav := buildPCM16WAV(bytes.Repeat([]byte{0x12, 0x34}, 1600), 16000, 1)
		wantB64 := base64.StdEncoding.EncodeToString(wav)

		var mu sync.Mutex
		var modesSeen []string
		var dataSeen []string

		gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
		gemini.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if !strings.Contains(req.URL.String(), "/interactions") {
					_, _ = io.Copy(io.Discard, req.Body)
					return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Smart Test Title")), nil
				}
				var decoded interactionsCreateRequest
				if err := json.NewDecoder(req.Body).Decode(&decoded); err != nil {
					return nil, fmt.Errorf("failed to decode streamed interactions body: %w", err)
				}
				if len(decoded.Input) != 1 {
					return nil, fmt.Errorf("expected 1 input item, got %d", len(decoded.Input))
				}
				if decoded.Input[0].URI != "" {
					return nil, fmt.Errorf("expected empty URI on inline fallback, got %q", decoded.Input[0].URI)
				}
				modeType := ""
				if decoded.GenerationConfig != nil && decoded.GenerationConfig.TranscriptionConfig != nil && decoded.GenerationConfig.TranscriptionConfig.Mode != nil {
					modeType = decoded.GenerationConfig.TranscriptionConfig.Mode.Type
				}

				mu.Lock()
				modesSeen = append(modesSeen, modeType)
				dataSeen = append(dataSeen, decoded.Input[0].Data)
				mu.Unlock()

				if modeType == "smart" {
					return newJSONHTTPResponse(http.StatusOK, `{"status":"completed","steps":[{"type":"model_output","content":[{"type":"text","text":"Cleaned smart transcript."}]}]}`), nil
				}
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			}),
		}

		res, err := gemini.DiarizeAudio(t.Context(), wav, "", "en", false, "", "smart")
		if err != nil {
			t.Fatalf("DiarizeAudio failed: %v", err)
		}
		if len(res.Segments) != 1 {
			t.Errorf("len(res.Segments) = %d, want 1", len(res.Segments))
		}
		if res.SmartTranscript != "Cleaned smart transcript." {
			t.Errorf("SmartTranscript = %q, want %q", res.SmartTranscript, "Cleaned smart transcript.")
		}
		if len(modesSeen) != 2 {
			t.Fatalf("expected 2 interactions requests (verbatim + smart), got %d (%v)", len(modesSeen), modesSeen)
		}
		var sawVerbatim, sawSmart bool
		for _, m := range modesSeen {
			if m == "verbatim" {
				sawVerbatim = true
			}
			if m == "smart" {
				sawSmart = true
			}
		}
		if !sawVerbatim || !sawSmart {
			t.Errorf("modesSeen = %v, want both verbatim and smart", modesSeen)
		}
		for i, d := range dataSeen {
			if d != wantB64 {
				t.Errorf("request %d base64 data len = %d, want %d", i, len(d), len(wantB64))
			}
		}
	})

	t.Run("early_return_without_reading_body_unblocks_pipe", func(t *testing.T) {
		// 256 KB WAV ensures io.Pipe writer would block indefinitely if pr.Close() is missing.
		wav := buildPCM16WAV(make([]byte, 256<<10), 16000, 1)
		gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
		gemini.httpClient = &http.Client{
			Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				// Deliberately ignore req.Body and return immediately.
				return newJSONHTTPResponse(http.StatusInternalServerError, `{"error":"upstream rejected"}`), nil
			}),
		}

		_, err := gemini.DiarizeAudio(t.Context(), wav, "", "en", false, "", "verbatim")
		if err == nil {
			t.Fatalf("expected error on HTTP 500 response, got nil")
		}
	})
}

func BenchmarkDiarizeAudio_SmartInline10MB(b *testing.B) {
	wav := buildPCM16WAV(make([]byte, 10<<20), 16000, 1)
	gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			_, _ = io.Copy(io.Discard, req.Body)
			return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
		}),
	}

	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := gemini.DiarizeAudio(ctx, wav, "", "en", false, "", "smart"); err != nil {
			b.Fatalf("DiarizeAudio failed: %v", err)
		}
	}
}
