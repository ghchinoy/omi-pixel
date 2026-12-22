package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/oauth2"
	"omi-pixel-service/web"
)

func TestResolveDuplicateRejectsOversizedArrays(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	for _, id := range []string{"check-s1", "check-s2", "check-s3"} {
		if err := store.SaveSession(ctx, &Session{
			ID:        id,
			OwnerUID:  "dev-user-uid",
			Status:    StatusCompleted,
			StartedAt: time.Now().UTC(),
		}); err != nil {
			t.Fatalf("SaveSession(%s) failed: %v", id, err)
		}
	}

	server := NewServer(store, &NoopAudioStore{}, nil, nil, nil, nil, web.DefaultWebConfig)
	handler := server.protectedRoutes()

	t.Run("oversized keep_ids returns 400 and leaves duplicate_dismissed_ids unchanged", func(t *testing.T) {
		ids := make([]string, 0, 502)
		ids = append(ids, "check-s1", "check-s2")
		for i := range 500 {
			ids = append(ids, fmt.Sprintf("inert-id-%04d", i))
		}
		payload, err := json.Marshal(map[string]any{
			"keep_ids":   ids,
			"delete_ids": []string{},
		})
		if err != nil {
			t.Fatalf("json.Marshal failed: %v", err)
		}

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(payload))
		req = req.WithContext(ContextWithCaller(req.Context(), "dev-user-uid", "dev@example.com", "admin"))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d (body=%q)", rec.Code, http.StatusBadRequest, rec.Body.String())
		}

		for _, id := range []string{"check-s1", "check-s2"} {
			sess, err := store.GetSession(ctx, id)
			if err != nil {
				t.Fatalf("GetSession(%s) failed: %v", id, err)
			}
			if len(sess.DuplicateDismissedIDs) != 0 {
				t.Fatalf("%s DuplicateDismissedIDs = %v, want empty", id, sess.DuplicateDismissedIDs)
			}
		}
	})

	t.Run("oversized delete_ids returns 400 and does not delete sessions", func(t *testing.T) {
		ids := make([]string, 0, defaultMaxResolveDuplicateIDs+1)
		ids = append(ids, "check-s1")
		for i := range defaultMaxResolveDuplicateIDs {
			ids = append(ids, fmt.Sprintf("del-inert-%04d", i))
		}
		payload, _ := json.Marshal(map[string]any{
			"keep_ids":   []string{},
			"delete_ids": ids,
		})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(payload))
		req = req.WithContext(ContextWithCaller(req.Context(), "dev-user-uid", "dev@example.com", "admin"))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d (body=%q)", rec.Code, http.StatusBadRequest, rec.Body.String())
		}

		if _, err := store.GetSession(ctx, "check-s1"); err != nil {
			t.Fatalf("check-s1 should still exist after rejected delete_ids, got err: %v", err)
		}
	})

	t.Run("duplicate-padded keep_ids exceeding cap is rejected before dedup", func(t *testing.T) {
		ids := make([]string, defaultMaxResolveDuplicateIDs+1)
		for i := range ids {
			ids[i] = "check-s1"
		}
		payload, _ := json.Marshal(map[string]any{
			"keep_ids":   ids,
			"delete_ids": []string{},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(payload))
		req = req.WithContext(ContextWithCaller(req.Context(), "dev-user-uid", "dev@example.com", "admin"))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d (body=%q)", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})

	t.Run("custom SetMaxResolveDuplicateIDs cap is respected", func(t *testing.T) {
		customServer := NewServer(store, &NoopAudioStore{}, nil, nil, nil, nil, web.DefaultWebConfig)
		customServer.SetMaxResolveDuplicateIDs(2)
		customHandler := customServer.protectedRoutes()

		overPayload := []byte(`{"keep_ids":["check-s1","check-s2","check-s3"],"delete_ids":[]}`)
		reqOver := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(overPayload))
		reqOver = reqOver.WithContext(ContextWithCaller(reqOver.Context(), "dev-user-uid", "dev@example.com", "admin"))
		recOver := httptest.NewRecorder()
		customHandler.ServeHTTP(recOver, reqOver)
		if recOver.Code != http.StatusBadRequest {
			t.Fatalf("over-cap status = %d, want %d", recOver.Code, http.StatusBadRequest)
		}

		okPayload := []byte(`{"keep_ids":["check-s1","check-s2"],"delete_ids":[]}`)
		reqOK := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(okPayload))
		reqOK = reqOK.WithContext(ContextWithCaller(reqOK.Context(), "dev-user-uid", "dev@example.com", "admin"))
		recOK := httptest.NewRecorder()
		customHandler.ServeHTTP(recOK, reqOK)
		if recOK.Code != http.StatusOK {
			t.Fatalf("at-cap status = %d, want %d (body=%q)", recOK.Code, http.StatusOK, recOK.Body.String())
		}
	})
}

