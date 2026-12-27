package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
	"omi-pixel-service/web"
)

// streamingSpyAudioStore implements both AudioStore and StreamingAudioStore so
// tests can verify that handleUploadAudio streams via UploadWAVReader instead of
// buffering into UploadWAV.
type streamingSpyAudioStore struct {
	mu               sync.Mutex
	uriPrefix        string
	uploadErr        error
	readerCalls      atomic.Int32
	bufferCalls      atomic.Int32
	stored           map[string][]byte
	lastStreamedHash string
	lastStreamedSize int64
}

var _ StreamingAudioStore = (*streamingSpyAudioStore)(nil)

func newStreamingSpyAudioStore(uriPrefix string) *streamingSpyAudioStore {
	return &streamingSpyAudioStore{
		uriPrefix: uriPrefix,
		stored:    make(map[string][]byte),
	}
}

func (s *streamingSpyAudioStore) UploadWAV(_ context.Context, sessionID string, wavBytes []byte) (string, error) {
	s.bufferCalls.Add(1)
	if s.uploadErr != nil {
		return "", s.uploadErr
	}
	s.mu.Lock()
	copied := make([]byte, len(wavBytes))
	copy(copied, wavBytes)
	s.stored[sessionID] = copied
	s.mu.Unlock()
	return fmt.Sprintf("%s/sessions/%s/audio.wav", s.uriPrefix, sessionID), nil
}

func (s *streamingSpyAudioStore) UploadWAVReader(_ context.Context, sessionID string, r io.Reader) (string, error) {
	s.readerCalls.Add(1)
	if s.uploadErr != nil {
		_, _ = io.Copy(io.Discard, r)
		return "", s.uploadErr
	}
	var buf bytes.Buffer
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(&buf, h), r)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.stored[sessionID] = buf.Bytes()
	s.lastStreamedSize = n
	s.lastStreamedHash = hex.EncodeToString(h.Sum(nil))
	s.mu.Unlock()
	return fmt.Sprintf("%s/sessions/%s/audio.wav", s.uriPrefix, sessionID), nil
}

func (s *streamingSpyAudioStore) StatWAV(_ context.Context, sessionID string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.stored[sessionID]
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrAudioNotFound, sessionID)
	}
	return int64(len(data)), nil
}

func (s *streamingSpyAudioStore) DownloadWAV(_ context.Context, sessionID string) (io.ReadCloser, int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.stored[sessionID]
	if !ok {
		return nil, 0, fmt.Errorf("%w: %s", ErrAudioNotFound, sessionID)
	}
	copied := make([]byte, len(data))
	copy(copied, data)
	return io.NopCloser(bytes.NewReader(copied)), int64(len(copied)), nil
}

func (s *streamingSpyAudioStore) DownloadWAVRange(_ context.Context, _ string, _, _ int64) (io.ReadCloser, AudioRange, error) {
	return nil, AudioRange{}, errors.New("not implemented")
}

func (s *streamingSpyAudioStore) DeleteWAV(_ context.Context, sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.stored, sessionID)
	return nil
}

func (s *streamingSpyAudioStore) Close() error { return nil }

// repeatingReader yields n bytes of a deterministic repeating pattern without
// allocating an n-byte buffer in memory.
type repeatingReader struct {
	remaining int64
	pattern   []byte
	offset    int
}

func (r *repeatingReader) Read(p []byte) (int, error) {
	if r.remaining <= 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	for i := range p {
		p[i] = r.pattern[r.offset]
		r.offset = (r.offset + 1) % len(r.pattern)
	}
	r.remaining -= int64(len(p))
	return len(p), nil
}

func assertTempDirEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("os.ReadDir(%q) failed: %v", dir, err)
	}
	if len(entries) != 0 {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("expected temp upload dir %q to be empty, found lingering files: %v", dir, names)
	}
}

