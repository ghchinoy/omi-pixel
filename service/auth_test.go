package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"omi-pixel-service/web"
)

type closeTrackingStore struct {
	*MemoryStore
	closed bool
}

func (c *closeTrackingStore) Close() error {
	c.closed = true
	return c.MemoryStore.Close()
}

func TestMemoryStoreIsAuthorizedUser_FailClosed(t *testing.T) {
	ctx := t.Context()

	store := NewMemoryStore()
	for _, email := range []string{"anyone@example.com", "admin@example.com", "", "   "} {
		allowed, err := store.IsAuthorizedUser(ctx, email)
		if err != nil {
			t.Fatalf("NewMemoryStore().IsAuthorizedUser(%q) unexpected error: %v", email, err)
		}
		if allowed {
			t.Errorf("NewMemoryStore().IsAuthorizedUser(%q) = true, want false (fail closed by default)", email)
		}
	}

	var zeroStore MemoryStore
	if allowed, err := zeroStore.IsAuthorizedUser(ctx, "anyone@example.com"); err != nil || allowed {
		t.Errorf("zero-value MemoryStore.IsAuthorizedUser = (%v, %v), want (false, nil)", allowed, err)
	}

	// Explicit allowlist entry works with case/whitespace normalization
	store.SetAuthorizedUser("  Allowed@Example.com ", true)
	if allowed, err := store.IsAuthorizedUser(ctx, "allowed@example.com"); err != nil || !allowed {
		t.Errorf("IsAuthorizedUser(allowed@example.com) = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := store.IsAuthorizedUser(ctx, "ALLOWED@EXAMPLE.COM"); err != nil || !allowed {
		t.Errorf("IsAuthorizedUser(ALLOWED@EXAMPLE.COM) = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := store.IsAuthorizedUser(ctx, "other@example.com"); err != nil || allowed {
		t.Errorf("IsAuthorizedUser(other@example.com) = (%v, %v), want (false, nil)", allowed, err)
	}

	// Revoking removes access
	store.SetAuthorizedUser("allowed@example.com", false)
	if allowed, err := store.IsAuthorizedUser(ctx, "allowed@example.com"); err != nil || allowed {
		t.Errorf("IsAuthorizedUser(revoked) = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestServerRoutes_NilAuthFailsClosed(t *testing.T) {
	store := NewMemoryStore()
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("web.ParseTemplates() error = %v", err)
	}

	server := NewServer(store, &NoopAudioStore{}, nil, nil, nil, spaTmpl, web.DefaultWebConfig)
	handler := server.Routes()

	// Public endpoints must remain accessible
	for _, path := range []string{"/api/health", "/api/client-config", "/", "/sessions/sess-1"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s with nil auth status = %d, want %d", path, rec.Code, http.StatusOK)
		}
	}

	// Protected API endpoints must fail closed with HTTP 500
	protectedCases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/sessions"},
		{http.MethodPost, "/api/sessions"},
		{http.MethodGet, "/api/sessions/sess-1"},
		{http.MethodDelete, "/api/sessions/sess-1"},
		{http.MethodGet, "/api/live"},
	}
	for _, tc := range protectedCases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s %s with nil auth status = %d, want %d (body: %s)", tc.method, tc.path, rec.Code, http.StatusInternalServerError, rec.Body.String())
		}
	}
}

