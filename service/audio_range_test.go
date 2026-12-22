package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/storage"
	"omi-pixel-service/web"
)

// countingAudioStore wraps an AudioStore and counts full and range download calls.
type countingAudioStore struct {
	AudioStore
	fullCalls  atomic.Int64
	rangeCalls atomic.Int64
}

func (c *countingAudioStore) DownloadWAV(ctx context.Context, sessionID string) (io.ReadCloser, int64, error) {
	c.fullCalls.Add(1)
	return c.AudioStore.DownloadWAV(ctx, sessionID)
}

func (c *countingAudioStore) DownloadWAVRange(ctx context.Context, sessionID string, offset, length int64) (io.ReadCloser, AudioRange, error) {
	c.rangeCalls.Add(1)
	return c.AudioStore.DownloadWAVRange(ctx, sessionID, offset, length)
}

func makeDistinctWAVPayload(pcmLen int) ([]byte, string) {
	pcm := make([]byte, pcmLen)
	for i := range pcm {
		pcm[i] = byte((i*31 + 17) & 0xff)
	}
	wav := buildPCM16WAV(pcm, 16000, 1)
	sum := sha256.Sum256(wav)
	return wav, hex.EncodeToString(sum[:])
}

func newAudioTestHandler(t testing.TB, store Store, audioStore AudioStore) http.Handler {
	t.Helper()
	auth, err := NewAuthenticator(context.Background(), "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	srv := NewServer(store, audioStore, nil, nil, auth, nil, web.DefaultWebConfig)
	return srv.Routes()
}

func TestHandleDownloadAudio_ETagAndCaching(t *testing.T) {
	ctx := t.Context()
	wav, hash := makeDistinctWAVPayload(4096)
	wantETag := fmt.Sprintf("%q", hash)

	store := NewMemoryStore()
	backing := &NoopAudioStore{}
	cacheAudioURL, err := backing.UploadWAV(ctx, "sess_cache", wav)
	if err != nil {
		t.Fatalf("UploadWAV failed: %v", err)
	}
	if err := store.SaveSession(ctx, &Session{
		ID:          "sess_cache",
		OwnerUID:    "dev-user-uid",
		Status:      StatusCompleted,
		AudioURL:    cacheAudioURL,
		AudioSHA256: hash,
		AudioBytes:  int64(len(wav)),
		CreatedAt:   time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Legacy session without AudioSHA256.
	noHashAudioURL, err := backing.UploadWAV(ctx, "sess_no_hash", wav)
	if err != nil {
		t.Fatalf("UploadWAV failed: %v", err)
	}
	if err := store.SaveSession(ctx, &Session{
		ID:         "sess_no_hash",
		OwnerUID:   "dev-user-uid",
		Status:     StatusCompleted,
		AudioURL:   noHashAudioURL,
		AudioBytes: int64(len(wav)),
		CreatedAt:  time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Failed-upload session: AudioSHA256 and AudioBytes were saved before UploadWAV failed,
	// leaving AudioURL empty (HasAudio == false).
	if err := store.SaveSession(ctx, &Session{
		ID:          "sess_failed_upload",
		OwnerUID:    "dev-user-uid",
		Status:      StatusFailed,
		AudioURL:    "",
		AudioSHA256: hash,
		AudioBytes:  int64(len(wav)),
		CreatedAt:   time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	audioStore := &countingAudioStore{AudioStore: backing}
	handler := newAudioTestHandler(t, store, audioStore)

	t.Run("full_download_sets_etag_and_cache_headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_cache/audio", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != "audio/wav" {
			t.Errorf("Content-Type = %q, want audio/wav", got)
		}
		if got := rec.Header().Get("Accept-Ranges"); got != "bytes" {
			t.Errorf("Accept-Ranges = %q, want bytes", got)
		}
		if got := rec.Header().Get("Content-Length"); got != strconv.Itoa(len(wav)) {
			t.Errorf("Content-Length = %q, want %d", got, len(wav))
		}
		if got := rec.Header().Get("ETag"); got != wantETag {
			t.Errorf("ETag = %q, want %q", got, wantETag)
		}
		if got := rec.Header().Get("Cache-Control"); got != "private, max-age=3600, must-revalidate" {
			t.Errorf("Cache-Control = %q, want %q", got, "private, max-age=3600, must-revalidate")
		}
		if got := rec.Header().Get("Vary"); got != "Authorization" {
			t.Errorf("Vary = %q, want Authorization", got)
		}
		if !bytes.Equal(rec.Body.Bytes(), wav) {
			t.Errorf("body length = %d, want %d (exact WAV match)", rec.Body.Len(), len(wav))
		}
	})

	ifNoneMatchCases := []struct {
		name  string
		value string
	}{
		{name: "exact_strong_etag", value: wantETag},
		{name: "weak_etag_prefix", value: "W/" + wantETag},
		{name: "comma_separated_list", value: `"other-tag", ` + wantETag + `, "third"`},
		{name: "wildcard", value: "*"},
	}

	for _, tc := range ifNoneMatchCases {
		t.Run("304_not_modified_"+tc.name, func(t *testing.T) {
			beforeFull := audioStore.fullCalls.Load()
			beforeRange := audioStore.rangeCalls.Load()

			req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_cache/audio", nil)
			req.Header.Set("If-None-Match", tc.value)
			req.Header.Set("Range", "bytes=0-1023") // If-None-Match takes precedence over Range
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotModified {
				t.Fatalf("status = %d, want 304", rec.Code)
			}
			if rec.Body.Len() != 0 {
				t.Errorf("304 body length = %d, want 0", rec.Body.Len())
			}
			if got := rec.Header().Get("ETag"); got != wantETag {
				t.Errorf("ETag = %q, want %q", got, wantETag)
			}
			if got := rec.Header().Get("Cache-Control"); got != "private, max-age=3600, must-revalidate" {
				t.Errorf("Cache-Control = %q, want private, max-age=3600, must-revalidate", got)
			}
			if got := rec.Header().Get("Accept-Ranges"); got != "bytes" {
				t.Errorf("Accept-Ranges = %q, want bytes", got)
			}
			if got := rec.Header().Get("Vary"); got != "Authorization" {
				t.Errorf("Vary = %q, want Authorization", got)
			}
			if audioStore.fullCalls.Load() != beforeFull || audioStore.rangeCalls.Load() != beforeRange {
				t.Errorf("AudioStore was called on 304 cache hit: full=%d->%d range=%d->%d",
					beforeFull, audioStore.fullCalls.Load(), beforeRange, audioStore.rangeCalls.Load())
			}
		})
	}

	t.Run("non_matching_if_none_match_returns_200", func(t *testing.T) {
		beforeFull := audioStore.fullCalls.Load()
		req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_cache/audio", nil)
		req.Header.Set("If-None-Match", `"stale-etag"`)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if audioStore.fullCalls.Load() != beforeFull+1 {
			t.Errorf("expected 1 DownloadWAV call, got %d", audioStore.fullCalls.Load()-beforeFull)
		}
	})

	t.Run("session_without_sha256_omits_etag", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_no_hash/audio", nil)
		req.Header.Set("If-None-Match", "*")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("ETag"); got != "" {
			t.Errorf("ETag = %q, want empty when AudioSHA256 is unset", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "private, max-age=3600, must-revalidate" {
			t.Errorf("Cache-Control = %q, want private, max-age=3600, must-revalidate", got)
		}
	})

	t.Run("failed_upload_session_returns_404_before_etag_and_range_checks", func(t *testing.T) {
		cases := []struct {
			name        string
			ifNoneMatch string
			rangeHeader string
		}{
			{name: "matching_etag", ifNoneMatch: wantETag},
			{name: "wildcard_etag", ifNoneMatch: "*"},
			{name: "out_of_bounds_range", rangeHeader: fmt.Sprintf("bytes=%d-", len(wav)+100)},
			{name: "valid_range", rangeHeader: "bytes=0-1023"},
			{name: "plain_get"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				beforeFull := audioStore.fullCalls.Load()
				beforeRange := audioStore.rangeCalls.Load()

				req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_failed_upload/audio", nil)
				if tc.ifNoneMatch != "" {
					req.Header.Set("If-None-Match", tc.ifNoneMatch)
				}
				if tc.rangeHeader != "" {
					req.Header.Set("Range", tc.rangeHeader)
				}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)

				if rec.Code != http.StatusNotFound {
					t.Fatalf("status = %d, want 404 (body=%q)", rec.Code, rec.Body.String())
				}
				if got := strings.TrimSpace(rec.Body.String()); got != "audio not found" {
					t.Errorf("body = %q, want %q", got, "audio not found")
				}
				if audioStore.fullCalls.Load() != beforeFull || audioStore.rangeCalls.Load() != beforeRange {
					t.Errorf("AudioStore should not be called when HasAudio is false: full=%d->%d range=%d->%d",
						beforeFull, audioStore.fullCalls.Load(), beforeRange, audioStore.rangeCalls.Load())
				}
			})
		}
	})
}

func TestHandleDownloadAudio_ByteRanges(t *testing.T) {
	ctx := t.Context()
	wav, hash := makeDistinctWAVPayload(4096)
	total := len(wav)
	wantETag := fmt.Sprintf("%q", hash)

	store := NewMemoryStore()
	backing := &NoopAudioStore{}
	rangeAudioURL, err := backing.UploadWAV(ctx, "sess_range", wav)
	if err != nil {
		t.Fatalf("UploadWAV(sess_range) failed: %v", err)
	}
	legacyAudioURL, err := backing.UploadWAV(ctx, "sess_legacy_range", wav)
	if err != nil {
		t.Fatalf("UploadWAV(sess_legacy_range) failed: %v", err)
	}
	if err := store.SaveSession(ctx, &Session{
		ID:          "sess_range",
		OwnerUID:    "dev-user-uid",
		Status:      StatusCompleted,
		AudioURL:    rangeAudioURL,
		AudioSHA256: hash,
		AudioBytes:  int64(total),
		CreatedAt:   time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}
	if err := store.SaveSession(ctx, &Session{
		ID:          "sess_legacy_range",
		OwnerUID:    "dev-user-uid",
		Status:      StatusCompleted,
		AudioURL:    legacyAudioURL,
		AudioSHA256: hash,
		AudioBytes:  0, // Legacy session without AudioBytes metadata
		CreatedAt:   time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	audioStore := &countingAudioStore{AudioStore: backing}
	handler := newAudioTestHandler(t, store, audioStore)

	validCases := []struct {
		name        string
		rangeHeader string
		wantStart   int
		wantEnd     int
	}{
		{name: "closed_start_end", rangeHeader: "bytes=0-1023", wantStart: 0, wantEnd: 1023},
		{name: "open_ended", rangeHeader: "bytes=1024-", wantStart: 1024, wantEnd: total - 1},
		{name: "suffix", rangeHeader: "bytes=-512", wantStart: total - 512, wantEnd: total - 1},
		{name: "single_byte", rangeHeader: "bytes=44-44", wantStart: 44, wantEnd: 44},
		{name: "clamped_end_beyond_eof", rangeHeader: fmt.Sprintf("bytes=3000-%d", total+5000), wantStart: 3000, wantEnd: total - 1},
		{name: "suffix_larger_than_file", rangeHeader: fmt.Sprintf("bytes=-%d", total+5000), wantStart: 0, wantEnd: total - 1},
	}

	for _, sessID := range []string{"sess_range", "sess_legacy_range"} {
		for _, tc := range validCases {
			t.Run(sessID+"/"+tc.name, func(t *testing.T) {
				beforeFull := audioStore.fullCalls.Load()
				beforeRange := audioStore.rangeCalls.Load()

				req := httptest.NewRequest(http.MethodGet, "/api/sessions/"+sessID+"/audio", nil)
				req.Header.Set("Range", tc.rangeHeader)
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)

				if rec.Code != http.StatusPartialContent {
					t.Fatalf("status = %d, want 206 (body=%q)", rec.Code, rec.Body.String())
				}
				wantSlice := wav[tc.wantStart : tc.wantEnd+1]
				wantContentRange := fmt.Sprintf("bytes %d-%d/%d", tc.wantStart, tc.wantEnd, total)

				if got := rec.Header().Get("Content-Range"); got != wantContentRange {
					t.Errorf("Content-Range = %q, want %q", got, wantContentRange)
				}
				if got := rec.Header().Get("Content-Length"); got != strconv.Itoa(len(wantSlice)) {
					t.Errorf("Content-Length = %q, want %d", got, len(wantSlice))
				}
				if got := rec.Header().Get("Content-Type"); got != "audio/wav" {
					t.Errorf("Content-Type = %q, want audio/wav", got)
				}
				if got := rec.Header().Get("Accept-Ranges"); got != "bytes" {
					t.Errorf("Accept-Ranges = %q, want bytes", got)
				}
				if got := rec.Header().Get("ETag"); got != wantETag {
					t.Errorf("ETag = %q, want %q", got, wantETag)
				}
				if got := rec.Header().Get("Cache-Control"); got != "private, max-age=3600, must-revalidate" {
					t.Errorf("Cache-Control = %q, want private, max-age=3600, must-revalidate", got)
				}
				if !bytes.Equal(rec.Body.Bytes(), wantSlice) {
					t.Errorf("body mismatch: got %d bytes, want %d bytes", rec.Body.Len(), len(wantSlice))
				}
				if audioStore.fullCalls.Load() != beforeFull {
					t.Errorf("DownloadWAV (full) should not be called for range request")
				}
				if audioStore.rangeCalls.Load() != beforeRange+1 {
					t.Errorf("expected 1 DownloadWAVRange call, got %d", audioStore.rangeCalls.Load()-beforeRange)
				}
			})
		}

		outOfBoundsCases := []struct {
			name        string
			rangeHeader string
		}{
			{name: "start_equals_total", rangeHeader: fmt.Sprintf("bytes=%d-", total)},
			{name: "start_past_eof", rangeHeader: fmt.Sprintf("bytes=%d-%d", total+100, total+200)},
			{name: "zero_suffix", rangeHeader: "bytes=-0"},
		}
		for _, tc := range outOfBoundsCases {
			t.Run(sessID+"/416_"+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodGet, "/api/sessions/"+sessID+"/audio", nil)
				req.Header.Set("Range", tc.rangeHeader)
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)

				if rec.Code != http.StatusRequestedRangeNotSatisfiable {
					t.Fatalf("status = %d, want 416", rec.Code)
				}
				wantCR := fmt.Sprintf("bytes */%d", total)
				if got := rec.Header().Get("Content-Range"); got != wantCR {
					t.Errorf("Content-Range = %q, want %q", got, wantCR)
				}
			})
		}
	}

	malformedCases := []string{
		"items=0-100",
		"bytes=",
		"bytes=-",
		"bytes=abc-def",
		"bytes=500-100",
		"bytes=0-10, 20-30",
	}
	for _, hdr := range malformedCases {
		t.Run("malformed_falls_back_to_200/"+hdr, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_range/audio", nil)
			req.Header.Set("Range", hdr)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("Range=%q status = %d, want 200", hdr, rec.Code)
			}
			if !bytes.Equal(rec.Body.Bytes(), wav) {
				t.Errorf("Range=%q body length = %d, want full %d", hdr, rec.Body.Len(), len(wav))
			}
		})
	}
}

func TestGCSStoreDownloadWAVRange_SingleRequest(t *testing.T) {
	wavPayload, _ := makeDistinctWAVPayload(2048)
	total := len(wavPayload)

	t.Run("closed_range_issues_single_http_request", func(t *testing.T) {
		var reqCount atomic.Int32
		var gotRangeHeader string
		gcs, ts := newFakeGCSStore(t, func(w http.ResponseWriter, r *http.Request) {
			reqCount.Add(1)
			gotRangeHeader = r.Header.Get("Range")
			slice := wavPayload[100:612]
			w.Header().Set("Content-Type", "audio/wav")
			w.Header().Set("Content-Range", fmt.Sprintf("bytes 100-611/%d", total))
			w.Header().Set("Content-Length", strconv.Itoa(len(slice)))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(slice)
		})
		defer ts.Close()
		defer func() { _ = gcs.Close() }()

		reader, rng, err := gcs.DownloadWAVRange(t.Context(), "sess_gcs_range", 100, 512)
		if err != nil {
			t.Fatalf("DownloadWAVRange error = %v", err)
		}
		data, readErr := io.ReadAll(reader)
		_ = reader.Close()
		if readErr != nil {
			t.Fatalf("ReadAll error = %v", readErr)
		}

		if got := reqCount.Load(); got != 1 {
			t.Errorf("HTTP request count = %d, want 1", got)
		}
		if gotRangeHeader != "bytes=100-611" {
			t.Errorf("Range header sent to GCS = %q, want %q", gotRangeHeader, "bytes=100-611")
		}
		if rng.Start != 100 || rng.Length != 512 || rng.TotalSize != int64(total) {
			t.Errorf("AudioRange = %+v, want {Start:100 Length:512 TotalSize:%d}", rng, total)
		}
		if !bytes.Equal(data, wavPayload[100:612]) {
			t.Errorf("downloaded slice mismatch: got %d bytes, want 512", len(data))
		}
	})

	t.Run("suffix_range_issues_single_http_request", func(t *testing.T) {
		var reqCount atomic.Int32
		var gotRangeHeader string
		gcs, ts := newFakeGCSStore(t, func(w http.ResponseWriter, r *http.Request) {
			reqCount.Add(1)
			gotRangeHeader = r.Header.Get("Range")
			start := total - 256
			slice := wavPayload[start:]
			w.Header().Set("Content-Type", "audio/wav")
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, total-1, total))
			w.Header().Set("Content-Length", strconv.Itoa(len(slice)))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(slice)
		})
		defer ts.Close()
		defer func() { _ = gcs.Close() }()

		reader, rng, err := gcs.DownloadWAVRange(t.Context(), "sess_gcs_suffix", -256, -1)
		if err != nil {
			t.Fatalf("DownloadWAVRange error = %v", err)
		}
		data, readErr := io.ReadAll(reader)
		_ = reader.Close()
		if readErr != nil {
			t.Fatalf("ReadAll error = %v", readErr)
		}

		if got := reqCount.Load(); got != 1 {
			t.Errorf("HTTP request count = %d, want 1", got)
		}
		if gotRangeHeader != "bytes=-256" {
			t.Errorf("Range header sent to GCS = %q, want %q", gotRangeHeader, "bytes=-256")
		}
		if rng.Start != int64(total-256) || rng.Length != 256 || rng.TotalSize != int64(total) {
			t.Errorf("AudioRange = %+v, want {Start:%d Length:256 TotalSize:%d}", rng, total-256, total)
		}
		if !bytes.Equal(data, wavPayload[total-256:]) {
			t.Errorf("downloaded suffix slice mismatch")
		}
	})

	t.Run("416_returns_range_not_satisfiable_error", func(t *testing.T) {
		var reqCount atomic.Int32
		gcs, ts := newFakeGCSStore(t, func(w http.ResponseWriter, r *http.Request) {
			reqCount.Add(1)
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", total))
			http.Error(w, "Requested range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
		})
		defer ts.Close()
		defer func() { _ = gcs.Close() }()

		_, _, err := gcs.DownloadWAVRange(t.Context(), "sess_gcs_oob", int64(total+50), 100)
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
		if got := reqCount.Load(); got != 1 {
			t.Errorf("HTTP request count = %d, want 1", got)
		}
		var rangeErr *RangeNotSatisfiableError
		if !errors.As(err, &rangeErr) {
			t.Fatalf("err = %v (%T), want *RangeNotSatisfiableError", err, err)
		}
		if rangeErr.TotalSize != int64(total) {
			t.Errorf("TotalSize = %d, want %d", rangeErr.TotalSize, total)
		}
	})

	t.Run("404_wraps_audio_not_found", func(t *testing.T) {
		gcs, ts := newFakeGCSStore(t, func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "No such object", http.StatusNotFound)
		})
		defer ts.Close()
		defer func() { _ = gcs.Close() }()

		_, _, err := gcs.DownloadWAVRange(t.Context(), "sess_gcs_missing", 0, 100)
		if !errors.Is(err, ErrAudioNotFound) || !errors.Is(err, storage.ErrObjectNotExist) {
			t.Errorf("err = %v, want ErrAudioNotFound + storage.ErrObjectNotExist", err)
		}
	})
}

