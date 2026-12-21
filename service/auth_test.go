package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"firebase.google.com/go/v4/auth"
	"omi-pixel-service/web"
)

type mockTokenVerifier struct {
	fn    func(ctx context.Context, idToken string) (*auth.Token, error)
	calls int
}

func (m *mockTokenVerifier) VerifyIDTokenAndCheckRevoked(ctx context.Context, idToken string) (*auth.Token, error) {
	m.calls++
	return m.fn(ctx, idToken)
}

type allowlistStore struct {
	*MemoryStore
	allowed      map[string]bool
	authzQueries int
}

func newAllowlistStore(allowedEmails ...string) *allowlistStore {
	allowed := make(map[string]bool, len(allowedEmails))
	for _, e := range allowedEmails {
		allowed[strings.ToLower(strings.TrimSpace(e))] = true
	}
	return &allowlistStore{
		MemoryStore: NewMemoryStore(),
		allowed:     allowed,
	}
}

func (s *allowlistStore) IsAuthorizedUser(_ context.Context, email string) (bool, error) {
	s.authzQueries++
	return s.allowed[strings.ToLower(strings.TrimSpace(email))], nil
}

func (s *allowlistStore) GetAuthorizedUserRole(_ context.Context, email string) (string, bool, error) {
	s.authzQueries++
	if s.allowed[strings.ToLower(strings.TrimSpace(email))] {
		return "member", true, nil
	}
	return "", false, nil
}

func newTestAuthenticator(verifier idTokenVerifier, store Store) *Authenticator {
	return &Authenticator{
		authClient: verifier,
		store:      store,
		disabled:   false,
		cache:      make(map[string]authCacheEntry),
		lastFlush:  time.Now(),
	}
}

func TestVerifyToken_ClaimsAndErrors(t *testing.T) {
	tests := []struct {
		name      string
		idToken   string
		token     *auth.Token
		verifyErr error
		wantEmail string
		wantUID   string
		wantErr   error
	}{
		{
			name:    "valid verified token",
			idToken: "valid-jwt",
			token: &auth.Token{
				UID: "uid-123",
				Claims: map[string]any{
					"email":          "allowlisted@example.com",
					"email_verified": true,
				},
			},
			wantEmail: "allowlisted@example.com",
			wantUID:   "uid-123",
		},
		{
			name:    "unverified email false",
			idToken: "unverified-jwt",
			token: &auth.Token{
				UID: "uid-123",
				Claims: map[string]any{
					"email":          "allowlisted@example.com",
					"email_verified": false,
				},
			},
			wantErr: errEmailNotVerified,
		},
		{
			name:    "missing email_verified claim",
			idToken: "missing-verified-jwt",
			token: &auth.Token{
				UID: "uid-123",
				Claims: map[string]any{
					"email": "allowlisted@example.com",
				},
			},
			wantErr: errEmailNotVerified,
		},
		{
			name:    "non-bool email_verified claim",
			idToken: "string-verified-jwt",
			token: &auth.Token{
				UID: "uid-123",
				Claims: map[string]any{
					"email":          "allowlisted@example.com",
					"email_verified": "true",
				},
			},
			wantErr: errEmailNotVerified,
		},
		{
			name:    "empty email claim",
			idToken: "empty-email-jwt",
			token: &auth.Token{
				UID: "uid-123",
				Claims: map[string]any{
					"email":          "",
					"email_verified": true,
				},
			},
			wantErr: errMissingEmail,
		},
		{
			name:    "whitespace email claim",
			idToken: "whitespace-email-jwt",
			token: &auth.Token{
				UID: "uid-123",
				Claims: map[string]any{
					"email":          "   ",
					"email_verified": true,
				},
			},
			wantErr: errMissingEmail,
		},
		{
			name:    "missing email claim",
			idToken: "missing-email-jwt",
			token: &auth.Token{
				UID: "uid-123",
				Claims: map[string]any{
					"email_verified": true,
				},
			},
			wantErr: errMissingEmail,
		},
		{
			name:    "empty idToken",
			idToken: "",
			wantErr: errMissingToken,
		},
		{
			name:      "internal sdk error is masked",
			idToken:   "bad-jwt",
			verifyErr: errors.New(`Post "https://identitytoolkit.googleapis.com/v1/projects/secret-proj/accounts:lookup": dial tcp timeout`),
			wantErr:   errInvalidToken,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verifier := &mockTokenVerifier{
				fn: func(_ context.Context, _ string) (*auth.Token, error) {
					return tc.token, tc.verifyErr
				},
			}
			a := newTestAuthenticator(verifier, NewMemoryStore())

			email, uid, err := a.VerifyToken(t.Context(), tc.idToken)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("VerifyToken() error = %v, want %v", err, tc.wantErr)
				}
				if email != "" || uid != "" {
					t.Errorf("VerifyToken() returned email=%q uid=%q on error, want empty", email, uid)
				}
				return
			}
			if err != nil {
				t.Fatalf("VerifyToken() unexpected error = %v", err)
			}
			if email != tc.wantEmail || uid != tc.wantUID {
				t.Errorf("VerifyToken() = (%q, %q), want (%q, %q)", email, uid, tc.wantEmail, tc.wantUID)
			}
			if verifier.calls != 1 {
				t.Errorf("VerifyIDTokenAndCheckRevoked called %d times, want 1", verifier.calls)
			}
		})
	}
}

