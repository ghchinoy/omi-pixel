package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
)

type contextKey string

const (
	userEmailContextKey contextKey = "user_email"
	userUIDContextKey   contextKey = "user_uid"
	userRoleContextKey  contextKey = "user_role"
)

// CallerIdentity extracts the authenticated caller's UID and email from ctx.
func CallerIdentity(ctx context.Context) (uid, email string) {
	if ctx == nil {
		return "", ""
	}
	if v, ok := ctx.Value(userUIDContextKey).(string); ok {
		uid = strings.TrimSpace(v)
	}
	if v, ok := ctx.Value(userEmailContextKey).(string); ok {
		email = strings.TrimSpace(v)
	}
	return uid, email
}

// CallerRole extracts the authenticated caller's role from ctx (e.g. "admin" or "member").
func CallerRole(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(userRoleContextKey).(string); ok {
		return strings.ToLower(strings.TrimSpace(v))
	}
	return ""
}

// IsCallerAdmin reports whether the authenticated caller has the admin role.
func IsCallerAdmin(ctx context.Context) bool {
	return CallerRole(ctx) == "admin"
}

// ContextWithCaller attaches the authenticated caller's UID, email, and role to ctx.
func ContextWithCaller(ctx context.Context, uid, email, role string) context.Context {
	ctx = context.WithValue(ctx, userUIDContextKey, strings.TrimSpace(uid))
	ctx = context.WithValue(ctx, userEmailContextKey, strings.TrimSpace(email))
	if r := strings.ToLower(strings.TrimSpace(role)); r != "" {
		ctx = context.WithValue(ctx, userRoleContextKey, r)
	}
	return ctx
}

type authCacheEntry struct {
	authorized bool
	role       string
}

var (
	errMissingToken     = errors.New("missing token")
	errInvalidToken     = errors.New("invalid or expired token")
	errTokenRevoked     = errors.New("token has been revoked")
	errUserDisabled     = errors.New("user account is disabled")
	errEmailNotVerified = errors.New("email address is not verified")
	errMissingEmail     = errors.New("token missing email claim")
)

// idTokenVerifier abstracts Firebase ID token verification for unit testing.
type idTokenVerifier interface {
	VerifyIDTokenAndCheckRevoked(ctx context.Context, idToken string) (*auth.Token, error)
}

// Authenticator validates Firebase ID tokens and checks user authorization allowlist.
type Authenticator struct {
	authClient idTokenVerifier
	store      Store
	disabled   bool

	mu        sync.RWMutex
	cache     map[string]authCacheEntry
	lastFlush time.Time
}

// NewAuthenticator initializes Firebase Auth using ADC credentials.
func NewAuthenticator(ctx context.Context, projectID string, store Store, disabled bool) (*Authenticator, error) {
	if disabled {
		log.Println("⚠️  WARNING: Firebase Authentication is DISABLED via AUTH_DISABLED=true.")
		return &Authenticator{store: store, disabled: true, cache: make(map[string]authCacheEntry)}, nil
	}

	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: projectID})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Firebase app: %w", err)
	}

	authClient, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Firebase Auth client: %w", err)
	}

	return &Authenticator{
		authClient: authClient,
		store:      store,
		disabled:   false,
		cache:      make(map[string]authCacheEntry),
		lastFlush:  time.Now(),
	}, nil
}

// VerifyToken verifies a Firebase JWT ID token, checks revocation/disabled state,
// requires email_verified == true, and returns the non-empty email and UID.
func (a *Authenticator) VerifyToken(ctx context.Context, idToken string) (string, string, error) {
	if a.disabled {
		return "dev-user@localhost", "dev-user-uid", nil
	}

	if idToken == "" {
		return "", "", errMissingToken
	}

	if a.authClient == nil {
		log.Printf("[Auth] Token verification failed: firebase auth client is not initialized")
		return "", "", errInvalidToken
	}

	token, err := a.authClient.VerifyIDTokenAndCheckRevoked(ctx, idToken)
	if err != nil {
		log.Printf("[Auth] Token verification failed: %v", err)
		switch {
		case auth.IsIDTokenRevoked(err):
			return "", "", errTokenRevoked
		case auth.IsUserDisabled(err):
			return "", "", errUserDisabled
		default:
			return "", "", errInvalidToken
		}
	}

	if token == nil {
		return "", "", errInvalidToken
	}

	verified, ok := token.Claims["email_verified"].(bool)
	if !ok || !verified {
		return "", "", errEmailNotVerified
	}

	email, _ := token.Claims["email"].(string)
	email = strings.TrimSpace(email)
	if email == "" {
		return "", "", errMissingEmail
	}

	return email, token.UID, nil
}