func TestResolveDuplicateSetDeduplication(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	if err := store.SaveSession(ctx, &Session{
		ID:                    "dedup-1",
		OwnerUID:              "dev-user-uid",
		Status:                StatusCompleted,
		StartedAt:             time.Now().UTC(),
		DuplicateDismissedIDs: []string{"dedup-2", "already-dismissed"},
	}); err != nil {
		t.Fatalf("SaveSession(dedup-1) failed: %v", err)
	}
	for _, id := range []string{"dedup-2", "dedup-3"} {
		if err := store.SaveSession(ctx, &Session{
			ID:        id,
			OwnerUID:  "dev-user-uid",
			Status:    StatusCompleted,
			StartedAt: time.Now().UTC(),
		}); err != nil {
			t.Fatalf("SaveSession(%s) failed: %v", id, err)
		}
	}

	server := NewServer(store, &NoopAudioStore{}, nil, nil, nil, nil, web.DefaultWebConfig)
	handler := server.protectedRoutes()

	payload := []byte(`{"keep_ids":["dedup-1","dedup-2","dedup-3","dedup-2"],"delete_ids":[]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(payload))
	req = req.WithContext(ContextWithCaller(req.Context(), "dev-user-uid", "dev@example.com", "admin"))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body=%q)", rec.Code, http.StatusOK, rec.Body.String())
	}

	s1, err := store.GetSession(ctx, "dedup-1")
	if err != nil {
		t.Fatalf("GetSession(dedup-1) failed: %v", err)
	}
	wantS1 := []string{"dedup-2", "already-dismissed", "dedup-3"}
	if !slices.Equal(s1.DuplicateDismissedIDs, wantS1) {
		t.Fatalf("dedup-1 DuplicateDismissedIDs = %v, want %v", s1.DuplicateDismissedIDs, wantS1)
	}

	s2, err := store.GetSession(ctx, "dedup-2")
	if err != nil {
		t.Fatalf("GetSession(dedup-2) failed: %v", err)
	}
	wantS2 := []string{"dedup-1", "dedup-3"}
	if !slices.Equal(s2.DuplicateDismissedIDs, wantS2) {
		t.Fatalf("dedup-2 DuplicateDismissedIDs = %v, want %v", s2.DuplicateDismissedIDs, wantS2)
	}
}

func TestAsyncSemaphoreUploadAndReprocess(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	wav := buildPCM16WAV(make([]byte, 3200), 16000, 1)

	// Audio store that returns wav on DownloadWAV for reprocess tests.
	audioStore := &memAudioStore{
		files: map[string][]byte{
			"reproc-blocked": wav,
			"reproc-ok":      wav,
		},
	}

	for _, id := range []string{"upload-1", "upload-blocked", "reproc-blocked", "reproc-ok"} {
		if err := store.SaveSession(ctx, &Session{
			ID:        id,
			OwnerUID:  "dev-user-uid",
			Status:    StatusFailed,
			StartedAt: time.Now().UTC(),
		}); err != nil {
			t.Fatalf("SaveSession(%s) failed: %v", id, err)
		}
	}

	diarizeStarted := make(chan struct{}, 4)
	releaseDiarize := make(chan struct{})

	gemini := NewGeminiClient(newTestVertexAuth(), "test-proj", "global", "gemini-transcribe-1", "gemini-3.5-flash-lite", "gemini-4-hydrogen")
	gemini.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			url := req.URL.String()
			switch {
			case strings.Contains(url, "/interactions"):
				diarizeStarted <- struct{}{}
				<-releaseDiarize
				return newJSONHTTPResponse(http.StatusOK, mockInteractionsDiarizeJSON()), nil
			case strings.Contains(url, "gemini-3.5-flash-lite"):
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Async Cap Title")), nil
			case strings.Contains(url, "gemini-4-hydrogen"):
				return newJSONHTTPResponse(http.StatusOK, mockGenerateTextJSON("Async Cap Summary")), nil
			default:
				return nil, fmt.Errorf("unexpected URL: %s", url)
			}
		}),
	}

	server := NewServer(store, audioStore, gemini, nil, nil, nil, web.DefaultWebConfig)
	server.SetMaxAsyncJobs(1)
	handler := server.protectedRoutes()

	// 1. First async upload acquires the single slot and returns 202.
	req1 := httptest.NewRequest(http.MethodPost, "/api/sessions/upload-1/audio?async=true&summary=false", bytes.NewReader(wav))
	req1 = req1.WithContext(ContextWithCaller(req1.Context(), "dev-user-uid", "dev@example.com", "admin"))
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusAccepted {
		t.Fatalf("first async upload status = %d, want %d (body=%q)", rec1.Code, http.StatusAccepted, rec1.Body.String())
	}

	select {
	case <-diarizeStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for first async diarization job to start")
	}

	// 2. Second concurrent async upload is rejected with 429 and does NOT mutate session state.
	req2 := httptest.NewRequest(http.MethodPost, "/api/sessions/upload-blocked/audio?async=true&summary=false", bytes.NewReader(wav))
	req2 = req2.WithContext(ContextWithCaller(req2.Context(), "dev-user-uid", "dev@example.com", "admin"))
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("saturated async upload status = %d, want %d (body=%q)", rec2.Code, http.StatusTooManyRequests, rec2.Body.String())
	}
	if rec2.Header().Get("Retry-After") == "" {
		t.Error("expected Retry-After header on 429 response")
	}
	blockedUploadSess, err := store.GetSession(ctx, "upload-blocked")
	if err != nil {
		t.Fatalf("GetSession(upload-blocked) failed: %v", err)
	}
	if blockedUploadSess.Status != StatusFailed {
		t.Fatalf("upload-blocked status mutated to %q, want %q", blockedUploadSess.Status, StatusFailed)
	}

	// 3. Concurrent async reprocess shares the same semaphore and is also rejected with 429 without mutating state.
	req3 := httptest.NewRequest(http.MethodPost, "/api/sessions/reproc-blocked/reprocess?async=true&summary=false", nil)
	req3 = req3.WithContext(ContextWithCaller(req3.Context(), "dev-user-uid", "dev@example.com", "admin"))
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusTooManyRequests {
		t.Fatalf("saturated async reprocess status = %d, want %d (body=%q)", rec3.Code, http.StatusTooManyRequests, rec3.Body.String())
	}
	blockedReprocSess, err := store.GetSession(ctx, "reproc-blocked")
	if err != nil {
		t.Fatalf("GetSession(reproc-blocked) failed: %v", err)
	}
	if blockedReprocSess.Status != StatusFailed {
		t.Fatalf("reproc-blocked status mutated to %q, want %q", blockedReprocSess.Status, StatusFailed)
	}

	// 4. Release the first job; once finished, the slot must be freed.
	close(releaseDiarize)
	server.WaitForBackgroundJobs()

	// 5. Verify an early validation error on async upload releases the slot immediately.
	reqBad := httptest.NewRequest(http.MethodPost, "/api/sessions/upload-blocked/audio?async=true", bytes.NewReader([]byte("too-short")))
	reqBad = reqBad.WithContext(ContextWithCaller(reqBad.Context(), "dev-user-uid", "dev@example.com", "admin"))
	recBad := httptest.NewRecorder()
	handler.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("invalid wav async upload status = %d, want %d", recBad.Code, http.StatusBadRequest)
	}

	// 6. Now async reprocess succeeds with 202.
	req4 := httptest.NewRequest(http.MethodPost, "/api/sessions/reproc-ok/reprocess?async=true&summary=false", nil)
	req4 = req4.WithContext(ContextWithCaller(req4.Context(), "dev-user-uid", "dev@example.com", "admin"))
	rec4 := httptest.NewRecorder()
	handler.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusAccepted {
		t.Fatalf("post-release async reprocess status = %d, want %d (body=%q)", rec4.Code, http.StatusAccepted, rec4.Body.String())
	}
	server.WaitForBackgroundJobs()
}

type memAudioStore struct {
	NoopAudioStore
	files map[string][]byte
}

func (m *memAudioStore) DownloadWAV(_ context.Context, sessionID string) (io.ReadCloser, int64, error) {
	b, ok := m.files[sessionID]
	if !ok {
		return nil, 0, fmt.Errorf("audio not found: %s", sessionID)
	}
	return io.NopCloser(bytes.NewReader(b)), int64(len(b)), nil
}

func TestLiveProxySemaphoreRejectsExcessConnections(t *testing.T) {
	ctx := t.Context()
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer func() { _ = conn.Close(websocket.StatusNormalClosure, "done") }()

		if _, _, err := conn.Read(r.Context()); err != nil {
			return
		}
		if err := conn.Write(r.Context(), websocket.MessageText, []byte(`{"setupComplete":{"sessionId":"vertex-cap-test"}}`)); err != nil {
			return
		}
		for {
			if _, _, err := conn.Read(r.Context()); err != nil {
				return
			}
		}
	}))
	defer mockUpstream.Close()

	store := NewMemoryStore()
	vertexAuth := &VertexAuth{
		tokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-vertex-token"}),
	}
	liveProxy := NewLiveProxy(vertexAuth, "test-proj", "us", "gemini-transcribe-live-1")
	liveProxy.upstreamURL = "ws" + strings.TrimPrefix(mockUpstream.URL, "http")
	liveProxy.SetPersistence(store, &NoopAudioStore{})
	liveProxy.orphanGracePeriod = 10 * time.Millisecond
	liveProxy.SetMaxLiveSessions(1)

	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	server := NewServer(store, &NoopAudioStore{}, nil, liveProxy, auth, nil, web.DefaultWebConfig)
	handlerDone := make(chan struct{}, 2)
	baseHandler := server.Routes()
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if r.URL.Path == "/api/live" {
				handlerDone <- struct{}{}
			}
		}()
		baseHandler.ServeHTTP(w, r)
	}))
	defer proxySrv.Close()

	wsURL := "ws" + strings.TrimPrefix(proxySrv.URL, "http") + "/api/live"

	// 1. First client acquires the single live session slot and receives "ready".
	conn1, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("first websocket.Dial failed: %v", err)
	}
	_, readyData, err := conn1.Read(ctx)
	if err != nil {
		t.Fatalf("conn1.Read(ready) failed: %v", err)
	}
	if !bytes.Contains(readyData, []byte(`"ready"`)) {
		t.Fatalf("unexpected first event: %s", string(readyData))
	}

	// 2. Second concurrent client is rejected with HTTP 429 before WebSocket upgrade.
	_, resp2, err := websocket.Dial(ctx, wsURL, nil)
	if err == nil {
		t.Fatal("expected second concurrent websocket.Dial to be rejected when semaphore is full")
	}
	if resp2 == nil || resp2.StatusCode != http.StatusTooManyRequests {
		var status int
		if resp2 != nil {
			status = resp2.StatusCode
		}
		t.Fatalf("second dial HTTP status = %d, want %d (err=%v)", status, http.StatusTooManyRequests, err)
	}
	// Drain the rejected handler's done signal.
	<-handlerDone

	// 3. Close the first connection and wait for its handler to exit and release the slot.
	_ = conn1.Close(websocket.StatusNormalClosure, "bye")
	select {
	case <-handlerDone:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for first live handler to release semaphore")
	}

	// 4. Subsequent connection succeeds once the slot is released.
	conn3, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("third websocket.Dial after release failed: %v", err)
	}
	_, readyData3, err := conn3.Read(ctx)
	if err != nil {
		t.Fatalf("conn3.Read(ready) failed: %v", err)
	}
	if !bytes.Contains(readyData3, []byte(`"ready"`)) {
		t.Fatalf("unexpected third event: %s", string(readyData3))
	}
	_ = conn3.Close(websocket.StatusNormalClosure, "bye")
	select {
	case <-handlerDone:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for third live handler to finish")
	}
}

func TestLiveProxySameSessionReconnectAvoidsSelfLockout(t *testing.T) {
	ctx := t.Context()
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer func() { _ = conn.Close(websocket.StatusNormalClosure, "done") }()

		if _, _, err := conn.Read(r.Context()); err != nil {
			return
		}
		if err := conn.Write(r.Context(), websocket.MessageText, []byte(`{"setupComplete":{"sessionId":"vertex-rotate-test"}}`)); err != nil {
			return
		}
		for {
			if _, _, err := conn.Read(r.Context()); err != nil {
				return
			}
		}
	}))
	defer mockUpstream.Close()

	store := NewMemoryStore()
	if err := store.SaveSession(ctx, &Session{
		ID:        "sess-rotate",
		OwnerUID:  "dev-user-uid",
		Status:    StatusRecording,
		StartedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("SaveSession(sess-rotate) failed: %v", err)
	}

	vertexAuth := &VertexAuth{
		tokenSource: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "test-vertex-token"}),
	}
	liveProxy := NewLiveProxy(vertexAuth, "test-proj", "us", "gemini-transcribe-live-1")
	liveProxy.upstreamURL = "ws" + strings.TrimPrefix(mockUpstream.URL, "http")
	liveProxy.SetPersistence(store, &NoopAudioStore{})
	liveProxy.orphanGracePeriod = 5 * time.Second
	liveProxy.SetMaxLiveSessions(1)

	auth, err := NewAuthenticator(ctx, "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	server := NewServer(store, &NoopAudioStore{}, nil, liveProxy, auth, nil, web.DefaultWebConfig)
	handlerDone := make(chan struct{}, 8)
	baseHandler := server.Routes()
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if r.URL.Path == "/api/live" {
				handlerDone <- struct{}{}
			}
		}()
		baseHandler.ServeHTTP(w, r)
	}))
	defer proxySrv.Close()

	wsURL := "ws" + strings.TrimPrefix(proxySrv.URL, "http") + "/api/live?session=sess-rotate"
	otherWSURL := "ws" + strings.TrimPrefix(proxySrv.URL, "http") + "/api/live?session=sess-other"

	dialAndExpectReady := func(t *testing.T, url string) *websocket.Conn {
		t.Helper()
		conn, resp, err := websocket.Dial(ctx, url, nil)
		if err != nil {
			var status int
			if resp != nil {
				status = resp.StatusCode
			}
			t.Fatalf("websocket.Dial(%s) failed (status=%d): %v", url, status, err)
		}
		_, readyData, err := conn.Read(ctx)
		if err != nil {
			_ = conn.Close(websocket.StatusNormalClosure, "read failed")
			t.Fatalf("conn.Read(ready) failed: %v", err)
		}
		if !bytes.Contains(readyData, []byte(`"ready"`)) {
			_ = conn.Close(websocket.StatusNormalClosure, "unexpected event")
			t.Fatalf("unexpected ready event: %s", string(readyData))
		}
		return conn
	}

	// 1. Connect conn1 for sess-rotate, send a PCM audio frame, then disconnect and
	// immediately reconnect conn2 with the same session (9-minute rotation path).
	conn1 := dialAndExpectReady(t, wsURL)
	if err := conn1.Write(ctx, websocket.MessageText, []byte(`{"audio":"AAAA","mimeType":"audio/pcm;rate=16000"}`)); err != nil {
		t.Fatalf("conn1.Write audio failed: %v", err)
	}
	_ = conn1.Close(websocket.StatusNormalClosure, "rotate")

	reconnectStart := time.Now()
	conn2 := dialAndExpectReady(t, wsURL)
	if elapsed := time.Since(reconnectStart); elapsed >= 500*time.Millisecond {
		t.Fatalf("immediate same-session reconnect took %s, want < 500ms", elapsed)
	}

	// Ensure conn1's handler exited cleanly (cancelled orphan recovery, did not sleep 5s).
	select {
	case <-handlerDone:
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for conn1 handler to exit after same-session reconnect")
	}

	// Verify sess-rotate was NOT falsely marked StatusFailed.
	sess, err := store.GetSession(ctx, "sess-rotate")
	if err != nil {
		t.Fatalf("GetSession(sess-rotate) failed: %v", err)
	}
	if sess.Status != StatusRecording {
		t.Fatalf("sess-rotate status = %q, want %q", sess.Status, StatusRecording)
	}

	// 2. While conn2 is active, a different session is still rejected with 429 immediately.
	_, respOther, err := websocket.Dial(ctx, otherWSURL, nil)
	if err == nil || respOther == nil || respOther.StatusCode != http.StatusTooManyRequests {
		var status int
		if respOther != nil {
			status = respOther.StatusCode
		}
		t.Fatalf("other session dial status = %d (err=%v), want %d", status, err, http.StatusTooManyRequests)
	}
	<-handlerDone

	// 3. Disconnect conn2, wait until conn2 is explicitly sleeping in orphanGracePeriod
	// (orphanCancel populated), then reconnect conn3 and verify it still succeeds < 500ms.
	_ = conn2.Close(websocket.StatusNormalClosure, "drop")
	deadline := time.Now().Add(1 * time.Second)
	for {
		liveProxy.sessionMu.Lock()
		_, hasWaiter := liveProxy.orphanCancel["sess-rotate"]
		liveProxy.sessionMu.Unlock()
		if hasWaiter {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for conn2 to enter orphanGracePeriod")
		}
		time.Sleep(5 * time.Millisecond)
	}

	reconnectStart2 := time.Now()
	conn3 := dialAndExpectReady(t, wsURL)
	if elapsed := time.Since(reconnectStart2); elapsed >= 500*time.Millisecond {
		t.Fatalf("orphan-wait same-session reconnect took %s, want < 500ms", elapsed)
	}
	select {
	case <-handlerDone:
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for conn2 handler to exit after orphan cancellation")
	}

	sess, err = store.GetSession(ctx, "sess-rotate")
	if err != nil {
		t.Fatalf("GetSession(sess-rotate) failed: %v", err)
	}
	if sess.Status != StatusRecording {
		t.Fatalf("sess-rotate status after orphan-wait reconnect = %q, want %q", sess.Status, StatusRecording)
	}

	// Clean up conn3 without waiting for the full 5s orphan grace period.
	_ = conn3.Close(websocket.StatusNormalClosure, "done")
	cleanupDeadline := time.Now().Add(2 * time.Second)
	for {
		liveProxy.CancelPendingOrphanRecovery("sess-rotate")
		select {
		case <-handlerDone:
			return
		case <-time.After(5 * time.Millisecond):
		}
		if time.Now().After(cleanupDeadline) {
			t.Fatal("timed out waiting for conn3 handler to finish")
		}
	}
}

func TestParsePositiveIntEnv(t *testing.T) {
	t.Setenv("TEST_CAP_ENV_VALID", "12")
	if got := parsePositiveIntEnv("TEST_CAP_ENV_VALID", 4); got != 12 {
		t.Fatalf("valid env = %d, want 12", got)
	}

	t.Setenv("TEST_CAP_ENV_EMPTY", "")
	if got := parsePositiveIntEnv("TEST_CAP_ENV_EMPTY", 4); got != 4 {
		t.Fatalf("empty env = %d, want 4", got)
	}

	t.Setenv("TEST_CAP_ENV_ZERO", "0")
	if got := parsePositiveIntEnv("TEST_CAP_ENV_ZERO", 4); got != 4 {
		t.Fatalf("zero env = %d, want 4", got)
	}

	t.Setenv("TEST_CAP_ENV_NEG", "-5")
	if got := parsePositiveIntEnv("TEST_CAP_ENV_NEG", 4); got != 4 {
		t.Fatalf("negative env = %d, want 4", got)
	}

	t.Setenv("TEST_CAP_ENV_BAD", "not-a-number")
	if got := parsePositiveIntEnv("TEST_CAP_ENV_BAD", 4); got != 4 {
		t.Fatalf("invalid env = %d, want 4", got)
	}
}