func TestNoopAudioStoreDownloadWAVRange(t *testing.T) {
	ctx := t.Context()
	wav, _ := makeDistinctWAVPayload(1024)
	total := int64(len(wav))

	store := &NoopAudioStore{}
	if _, err := store.UploadWAV(ctx, "sess_noop", wav); err != nil {
		t.Fatalf("UploadWAV failed: %v", err)
	}
	if _, err := store.UploadWAV(ctx, "sess_empty", []byte{}); err != nil {
		t.Fatalf("UploadWAV empty failed: %v", err)
	}

	t.Run("bounded_slice", func(t *testing.T) {
		r, rng, err := store.DownloadWAVRange(ctx, "sess_noop", 10, 50)
		if err != nil {
			t.Fatalf("DownloadWAVRange error = %v", err)
		}
		data, _ := io.ReadAll(r)
		_ = r.Close()
		if rng != (AudioRange{Start: 10, Length: 50, TotalSize: total}) {
			t.Errorf("AudioRange = %+v", rng)
		}
		if !bytes.Equal(data, wav[10:60]) {
			t.Errorf("slice mismatch")
		}
	})

	t.Run("open_ended_slice", func(t *testing.T) {
		r, rng, err := store.DownloadWAVRange(ctx, "sess_noop", 100, -1)
		if err != nil {
			t.Fatalf("DownloadWAVRange error = %v", err)
		}
		data, _ := io.ReadAll(r)
		_ = r.Close()
		if rng != (AudioRange{Start: 100, Length: total - 100, TotalSize: total}) {
			t.Errorf("AudioRange = %+v", rng)
		}
		if !bytes.Equal(data, wav[100:]) {
			t.Errorf("slice mismatch")
		}
	})

	t.Run("suffix_slice", func(t *testing.T) {
		r, rng, err := store.DownloadWAVRange(ctx, "sess_noop", -128, -1)
		if err != nil {
			t.Fatalf("DownloadWAVRange error = %v", err)
		}
		data, _ := io.ReadAll(r)
		_ = r.Close()
		if rng != (AudioRange{Start: total - 128, Length: 128, TotalSize: total}) {
			t.Errorf("AudioRange = %+v", rng)
		}
		if !bytes.Equal(data, wav[total-128:]) {
			t.Errorf("slice mismatch")
		}
	})

	t.Run("out_of_bounds_returns_range_not_satisfiable", func(t *testing.T) {
		_, _, err := store.DownloadWAVRange(ctx, "sess_noop", total, 10)
		var rangeErr *RangeNotSatisfiableError
		if !errors.As(err, &rangeErr) || rangeErr.TotalSize != total {
			t.Errorf("err = %v, want *RangeNotSatisfiableError{TotalSize: %d}", err, total)
		}
	})

	t.Run("empty_file_returns_range_not_satisfiable", func(t *testing.T) {
		_, _, err := store.DownloadWAVRange(ctx, "sess_empty", 0, 10)
		var rangeErr *RangeNotSatisfiableError
		if !errors.As(err, &rangeErr) || rangeErr.TotalSize != 0 {
			t.Errorf("err = %v, want *RangeNotSatisfiableError{TotalSize: 0}", err)
		}
	})

	t.Run("missing_session_returns_not_found", func(t *testing.T) {
		_, _, err := store.DownloadWAVRange(ctx, "sess_unknown", 0, 10)
		if !errors.Is(err, ErrAudioNotFound) {
			t.Errorf("err = %v, want ErrAudioNotFound", err)
		}
	})
}