// AuthorizeUser checks if the user's email is on the Firestore authorized_users allowlist
// and returns whether they are authorized along with their role ("admin" or "member").
func (a *Authenticator) AuthorizeUser(ctx context.Context, email string) (bool, string, error) {
	if a.disabled {
		return true, "admin", nil
	}
	if email == "" {
		return false, "", nil
	}

	email = strings.ToLower(strings.TrimSpace(email))

	// Check short-lived memory cache (60s TTL)
	a.mu.RLock()
	if time.Since(a.lastFlush) < 60*time.Second {
		if entry, found := a.cache[email]; found {
			a.mu.RUnlock()
			return entry.authorized, entry.role, nil
		}
	}
	a.mu.RUnlock()

	// Check store
	role, isAuthz, err := a.store.GetAuthorizedUserRole(ctx, email)
	if err != nil {
		return false, "", err
	}

	a.mu.Lock()
	if time.Since(a.lastFlush) >= 60*time.Second {
		a.cache = make(map[string]authCacheEntry)
		a.lastFlush = time.Now()
	}
	a.cache[email] = authCacheEntry{authorized: isAuthz, role: role}
	a.mu.Unlock()

	return isAuthz, role, nil
}

// IsAuthorized checks if the user's email is on the Firestore authorized_users allowlist.
func (a *Authenticator) IsAuthorized(ctx context.Context, email string) (bool, error) {
	authorized, _, err := a.AuthorizeUser(ctx, email)
	return authorized, err
}

// extractBearerToken parses the Bearer JWT strictly from the Authorization HTTP header.
// Query-string tokens (?access_token=...) are intentionally rejected so JWTs are
// never recorded in Cloud Run / reverse-proxy HTTP request logs.
func extractBearerToken(r *http.Request) string {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	token, ok := strings.CutPrefix(authHeader, "Bearer ")
	if !ok {
		return ""
	}
	return strings.TrimSpace(token)
}

// Middleware enforces Firebase Authentication on HTTP handlers.
func (a *Authenticator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.disabled {
			ctx := ContextWithCaller(r.Context(), "dev-user-uid", "dev-user@localhost", "admin")
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		// 1. Extract Bearer token strictly from the Authorization header
		token := extractBearerToken(r)
		if token == "" {
			respondJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Unauthorized: missing Bearer token in Authorization header",
			})
			return
		}

		// 2. Verify Firebase ID Token
		email, uid, err := a.VerifyToken(r.Context(), token)
		if err != nil {
			respondJSON(w, http.StatusUnauthorized, map[string]string{
				"error": fmt.Sprintf("Unauthorized: %v", err),
			})
			return
		}
		if strings.TrimSpace(uid) == "" {
			respondJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Unauthorized: missing caller UID in token",
			})
			return
		}

		// 3. Check Authorized Users Allowlist & Role
		authorized, role, err := a.AuthorizeUser(r.Context(), email)
		if err != nil {
			log.Printf("[Auth] Error checking allowlist for %s: %v", email, err)
			respondJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Failed to verify authorization allowlist",
			})
			return
		}

		if !authorized {
			log.Printf("[Auth] Access denied for authenticated email %q (not in authorized_users)", email)
			respondJSON(w, http.StatusForbidden, map[string]string{
				"error": fmt.Sprintf("Forbidden: account %q is not on the authorized users allowlist", email),
			})
			return
		}

		ctx := ContextWithCaller(r.Context(), uid, email, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