func TestInitStoreAndAuth_FailClosedWhenAuthEnabled(t *testing.T) {
	ctx := t.Context()

	t.Run("missing_project_id", func(t *testing.T) {
		firestoreCalled := false
		authCalled := false
		_, _, err := initStoreAndAuth(
			ctx,
			"",
			"omi-pixel",
			false,
			func(context.Context, string, string) (Store, error) {
				firestoreCalled = true
				return NewMemoryStore(), nil
			},
			func(context.Context, string, Store, bool) (*Authenticator, error) {
				authCalled = true
				return &Authenticator{}, nil
			},
		)
		if err == nil {
			t.Fatal("initStoreAndAuth with empty projectID and authDisabled=false succeeded, want error")
		}
		if firestoreCalled || authCalled {
			t.Errorf("unexpected initializer calls: firestoreCalled=%v authCalled=%v", firestoreCalled, authCalled)
		}
	})

	t.Run("firestore_init_failure_does_not_fallback_to_memory", func(t *testing.T) {
		authCalled := false
		_, _, err := initStoreAndAuth(
			ctx,
			"test-proj",
			"omi-pixel",
			false,
			func(context.Context, string, string) (Store, error) {
				return nil, errors.New("missing ADC credentials")
			},
			func(context.Context, string, Store, bool) (*Authenticator, error) {
				authCalled = true
				return &Authenticator{}, nil
			},
		)
		if err == nil {
			t.Fatal("initStoreAndAuth with Firestore error and authDisabled=false succeeded, want error")
		}
		if authCalled {
			t.Error("newAuth should not be called after Firestore init failure")
		}
	})

	t.Run("auth_init_failure_closes_store_and_fails", func(t *testing.T) {
		trackedStore := &closeTrackingStore{MemoryStore: NewMemoryStore()}
		_, _, err := initStoreAndAuth(
			ctx,
			"test-proj",
			"omi-pixel",
			false,
			func(context.Context, string, string) (Store, error) {
				return trackedStore, nil
			},
			func(context.Context, string, Store, bool) (*Authenticator, error) {
				return nil, errors.New("firebase auth init failed")
			},
		)
		if err == nil {
			t.Fatal("initStoreAndAuth with Firebase Auth error and authDisabled=false succeeded, want error")
		}
		if !trackedStore.closed {
			t.Error("expected store.Close() to be called when auth initialization fails")
		}
	})

	t.Run("succeeds_when_firestore_and_auth_initialize", func(t *testing.T) {
		trackedStore := &closeTrackingStore{MemoryStore: NewMemoryStore()}
		wantAuth := &Authenticator{store: trackedStore, disabled: false}
		gotStore, gotAuth, err := initStoreAndAuth(
			ctx,
			"test-proj",
			"omi-pixel",
			false,
			func(context.Context, string, string) (Store, error) {
				return trackedStore, nil
			},
			func(context.Context, string, Store, bool) (*Authenticator, error) {
				return wantAuth, nil
			},
		)
		if err != nil {
			t.Fatalf("initStoreAndAuth unexpected error: %v", err)
		}
		if gotStore != trackedStore {
			t.Errorf("gotStore = %T, want trackedStore", gotStore)
		}
		if gotAuth != wantAuth {
			t.Errorf("gotAuth = %v, want wantAuth", gotAuth)
		}
		if trackedStore.closed {
			t.Error("store should remain open on successful startup")
		}
	})
}

func TestInitStoreAndAuth_ExplicitAuthDisabledAllowsInMemory(t *testing.T) {
	ctx := t.Context()

	t.Run("empty_project_uses_memory_store", func(t *testing.T) {
		store, auth, err := initStoreAndAuth(
			ctx,
			"",
			"",
			true,
			func(context.Context, string, string) (Store, error) {
				t.Fatal("newFirestore should not be called when projectID is empty")
				return nil, nil
			},
			NewAuthenticator,
		)
		if err != nil {
			t.Fatalf("initStoreAndAuth(authDisabled=true, empty project) error = %v", err)
		}
		defer func() { _ = store.Close() }()
		if _, ok := store.(*MemoryStore); !ok {
			t.Errorf("store type = %T, want *MemoryStore", store)
		}
		if auth == nil || !auth.disabled {
			t.Errorf("auth = %+v, want non-nil with disabled=true", auth)
		}
	})

	t.Run("firestore_error_falls_back_to_memory_store", func(t *testing.T) {
		store, auth, err := initStoreAndAuth(
			ctx,
			"test-proj",
			"omi-pixel",
			true,
			func(context.Context, string, string) (Store, error) {
				return nil, errors.New("no ADC locally")
			},
			NewAuthenticator,
		)
		if err != nil {
			t.Fatalf("initStoreAndAuth(authDisabled=true, firestore err) error = %v", err)
		}
		defer func() { _ = store.Close() }()
		if _, ok := store.(*MemoryStore); !ok {
			t.Errorf("store type = %T, want *MemoryStore", store)
		}
		if auth == nil || !auth.disabled {
			t.Errorf("auth = %+v, want non-nil with disabled=true", auth)
		}
	})
}

func TestAuthenticatorMiddleware_NoInternalErrorLeak(t *testing.T) {
	store := NewMemoryStore()
	auth := &Authenticator{
		store:    store,
		disabled: false,
		cache:    make(map[string]authCacheEntry),
	}

	handler := auth.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	req.Header.Set("Authorization", "Bearer some-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	body := rec.Body.String()
	if strings.Contains(body, "firebase auth client is not initialized") || strings.Contains(body, "some-token") {
		t.Errorf("401 response leaked internal error or token details: %s", body)
	}
}