func TestVerifyToken_DisabledBypass(t *testing.T) {
	a, err := NewAuthenticator(t.Context(), "test-proj", NewMemoryStore(), true)
	if err != nil {
		t.Fatalf("NewAuthenticator(disabled=true) error = %v", err)
	}

	email, uid, err := a.VerifyToken(t.Context(), "")
	if err != nil {
		t.Fatalf("VerifyToken() with disabled=true error = %v", err)
	}
	if email != "dev-user@localhost" || uid != "dev-user-uid" {
		t.Errorf("VerifyToken() = (%q, %q), want (%q, %q)", email, uid, "dev-user@localhost", "dev-user-uid")
	}

	var gotEmail, gotUID string
	handler := a.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotEmail, _ = r.Context().Value(userEmailContextKey).(string)
		gotUID, _ = r.Context().Value(userUIDContextKey).(string)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if gotEmail != "dev-user@localhost" || gotUID != "dev-user-uid" {
		t.Errorf("context = (%q, %q), want (%q, %q)", gotEmail, gotUID, "dev-user@localhost", "dev-user-uid")
	}
}

func TestAuthMiddleware_EnforcesVerifiedEmailAllowlistAndMasksErrors(t *testing.T) {
	t.Run("unverified email returns 401 before allowlist check", func(t *testing.T) {
		store := newAllowlistStore("allowlisted@example.com")
		verifier := &mockTokenVerifier{
			fn: func(_ context.Context, _ string) (*auth.Token, error) {
				return &auth.Token{
					UID: "uid-unverified",
					Claims: map[string]any{
						"email":          "allowlisted@example.com",
						"email_verified": false,
					},
				}, nil
			},
		}
		a := newTestAuthenticator(verifier, store)
		handler := a.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Authorization", "Bearer unverified-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
		}
		if store.authzQueries != 0 {
			t.Errorf("IsAuthorizedUser called %d times, want 0", store.authzQueries)
		}
		var resp map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("Decode response error = %v", err)
		}
		if !strings.HasPrefix(resp["error"], "Unauthorized:") {
			t.Errorf("error = %q, want prefix %q", resp["error"], "Unauthorized:")
		}
	})

	t.Run("empty email returns 401 before allowlist check", func(t *testing.T) {
		store := newAllowlistStore("allowlisted@example.com")
		verifier := &mockTokenVerifier{
			fn: func(_ context.Context, _ string) (*auth.Token, error) {
				return &auth.Token{
					UID: "uid-empty-email",
					Claims: map[string]any{
						"email":          "",
						"email_verified": true,
					},
				}, nil
			},
		}
		a := newTestAuthenticator(verifier, store)
		handler := a.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Authorization", "Bearer empty-email-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
		}
		if store.authzQueries != 0 {
			t.Errorf("IsAuthorizedUser called %d times, want 0", store.authzQueries)
		}
	})

	t.Run("internal SDK error string is not leaked in 401 body", func(t *testing.T) {
		store := newAllowlistStore("allowlisted@example.com")
		verifier := &mockTokenVerifier{
			fn: func(_ context.Context, _ string) (*auth.Token, error) {
				return nil, errors.New(`internal-sdk-secret-project-123: https://identitytoolkit.googleapis.com/internal`)
			},
		}
		a := newTestAuthenticator(verifier, store)
		handler := a.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Authorization", "Bearer bad-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
		body := rec.Body.String()
		if strings.Contains(body, "internal-sdk-secret-project-123") || strings.Contains(body, "identitytoolkit") {
			t.Errorf("401 response leaked internal SDK error: %s", body)
		}
		var resp map[string]string
		if err := json.Unmarshal([]byte(body), &resp); err != nil {
			t.Fatalf("Unmarshal response error = %v", err)
		}
		if resp["error"] != "Unauthorized: invalid or expired token" {
			t.Errorf("error = %q, want %q", resp["error"], "Unauthorized: invalid or expired token")
		}
	})

	t.Run("verified non-allowlisted user returns 403", func(t *testing.T) {
		store := newAllowlistStore("allowlisted@example.com")
		verifier := &mockTokenVerifier{
			fn: func(_ context.Context, _ string) (*auth.Token, error) {
				return &auth.Token{
					UID: "uid-other",
					Claims: map[string]any{
						"email":          "outsider@example.com",
						"email_verified": true,
					},
				}, nil
			},
		}
		a := newTestAuthenticator(verifier, store)
		handler := a.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Authorization", "Bearer valid-outsider-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusForbidden, rec.Body.String())
		}
	})

	t.Run("verified allowlisted user returns 200 with context", func(t *testing.T) {
		store := newAllowlistStore("allowlisted@example.com")
		verifier := &mockTokenVerifier{
			fn: func(_ context.Context, _ string) (*auth.Token, error) {
				return &auth.Token{
					UID: "uid-ok",
					Claims: map[string]any{
						"email":          "allowlisted@example.com",
						"email_verified": true,
					},
				}, nil
			},
		}
		a := newTestAuthenticator(verifier, store)
		var gotEmail, gotUID string
		handler := a.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotEmail, _ = r.Context().Value(userEmailContextKey).(string)
			gotUID, _ = r.Context().Value(userUIDContextKey).(string)
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Authorization", "Bearer valid-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if gotEmail != "allowlisted@example.com" || gotUID != "uid-ok" {
			t.Errorf("context = (%q, %q), want (%q, %q)", gotEmail, gotUID, "allowlisted@example.com", "uid-ok")
		}
	})
}

