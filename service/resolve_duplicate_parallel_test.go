package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/firestore/apiv1/firestorepb"
	"google.golang.org/api/option"
	"google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	grpcstatus "google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"omi-pixel-service/web"
)

type resolveTestStore struct {
	*MemoryStore

	getDelay    time.Duration
	deleteDelay time.Duration
	saveDelay   time.Duration

	mu              sync.Mutex
	getDelaysByID   map[string]time.Duration
	getErrsByID     map[string]error
	cancelErrsByID  map[string]error
	deleteErrsByID  map[string]error
	saveErrsByID    map[string]error
	getCallsByID    map[string]int
	deleteCallsByID map[string]int
	saveCallsByID   map[string]int

	getInFlight      atomic.Int32
	maxGetInFlight   atomic.Int32
	writeInFlight    *atomic.Int32
	maxWriteInFlight *atomic.Int32
	canceledGets     atomic.Int32

	getCalls    atomic.Int32
	deleteCalls atomic.Int32
	saveCalls   atomic.Int32
}

func newResolveTestStore(getDelay, deleteDelay, saveDelay time.Duration, sharedWriteInFlight, sharedMaxWriteInFlight *atomic.Int32) *resolveTestStore {
	if sharedWriteInFlight == nil {
		sharedWriteInFlight = &atomic.Int32{}
	}
	if sharedMaxWriteInFlight == nil {
		sharedMaxWriteInFlight = &atomic.Int32{}
	}
	return &resolveTestStore{
		MemoryStore:      NewMemoryStore(),
		getDelay:         getDelay,
		deleteDelay:      deleteDelay,
		saveDelay:        saveDelay,
		getDelaysByID:    make(map[string]time.Duration),
		getErrsByID:      make(map[string]error),
		cancelErrsByID:   make(map[string]error),
		deleteErrsByID:   make(map[string]error),
		saveErrsByID:     make(map[string]error),
		getCallsByID:     make(map[string]int),
		deleteCallsByID:  make(map[string]int),
		saveCallsByID:    make(map[string]int),
		writeInFlight:    sharedWriteInFlight,
		maxWriteInFlight: sharedMaxWriteInFlight,
	}
}

func waitDelayCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *resolveTestStore) GetSession(ctx context.Context, id string) (*Session, error) {
	s.getCalls.Add(1)
	s.mu.Lock()
	s.getCallsByID[id]++
	delay := s.getDelay
	if override, ok := s.getDelaysByID[id]; ok {
		delay = override
	}
	injectedErr := s.getErrsByID[id]
	cancelErr := s.cancelErrsByID[id]
	s.mu.Unlock()

	cur := s.getInFlight.Add(1)
	recordMaxAtomic(&s.maxGetInFlight, cur)
	defer s.getInFlight.Add(-1)

	if err := waitDelayCtx(ctx, delay); err != nil {
		s.canceledGets.Add(1)
		if cancelErr != nil {
			return nil, cancelErr
		}
		return nil, err
	}
	if injectedErr != nil {
		return nil, injectedErr
	}
	return s.MemoryStore.GetSession(ctx, id)
}

func (s *resolveTestStore) DeleteSession(ctx context.Context, id string) error {
	s.deleteCalls.Add(1)
	s.mu.Lock()
	s.deleteCallsByID[id]++
	injectedErr := s.deleteErrsByID[id]
	s.mu.Unlock()

	cur := s.writeInFlight.Add(1)
	recordMaxAtomic(s.maxWriteInFlight, cur)
	defer s.writeInFlight.Add(-1)

	if err := waitDelayCtx(ctx, s.deleteDelay); err != nil {
		return err
	}
	if injectedErr != nil {
		return injectedErr
	}
	return s.MemoryStore.DeleteSession(ctx, id)
}

func (s *resolveTestStore) SaveSession(ctx context.Context, session *Session) error {
	s.saveCalls.Add(1)
	s.mu.Lock()
	s.saveCallsByID[session.ID]++
	injectedErr := s.saveErrsByID[session.ID]
	s.mu.Unlock()

	cur := s.writeInFlight.Add(1)
	recordMaxAtomic(s.maxWriteInFlight, cur)
	defer s.writeInFlight.Add(-1)

	if err := waitDelayCtx(ctx, s.saveDelay); err != nil {
		return err
	}
	if injectedErr != nil {
		return injectedErr
	}
	return s.MemoryStore.SaveSession(ctx, session)
}

type resolveTestAudioStore struct {
	*NoopAudioStore

	deleteDelay      time.Duration
	mu               sync.Mutex
	deleteErrsByID   map[string]error
	deleteCallsByID  map[string]int
	deleteCalls      atomic.Int32
	writeInFlight    *atomic.Int32
	maxWriteInFlight *atomic.Int32
}