func TestHandleUploadAudio_StreamingSpoolToGCS(t *testing.T) {
	wav := buildPCM16WAV(bytes.Repeat([]byte{0x11, 0x22, 0x33, 0x44}, 1600), 16000, 1)
	sum := sha256.Sum256(wav)
	wantHash := hex.EncodeToString(sum[:])

	tests := []struct {
		name      string
		multipart bool
		async     bool
	}{
		{name: "raw_sync", multipart: false, async: false},
		{name: "raw_async", multipart: false, async: true},
		{name: "multipart_sync", multipart: true, async: false},
		{name: "multipart_async", multipart: true, async: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			store := NewMemoryStore()
			audioStore := newStreamingSpyAudioStore("gs://stream-bucket")
			auth, err := NewAuthenticator(ctx, "test-proj", store, true)
			if err != nil {
				t.Fatalf("NewAuthenticator failed: %v", err)
			}
			spaTmpl, err := web.ParseTemplates()
			if err != nil {
				t.Fatalf("ParseTemplates failed: %v", err)
			}

			tmpDir := t.TempDir()
			var gotInput interactionsAudioInput
			var tempDirEntriesDuringDiarize int
			var interactionsCalls atomic.Int32

			gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
			gemini.httpClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if !strings.Contains(req.URL.String(), "/interactions") {
						_, _ = io.Copy(io.Discard, req.Body)
						return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Streamed Session")), nil
					}
					interactionsCalls.Add(1)
					if entries, rdErr := os.ReadDir(tmpDir); rdErr == nil {
						tempDirEntriesDuringDiarize = len(entries)
					}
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

			server := NewServer(store, audioStore, gemini, nil, auth, spaTmpl, web.DefaultWebConfig)
			server.uploadTempDir = tmpDir
			handler := server.Routes()

			sessID := "sess-stream-" + tc.name
			path := "/api/sessions/" + sessID + "/audio?summary=false"
			if tc.async {
				path += "&async=true"
			}

			var req *http.Request
			if tc.multipart {
				body, ct := buildMultipartWAVPayload(t, wav, map[string]string{"note": "stream-test"})
				req = httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
				req.Header.Set("Content-Type", ct)
			} else {
				req = httptest.NewRequest(http.MethodPost, path, bytes.NewReader(wav))
				req.Header.Set("Content-Type", "audio/wav")
			}

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			wantStatus := http.StatusOK
			if tc.async {
				wantStatus = http.StatusAccepted
			}
			if rec.Code != wantStatus {
				t.Fatalf("POST %s status = %d, want %d (body: %s)", path, rec.Code, wantStatus, rec.Body.String())
			}
			if tc.async {
				server.WaitForBackgroundJobs()
			}

			if audioStore.readerCalls.Load() != 1 {
				t.Errorf("UploadWAVReader calls = %d, want 1", audioStore.readerCalls.Load())
			}
			if audioStore.bufferCalls.Load() != 0 {
				t.Errorf("UploadWAV (buffered) calls = %d, want 0", audioStore.bufferCalls.Load())
			}
			if audioStore.lastStreamedHash != wantHash {
				t.Errorf("streamed SHA-256 = %q, want %q", audioStore.lastStreamedHash, wantHash)
			}
			if audioStore.lastStreamedSize != int64(len(wav)) {
				t.Errorf("streamed size = %d, want %d", audioStore.lastStreamedSize, len(wav))
			}

			if interactionsCalls.Load() != 1 {
				t.Fatalf("interactions calls = %d, want 1", interactionsCalls.Load())
			}
			wantURI := "gs://stream-bucket/sessions/" + sessID + "/audio.wav"
			if gotInput.URI != wantURI {
				t.Errorf("DiarizeAudio input URI = %q, want %q", gotInput.URI, wantURI)
			}
			if gotInput.Data != "" {
				t.Errorf("DiarizeAudio input inline Data len = %d, want 0 when gs:// URI is available", len(gotInput.Data))
			}
			if tempDirEntriesDuringDiarize != 0 {
				t.Errorf("temp spool file still present during diarization (%d files), want 0", tempDirEntriesDuringDiarize)
			}

			sess, err := store.GetSession(ctx, sessID)
			if err != nil {
				t.Fatalf("GetSession failed: %v", err)
			}
			if sess.AudioSHA256 != wantHash {
				t.Errorf("session.AudioSHA256 = %q, want %q", sess.AudioSHA256, wantHash)
			}
			if sess.AudioBytes != int64(len(wav)) {
				t.Errorf("session.AudioBytes = %d, want %d", sess.AudioBytes, len(wav))
			}
			if sess.Status != StatusCompleted {
				t.Errorf("session.Status = %q, want %q", sess.Status, StatusCompleted)
			}

			assertTempDirEmpty(t, tmpDir)
		})
	}
}