func hasVaryToken(h http.Header, want string) bool {
	for _, v := range h.Values("Vary") {
		for token := range strings.SplitSeq(v, ",") {
			if strings.EqualFold(strings.TrimSpace(token), want) {
				return true
			}
		}
	}
	return false
}

func TestCORS_AudioRangeAndETagHeaders(t *testing.T) {
	ctx := t.Context()
	wav, hash := makeDistinctWAVPayload(4096)
	etag := fmt.Sprintf("%q", hash)

	store := NewMemoryStore()
	audioStore := &NoopAudioStore{}
	audioURL, err := audioStore.UploadWAV(ctx, "sess_cors", wav)
	if err != nil {
		t.Fatalf("UploadWAV failed: %v", err)
	}
	if err := store.SaveSession(ctx, &Session{
		ID:          "sess_cors",
		OwnerUID:    "dev-user-uid",
		Status:      StatusCompleted,
		AudioURL:    audioURL,
		AudioSHA256: hash,
		AudioBytes:  int64(len(wav)),
		CreatedAt:   time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	srv := NewServer(store, audioStore, nil, nil, auth, nil, web.DefaultWebConfig)
	srv.SetAllowedOrigins([]string{"https://example.com"})
	handler := srv.Routes()

	t.Run("preflight_options", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/sessions/sess_cors/audio", nil)
		req.Header.Set("Origin", "https://example.com")
		req.Header.Set("Access-Control-Request-Method", "GET")
		req.Header.Set("Access-Control-Request-Headers", "Authorization, Range, If-None-Match")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("OPTIONS status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://example.com" {
			t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "https://example.com")
		}
		if !hasVaryToken(rec.Header(), "Origin") {
			t.Errorf("Vary = %v, want to contain Origin", rec.Header().Values("Vary"))
		}

		allowHeaders := rec.Header().Get("Access-Control-Allow-Headers")
		for _, want := range []string{"Content-Type", "Authorization", "Range", "If-None-Match"} {
			if !strings.Contains(allowHeaders, want) {
				t.Errorf("Access-Control-Allow-Headers = %q, missing %q", allowHeaders, want)
			}
		}

		exposeHeaders := rec.Header().Get("Access-Control-Expose-Headers")
		for _, want := range []string{"Accept-Ranges", "Content-Range", "Content-Length", "ETag"} {
			if !strings.Contains(exposeHeaders, want) {
				t.Errorf("Access-Control-Expose-Headers = %q, missing %q", exposeHeaders, want)
			}
		}
	})

	getCases := []struct {
		name        string
		rangeHeader string
		ifNoneMatch string
		wantStatus  int
	}{
		{name: "full_200", wantStatus: http.StatusOK},
		{name: "range_206", rangeHeader: "bytes=0-1023", wantStatus: http.StatusPartialContent},
		{name: "not_modified_304", ifNoneMatch: etag, wantStatus: http.StatusNotModified},
	}

	for _, tc := range getCases {
		t.Run("cross_origin_get_"+tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/sessions/sess_cors/audio", nil)
			req.Header.Set("Origin", "https://example.com")
			if tc.rangeHeader != "" {
				req.Header.Set("Range", tc.rangeHeader)
			}
			if tc.ifNoneMatch != "" {
				req.Header.Set("If-None-Match", tc.ifNoneMatch)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("GET /audio (%s) status = %d, want %d", tc.name, rec.Code, tc.wantStatus)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://example.com" {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "https://example.com")
			}
			exposeHeaders := rec.Header().Get("Access-Control-Expose-Headers")
			for _, want := range []string{"Accept-Ranges", "Content-Range", "Content-Length", "ETag"} {
				if !strings.Contains(exposeHeaders, want) {
					t.Errorf("Access-Control-Expose-Headers = %q, missing %q", exposeHeaders, want)
				}
			}
			if !hasVaryToken(rec.Header(), "Origin") {
				t.Errorf("Vary = %v, missing Origin", rec.Header().Values("Vary"))
			}
			if !hasVaryToken(rec.Header(), "Authorization") {
				t.Errorf("Vary = %v, missing Authorization", rec.Header().Values("Vary"))
			}
		})
	}
}