func newResolveTestAudioStore(deleteDelay time.Duration, sharedWriteInFlight, sharedMaxWriteInFlight *atomic.Int32) *resolveTestAudioStore {
	if sharedWriteInFlight == nil {
		sharedWriteInFlight = &atomic.Int32{}
	}
	if sharedMaxWriteInFlight == nil {
		sharedMaxWriteInFlight = &atomic.Int32{}
	}
	return &resolveTestAudioStore{
		NoopAudioStore:   &NoopAudioStore{},
		deleteDelay:      deleteDelay,
		deleteErrsByID:   make(map[string]error),
		deleteCallsByID:  make(map[string]int),
		writeInFlight:    sharedWriteInFlight,
		maxWriteInFlight: sharedMaxWriteInFlight,
	}
}

func (a *resolveTestAudioStore) DeleteWAV(ctx context.Context, sessionID string) error {
	a.deleteCalls.Add(1)
	a.mu.Lock()
	a.deleteCallsByID[sessionID]++
	injectedErr := a.deleteErrsByID[sessionID]
	a.mu.Unlock()

	cur := a.writeInFlight.Add(1)
	recordMaxAtomic(a.maxWriteInFlight, cur)
	defer a.writeInFlight.Add(-1)

	if err := waitDelayCtx(ctx, a.deleteDelay); err != nil {
		return err
	}
	if injectedErr != nil {
		return injectedErr
	}
	return a.NoopAudioStore.DeleteWAV(ctx, sessionID)
}

func (a *resolveTestAudioStore) Close() error { return nil }

func newResolveTestServer(t testing.TB, store Store, audioStore AudioStore) http.Handler {
	t.Helper()
	auth, err := NewAuthenticator(context.Background(), "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator failed: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates failed: %v", err)
	}
	server := NewServer(store, audioStore, nil, nil, auth, spaTmpl, web.DefaultWebConfig)
	return server.Routes()
}