func TestHandleUploadAudio_StreamingRejectionsAndFallbackCleanup(t *testing.T) {
	ctx := t.Context()

	newTestEnv := func(t *testing.T, audioStore AudioStore, gemini *GeminiClient) (*MemoryStore, http.Handler, string) {
		t.Helper()
		store := NewMemoryStore()
		auth, err := NewAuthenticator(ctx, "test-proj", store, true)
		if err != nil {
			t.Fatalf("NewAuthenticator failed: %v", err)
		}
		spaTmpl, err := web.ParseTemplates()
		if err != nil {
			t.Fatalf("ParseTemplates failed: %v", err)
		}
		tmpDir := t.TempDir()
		server := NewServer(store, audioStore, gemini, nil, auth, spaTmpl, web.DefaultWebConfig)
		server.uploadTempDir = tmpDir
		return store, server.Routes(), tmpDir
	}

	t.Run("empty_raw_body_returns_400_and_cleans_temp_file", func(t *testing.T) {
		audioStore := newStreamingSpyAudioStore("gs://stream-bucket")
		_, handler, tmpDir := newTestEnv(t, audioStore, nil)

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-empty/audio", http.NoBody)
		req.Header.Set("Content-Type", "audio/wav")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d (body: %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
		if audioStore.readerCalls.Load() != 0 {
			t.Errorf("UploadWAVReader calls = %d, want 0", audioStore.readerCalls.Load())
		}
		assertTempDirEmpty(t, tmpDir)
	})

	t.Run("undersized_raw_body_returns_400_and_cleans_temp_file", func(t *testing.T) {
		audioStore := newStreamingSpyAudioStore("gs://stream-bucket")
		_, handler, tmpDir := newTestEnv(t, audioStore, nil)

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-tiny/audio", bytes.NewReader([]byte("RIFFsmall")))
		req.Header.Set("Content-Type", "audio/wav")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d (body: %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
		assertTempDirEmpty(t, tmpDir)
	})

	t.Run("oversized_raw_body_returns_413_and_cleans_temp_file", func(t *testing.T) {
		audioStore := newStreamingSpyAudioStore("gs://stream-bucket")
		_, handler, tmpDir := newTestEnv(t, audioStore, nil)

		oversized := &repeatingReader{
			remaining: maxAudioBodyBytes + 1,
			pattern:   []byte("RIFF0123WAVEfmt "),
		}
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-too-large/audio", oversized)
		req.Header.Set("Content-Type", "audio/wav")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("status = %d, want %d (body: %s)", rec.Code, http.StatusRequestEntityTooLarge, rec.Body.String())
		}
		if audioStore.readerCalls.Load() != 0 {
			t.Errorf("UploadWAVReader calls = %d, want 0", audioStore.readerCalls.Load())
		}
		assertTempDirEmpty(t, tmpDir)
	})

	t.Run("streaming_upload_error_falls_back_to_inline_audio_and_cleans_temp_file", func(t *testing.T) {
		wav := buildPCM16WAV(bytes.Repeat([]byte{0x05, 0x06}, 800), 16000, 1)
		audioStore := newStreamingSpyAudioStore("gs://stream-bucket")
		audioStore.uploadErr = errors.New("simulated GCS outage")

		var gotInput interactionsAudioInput
		gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
		gemini.httpClient = &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if strings.Contains(req.URL.String(), "/interactions") {
					var decoded interactionsCreateRequest
					if err := json.NewDecoder(req.Body).Decode(&decoded); err != nil {
						return nil, err
					}
					if len(decoded.Input) > 0 {
						gotInput = decoded.Input[0]
					}
					return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
				}
				_, _ = io.Copy(io.Discard, req.Body)
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Fallback Title")), nil
			}),
		}

		_, handler, tmpDir := newTestEnv(t, audioStore, gemini)
		req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-fallback-inline/audio?summary=false", bytes.NewReader(wav))
		req.Header.Set("Content-Type", "audio/wav")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if audioStore.readerCalls.Load() != 1 {
			t.Errorf("UploadWAVReader calls = %d, want 1", audioStore.readerCalls.Load())
		}
		if gotInput.URI != "" {
			t.Errorf("expected empty URI on fallback, got %q", gotInput.URI)
		}
		if gotInput.Data == "" {
			t.Errorf("expected inline base64 audio data on fallback, got empty string")
		}
		assertTempDirEmpty(t, tmpDir)
	})
}