func BenchmarkHandleDownloadAudio(b *testing.B) {
	ctx := context.Background()
	// 1 MB WAV payload to represent realistic audio download vs seek vs cache hit.
	wav, hash := makeDistinctWAVPayload(1 << 20)
	etag := fmt.Sprintf("%q", hash)

	store := NewMemoryStore()
	backing := &NoopAudioStore{}
	benchAudioURL, err := backing.UploadWAV(ctx, "bench_audio", wav)
	if err != nil {
		b.Fatalf("UploadWAV failed: %v", err)
	}
	if err := store.SaveSession(ctx, &Session{
		ID:          "bench_audio",
		OwnerUID:    "dev-user-uid",
		Status:      StatusCompleted,
		AudioURL:    benchAudioURL,
		AudioSHA256: hash,
		AudioBytes:  int64(len(wav)),
		CreatedAt:   time.Now().UTC(),
	}); err != nil {
		b.Fatalf("SaveSession failed: %v", err)
	}

	b.Run("Full200", func(b *testing.B) {
		audioStore := &countingAudioStore{AudioStore: backing}
		handler := newAudioTestHandler(b, store, audioStore)
		var totalBytes int64
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/sessions/bench_audio/audio", nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("status = %d, want 200", rec.Code)
			}
			totalBytes += int64(rec.Body.Len())
		}
		b.StopTimer()
		b.ReportMetric(float64(totalBytes)/float64(b.N), "resp_bytes/op")
		b.ReportMetric(float64(audioStore.fullCalls.Load()+audioStore.rangeCalls.Load())/float64(b.N), "store_reads/op")
	})

	b.Run("Range206_64KB", func(b *testing.B) {
		audioStore := &countingAudioStore{AudioStore: backing}
		handler := newAudioTestHandler(b, store, audioStore)
		var totalBytes int64
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/sessions/bench_audio/audio", nil)
			req.Header.Set("Range", "bytes=65536-131071")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusPartialContent {
				b.Fatalf("status = %d, want 206", rec.Code)
			}
			totalBytes += int64(rec.Body.Len())
		}
		b.StopTimer()
		b.ReportMetric(float64(totalBytes)/float64(b.N), "resp_bytes/op")
		b.ReportMetric(float64(audioStore.fullCalls.Load()+audioStore.rangeCalls.Load())/float64(b.N), "store_reads/op")
	})

	b.Run("ETag304_CacheHit", func(b *testing.B) {
		audioStore := &countingAudioStore{AudioStore: backing}
		handler := newAudioTestHandler(b, store, audioStore)
		var totalBytes int64
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/sessions/bench_audio/audio", nil)
			req.Header.Set("If-None-Match", etag)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotModified {
				b.Fatalf("status = %d, want 304", rec.Code)
			}
			totalBytes += int64(rec.Body.Len())
		}
		b.StopTimer()
		b.ReportMetric(float64(totalBytes)/float64(b.N), "resp_bytes/op")
		b.ReportMetric(float64(audioStore.fullCalls.Load()+audioStore.rangeCalls.Load())/float64(b.N), "store_reads/op")
	})
}