func TestHandleResolveDuplicate_ParallelWavesAndBoundedConcurrency(t *testing.T) {
	const (
		numDelete = 10
		numKeep   = 2
		rpcDelay  = 25 * time.Millisecond
	)

	ctx := t.Context()
	var writeInFlight, maxWriteInFlight atomic.Int32
	store := newResolveTestStore(rpcDelay, rpcDelay, rpcDelay, &writeInFlight, &maxWriteInFlight)
	audioStore := newResolveTestAudioStore(rpcDelay, &writeInFlight, &maxWriteInFlight)
	handler := newResolveTestServer(t, store, audioStore)

	wav := buildPCM16WAV(make([]byte, 320), 16000, 1)
	deleteIDs := make([]string, 0, numDelete)
	for i := range numDelete {
		id := fmt.Sprintf("del_%02d", i)
		deleteIDs = append(deleteIDs, id)
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:       id,
			OwnerUID: "dev-user-uid",
			Status:   StatusCompleted,
			HasAudio: true,
		})
		_, _ = audioStore.UploadWAV(ctx, id, wav)
	}
	keepIDs := make([]string, 0, numKeep)
	for i := range numKeep {
		id := fmt.Sprintf("keep_%02d", i)
		keepIDs = append(keepIDs, id)
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:          id,
			OwnerUID:    "dev-user-uid",
			Status:      StatusCompleted,
			HasAudio:    true,
			DuplicateOf: deleteIDs[0],
		})
	}

	payload, _ := json.Marshal(map[string]any{
		"keep_ids":   keepIDs,
		"delete_ids": deleteIDs,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	start := time.Now()
	handler.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var resp struct {
		Kept    []string `json:"kept"`
		Deleted []string `json:"deleted"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !slices.Equal(resp.Kept, keepIDs) {
		t.Errorf("kept = %v, want %v", resp.Kept, keepIDs)
	}
	if !slices.Equal(resp.Deleted, deleteIDs) {
		t.Errorf("deleted = %v, want %v", resp.Deleted, deleteIDs)
	}

	// Verify overlapping in-flight calls and bounded concurrency in both waves.
	if got := store.maxGetInFlight.Load(); got < 2 || got > resolveDuplicateMaxConcurrency {
		t.Errorf("Phase 1 maxGetInFlight = %d, want in [2, %d]", got, resolveDuplicateMaxConcurrency)
	}
	if got := maxWriteInFlight.Load(); got < 2 || got > resolveDuplicateMaxConcurrency {
		t.Errorf("Phase 2 maxWriteInFlight = %d, want in [2, %d]", got, resolveDuplicateMaxConcurrency)
	}

	// Sequential baseline for 12 GetSession + 10 DeleteSession + 10 DeleteWAV + 2 SaveSession = 34 * 25ms = 850ms.
	// With concurrency 8, Phase 1 takes 2 batches (50ms) and Phase 2 takes 3 batches (75ms) -> ~125ms.
	sequentialBaseline := time.Duration(numDelete+numKeep+numDelete*2+numKeep) * rpcDelay
	if elapsed >= sequentialBaseline/2 {
		t.Errorf("elapsed = %v, expected well below sequential baseline %v (calls may have serialized)", elapsed, sequentialBaseline)
	}

	// Verify all deletes and WAV deletions completed before 200 OK.
	for _, id := range deleteIDs {
		if _, err := store.MemoryStore.GetSession(ctx, id); err == nil {
			t.Errorf("expected session %s to be deleted", id)
		}
		if _, _, err := audioStore.DownloadWAV(ctx, id); err == nil {
			t.Errorf("expected WAV for %s to be deleted before response", id)
		}
	}
	for _, id := range keepIDs {
		sess, err := store.MemoryStore.GetSession(ctx, id)
		if err != nil {
			t.Fatalf("expected kept session %s to exist: %v", id, err)
		}
		if sess.DuplicateOf != "" {
			t.Errorf("kept session %s DuplicateOf = %q, want empty", id, sess.DuplicateOf)
		}
		for _, other := range keepIDs {
			if other != id && !slices.Contains(sess.DuplicateDismissedIDs, other) {
				t.Errorf("kept session %s missing dismissed ID %s: %v", id, other, sess.DuplicateDismissedIDs)
			}
		}
	}
}

func TestHandleResolveDuplicate_DeduplicatesIDsPreservingOrder(t *testing.T) {
	ctx := t.Context()
	store := newResolveTestStore(0, 0, 0, nil, nil)
	audioStore := newResolveTestAudioStore(0, nil, nil)
	handler := newResolveTestServer(t, store, audioStore)

	for _, id := range []string{"del_2", "del_1", "keep_2", "keep_1"} {
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:          id,
			OwnerUID:    "dev-user-uid",
			Status:      StatusCompleted,
			DuplicateOf: "del_2",
		})
	}

	body := []byte(`{"delete_ids":["del_2","del_1","del_2"],"keep_ids":["keep_2","keep_1","keep_2"]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	var resp struct {
		Kept    []string `json:"kept"`
		Deleted []string `json:"deleted"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !slices.Equal(resp.Deleted, []string{"del_2", "del_1"}) {
		t.Errorf("deleted = %v, want [del_2 del_1]", resp.Deleted)
	}
	if !slices.Equal(resp.Kept, []string{"keep_2", "keep_1"}) {
		t.Errorf("kept = %v, want [keep_2 keep_1]", resp.Kept)
	}
	if store.getCalls.Load() != 4 {
		t.Errorf("getCalls = %d, want 4 (deduplicated)", store.getCalls.Load())
	}
	if store.deleteCalls.Load() != 2 {
		t.Errorf("deleteCalls = %d, want 2 (deduplicated)", store.deleteCalls.Load())
	}
	if audioStore.deleteCalls.Load() != 2 {
		t.Errorf("audio deleteCalls = %d, want 2 (deduplicated)", audioStore.deleteCalls.Load())
	}
	if store.saveCalls.Load() != 2 {
		t.Errorf("saveCalls = %d, want 2 (deduplicated)", store.saveCalls.Load())
	}
}

func withTestCaller(req *http.Request, uid, email, role string) *http.Request {
	return req.WithContext(ContextWithCaller(req.Context(), uid, email, role))
}

func TestHandleResolveDuplicate_FailFastAuthAndCancellation(t *testing.T) {
	t.Run("deterministic_input_order_precedence_and_anti_enumeration", func(t *testing.T) {
		ctx := t.Context()
		store := newResolveTestStore(0, 0, 0, nil, nil)
		audioStore := newResolveTestAudioStore(0, nil, nil)
		server := NewServer(store, audioStore, nil, nil, nil, nil, web.DefaultWebConfig)
		handler := server.protectedRoutes()

		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "owned_1", OwnerUID: "uid-a", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "unowned_1", OwnerUID: "uid-b", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:         "shared_readonly_1",
			OwnerUID:   "uid-b",
			SharedWith: []string{"a@example.com"},
			Status:     StatusCompleted,
		})

		// Missing and unreadable private sessions both return uniform 404 ("session not found")
		// to prevent cross-user session ID enumeration, while shared read-only sessions return 403 ("forbidden").
		// Input order (delete_ids then keep_ids) deterministically picks the first failure.
		cases := []struct {
			name       string
			payload    string
			wantStatus int
			wantBody   string
		}{
			{
				name:       "missing_before_shared_readonly_returns_404",
				payload:    `{"delete_ids":["missing_1"],"keep_ids":["shared_readonly_1"]}`,
				wantStatus: http.StatusNotFound,
				wantBody:   "session not found",
			},
			{
				name:       "shared_readonly_before_missing_returns_403",
				payload:    `{"delete_ids":["shared_readonly_1"],"keep_ids":["missing_1"]}`,
				wantStatus: http.StatusForbidden,
				wantBody:   "forbidden",
			},
			{
				name:       "owned_then_missing_returns_404",
				payload:    `{"delete_ids":["owned_1"],"keep_ids":["missing_1"]}`,
				wantStatus: http.StatusNotFound,
				wantBody:   "session not found",
			},
			{
				name:       "owned_then_unowned_private_returns_uniform_404",
				payload:    `{"delete_ids":["owned_1"],"keep_ids":["unowned_1"]}`,
				wantStatus: http.StatusNotFound,
				wantBody:   "session not found",
			},
			{
				name:       "owned_then_shared_readonly_returns_403",
				payload:    `{"delete_ids":["owned_1"],"keep_ids":["shared_readonly_1"]}`,
				wantStatus: http.StatusForbidden,
				wantBody:   "forbidden",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				req := withTestCaller(httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader([]byte(tc.payload))), "uid-a", "a@example.com", "member")
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)

				if rec.Code != tc.wantStatus {
					t.Errorf("status = %d, want %d (body: %s)", rec.Code, tc.wantStatus, rec.Body.String())
				}
				if gotBody := strings.TrimSpace(rec.Body.String()); gotBody != tc.wantBody {
					t.Errorf("body = %q, want %q", gotBody, tc.wantBody)
				}
				if store.deleteCalls.Load() != 0 || store.saveCalls.Load() != 0 || audioStore.deleteCalls.Load() != 0 {
					t.Errorf("expected zero writes on Phase 1 failure, got delete=%d save=%d wav=%d",
						store.deleteCalls.Load(), store.saveCalls.Load(), audioStore.deleteCalls.Load())
				}
			})
		}
	})

	t.Run("cancels_slow_sibling_fetches_on_shared_readonly_session", func(t *testing.T) {
		ctx := t.Context()
		store := newResolveTestStore(500*time.Millisecond, 0, 0, nil, nil)
		store.getDelaysByID["shared_readonly_fast"] = 5 * time.Millisecond
		audioStore := newResolveTestAudioStore(0, nil, nil)
		server := NewServer(store, audioStore, nil, nil, nil, nil, web.DefaultWebConfig)
		handler := server.protectedRoutes()

		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "owned_slow_1", OwnerUID: "uid-a", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "owned_slow_2", OwnerUID: "uid-a", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:         "shared_readonly_fast",
			OwnerUID:   "uid-b",
			SharedWith: []string{"a@example.com"},
			Status:     StatusCompleted,
		})

		payload := `{"delete_ids":["owned_slow_1","owned_slow_2"],"keep_ids":["shared_readonly_fast"]}`
		req := withTestCaller(httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader([]byte(payload))), "uid-a", "a@example.com", "member")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		start := time.Now()
		handler.ServeHTTP(rec, req)
		elapsed := time.Since(start)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusForbidden, rec.Body.String())
		}
		if strings.TrimSpace(rec.Body.String()) != "forbidden" {
			t.Errorf("body = %q, want %q", strings.TrimSpace(rec.Body.String()), "forbidden")
		}
		if elapsed >= 250*time.Millisecond {
			t.Errorf("elapsed = %v, want fast cancellation well below 500ms sibling delay", elapsed)
		}
		if store.canceledGets.Load() == 0 {
			t.Errorf("expected at least one sibling GetSession to be canceled")
		}
		if store.deleteCalls.Load() != 0 || store.saveCalls.Load() != 0 || audioStore.deleteCalls.Load() != 0 {
			t.Errorf("expected zero writes on unauthorized request")
		}
	})

	t.Run("grpc_codes_canceled_sibling_not_misclassified_as_404_or_500", func(t *testing.T) {
		ctx := t.Context()
		store := newResolveTestStore(500*time.Millisecond, 0, 0, nil, nil)
		// Simulate FirestoreStore.GetSession returning a wrapped gRPC codes.Canceled error
		// when a later unauthorized session triggers fail-fast cancellation.
		store.cancelErrsByID["owned_slow_1"] = fmt.Errorf("failed to get session owned_slow_1 from firestore: %w", grpcstatus.Error(codes.Canceled, "context canceled"))
		store.cancelErrsByID["owned_slow_2"] = grpcstatus.Error(codes.Canceled, "context canceled")
		store.getDelaysByID["shared_readonly_fast"] = 5 * time.Millisecond
		audioStore := newResolveTestAudioStore(0, nil, nil)
		server := NewServer(store, audioStore, nil, nil, nil, nil, web.DefaultWebConfig)
		handler := server.protectedRoutes()

		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "owned_slow_1", OwnerUID: "uid-a", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "owned_slow_2", OwnerUID: "uid-a", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{
			ID:         "shared_readonly_fast",
			OwnerUID:   "uid-b",
			SharedWith: []string{"a@example.com"},
			Status:     StatusCompleted,
		})

		payload := `{"delete_ids":["owned_slow_1","owned_slow_2"],"keep_ids":["shared_readonly_fast"]}`
		req := withTestCaller(httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader([]byte(payload))), "uid-a", "a@example.com", "member")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusForbidden, rec.Body.String())
		}
		if strings.TrimSpace(rec.Body.String()) != "forbidden" {
			t.Errorf("body = %q, want %q", strings.TrimSpace(rec.Body.String()), "forbidden")
		}
		if store.deleteCalls.Load() != 0 || store.saveCalls.Load() != 0 || audioStore.deleteCalls.Load() != 0 {
			t.Errorf("expected zero writes on unauthorized request")
		}
	})
}

func TestHandleResolveDuplicate_PartialFailureSemantics(t *testing.T) {
	t.Run("delete_wav_error_is_warning_only", func(t *testing.T) {
		ctx := t.Context()
		store := newResolveTestStore(0, 0, 0, nil, nil)
		audioStore := newResolveTestAudioStore(0, nil, nil)
		audioStore.deleteErrsByID["del_1"] = errors.New("gcs timeout")
		handler := newResolveTestServer(t, store, audioStore)

		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "del_1", OwnerUID: "dev-user-uid", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "keep_1", OwnerUID: "dev-user-uid", Status: StatusCompleted, DuplicateOf: "del_1"})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader([]byte(`{"delete_ids":["del_1"],"keep_ids":["keep_1"]}`)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if _, err := store.MemoryStore.GetSession(ctx, "del_1"); err == nil {
			t.Errorf("expected del_1 deleted despite DeleteWAV failure")
		}
	})

	t.Run("delete_session_error_skips_delete_wav_and_returns_sanitized_500", func(t *testing.T) {
		ctx := t.Context()
		store := newResolveTestStore(0, 0, 0, nil, nil)
		store.deleteErrsByID["del_1"] = errors.New("delete boom 1")
		audioStore := newResolveTestAudioStore(0, nil, nil)
		handler := newResolveTestServer(t, store, audioStore)

		wav := buildPCM16WAV(make([]byte, 320), 16000, 1)
		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "del_1", OwnerUID: "dev-user-uid", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "del_2", OwnerUID: "dev-user-uid", Status: StatusCompleted})
		_, _ = audioStore.UploadWAV(ctx, "del_1", wav)
		_, _ = audioStore.UploadWAV(ctx, "del_2", wav)

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader([]byte(`{"delete_ids":["del_1","del_2"],"keep_ids":[]}`)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if gotBody := strings.TrimSpace(rec.Body.String()); gotBody != "failed to delete session" {
			t.Errorf("body = %q, want sanitized %q", gotBody, "failed to delete session")
		}
		// del_1 failed DeleteSession, so its WAV must NOT be deleted.
		audioStore.mu.Lock()
		del1WAVCalls := audioStore.deleteCallsByID["del_1"]
		del2WAVCalls := audioStore.deleteCallsByID["del_2"]
		audioStore.mu.Unlock()
		if del1WAVCalls != 0 {
			t.Errorf("DeleteWAV called %d times for failed del_1, want 0", del1WAVCalls)
		}
		if _, _, err := audioStore.DownloadWAV(ctx, "del_1"); err != nil {
			t.Errorf("expected WAV for failed del_1 to remain intact, got err: %v", err)
		}
		// del_2 succeeded DeleteSession, so its WAV should be deleted.
		if del2WAVCalls != 1 {
			t.Errorf("DeleteWAV called %d times for succeeded del_2, want 1", del2WAVCalls)
		}
	})

	t.Run("save_session_error_returns_sanitized_500", func(t *testing.T) {
		ctx := t.Context()
		store := newResolveTestStore(0, 0, 0, nil, nil)
		store.saveErrsByID["keep_1"] = errors.New("save boom")
		audioStore := newResolveTestAudioStore(0, nil, nil)
		handler := newResolveTestServer(t, store, audioStore)

		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "keep_1", OwnerUID: "dev-user-uid", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "keep_2", OwnerUID: "dev-user-uid", Status: StatusCompleted})

		req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader([]byte(`{"delete_ids":[],"keep_ids":["keep_1","keep_2"]}`)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		if gotBody := strings.TrimSpace(rec.Body.String()); gotBody != "failed to update session" {
			t.Errorf("body = %q, want sanitized %q", gotBody, "failed to update session")
		}
	})
}

func TestHandleDeleteSession_OverlapsDeleteWAVAndDeleteSession(t *testing.T) {
	const (
		storeDelay = 50 * time.Millisecond
		wavDelay   = 60 * time.Millisecond
	)

	t.Run("overlaps_delete_wav_and_delete_session", func(t *testing.T) {
		ctx := t.Context()
		var inFlight, maxInFlight atomic.Int32
		store := newResolveTestStore(0, storeDelay, 0, &inFlight, &maxInFlight)
		audioStore := newResolveTestAudioStore(wavDelay, &inFlight, &maxInFlight)
		handler := newResolveTestServer(t, store, audioStore)

		wav := buildPCM16WAV(make([]byte, 320), 16000, 1)
		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "sess_del_overlap", OwnerUID: "dev-user-uid", Status: StatusCompleted})
		_, _ = audioStore.UploadWAV(ctx, "sess_del_overlap", wav)

		req := httptest.NewRequest(http.MethodDelete, "/api/sessions/sess_del_overlap", nil)
		rec := httptest.NewRecorder()

		start := time.Now()
		handler.ServeHTTP(rec, req)
		elapsed := time.Since(start)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		var resp map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if resp["status"] != "deleted" || resp["id"] != "sess_del_overlap" {
			t.Errorf("response = %v, want status=deleted id=sess_del_overlap", resp)
		}
		if maxInFlight.Load() < 2 {
			t.Errorf("maxInFlight = %d, want >= 2 (DeleteWAV and DeleteSession must overlap)", maxInFlight.Load())
		}
		if elapsed >= storeDelay+wavDelay-15*time.Millisecond {
			t.Errorf("elapsed = %v, want well below serial sum %v", elapsed, storeDelay+wavDelay)
		}
		if _, _, err := audioStore.DownloadWAV(ctx, "sess_del_overlap"); err == nil {
			t.Errorf("expected WAV deleted before 200 OK")
		}
	})

	t.Run("wav_error_is_warning_only_and_store_error_returns_500", func(t *testing.T) {
		ctx := t.Context()
		store := newResolveTestStore(0, 0, 0, nil, nil)
		audioStore := newResolveTestAudioStore(0, nil, nil)
		audioStore.deleteErrsByID["sess_wav_err"] = errors.New("gcs unavailable")
		store.deleteErrsByID["sess_store_err"] = errors.New("firestore unavailable")
		handler := newResolveTestServer(t, store, audioStore)

		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "sess_wav_err", OwnerUID: "dev-user-uid", Status: StatusCompleted})
		_ = store.MemoryStore.SaveSession(ctx, &Session{ID: "sess_store_err", OwnerUID: "dev-user-uid", Status: StatusCompleted})

		rec1 := httptest.NewRecorder()
		handler.ServeHTTP(rec1, httptest.NewRequest(http.MethodDelete, "/api/sessions/sess_wav_err", nil))
		if rec1.Code != http.StatusOK {
			t.Errorf("wav error status = %d, want %d", rec1.Code, http.StatusOK)
		}

		rec2 := httptest.NewRecorder()
		handler.ServeHTTP(rec2, httptest.NewRequest(http.MethodDelete, "/api/sessions/sess_store_err", nil))
		if rec2.Code != http.StatusInternalServerError {
			t.Errorf("store error status = %d, want %d", rec2.Code, http.StatusInternalServerError)
		}
	})
}

// fakeFirestoreDeleteServer implements the minimal Firestore RPCs used by FirestoreStore.DeleteSession.
type fakeFirestoreDeleteServer struct {
	firestorepb.UnimplementedFirestoreServer

	mu              sync.Mutex
	segmentDocNames []string
	batchWriteCalls int
	batchDeletes    [][]string
	commitCalls     int
	commitDeletes   []string
	rpcOrder        []string
	failDocName     string
	failCommit      bool
}

func (f *fakeFirestoreDeleteServer) ListDocuments(_ context.Context, _ *firestorepb.ListDocumentsRequest) (*firestorepb.ListDocumentsResponse, error) {
	f.mu.Lock()
	names := slices.Clone(f.segmentDocNames)
	f.mu.Unlock()

	docs := make([]*firestorepb.Document, len(names))
	for i, name := range names {
		docs[i] = &firestorepb.Document{Name: name}
	}
	return &firestorepb.ListDocumentsResponse{Documents: docs}, nil
}

func (f *fakeFirestoreDeleteServer) BatchWrite(_ context.Context, req *firestorepb.BatchWriteRequest) (*firestorepb.BatchWriteResponse, error) {
	f.mu.Lock()
	f.batchWriteCalls++
	f.rpcOrder = append(f.rpcOrder, "BatchWrite")
	failDoc := f.failDocName
	var deleted []string
	writeResults := make([]*firestorepb.WriteResult, len(req.Writes))
	statuses := make([]*status.Status, len(req.Writes))
	for i, w := range req.Writes {
		docName := w.GetDelete()
		deleted = append(deleted, docName)
		writeResults[i] = &firestorepb.WriteResult{UpdateTime: timestamppb.Now()}
		if failDoc != "" && docName == failDoc {
			statuses[i] = &status.Status{Code: int32(codes.PermissionDenied), Message: "simulated write error"}
		} else {
			statuses[i] = &status.Status{Code: int32(codes.OK)}
		}
	}
	f.batchDeletes = append(f.batchDeletes, deleted)
	f.mu.Unlock()

	return &firestorepb.BatchWriteResponse{
		WriteResults: writeResults,
		Status:       statuses,
	}, nil
}

func (f *fakeFirestoreDeleteServer) Commit(_ context.Context, req *firestorepb.CommitRequest) (*firestorepb.CommitResponse, error) {
	f.mu.Lock()
	f.commitCalls++
	f.rpcOrder = append(f.rpcOrder, "Commit")
	for _, w := range req.Writes {
		if del := w.GetDelete(); del != "" {
			f.commitDeletes = append(f.commitDeletes, del)
		}
	}
	fail := f.failCommit
	f.mu.Unlock()

	if fail {
		return nil, grpcstatus.Error(codes.PermissionDenied, "simulated commit error")
	}
	writeResults := make([]*firestorepb.WriteResult, len(req.Writes))
	for i := range req.Writes {
		writeResults[i] = &firestorepb.WriteResult{UpdateTime: timestamppb.Now()}
	}
	return &firestorepb.CommitResponse{
		CommitTime:   timestamppb.Now(),
		WriteResults: writeResults,
	}, nil
}

func TestFirestoreStore_DeleteSession_DeletesSegmentsBeforeParent(t *testing.T) {
	parentName := "projects/test-proj/databases/(default)/documents/omi_sessions/sess_bw_1"
	seg1Name := parentName + "/segments/00000"
	seg2Name := parentName + "/segments/00001"

	newClient := func(t *testing.T, srv *fakeFirestoreDeleteServer) *FirestoreStore {
		t.Helper()
		lis, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		grpcServer := grpc.NewServer()
		firestorepb.RegisterFirestoreServer(grpcServer, srv)
		go func() { _ = grpcServer.Serve(lis) }()
		t.Cleanup(func() {
			grpcServer.Stop()
			_ = lis.Close()
		})

		conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatalf("grpc.NewClient: %v", err)
		}
		t.Cleanup(func() { _ = conn.Close() })

		client, err := firestore.NewClient(t.Context(), "test-proj", option.WithGRPCConn(conn))
		if err != nil {
			t.Fatalf("firestore.NewClient: %v", err)
		}
		t.Cleanup(func() { _ = client.Close() })

		return &FirestoreStore{client: client}
	}

	t.Run("deletes_segments_in_bulkwriter_then_parent_via_commit", func(t *testing.T) {
		srv := &fakeFirestoreDeleteServer{
			segmentDocNames: []string{seg1Name, seg2Name},
		}
		fs := newClient(t, srv)

		if err := fs.DeleteSession(t.Context(), "sess_bw_1"); err != nil {
			t.Fatalf("DeleteSession failed: %v", err)
		}

		srv.mu.Lock()
		defer srv.mu.Unlock()
		if srv.batchWriteCalls != 1 {
			t.Errorf("batchWriteCalls = %d, want 1", srv.batchWriteCalls)
		}
		wantSegDeletes := []string{seg1Name, seg2Name}
		if len(srv.batchDeletes) != 1 || !slices.Equal(srv.batchDeletes[0], wantSegDeletes) {
			t.Errorf("batchDeletes = %v, want [%v]", srv.batchDeletes, wantSegDeletes)
		}
		if srv.commitCalls != 1 {
			t.Errorf("commitCalls = %d, want 1", srv.commitCalls)
		}
		if !slices.Equal(srv.commitDeletes, []string{parentName}) {
			t.Errorf("commitDeletes = %v, want [%s]", srv.commitDeletes, parentName)
		}
		if !slices.Equal(srv.rpcOrder, []string{"BatchWrite", "Commit"}) {
			t.Errorf("rpcOrder = %v, want [BatchWrite Commit]", srv.rpcOrder)
		}
	})

	t.Run("deletes_parent_directly_when_no_segments", func(t *testing.T) {
		srv := &fakeFirestoreDeleteServer{}
		fs := newClient(t, srv)

		if err := fs.DeleteSession(t.Context(), "sess_bw_1"); err != nil {
			t.Fatalf("DeleteSession failed: %v", err)
		}

		srv.mu.Lock()
		defer srv.mu.Unlock()
		if srv.batchWriteCalls != 0 {
			t.Errorf("batchWriteCalls = %d, want 0 when there are no segments", srv.batchWriteCalls)
		}
		if srv.commitCalls != 1 || !slices.Equal(srv.commitDeletes, []string{parentName}) {
			t.Errorf("commitCalls=%d commitDeletes=%v, want 1 [%s]", srv.commitCalls, srv.commitDeletes, parentName)
		}
	})

	t.Run("preserves_parent_doc_if_segment_delete_fails", func(t *testing.T) {
		srv := &fakeFirestoreDeleteServer{
			segmentDocNames: []string{seg1Name, seg2Name},
			failDocName:     seg2Name,
		}
		fs := newClient(t, srv)

		err := fs.DeleteSession(t.Context(), "sess_bw_1")
		if err == nil || !strings.Contains(err.Error(), "failed to delete segment doc") {
			t.Errorf("DeleteSession err = %v, want segment delete error", err)
		}
		srv.mu.Lock()
		defer srv.mu.Unlock()
		if srv.commitCalls != 0 {
			t.Errorf("commitCalls = %d, want 0 (parent doc must not be deleted if segment delete fails)", srv.commitCalls)
		}
	})

	t.Run("returns_error_if_parent_delete_fails", func(t *testing.T) {
		srv := &fakeFirestoreDeleteServer{
			segmentDocNames: []string{seg1Name},
			failCommit:      true,
		}
		fs := newClient(t, srv)

		err := fs.DeleteSession(t.Context(), "sess_bw_1")
		if err == nil || !strings.Contains(err.Error(), "failed to delete session sess_bw_1") {
			t.Errorf("DeleteSession err = %v, want parent session delete error", err)
		}
	})
}

func BenchmarkResolveDuplicate_D10_K2(b *testing.B) {
	const (
		numDelete = 10
		numKeep   = 2
		rpcDelay  = 5 * time.Millisecond
	)

	seedBatch := func(ctx context.Context, store *resolveTestStore, audioStore *resolveTestAudioStore) ([]string, []string) {
		deleteIDs := make([]string, 0, numDelete)
		for i := range numDelete {
			id := fmt.Sprintf("bench_del_%02d", i)
			deleteIDs = append(deleteIDs, id)
			_ = store.MemoryStore.SaveSession(ctx, &Session{
				ID:       id,
				OwnerUID: "dev-user-uid",
				Status:   StatusCompleted,
				HasAudio: true,
			})
			_, _ = audioStore.UploadWAV(ctx, id, []byte("RIFF"))
		}
		keepIDs := make([]string, 0, numKeep)
		for i := range numKeep {
			id := fmt.Sprintf("bench_keep_%02d", i)
			keepIDs = append(keepIDs, id)
			_ = store.MemoryStore.SaveSession(ctx, &Session{
				ID:          id,
				OwnerUID:    "dev-user-uid",
				Status:      StatusCompleted,
				HasAudio:    true,
				DuplicateOf: deleteIDs[0],
			})
		}
		return deleteIDs, keepIDs
	}

	b.Run("SequentialBaseline", func(b *testing.B) {
		ctx := context.Background()
		store := newResolveTestStore(rpcDelay, rpcDelay, rpcDelay, nil, nil)
		audioStore := newResolveTestAudioStore(rpcDelay, nil, nil)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			deleteIDs, keepIDs := seedBatch(ctx, store, audioStore)
			deleteSet := make(map[string]bool, len(deleteIDs))
			for _, id := range deleteIDs {
				deleteSet[id] = true
			}
			b.StartTimer()

			for _, id := range deleteIDs {
				if _, err := store.GetSession(ctx, id); err != nil {
					b.Fatalf("GetSession(%s): %v", id, err)
				}
			}
			keepSessions := make(map[string]*Session, len(keepIDs))
			for _, id := range keepIDs {
				sess, err := store.GetSession(ctx, id)
				if err != nil {
					b.Fatalf("GetSession(%s): %v", id, err)
				}
				keepSessions[id] = sess
			}
			for _, id := range deleteIDs {
				if err := store.DeleteSession(ctx, id); err != nil {
					b.Fatalf("DeleteSession(%s): %v", id, err)
				}
				_ = audioStore.DeleteWAV(ctx, id)
			}
			for _, id := range keepIDs {
				sess := keepSessions[id]
				sess.DuplicateOf = ""
				for _, otherID := range keepIDs {
					if otherID != id && !slices.Contains(sess.DuplicateDismissedIDs, otherID) {
						sess.DuplicateDismissedIDs = append(sess.DuplicateDismissedIDs, otherID)
					}
				}
				if err := store.SaveSession(ctx, sess); err != nil {
					b.Fatalf("SaveSession(%s): %v", id, err)
				}
			}
		}
	})

	b.Run("ParallelHandler", func(b *testing.B) {
		ctx := context.Background()
		store := newResolveTestStore(rpcDelay, rpcDelay, rpcDelay, nil, nil)
		audioStore := newResolveTestAudioStore(rpcDelay, nil, nil)
		handler := newResolveTestServer(b, store, audioStore)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			deleteIDs, keepIDs := seedBatch(ctx, store, audioStore)
			payload, _ := json.Marshal(map[string]any{
				"keep_ids":   keepIDs,
				"delete_ids": deleteIDs,
			})
			req := httptest.NewRequest(http.MethodPost, "/api/sessions/resolve-duplicate", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			b.StartTimer()

			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				b.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
			}
			_, _ = io.Copy(io.Discard, rec.Body)
		}
	})
}