func TestNoopAudioStore_UploadWAVReader(t *testing.T) {
	ctx := t.Context()
	store := &NoopAudioStore{}

	var _ StreamingAudioStore = store

	wav := buildPCM16WAV(make([]byte, 1600), 16000, 1)
	uri, err := store.UploadWAVReader(ctx, "sess_noop_stream", bytes.NewReader(wav))
	if err != nil {
		t.Fatalf("UploadWAVReader failed: %v", err)
	}
	if uri != "memory://sessions/sess_noop_stream/audio.wav" {
		t.Errorf("uri = %q, want memory://sessions/sess_noop_stream/audio.wav", uri)
	}

	rc, size, err := store.DownloadWAV(ctx, "sess_noop_stream")
	if err != nil {
		t.Fatalf("DownloadWAV failed: %v", err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if size != int64(len(wav)) || !bytes.Equal(got, wav) {
		t.Errorf("downloaded bytes mismatch: len=%d want=%d", len(got), len(wav))
	}

	if _, err := store.UploadWAVReader(ctx, "sess_nil", nil); err == nil {
		t.Errorf("UploadWAVReader(nil) succeeded, want error")
	}
}

type failingReader struct {
	err error
}

func (f failingReader) Read(_ []byte) (int, error) {
	return 0, f.err
}

func TestGCSStore_UploadWAVReader(t *testing.T) {
	ctx := t.Context()

	var uploadedBody []byte
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		uploadedBody = body
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"sessions/sess-gcs-stream/audio.wav","bucket":"test-bucket"}`))
	}))
	defer srv.Close()

	client, err := storage.NewClient(
		ctx,
		option.WithEndpoint(srv.URL),
		option.WithoutAuthentication(),
		option.WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("storage.NewClient failed: %v", err)
	}
	defer func() { _ = client.Close() }()

	gcs := &GCSStore{client: client, bucket: "test-bucket"}
	var _ StreamingAudioStore = gcs

	wav := buildPCM16WAV(bytes.Repeat([]byte{0x42, 0x24}, 512), 16000, 1)
	uri, err := gcs.UploadWAVReader(ctx, "sess-gcs-stream", bytes.NewReader(wav))
	if err != nil {
		t.Fatalf("GCSStore.UploadWAVReader failed: %v", err)
	}
	if uri != "gs://test-bucket/sessions/sess-gcs-stream/audio.wav" {
		t.Errorf("uri = %q, want gs://test-bucket/sessions/sess-gcs-stream/audio.wav", uri)
	}
	mu.Lock()
	containsWAV := bytes.Contains(uploadedBody, wav)
	mu.Unlock()
	if !containsWAV {
		t.Errorf("mock GCS upload payload did not contain streamed WAV bytes")
	}

	if _, err := gcs.UploadWAVReader(ctx, "sess-gcs-fail", failingReader{err: errors.New("disk read boom")}); err == nil {
		t.Errorf("expected error when source reader fails, got nil")
	}
	if _, err := gcs.UploadWAVReader(ctx, "sess-gcs-nil", nil); err == nil {
		t.Errorf("expected error when source reader is nil, got nil")
	}
	var uninit *GCSStore
	if _, err := uninit.UploadWAVReader(ctx, "sess-uninit", bytes.NewReader(wav)); err == nil {
		t.Errorf("expected error on nil GCSStore, got nil")
	}
}

func TestSanitizeDiarizationFailure(t *testing.T) {
	forbiddenTokens := []string{
		"secret-prod-999",
		"ya29.",
		"gserviceaccount.com",
		"internal.corp",
		"https://",
		"gs://",
		"goroutine",
		"panic:",
		"Bearer",
	}

	tests := []struct {
		name         string
		err          error
		wantContains string
	}{
		{
			name:         "nil_error",
			err:          nil,
			wantContains: "",
		},
		{
			name:         "deadline_exceeded",
			err:          fmt.Errorf("vertex call to projects/secret-prod-999 failed: %w", context.DeadlineExceeded),
			wantContains: "timed out",
		},
		{
			name:         "gateway_timeout_504",
			err:          errors.New("vertex interactions api error (HTTP 504): upstream gateway timeout on https://us-aiplatform.googleapis.com/projects/secret-prod-999"),
			wantContains: "timed out",
		},
		{
			name:         "context_canceled",
			err:          fmt.Errorf("aborted: %w", context.Canceled),
			wantContains: "canceled",
		},
		{
			name:         "too_many_segments",
			err:          fmt.Errorf("diarization produced 12000 segments: %w", ErrTooManySegments),
			wantContains: "segment limit",
		},
		{
			name:         "rate_limited_429",
			err:          errors.New("vertex interactions api error (HTTP 429): RESOURCE_EXHAUSTED quota for project secret-prod-999 Bearer ya29.secret"),
			wantContains: "rate-limited",
		},
		{
			name:         "auth_permission_403",
			err:          errors.New("vertex interactions api error (HTTP 403): PERMISSION_DENIED for sa@secret-prod-999.iam.gserviceaccount.com"),
			wantContains: "authentication or configuration",
		},
		{
			name:         "unconfigured_gemini",
			err:          errors.New("gemini client is not configured"),
			wantContains: "authentication or configuration",
		},
		{
			name:         "missing_audio",
			err:          fmt.Errorf("gs://secret-prod-999-bucket/audio.wav: %w", ErrAudioNotFound),
			wantContains: "could not be found",
		},
		{
			name:         "invalid_or_empty_audio_400",
			err:          errors.New("vertex interactions api error (HTTP 400): INVALID_ARGUMENT empty audio from gs://secret-prod-999-bucket/a.wav"),
			wantContains: "empty or invalid",
		},
		{
			name:         "no_candidates",
			err:          errors.New("no transcription candidates returned by vertex"),
			wantContains: "empty or invalid",
		},
		{
			name:         "upstream_unavailable_503",
			err:          errors.New("vertex interactions api error (HTTP 503): service unavailable at https://us-aiplatform.googleapis.com"),
			wantContains: "temporarily unavailable",
		},
		{
			name:         "arbitrary_internal_error_with_secrets_and_stack",
			err:          errors.New("panic: goroutine 42 failed talking to admin@internal.corp with Bearer ya29.topsecret at https://us-aiplatform.googleapis.com/projects/secret-prod-999"),
			wantContains: "processing error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := sanitizeDiarizationFailure(tc.err)
			if tc.wantContains == "" {
				if got != "" {
					t.Errorf("sanitizeDiarizationFailure(nil) = %q, want empty", got)
				}
				return
			}
			if !strings.Contains(strings.ToLower(got), strings.ToLower(tc.wantContains)) {
				t.Errorf("sanitizeDiarizationFailure(%v) = %q, want substring %q", tc.err, got, tc.wantContains)
			}
			for _, tok := range forbiddenTokens {
				if strings.Contains(got, tok) {
					t.Errorf("sanitizeDiarizationFailure leaked forbidden token %q in %q", tok, got)
				}
			}
		})
	}
}

func TestAsyncDiarizationFailurePersistsSanitizedErrorAndClearsOnReprocess(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	audioStore := newStreamingSpyAudioStore("gs://prod-secret-bucket")
	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}

	var shouldFail atomic.Bool
	shouldFail.Store(true)

	gemini := NewGeminiClient(newTestVertexAuth(), "secret-gcp-proj-42", "global", "gemini-transcribe-1", "", "")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			_, _ = io.Copy(io.Discard, req.Body)
			if shouldFail.Load() {
				return newJSONHTTPResponse(
					http.StatusTooManyRequests,
					`{"error":{"code":429,"status":"RESOURCE_EXHAUSTED","message":"Quota exceeded for projects/secret-gcp-proj-42 by sa@secret-gcp-proj-42.iam.gserviceaccount.com token Bearer ya29.supersecret"}}`,
				), nil
			}
			if strings.Contains(req.URL.String(), "/interactions") {
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			}
			return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Recovered Title")), nil
		}),
	}

	server := NewServer(store, audioStore, gemini, nil, auth, spaTmpl, web.DefaultWebConfig)
	server.uploadTempDir = t.TempDir()
	handler := server.Routes()

	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)

	// 1. Trigger async upload -> Vertex returns 429 with sensitive internal details
	req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-err-lifecycle/audio?async=true&summary=false", bytes.NewReader(wav))
	req.Header.Set("Content-Type", "audio/wav")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST /audio?async=true status = %d, want %d (body: %s)", rec.Code, http.StatusAccepted, rec.Body.String())
	}
	server.WaitForBackgroundJobs()

	// 2. Verify GET /api/sessions/{id} returns failed status + sanitized error_message
	req = httptest.NewRequest(http.MethodGet, "/api/sessions/sess-err-lifecycle", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions/sess-err-lifecycle status = %d, want %d", rec.Code, http.StatusOK)
	}
	rawFailedBody := rec.Body.String()
	for _, secret := range []string{"secret-gcp-proj-42", "gserviceaccount.com", "ya29.supersecret", "Bearer", "RESOURCE_EXHAUSTED"} {
		if strings.Contains(rawFailedBody, secret) {
			t.Errorf("GET /api/sessions/{id} leaked internal detail %q in body: %s", secret, rawFailedBody)
		}
	}

	var failedDetail SessionDetail
	if err := json.Unmarshal([]byte(rawFailedBody), &failedDetail); err != nil {
		t.Fatalf("Unmarshal failed detail: %v", err)
	}
	if failedDetail.Status != StatusFailed {
		t.Errorf("failedDetail.Status = %q, want %q", failedDetail.Status, StatusFailed)
	}
	if !strings.Contains(strings.ToLower(failedDetail.ErrorMessage), "rate-limited") {
		t.Errorf("failedDetail.ErrorMessage = %q, want rate-limited message", failedDetail.ErrorMessage)
	}

	// 3. Reprocess with Vertex succeeding -> ErrorMessage cleared immediately on 202 and stays cleared on completed
	shouldFail.Store(false)
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess-err-lifecycle/reprocess?async=true&summary=false", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST /reprocess?async=true status = %d, want %d (body: %s)", rec.Code, http.StatusAccepted, rec.Body.String())
	}
	var reprocessingDetail SessionDetail
	if err := json.NewDecoder(rec.Body).Decode(&reprocessingDetail); err != nil {
		t.Fatalf("Decode 202 reprocess response: %v", err)
	}
	if reprocessingDetail.Status != StatusProcessing {
		t.Errorf("reprocessing Status = %q, want %q", reprocessingDetail.Status, StatusProcessing)
	}
	if reprocessingDetail.ErrorMessage != "" {
		t.Errorf("reprocessing ErrorMessage = %q, want empty (cleared on reprocess)", reprocessingDetail.ErrorMessage)
	}

	server.WaitForBackgroundJobs()

	req = httptest.NewRequest(http.MethodGet, "/api/sessions/sess-err-lifecycle", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/sessions/sess-err-lifecycle after reprocess status = %d, want %d", rec.Code, http.StatusOK)
	}
	rawCompletedBody := rec.Body.String()
	if strings.Contains(rawCompletedBody, `"error_message"`) {
		t.Errorf("completed session JSON should omit empty error_message, got: %s", rawCompletedBody)
	}
	var completedDetail SessionDetail
	if err := json.Unmarshal([]byte(rawCompletedBody), &completedDetail); err != nil {
		t.Fatalf("Unmarshal completed detail: %v", err)
	}
	if completedDetail.Status != StatusCompleted {
		t.Errorf("completedDetail.Status = %q, want %q", completedDetail.Status, StatusCompleted)
	}
	if completedDetail.ErrorMessage != "" {
		t.Errorf("completedDetail.ErrorMessage = %q, want empty", completedDetail.ErrorMessage)
	}
}

func TestSyncAndReprocessFailurePersistence(t *testing.T) {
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

	var mode atomic.Int32 // 0 = fail with 503, 1 = fail with 400, 2 = succeed
	gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "", "")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			_, _ = io.Copy(io.Discard, req.Body)
			switch mode.Load() {
			case 0:
				return newJSONHTTPResponse(http.StatusServiceUnavailable, `{"error":{"code":503,"message":"backend down at https://internal.vertex.local/projects/secret-proj"}}`), nil
			case 1:
				return newJSONHTTPResponse(http.StatusBadRequest, `{"error":{"code":400,"message":"INVALID_ARGUMENT corrupt wav payload"}}`), nil
			default:
				if strings.Contains(req.URL.String(), "/interactions") {
					return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
				}
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Clean Title")), nil
			}
		}),
	}

	server := NewServer(store, audioStore, gemini, nil, auth, spaTmpl, web.DefaultWebConfig)
	server.uploadTempDir = t.TempDir()
	handler := server.Routes()

	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)

	// 1. Sync upload fails with 503 -> HTTP response stays sanitized "diarization failed", persisted ErrorMessage records unavailable cause
	req := httptest.NewRequest(http.MethodPost, "/api/sessions/sess-sync-fail/audio?summary=false", bytes.NewReader(wav))
	req.Header.Set("Content-Type", "audio/wav")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("sync upload status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.TrimSpace(rec.Body.String()) != "diarization failed" {
		t.Errorf("sync upload body = %q, want %q", strings.TrimSpace(rec.Body.String()), "diarization failed")
	}

	sess, err := store.GetSession(ctx, "sess-sync-fail")
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if sess.Status != StatusFailed {
		t.Errorf("sess.Status = %q, want %q", sess.Status, StatusFailed)
	}
	if !strings.Contains(strings.ToLower(sess.ErrorMessage), "temporarily unavailable") {
		t.Errorf("sess.ErrorMessage = %q, want temporarily unavailable message", sess.ErrorMessage)
	}
	if strings.Contains(sess.ErrorMessage, "secret-proj") || strings.Contains(sess.ErrorMessage, "https://") {
		t.Errorf("sess.ErrorMessage leaked internal details: %q", sess.ErrorMessage)
	}

	// 2. Sync reprocess fails with 400 -> ErrorMessage updates to invalid audio cause
	mode.Store(1)
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess-sync-fail/reprocess?summary=false", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("sync reprocess status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	sess, _ = store.GetSession(ctx, "sess-sync-fail")
	if sess.Status != StatusFailed || !strings.Contains(strings.ToLower(sess.ErrorMessage), "empty or invalid") {
		t.Errorf("after 400 reprocess: status=%q error_message=%q", sess.Status, sess.ErrorMessage)
	}

	// 3. Re-uploading WAV to the previously failed session succeeds and clears stale ErrorMessage
	mode.Store(2)
	req = httptest.NewRequest(http.MethodPost, "/api/sessions/sess-sync-fail/audio?summary=false", bytes.NewReader(wav))
	req.Header.Set("Content-Type", "audio/wav")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("retry upload status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	sess, _ = store.GetSession(ctx, "sess-sync-fail")
	if sess.Status != StatusCompleted || sess.ErrorMessage != "" {
		t.Errorf("after retry upload: status=%q error_message=%q, want completed and empty", sess.Status, sess.ErrorMessage)
	}
}