// buildUnsignedEmulatorJWT creates an unsigned JWT ("alg":"none") accepted by the
// Firebase Go SDK when FIREBASE_AUTH_EMULATOR_HOST is configured.
func buildUnsignedEmulatorJWT(t *testing.T, claims map[string]any) string {
	t.Helper()
	headerJSON, err := json.Marshal(map[string]any{
		"alg": "none",
		"typ": "JWT",
	})
	if err != nil {
		t.Fatalf("Marshal header: %v", err)
	}
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("Marshal payload: %v", err)
	}
	return base64.RawURLEncoding.EncodeToString(headerJSON) + "." +
		base64.RawURLEncoding.EncodeToString(payloadJSON) + "."
}

func TestFirebaseAuthEmulator_VerifiedUnverifiedRevokedAndDisabled(t *testing.T) {
	const projectID = "test-omi-pixel"
	now := time.Now().Unix()

	type emulatorUser struct {
		LocalID    string `json:"localId"`
		Email      string `json:"email"`
		Disabled   bool   `json:"disabled"`
		ValidSince string `json:"validSince"`
	}

	users := map[string]emulatorUser{
		"uid-active": {
			LocalID:    "uid-active",
			Email:      "allowlisted@example.com",
			Disabled:   false,
			ValidSince: strconv.FormatInt(now-3600, 10),
		},
		"uid-revoked": {
			LocalID:    "uid-revoked",
			Email:      "allowlisted@example.com",
			Disabled:   false,
			ValidSince: strconv.FormatInt(now+3600, 10), // tokens issued before validSince are revoked
		},
		"uid-disabled": {
			LocalID:    "uid-disabled",
			Email:      "allowlisted@example.com",
			Disabled:   true,
			ValidSince: strconv.FormatInt(now-3600, 10),
		},
	}

	emulator := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody struct {
			LocalID []string `json:"localId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var found []emulatorUser
		for _, id := range reqBody.LocalID {
			if u, ok := users[id]; ok {
				found = append(found, u)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"users": found})
	}))
	defer emulator.Close()

	t.Setenv("FIREBASE_AUTH_EMULATOR_HOST", strings.TrimPrefix(emulator.URL, "http://"))

	store := newAllowlistStore("allowlisted@example.com")
	authenticator, err := NewAuthenticator(t.Context(), projectID, store, false)
	if err != nil {
		t.Fatalf("NewAuthenticator(emulator) error = %v", err)
	}

	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates error = %v", err)
	}
	srv := NewServer(store, &NoopAudioStore{}, nil, nil, authenticator, spaTmpl, web.DefaultWebConfig)
	handler := srv.Routes()

	baseClaims := func(uid, email string, emailVerified bool) map[string]any {
		return map[string]any{
			"iss":            "https://securetoken.google.com/" + projectID,
			"aud":            projectID,
			"sub":            uid,
			"user_id":        uid,
			"iat":            now - 60,
			"exp":            now + 3600,
			"auth_time":      now - 60,
			"email":          email,
			"email_verified": emailVerified,
		}
	}

	// 1. Control: GET /api/sessions with no Authorization header -> HTTP 401
	t.Run("no authorization header returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
		}
	})

	// 2. Control: verified + active + allowlisted -> HTTP 200
	t.Run("verified active allowlisted token returns 200", func(t *testing.T) {
		jwt := buildUnsignedEmulatorJWT(t, baseClaims("uid-active", "allowlisted@example.com", true))
		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Authorization", "Bearer "+jwt)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
	})

	// 3. Regression check: email_verified=false -> HTTP 401
	t.Run("unverified email token returns 401", func(t *testing.T) {
		jwt := buildUnsignedEmulatorJWT(t, baseClaims("uid-active", "allowlisted@example.com", false))
		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Authorization", "Bearer "+jwt)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
		}
	})

	// 4. Revoked token -> HTTP 401
	t.Run("revoked user token returns 401", func(t *testing.T) {
		jwt := buildUnsignedEmulatorJWT(t, baseClaims("uid-revoked", "allowlisted@example.com", true))
		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Authorization", "Bearer "+jwt)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
		}
		var resp map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("Decode error = %v", err)
		}
		if resp["error"] != "Unauthorized: token has been revoked" {
			t.Errorf("error = %q, want %q", resp["error"], "Unauthorized: token has been revoked")
		}
	})

	// 5. Disabled user -> HTTP 401
	t.Run("disabled user token returns 401", func(t *testing.T) {
		jwt := buildUnsignedEmulatorJWT(t, baseClaims("uid-disabled", "allowlisted@example.com", true))
		req := httptest.NewRequest(http.MethodGet, "/api/sessions", nil)
		req.Header.Set("Authorization", "Bearer "+jwt)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d (body: %s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
		}
		var resp map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("Decode error = %v", err)
		}
		if resp["error"] != "Unauthorized: user account is disabled" {
			t.Errorf("error = %q, want %q", resp["error"], "Unauthorized: user account is disabled")
		}
	})
}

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

func TestInitStoreAndAuth_OfflineIsolationAndPlaceholderRejection(t *testing.T) {
	ctx := t.Context()

	t.Run("auth_enabled_rejects_placeholder_project_id", func(t *testing.T) {
		firestoreCalled := false
		authCalled := false
		_, _, err := initStoreAndAuth(
			ctx,
			placeholderGCPProjectID,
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
			t.Fatal("initStoreAndAuth with placeholder projectID and authDisabled=false succeeded, want error")
		}
		if !strings.Contains(err.Error(), placeholderGCPProjectID) {
			t.Errorf("error = %q, want mention of %q", err.Error(), placeholderGCPProjectID)
		}
		if firestoreCalled || authCalled {
			t.Errorf("unexpected initializer calls: firestoreCalled=%v authCalled=%v", firestoreCalled, authCalled)
		}
	})

	t.Run("auth_disabled_ignores_live_project_by_default", func(t *testing.T) {
		firestoreCalled := false
		store, auth, err := initStoreAndAuth(
			ctx,
			"prod-project",
			"omi-pixel",
			true,
			func(context.Context, string, string) (Store, error) {
				firestoreCalled = true
				return &closeTrackingStore{MemoryStore: NewMemoryStore()}, nil
			},
			NewAuthenticator,
		)
		if err != nil {
			t.Fatalf("initStoreAndAuth(authDisabled=true, prod-project) error = %v", err)
		}
		defer func() { _ = store.Close() }()
		if firestoreCalled {
			t.Error("newFirestore was called in default AUTH_DISABLED=true mode; want strict offline isolation")
		}
		if _, ok := store.(*MemoryStore); !ok {
			t.Errorf("store type = %T, want *MemoryStore", store)
		}
		if auth == nil || !auth.disabled {
			t.Errorf("auth = %+v, want non-nil with disabled=true", auth)
		}
	})

	t.Run("auth_disabled_with_opt_in_binds_firestore_for_real_project", func(t *testing.T) {
		trackedStore := &closeTrackingStore{MemoryStore: NewMemoryStore()}
		firestoreCalled := false
		store, auth, err := initStoreAndAuthWithOptions(
			ctx,
			"prod-project",
			"omi-pixel",
			true,
			true,
			func(context.Context, string, string) (Store, error) {
				firestoreCalled = true
				return trackedStore, nil
			},
			NewAuthenticator,
		)
		if err != nil {
			t.Fatalf("initStoreAndAuthWithOptions(allowCloudWithoutAuth=true) error = %v", err)
		}
		defer func() { _ = store.Close() }()
		if !firestoreCalled {
			t.Error("expected newFirestore to be called when allowCloudWithoutAuth=true")
		}
		if store != trackedStore {
			t.Errorf("store = %T, want trackedStore", store)
		}
		if auth == nil || !auth.disabled {
			t.Errorf("auth = %+v, want non-nil with disabled=true", auth)
		}
	})

	t.Run("auth_disabled_with_opt_in_rejects_placeholder_project", func(t *testing.T) {
		firestoreCalled := false
		_, _, err := initStoreAndAuthWithOptions(
			ctx,
			placeholderGCPProjectID,
			"omi-pixel",
			true,
			true,
			func(context.Context, string, string) (Store, error) {
				firestoreCalled = true
				return NewMemoryStore(), nil
			},
			NewAuthenticator,
		)
		if err == nil {
			t.Fatal("initStoreAndAuthWithOptions with placeholder project and allowCloudWithoutAuth=true succeeded, want error")
		}
		if firestoreCalled {
			t.Error("newFirestore should not be called for placeholder project ID")
		}
	})
}

func TestInitAudioStore_OfflineIsolation(t *testing.T) {
	ctx := t.Context()

	t.Run("auth_disabled_uses_noop_by_default", func(t *testing.T) {
		gcsCalled := false
		store := initAudioStore(ctx, "prod-bucket", true, false, func(context.Context, string) (AudioStore, error) {
			gcsCalled = true
			return &NoopAudioStore{}, nil
		})
		if gcsCalled {
			t.Error("newGCS was called in default AUTH_DISABLED=true mode; want NoopAudioStore")
		}
		if _, ok := store.(*NoopAudioStore); !ok {
			t.Errorf("audioStore = %T, want *NoopAudioStore", store)
		}
	})

	t.Run("auth_disabled_with_opt_in_binds_gcs_for_real_bucket", func(t *testing.T) {
		gcsCalled := false
		wantStore := &GCSStore{bucket: "prod-bucket"}
		store := initAudioStore(ctx, "prod-bucket", true, true, func(context.Context, string) (AudioStore, error) {
			gcsCalled = true
			return wantStore, nil
		})
		if !gcsCalled {
			t.Error("expected newGCS to be called when allowCloudWithoutAuth=true")
		}
		if store != wantStore {
			t.Errorf("audioStore = %T, want wantStore", store)
		}
	})

	t.Run("placeholder_bucket_is_ignored_even_with_opt_in", func(t *testing.T) {
		gcsCalled := false
		store := initAudioStore(ctx, placeholderGCPProjectID+"-omi-pixel-audio", true, true, func(context.Context, string) (AudioStore, error) {
			gcsCalled = true
			return &GCSStore{}, nil
		})
		if gcsCalled {
			t.Error("newGCS should not be called for placeholder bucket")
		}
		if _, ok := store.(*NoopAudioStore); !ok {
			t.Errorf("audioStore = %T, want *NoopAudioStore", store)
		}
	})

	t.Run("auth_enabled_binds_gcs_for_real_bucket", func(t *testing.T) {
		gcsCalled := false
		wantStore := &GCSStore{bucket: "prod-bucket"}
		store := initAudioStore(ctx, "prod-bucket", false, false, func(context.Context, string) (AudioStore, error) {
			gcsCalled = true
			return wantStore, nil
		})
		if !gcsCalled {
			t.Error("expected newGCS to be called when authDisabled=false")
		}
		if store != wantStore {
			t.Errorf("audioStore = %T, want wantStore", store)
		}
	})
}

func TestBuildWebConfig_OfflineAndPlaceholderGuard(t *testing.T) {
	emptyEnv := func(string) string { return "" }

	t.Run("offline_mode_does_not_leak_project_or_domains", func(t *testing.T) {
		cfg := buildWebConfig("prod-project", true, emptyEnv)
		if !cfg.AuthDisabled {
			t.Error("AuthDisabled = false, want true")
		}
		if cfg.ProjectID != "" || cfg.AuthDomain != "" || cfg.StorageBucket != "" {
			t.Errorf("offline webConfig leaked project/domains: %+v", cfg)
		}

		srv := NewServer(NewMemoryStore(), &NoopAudioStore{}, nil, nil, &Authenticator{store: NewMemoryStore(), disabled: true}, nil, cfg)
		req := httptest.NewRequest(http.MethodGet, "/api/client-config", nil)
		rec := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/client-config status = %d, want %d", rec.Code, http.StatusOK)
		}
		var payload map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("unmarshal client-config: %v", err)
		}
		if payload["project_id"] != "" || payload["auth_domain"] != "" || payload["storage_bucket"] != "" {
			t.Errorf("client-config leaked offline values: %+v", payload)
		}
		if payload["auth_disabled"] != true {
			t.Errorf("client-config auth_disabled = %v, want true", payload["auth_disabled"])
		}
	})

	t.Run("offline_mode_does_not_leak_firebase_env_vars", func(t *testing.T) {
		populatedEnv := func(key string) string {
			values := map[string]string{
				"FIREBASE_API_KEY":             "prod-api-key",
				"FIREBASE_APP_ID":              "1:999:web:prod",
				"FIREBASE_MESSAGING_SENDER_ID": "999888777",
				"FIREBASE_AUTH_DOMAIN":         "prod.firebaseapp.com",
				"FIREBASE_STORAGE_BUCKET":      "prod.firebasestorage.app",
			}
			return values[key]
		}

		cfg := buildWebConfig("prod-project", true, populatedEnv)
		want := web.WebConfig{AuthDisabled: true}
		if cfg != want {
			t.Errorf("buildWebConfig(authDisabled=true) = %+v, want %+v", cfg, want)
		}

		srv := NewServer(NewMemoryStore(), &NoopAudioStore{}, nil, nil, &Authenticator{store: NewMemoryStore(), disabled: true}, nil, cfg)
		req := httptest.NewRequest(http.MethodGet, "/api/client-config", nil)
		rec := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/client-config status = %d, want %d", rec.Code, http.StatusOK)
		}
		var payload map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("unmarshal client-config: %v", err)
		}
		for _, field := range []string{"project_id", "api_key", "app_id", "messaging_sender_id", "auth_domain", "storage_bucket"} {
			if payload[field] != "" {
				t.Errorf("client-config %s = %v, want empty string in offline mode", field, payload[field])
			}
		}
		if payload["auth_disabled"] != true {
			t.Errorf("client-config auth_disabled = %v, want true", payload["auth_disabled"])
		}
	})

	t.Run("placeholder_project_not_leaked_when_auth_enabled", func(t *testing.T) {
		cfg := buildWebConfig(placeholderGCPProjectID, false, emptyEnv)
		if cfg.ProjectID != "" || cfg.AuthDomain != "" || cfg.StorageBucket != "" {
			t.Errorf("placeholder project leaked into webConfig: %+v", cfg)
		}
	})

	t.Run("valid_project_populates_derived_domains_when_auth_enabled", func(t *testing.T) {
		cfg := buildWebConfig("my-real-proj", false, emptyEnv)
		if cfg.ProjectID != "my-real-proj" {
			t.Errorf("ProjectID = %q, want %q", cfg.ProjectID, "my-real-proj")
		}
		if cfg.AuthDomain != "my-real-proj.firebaseapp.com" {
			t.Errorf("AuthDomain = %q, want %q", cfg.AuthDomain, "my-real-proj.firebaseapp.com")
		}
		if cfg.StorageBucket != "my-real-proj.firebasestorage.app" {
			t.Errorf("StorageBucket = %q, want %q", cfg.StorageBucket, "my-real-proj.firebasestorage.app")
		}
	})
}
