package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/mail"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"omi-pixel-service/web"

	"github.com/ghchinoy/mcpkit/authutil"
)

const (
	maxJSONBodyBytes               = 5 << 20  // 5 MB
	maxAudioBodyBytes              = 50 << 20 // 50 MB
	resolveDuplicateMaxConcurrency = 8
	defaultMaxResolveDuplicateIDs  = 50
	defaultMaxAsyncJobs            = 4
)

var (
	validSessionIDRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
	// Firebase UIDs are 1-128 characters of ASCII alphanumerics, hyphens, or underscores.
	validShareUIDRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)
	// Strict DNS hostname pattern for safely interpolating Firebase AuthDomain into CSP.
	validAuthDomainRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)+$`)
)

// normalizeShareRecipient validates and normalizes a shared_with entry.
// Recipients must be either a bare email address (normalized to lowercase)
// or a Firebase UID (1-128 chars of [a-zA-Z0-9_-], preserving case).
func normalizeShareRecipient(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > 254 {
		return "", false
	}
	if strings.Contains(trimmed, "@") {
		addr, err := mail.ParseAddress(trimmed)
		if err != nil || addr.Name != "" || addr.Address != trimmed {
			return "", false
		}
		parts := strings.SplitN(trimmed, "@", 2)
		if len(parts) != 2 || parts[0] == "" || !strings.Contains(parts[1], ".") {
			return "", false
		}
		return strings.ToLower(trimmed), true
	}
	if !validShareUIDRe.MatchString(trimmed) {
		return "", false
	}
	return trimmed, true
}

func isValidSessionID(id string) bool {
	return validSessionIDRe.MatchString(id)
}

// Diarizer abstracts audio transcription and speaker diarization.
type Diarizer interface {
	DiarizeAudio(ctx context.Context, audioWavBytes []byte, gcsURI string, language string, generateSummary bool, summaryModelOverride string, transcriptionMode string) (*DiarizedResult, error)
}

// TranscriptSummarizer is an optional interface for lightweight text-only title
// and summary synthesis without reprocessing audio or accessing Cloud Storage.
type TranscriptSummarizer interface {
	SummarizeTranscript(ctx context.Context, transcript string, summaryModelOverride string) (title string, summary string, err error)
}

type Server struct {
	store                   Store
	audioStore              AudioStore
	gemini                  Diarizer
	liveProxy               *LiveProxy
	auth                    *Authenticator
	spaTmpl                 *template.Template
	oauthConsentTmpl        *template.Template
	webConfig               web.WebConfig
	webDevDir               string
	allowedOrigins          []string
	mcpEnabled              bool
	mcpTrustedProxyHops     int
	mcpAllowLoopbackOrigins bool
	mcpPublicBaseURL        string
	mcpStaticOAuthClients   map[string]authutil.ClientMetadata
	mcpCIMDOnce             sync.Once
	mcpCIMD                 *authutil.CIMDCache
	mcpCIMDHTTPClient       *http.Client // optional test override for CIMD fetches
	mcpGrantedScopes        []string     // test/config hook for verifying scope enforcement
	bgWg                    sync.WaitGroup
	asyncSem                chan struct{}
	maxResolveDuplicateIDs  int
	uploadTempDir           string
}

// SetMCPEnabled enables mounting the read-only MCP endpoint (/mcp and /sse).
// Must be called before Routes().
func (s *Server) SetMCPEnabled(enabled bool) {
	s.mcpEnabled = enabled
}

// SetMCPTrustedProxyHops configures right-to-left X-Forwarded-For proxy hops
// for MCP rate-limiting and request logging (e.g. 1 on Cloud Run behind GFE).
func (s *Server) SetMCPTrustedProxyHops(hops int) {
	if hops >= 0 {
		s.mcpTrustedProxyHops = hops
	}
}

// SetMCPAllowLoopbackOrigins permits loopback browser origins (e.g. MCP Inspector)
// on /mcp and /sse when enabled.
func (s *Server) SetMCPAllowLoopbackOrigins(allow bool) {
	s.mcpAllowLoopbackOrigins = allow
}

// SetMCPPublicBaseURL configures an optional canonical external base URL (e.g. https://omi.ghc.wtf)
// for RFC 9728 / RFC 8414 OAuth discovery metadata and RFC 8707 resource validation.
func (s *Server) SetMCPPublicBaseURL(baseURL string) {
	s.mcpPublicBaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
}

// SetMCPStaticOAuthClients configures optional static public OAuth 2.1 clients alongside CIMD.
func (s *Server) SetMCPStaticOAuthClients(clients map[string]authutil.ClientMetadata) {
	s.mcpStaticOAuthClients = clients
}

// SetAllowedOrigins configures explicit cross-origin browser origins permitted by CORS.
// Empty or wildcard entries are ignored; when unset, cross-origin CORS headers are omitted.
func (s *Server) SetAllowedOrigins(origins []string) {
	s.allowedOrigins = sanitizeAllowedOrigins(origins)
}

// SetWebDevDir configures an optional local directory for serving SPA assets
// (index.html, app.css, app.js) directly from disk with Cache-Control: no-store.
// Must be called before Routes().
func (s *Server) SetWebDevDir(dir string) {
	s.webDevDir = strings.TrimSpace(dir)
}

// WaitForBackgroundJobs blocks until any in-flight async diarization jobs finish.
func (s *Server) WaitForBackgroundJobs() {
	s.bgWg.Wait()
}

// SetMaxAsyncJobs configures the maximum number of concurrent async diarization jobs.
// Must be called before serving requests. Values <= 0 are ignored.
func (s *Server) SetMaxAsyncJobs(limit int) {
	if limit > 0 {
		s.asyncSem = make(chan struct{}, limit)
	}
}

// SetMaxResolveDuplicateIDs configures the maximum number of IDs allowed in keep_ids or delete_ids.
// Values <= 0 are ignored.
func (s *Server) SetMaxResolveDuplicateIDs(limit int) {
	if limit > 0 {
		s.maxResolveDuplicateIDs = limit
	}
}

func (s *Server) tryAcquireAsyncSlot() bool {
	if s.asyncSem == nil {
		return true
	}
	select {
	case s.asyncSem <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s *Server) releaseAsyncSlot() {
	if s.asyncSem == nil {
		return
	}
	<-s.asyncSem
}

func NewServer(store Store, audioStore AudioStore, gemini Diarizer, liveProxy *LiveProxy, auth *Authenticator, spaTmpl *template.Template, webConfig web.WebConfig) *Server {
	if audioStore == nil {
		audioStore = &NoopAudioStore{}
	}
	if gc, ok := gemini.(*GeminiClient); ok && gc == nil {
		gemini = nil
	}
	return &Server{
		store:                  store,
		audioStore:             audioStore,
		gemini:                 gemini,
		liveProxy:              liveProxy,
		auth:                   auth,
		spaTmpl:                spaTmpl,
		webConfig:              webConfig,
		asyncSem:               make(chan struct{}, defaultMaxAsyncJobs),
		maxResolveDuplicateIDs: defaultMaxResolveDuplicateIDs,
	}
}

func (s *Server) protectedRoutes() http.Handler {
	apiMux := http.NewServeMux()
	apiMux.HandleFunc("GET /api/me", s.handleGetMe)
	apiMux.HandleFunc("GET /api/mcp/tokens", s.handleListMCPTokens)
	apiMux.HandleFunc("POST /api/mcp/tokens", s.handleCreateMCPToken)
	apiMux.HandleFunc("DELETE /api/mcp/tokens/{id}", s.handleRevokeMCPToken)
	apiMux.HandleFunc("POST /api/sessions", s.handleCreateSession)
	apiMux.HandleFunc("GET /api/sessions", s.handleListSessions)
	apiMux.HandleFunc("POST /api/sessions/resolve-duplicate", s.handleResolveDuplicate)
	apiMux.HandleFunc("GET /api/sessions/{id}", s.handleGetSession)
	apiMux.HandleFunc("DELETE /api/sessions/{id}", s.handleDeleteSession)
	apiMux.HandleFunc("POST /api/sessions/{id}/audio", s.handleUploadAudio)
	apiMux.HandleFunc("GET /api/sessions/{id}/audio", s.handleDownloadAudio)
	apiMux.HandleFunc("POST /api/sessions/{id}/reprocess", s.handleReprocessSession)
	apiMux.HandleFunc("POST /api/sessions/{id}/resummarize", s.handleResummarizeSession)
	apiMux.HandleFunc("POST /api/sessions/{id}/segments", s.handleSaveSegments)
	apiMux.HandleFunc("PATCH /api/sessions/{id}/speakers", s.handleUpdateSpeakers)
	apiMux.HandleFunc("PATCH /api/sessions/{id}/sharing", s.handleUpdateSharing)
	apiMux.HandleFunc("GET /api/live", s.handleLiveWS)
	return apiMux
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// 1. Public Endpoints (SPA Shell, Embedded Static Assets, Client Config & Liveness)
	mux.HandleFunc("GET /{$}", s.handleWebSPA)
	mux.HandleFunc("GET /sessions/{id}", s.handleWebSPA)
	mux.Handle("GET /static/", http.StripPrefix("/static/", web.StaticHandlerWithDevDir(s.webDevDir)))
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/client-config", s.handleClientConfig)

	// 2. Protected API Endpoints (wrapped with Firebase Auth + Allowlist Middleware)
	apiMux := s.protectedRoutes()

	var protectedAPI http.Handler
	if s.auth != nil {
		protectedAPI = s.auth.Middleware(apiMux)
	} else {
		protectedAPI = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			respondJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Authentication middleware is not configured",
			})
		})
	}

	// Mount protected API routes on main mux
	mux.Handle("/api/me", protectedAPI)
	mux.Handle("/api/mcp/", protectedAPI)
	mux.Handle("/api/sessions", protectedAPI)
	mux.Handle("/api/sessions/", protectedAPI)
	mux.Handle("/api/live", protectedAPI)

	// 3. Optional Read-Only MCP Server (Streamable HTTP on /mcp + legacy SSE on /sse + OAuth 2.1 AS)
	if s.mcpEnabled {
		mcpHTTP := s.mcpHandler()
		mux.Handle("/mcp", mcpHTTP)
		mux.Handle("/sse", mcpHTTP)
		s.registerMCPOAuthRoutes(mux)
	}

	return withSecurityHeaders(s.withCORS(mux))
}

func (s *Server) handleLiveWS(w http.ResponseWriter, r *http.Request) {
	if s.liveProxy == nil {
		http.Error(w, "Live transcription proxy not available", http.StatusServiceUnavailable)
		return
	}
	s.liveProxy.HandleWebSocket(w, r)
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func addVaryHeader(h http.Header, value string) {
	for _, existing := range h.Values("Vary") {
		for token := range strings.SplitSeq(existing, ",") {
			if strings.EqualFold(strings.TrimSpace(token), value) {
				return
			}
		}
	}
	h.Add("Vary", value)
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// MCP endpoints (/mcp, /sse) enforce their own MCP-aware netsec.OriginPolicy,
		// and OAuth discovery/token endpoints manage their own public CORS headers.
		if s.mcpEnabled && (isMCPPath(r.URL.Path) || isMCPOAuthPublicCORSPath(r.URL.Path)) {
			next.ServeHTTP(w, r)
			return
		}
		if len(s.allowedOrigins) > 0 {
			addVaryHeader(w.Header(), "Origin")
		}

		origin := strings.TrimSpace(r.Header.Get("Origin"))
		matchedOrigin, allowed := isAllowedOrigin(origin, s.allowedOrigins)

		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", matchedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Range, If-None-Match")
			w.Header().Set("Access-Control-Expose-Headers", "Accept-Ranges, Content-Range, Content-Length, ETag")
		}

		if r.Method == http.MethodOptions {
			if allowed || isSameOriginRequest(r, origin) {
				w.WriteHeader(http.StatusOK)
				return
			}
			if origin != "" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "omi-pixel",
		"version": Version,
	})
}

func (s *Server) handleClientConfig(w http.ResponseWriter, _ *http.Request) {
	respondJSON(w, http.StatusOK, map[string]any{
		"project_id":          s.webConfig.ProjectID,
		"api_key":             s.webConfig.APIKey,
		"app_id":              s.webConfig.AppID,
		"messaging_sender_id": s.webConfig.MessagingSenderID,
		"auth_domain":         s.webConfig.AuthDomain,
		"storage_bucket":      s.webConfig.StorageBucket,
		"auth_disabled":       s.webConfig.AuthDisabled,
	})
}

func (s *Server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}
	role := CallerRole(r.Context())
	if role == "" {
		if isAdmin {
			role = "admin"
		} else {
			role = "member"
		}
	}
	authDisabled := s.webConfig.AuthDisabled || s.auth == nil || s.auth.disabled
	respondJSON(w, http.StatusOK, map[string]any{
		"uid":           callerUID,
		"email":         callerEmail,
		"role":          role,
		"is_admin":      isAdmin,
		"auth_disabled": authDisabled,
		"mcp_enabled":   s.mcpEnabled,
	})
}

type CreateSessionRequest struct {
	ID                string    `json:"id"`
	DeviceID          string    `json:"device_id"`
	Title             string    `json:"title"`
	Language          string    `json:"language"`
	TranscriptionMode string    `json:"transcription_mode,omitempty"`
	StartedAt         time.Time `json:"started_at"`
}

func (s *Server) requireCaller(w http.ResponseWriter, r *http.Request) (uid, email string, isAdmin, ok bool) {
	uid, email = CallerIdentity(r.Context())
	if uid == "" {
		http.Error(w, "unauthorized: missing caller uid", http.StatusUnauthorized)
		return "", "", false, false
	}
	return uid, strings.ToLower(strings.TrimSpace(email)), IsCallerAdmin(r.Context()), true
}

// checkReadableSession validates a pre-fetched session and error for read access.
// Missing or unauthorized sessions both return HTTP 404 ("session not found") to prevent
// cross-user session ID enumeration; unexpected store errors are logged and return HTTP 500.
func (s *Server) checkReadableSession(w http.ResponseWriter, id string, session *Session, err error, callerUID, callerEmail string, isAdmin bool) bool {
	if err != nil {
		if isSessionNotFoundError(err) {
			http.Error(w, "session not found", http.StatusNotFound)
			return false
		}
		log.Printf("Failed to load session %s: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return false
	}
	if !canReadSession(session, callerUID, callerEmail, isAdmin) {
		http.Error(w, "session not found", http.StatusNotFound)
		return false
	}
	return true
}

func (s *Server) loadReadableSession(w http.ResponseWriter, ctx context.Context, id, callerUID, callerEmail string, isAdmin bool) (*Session, bool) {
	session, err := s.store.GetSession(ctx, id)
	if !s.checkReadableSession(w, id, session, err, callerUID, callerEmail, isAdmin) {
		return nil, false
	}
	return session, true
}

// checkModifiableSession validates a pre-fetched session and error for write/modify access.
// Missing sessions and sessions unreadable by the caller return uniform HTTP 404 ("session not found").
// Shared read-only viewers (who already have read access) receive HTTP 403 ("forbidden").
// Unexpected store errors are logged server-side and return HTTP 500 ("internal server error").
func (s *Server) checkModifiableSession(w http.ResponseWriter, id string, session *Session, err error, callerUID, callerEmail string, isAdmin bool) bool {
	if err != nil {
		if isSessionNotFoundError(err) {
			http.Error(w, "session not found", http.StatusNotFound)
			return false
		}
		log.Printf("Failed to load session %s: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return false
	}
	if !canModifySession(session, callerUID, isAdmin) {
		if canReadSession(session, callerUID, callerEmail, isAdmin) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return false
		}
		http.Error(w, "session not found", http.StatusNotFound)
		return false
	}
	return true
}

// loadModifiableSession loads a session and verifies write/modify access.
func (s *Server) loadModifiableSession(w http.ResponseWriter, ctx context.Context, id, callerUID, callerEmail string, isAdmin bool) (*Session, bool) {
	session, err := s.store.GetSession(ctx, id)
	if !s.checkModifiableSession(w, id, session, err, callerUID, callerEmail, isAdmin) {
		return nil, false
	}
	return session, true
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	var req CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.ID == "" {
		req.ID = fmt.Sprintf("sess_%d", time.Now().UnixNano())
	} else if !isValidSessionID(req.ID) {
		http.Error(w, "invalid session id format", http.StatusBadRequest)
		return
	}

	if existing, err := s.store.GetSession(r.Context(), req.ID); err == nil {
		if !canModifySession(existing, callerUID, isAdmin) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	} else if !isSessionNotFoundError(err) {
		log.Printf("[handleCreateSession] Failed to check existing session %s: %v", req.ID, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if req.StartedAt.IsZero() {
		req.StartedAt = time.Now().UTC()
	}
	req.StartedAt = req.StartedAt.UTC()

	session := &Session{
		ID:                req.ID,
		OwnerUID:          callerUID,
		OwnerEmail:        callerEmail,
		DeviceID:          req.DeviceID,
		Title:             req.Title,
		Language:          req.Language,
		TranscriptionMode: NormalizeTranscriptionMode(req.TranscriptionMode),
		Status:            StatusRecording,
		StartedAt:         req.StartedAt,
	}

	if err := s.store.SaveSession(r.Context(), session); err != nil {
		log.Printf("Failed to save session: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusCreated, session)
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	sessions, err := s.store.ListSessions(r.Context(), SessionFilter{
		CallerUID:   callerUID,
		CallerEmail: callerEmail,
		IsAdmin:     isAdmin,
	}, 50)
	if err != nil {
		log.Printf("Failed to list sessions: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if sessions == nil {
		sessions = []*Session{}
	}
	list := make([]*Session, 0, len(sessions))
	for _, sess := range sessions {
		if sess == nil {
			continue
		}
		item := cloneSession(sess)
		item.HasSmartTranscript = item.HasSmartTranscript || strings.TrimSpace(item.SmartTranscript) != ""
		item.SmartTranscript = ""
		list = append(list, item)
	}
	respondJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if !isValidSessionID(id) {
		http.Error(w, "missing or invalid session id", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	segCtx, cancelSegments := context.WithCancel(ctx)
	defer cancelSegments()

	var (
		session     *Session
		sessionErr  error
		segments    []Segment
		segmentsErr error
		wg          sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		session, sessionErr = s.store.GetSession(ctx, id)
		if sessionErr != nil || !canReadSession(session, callerUID, callerEmail, isAdmin) {
			cancelSegments()
		}
	}()
	go func() {
		defer wg.Done()
		segments, segmentsErr = s.store.GetSegments(segCtx, id)
	}()
	wg.Wait()

	if !s.checkReadableSession(w, id, session, sessionErr, callerUID, callerEmail, isAdmin) {
		return
	}
	if segmentsErr != nil {
		log.Printf("[handleGetSession] Failed to load segments for session %s: %v", id, segmentsErr)
		http.Error(w, "failed to load session segments", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, &SessionDetail{
		Session:  *session,
		Segments: ApplySpeakerLabels(session, segments),
	})
}

func (s *Server) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if !isValidSessionID(id) {
		http.Error(w, "missing or invalid session id", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	if _, ok := s.loadModifiableSession(w, ctx, id, callerUID, callerEmail, isAdmin); !ok {
		return
	}

	if s.liveProxy != nil {
		s.liveProxy.CancelPendingOrphanRecovery(id)
	}

	var wg sync.WaitGroup
	if s.audioStore != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.audioStore.DeleteWAV(ctx, id); err != nil {
				log.Printf("[handleDeleteSession] Warning: failed deleting WAV for session %s: %v", id, err)
			}
		}()
	}

	deleteErr := s.store.DeleteSession(ctx, id)
	wg.Wait()

	if deleteErr != nil {
		log.Printf("[handleDeleteSession] Failed deleting session %s: %v", id, deleteErr)
		http.Error(w, "failed to delete session", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"status": "deleted",
		"id":     id,
	})
}

func (s *Server) handleUploadAudio(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if !isValidSessionID(id) {
		http.Error(w, "missing or invalid session id", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	existingSession, existingErr := s.store.GetSession(ctx, id)
	if existingErr != nil && !isSessionNotFoundError(existingErr) {
		log.Printf("[handleUploadAudio] Failed to load session %s: %v", id, existingErr)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if existingErr == nil && !canModifySession(existingSession, callerUID, isAdmin) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	asyncMode := r.URL.Query().Get("async") == "true" || r.URL.Query().Get("async") == "1"
	releaseAsyncSlot := false
	if asyncMode {
		if !s.tryAcquireAsyncSlot() {
			w.Header().Set("Retry-After", "5")
			http.Error(w, "too many concurrent async audio jobs; please retry shortly", http.StatusTooManyRequests)
			return
		}
		releaseAsyncSlot = true
		defer func() {
			if releaseAsyncSlot {
				s.releaseAsyncSlot()
			}
		}()
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAudioBodyBytes)

	// 1. Spool incoming WAV payload directly to a temp file while streaming SHA-256
	// so large uploads (up to 50 MiB) never need to be buffered in Go heap RAM.
	tmpFile, err := os.CreateTemp(s.uploadTempDir, "omi-upload-*.wav")
	if err != nil {
		log.Printf("[handleUploadAudio] Failed to create temp spool file for session %s: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	tmpPath := tmpFile.Name()
	tmpCleaned := false
	cleanupTempFile := func() {
		if tmpCleaned {
			return
		}
		tmpCleaned = true
		_ = tmpFile.Close()
		if rmErr := os.Remove(tmpPath); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			log.Printf("[handleUploadAudio] Failed to remove temp spool file %s: %v", tmpPath, rmErr)
		}
	}
	defer cleanupTempFile()

	hasher := sha256.New()
	spoolWriter := io.MultiWriter(tmpFile, hasher)
	var audioSize int64
	contentType := r.Header.Get("Content-Type")

	if strings.HasPrefix(contentType, "multipart/form-data") {
		mr, err := r.MultipartReader()
		if err != nil {
			http.Error(w, "failed to parse multipart form", http.StatusBadRequest)
			return
		}
		foundAudio := false
		for {
			part, err := mr.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				http.Error(w, "failed to parse multipart form", http.StatusBadRequest)
				return
			}
			if part.FormName() != "audio" {
				_ = part.Close()
				continue
			}
			foundAudio = true
			n, copyErr := io.Copy(spoolWriter, io.LimitReader(part, maxAudioBodyBytes+1))
			_ = part.Close()
			if copyErr != nil {
				var maxBytesErr *http.MaxBytesError
				if errors.As(copyErr, &maxBytesErr) || errors.Is(copyErr, io.ErrUnexpectedEOF) {
					http.Error(w, "failed to parse multipart form", http.StatusBadRequest)
					return
				}
				log.Printf("[handleUploadAudio] Failed to spool multipart audio for session %s: %v", id, copyErr)
				http.Error(w, "failed to read audio file", http.StatusInternalServerError)
				return
			}
			if n > maxAudioBodyBytes {
				http.Error(w, "audio payload exceeds maximum allowed size", http.StatusRequestEntityTooLarge)
				return
			}
			audioSize = n
			break
		}
		if !foundAudio {
			http.Error(w, "missing 'audio' file part in form", http.StatusBadRequest)
			return
		}
	} else {
		// Stream raw WAV body directly into the temp spool file + SHA-256 hasher
		n, copyErr := io.Copy(spoolWriter, io.LimitReader(r.Body, maxAudioBodyBytes+1))
		if copyErr != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(copyErr, &maxBytesErr) {
				http.Error(w, "audio payload exceeds maximum allowed size", http.StatusRequestEntityTooLarge)
				return
			}
			log.Printf("[handleUploadAudio] Failed to spool raw audio for session %s: %v", id, copyErr)
			http.Error(w, "failed to read raw audio body", http.StatusBadRequest)
			return
		}
		if n > maxAudioBodyBytes {
			http.Error(w, "audio payload exceeds maximum allowed size", http.StatusRequestEntityTooLarge)
			return
		}
		audioSize = n
	}

	if audioSize < 44 { // minimum WAV header size
		http.Error(w, "audio payload is too small to be a valid WAV", http.StatusBadRequest)
		return
	}

	audioHash := hex.EncodeToString(hasher.Sum(nil))

	// 2. Read existing session or create placeholder; guard against duplicate uploads
	session := existingSession
	if existingErr != nil {
		session = &Session{
			ID:         id,
			OwnerUID:   callerUID,
			OwnerEmail: callerEmail,
			Status:     StatusProcessing,
			StartedAt:  time.Now().UTC(),
		}
	} else if session.Status == StatusCompleted && session.AudioSHA256 != "" {
		if session.AudioSHA256 == audioHash {
			// Exact duplicate retry: return existing completed session without re-uploading or re-diarizing
			log.Printf("[handleUploadAudio] Idempotent hit: session %s already completed with identical audio (%s, %d bytes)", id, audioHash[:12], audioSize)
			segs, _ := s.store.GetSegments(ctx, id)
			if segs == nil {
				segs = []Segment{}
			}
			respondJSON(w, http.StatusOK, &SessionDetail{
				Session:  *session,
				Segments: segs,
			})
			return
		}
		if session.HasAudio || session.AudioURL != "" {
			// Different audio uploaded for an already-completed session: preserve both as a linked sibling
			dupID := buildDuplicateSessionID(id, audioHash)
			if dupExisting, dupErr := s.store.GetSession(ctx, dupID); dupErr == nil {
				if !canModifySession(dupExisting, callerUID, isAdmin) {
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
			} else if !isSessionNotFoundError(dupErr) {
				log.Printf("[handleUploadAudio] Failed to check duplicate session %s: %v", dupID, dupErr)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			log.Printf("[handleUploadAudio] Different audio uploaded for completed session %s (old=%dB new=%dB); preserving as sibling %s", id, session.AudioBytes, audioSize, dupID)
			id = dupID
			session = &Session{
				ID:                dupID,
				OwnerUID:          callerUID,
				OwnerEmail:        callerEmail,
				DeviceID:          session.DeviceID,
				Title:             session.Title,
				Language:          session.Language,
				TranscriptionMode: session.TranscriptionMode,
				StartedAt:         session.StartedAt,
				DuplicateOf:       session.ID,
				Status:            StatusProcessing,
			}
		}
	}

	session.Status = StatusProcessing
	session.ErrorMessage = ""
	session.AudioSHA256 = audioHash
	session.AudioBytes = audioSize

	// 3. Check query params for summary preference, summary model, and transcription mode
	generateSummary := true
	if summaryParam := r.URL.Query().Get("summary"); summaryParam != "" {
		generateSummary = (summaryParam == "true" || summaryParam == "1")
	}
	summaryModelOverride := ResolveSummaryModel(r.URL.Query().Get("summary_model"), "")
	if modeParam := r.URL.Query().Get("mode"); modeParam != "" {
		session.TranscriptionMode = NormalizeTranscriptionMode(modeParam)
	} else if session.TranscriptionMode == "" {
		session.TranscriptionMode = "verbatim"
	}

	// 4. Stream spooled WAV to GCS (or fallback to UploadWAV / inline audio bytes when no gs:// URI)
	var gcsURI string
	var audioBytes []byte
	if s.audioStore != nil {
		if _, err := tmpFile.Seek(0, io.SeekStart); err != nil {
			log.Printf("[handleUploadAudio] Failed seeking temp spool file for session %s: %v", id, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if streamingStore, ok := s.audioStore.(StreamingAudioStore); ok {
			uri, err := streamingStore.UploadWAVReader(ctx, id, tmpFile)
			if err != nil {
				log.Printf("[handleUploadAudio] Streaming audio store upload failed (%v), falling back to inline audio", err)
			} else if uri != "" {
				session.AudioURL = uri
				session.HasAudio = true
				if strings.HasPrefix(uri, "gs://") {
					gcsURI = uri
				}
			}
		} else {
			wavBytes, readErr := io.ReadAll(io.LimitReader(tmpFile, maxAudioBodyBytes+1))
			if readErr != nil {
				log.Printf("[handleUploadAudio] Failed reading temp spool file for session %s: %v", id, readErr)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			uri, err := s.audioStore.UploadWAV(ctx, id, wavBytes)
			if err != nil {
				log.Printf("[handleUploadAudio] Audio store upload failed (%v), falling back to inline audio", err)
				audioBytes = wavBytes
			} else if uri != "" {
				session.AudioURL = uri
				session.HasAudio = true
				if strings.HasPrefix(uri, "gs://") {
					gcsURI = uri
				} else {
					audioBytes = wavBytes
				}
			} else {
				audioBytes = wavBytes
			}
		}
	}

	// Only load WAV bytes into RAM when no gs:// URI is available (local no-auth / fallback mode).
	if gcsURI == "" && audioBytes == nil {
		if _, err := tmpFile.Seek(0, io.SeekStart); err != nil {
			log.Printf("[handleUploadAudio] Failed seeking temp spool file for inline fallback on session %s: %v", id, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		wavBytes, readErr := io.ReadAll(io.LimitReader(tmpFile, maxAudioBodyBytes+1))
		if readErr != nil {
			log.Printf("[handleUploadAudio] Failed reading temp spool file for inline fallback on session %s: %v", id, readErr)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		audioBytes = wavBytes
	}

	// Release the temp spool file before persisting or running long diarization calls.
	cleanupTempFile()

	if err := s.store.SaveSession(ctx, session); err != nil {
		log.Printf("[handleUploadAudio] Failed to persist processing session %s: %v", id, err)
	}
	if s.liveProxy != nil {
		s.liveProxy.CancelPendingOrphanRecovery(id)
	}

	if asyncMode {
		sessionCopy := *session
		s.bgWg.Add(1)
		releaseAsyncSlot = false
		go func() {
			defer s.bgWg.Done()
			defer s.releaseAsyncSlot()
			bgCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
			defer cancel()
			if _, err := s.runDiarizationAndPersist(bgCtx, &sessionCopy, audioBytes, gcsURI, generateSummary, summaryModelOverride); err != nil {
				log.Printf("[handleUploadAudio] Async diarization failed for session %s: %v", sessionCopy.ID, err)
			}
		}()

		respondJSON(w, http.StatusAccepted, &SessionDetail{
			Session:  *session,
			Segments: []Segment{},
		})
		return
	}

	// 5. Perform synchronous Gemini 3.5 Transcribe structured diarization & AI title/summary
	detail, err := s.runDiarizationAndPersist(ctx, session, audioBytes, gcsURI, generateSummary, summaryModelOverride)
	if err != nil {
		log.Printf("[handleUploadAudio] Diarization failed for session %s: %v", session.ID, err)
		http.Error(w, "diarization failed", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, detail)
}

// sanitizeDiarizationFailure maps internal diarization errors to concise,
// actionable, user-safe messages without exposing internal GCP project IDs,
// bucket paths, service account emails, tokens, stack traces, or raw upstream payloads.
func sanitizeDiarizationFailure(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "Transcription timed out before finishing. Please try reprocessing the session."
	}
	if errors.Is(err, context.Canceled) {
		return "Transcription was canceled before completion. Please try reprocessing the session."
	}
	if errors.Is(err, ErrTooManySegments) {
		return "Transcript exceeded the maximum supported segment limit for a single session."
	}
	if isAudioNotFoundError(err) {
		return "Recorded audio could not be found for transcription."
	}

	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "http 429"),
		strings.Contains(lower, "code 429"),
		strings.Contains(lower, "resource_exhausted"),
		strings.Contains(lower, "too many requests"),
		strings.Contains(lower, "rate limit"),
		strings.Contains(lower, "quota"):
		return "Transcription service is temporarily rate-limited. Please retry in a few moments."
	case strings.Contains(lower, "http 504"),
		strings.Contains(lower, "gateway timeout"),
		strings.Contains(lower, "deadline exceeded"),
		strings.Contains(lower, "timed out"),
		strings.Contains(lower, "timeout"):
		return "Transcription timed out before finishing. Please try reprocessing the session."
	case strings.Contains(lower, "http 401"),
		strings.Contains(lower, "http 403"),
		strings.Contains(lower, "code 401"),
		strings.Contains(lower, "code 403"),
		strings.Contains(lower, "permission_denied"),
		strings.Contains(lower, "permission denied"),
		strings.Contains(lower, "unauthenticated"),
		strings.Contains(lower, "unauthorized"),
		strings.Contains(lower, "oauth token"),
		strings.Contains(lower, "credentials not initialized"),
		strings.Contains(lower, "is not configured"):
		return "Transcription service authentication or configuration failed. Contact the administrator."
	case strings.Contains(lower, "http 404"),
		strings.Contains(lower, "code 404"),
		strings.Contains(lower, "no such object"),
		strings.Contains(lower, "audio not found"):
		return "Recorded audio could not be found for transcription."
	case strings.Contains(lower, "http 400"),
		strings.Contains(lower, "code 400"),
		strings.Contains(lower, "invalid_argument"),
		strings.Contains(lower, "invalid argument"),
		strings.Contains(lower, "no transcription candidates"),
		strings.Contains(lower, "empty audio"),
		strings.Contains(lower, "corrupt"),
		strings.Contains(lower, "too small"),
		strings.Contains(lower, "unsupported audio"):
		return "Audio could not be transcribed because the recording was empty or invalid."
	case strings.Contains(lower, "http 500"),
		strings.Contains(lower, "http 502"),
		strings.Contains(lower, "http 503"),
		strings.Contains(lower, "code 500"),
		strings.Contains(lower, "code 502"),
		strings.Contains(lower, "code 503"),
		strings.Contains(lower, "service unavailable"),
		strings.Contains(lower, "bad gateway"),
		strings.Contains(lower, "temporarily unavailable"):
		return "Transcription service is temporarily unavailable. Please try reprocessing the session."
	case strings.Contains(lower, "context canceled"):
		return "Transcription was canceled before completion. Please try reprocessing the session."
	default:
		return "Transcription failed due to a processing error. Please try reprocessing the session."
	}
}

func (s *Server) runDiarizationAndPersist(
	ctx context.Context,
	session *Session,
	audioBytes []byte,
	gcsURI string,
	generateSummary bool,
	summaryModelOverride string,
) (*SessionDetail, error) {
	if s.gemini == nil {
		err := fmt.Errorf("gemini client is not configured")
		session.Status = StatusFailed
		session.ErrorMessage = sanitizeDiarizationFailure(err)
		_ = s.store.SaveSession(ctx, session)
		return nil, err
	}

	loggedBytes := session.AudioBytes
	if loggedBytes == 0 {
		loggedBytes = int64(len(audioBytes))
	}
	log.Printf("Running Gemini 3.5 diarization for session %s (gcs=%s, bytes=%d, summary=%v, summaryModel=%q, mode=%q)...", session.ID, gcsURI, loggedBytes, generateSummary, summaryModelOverride, session.TranscriptionMode)
	diarized, err := s.gemini.DiarizeAudio(ctx, audioBytes, gcsURI, session.Language, generateSummary, summaryModelOverride, session.TranscriptionMode)
	if err != nil {
		log.Printf("Gemini diarization failed for session %s: %v", session.ID, err)
		session.Status = StatusFailed
		session.ErrorMessage = sanitizeDiarizationFailure(err)
		_ = s.store.SaveSession(ctx, session)
		return nil, err
	}
	if len(diarized.Segments) > maxSegmentsPerSession {
		err := fmt.Errorf("diarization produced %d segments (limit %d): %w", len(diarized.Segments), maxSegmentsPerSession, ErrTooManySegments)
		log.Printf("Gemini diarization exceeded segment limit for session %s: %v", session.ID, err)
		session.Status = StatusFailed
		session.ErrorMessage = sanitizeDiarizationFailure(err)
		_ = s.store.SaveSession(ctx, session)
		return nil, err
	}

	now := time.Now().UTC()
	session.Status = StatusCompleted
	session.ErrorMessage = ""
	session.FinishedAt = &now
	if diarized.Title != "" {
		session.Title = diarized.Title
	}
	if diarized.Summary != "" {
		session.Summary = diarized.Summary
	}
	if diarized.SmartTranscript != "" {
		session.SmartTranscript = diarized.SmartTranscript
		session.HasSmartTranscript = strings.TrimSpace(session.SmartTranscript) != ""
	}
	if len(diarized.Segments) > 0 {
		lastSeg := diarized.Segments[len(diarized.Segments)-1]
		session.DurationSeconds = lastSeg.End
	}

	sessionID := session.ID
	var persistWg sync.WaitGroup
	persistWg.Add(2)
	go func() {
		defer persistWg.Done()
		if err := s.store.SaveSession(ctx, session); err != nil {
			log.Printf("Failed to update session %s: %v", sessionID, err)
		}
	}()
	go func() {
		defer persistWg.Done()
		if err := s.store.SaveSegments(ctx, sessionID, diarized.Segments); err != nil {
			log.Printf("Failed to save segments for session %s: %v", sessionID, err)
		}
	}()
	persistWg.Wait()

	return &SessionDetail{
		Session:  *session,
		Segments: diarized.Segments,
	}, nil
}

func (s *Server) handleReprocessSession(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if !isValidSessionID(id) {
		http.Error(w, "missing or invalid session id", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	session, ok := s.loadModifiableSession(w, ctx, id, callerUID, callerEmail, isAdmin)
	if !ok {
		return
	}

	asyncMode := r.URL.Query().Get("async") == "true" || r.URL.Query().Get("async") == "1"
	releaseAsyncSlot := false
	if asyncMode {
		if !s.tryAcquireAsyncSlot() {
			w.Header().Set("Retry-After", "5")
			http.Error(w, "too many concurrent async audio jobs; please retry shortly", http.StatusTooManyRequests)
			return
		}
		releaseAsyncSlot = true
		defer func() {
			if releaseAsyncSlot {
				s.releaseAsyncSlot()
			}
		}()
	}

	var gcsURI string
	if strings.HasPrefix(session.AudioURL, "gs://") {
		gcsURI = session.AudioURL
	}

	var audioBytes []byte
	if gcsURI != "" {
		size, err := s.audioStore.StatWAV(ctx, id)
		if err != nil {
			log.Printf("[handleReprocessSession] Failed to stat audio for session %s: %v", id, err)
			if isAudioNotFoundError(err) {
				http.Error(w, "audio not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if size < 44 {
			http.Error(w, "stored audio is invalid or unreadable", http.StatusInternalServerError)
			return
		}
	} else {
		reader, _, err := s.audioStore.DownloadWAV(ctx, id)
		if err != nil {
			log.Printf("[handleReprocessSession] Failed to download audio for session %s: %v", id, err)
			if isAudioNotFoundError(err) {
				http.Error(w, "audio not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		audioBytes, err = io.ReadAll(io.LimitReader(reader, maxAudioBodyBytes))
		_ = reader.Close()
		if err != nil || len(audioBytes) < 44 {
			http.Error(w, "stored audio is invalid or unreadable", http.StatusInternalServerError)
			return
		}
	}

	generateSummary := true
	if summaryParam := r.URL.Query().Get("summary"); summaryParam != "" {
		generateSummary = (summaryParam == "true" || summaryParam == "1")
	}
	summaryModelOverride := ResolveSummaryModel(r.URL.Query().Get("summary_model"), "")
	if modeParam := r.URL.Query().Get("mode"); modeParam != "" {
		session.TranscriptionMode = NormalizeTranscriptionMode(modeParam)
	}

	session.Status = StatusProcessing
	session.ErrorMessage = ""
	_ = s.store.SaveSession(ctx, session)

	if asyncMode {
		sessionCopy := *session
		s.bgWg.Add(1)
		releaseAsyncSlot = false
		go func() {
			defer s.bgWg.Done()
			defer s.releaseAsyncSlot()
			bgCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
			defer cancel()
			if _, err := s.runDiarizationAndPersist(bgCtx, &sessionCopy, audioBytes, gcsURI, generateSummary, summaryModelOverride); err != nil {
				log.Printf("[handleReprocessSession] Async reprocess failed for %s: %v", sessionCopy.ID, err)
			}
		}()

		respondJSON(w, http.StatusAccepted, &SessionDetail{
			Session:  *session,
			Segments: []Segment{},
		})
		return
	}

	detail, err := s.runDiarizationAndPersist(ctx, session, audioBytes, gcsURI, generateSummary, summaryModelOverride)
	if err != nil {
		log.Printf("[handleReprocessSession] Diarization failed for session %s: %v", session.ID, err)
		http.Error(w, "diarization failed", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, detail)
}

func formatTranscriptForSummary(session *Session, labeledSegments []Segment) string {
	var sb strings.Builder
	for _, seg := range labeledSegments {
		text := strings.TrimSpace(seg.Text)
		if text == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte('\n')
		}
		speaker := strings.TrimSpace(seg.Speaker)
		if speaker != "" {
			fmt.Fprintf(&sb, "%s: %s", speaker, text)
		} else {
			sb.WriteString(text)
		}
	}
	if sb.Len() > 0 {
		return sb.String()
	}
	if session != nil {
		return strings.TrimSpace(session.SmartTranscript)
	}
	return ""
}

func (s *Server) handleResummarizeSession(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if !isValidSessionID(id) {
		http.Error(w, "missing or invalid session id", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	session, ok := s.loadModifiableSession(w, ctx, id, callerUID, callerEmail, isAdmin)
	if !ok {
		return
	}

	var req struct {
		SummaryModel string `json:"summary_model"`
	}
	if r.Body != nil {
		r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
	}

	requestedModel := strings.TrimSpace(req.SummaryModel)
	if requestedModel == "" {
		requestedModel = strings.TrimSpace(r.URL.Query().Get("summary_model"))
	}
	summaryModelOverride := ResolveSummaryModel(requestedModel, "")

	switch session.Status {
	case StatusCompleted:
		// OK
	case StatusRecording, StatusProcessing:
		http.Error(w, "session cannot be resummarized while recording or processing", http.StatusConflict)
		return
	case StatusFailed:
		http.Error(w, "cannot resummarize a failed session", http.StatusBadRequest)
		return
	default:
		http.Error(w, "session must be completed before resummarizing", http.StatusConflict)
		return
	}

	segments, err := s.store.GetSegments(ctx, id)
	if err != nil {
		log.Printf("[handleResummarizeSession] Failed to load segments for session %s: %v", id, err)
		http.Error(w, "failed to load session segments", http.StatusInternalServerError)
		return
	}
	labeledSegments := ApplySpeakerLabels(session, segments)

	transcript := formatTranscriptForSummary(session, labeledSegments)
	if transcript == "" {
		http.Error(w, "session has no transcript to summarize", http.StatusBadRequest)
		return
	}

	if s.gemini == nil {
		http.Error(w, "summarization service unavailable", http.StatusServiceUnavailable)
		return
	}
	summarizer, ok := s.gemini.(TranscriptSummarizer)
	if !ok || summarizer == nil {
		http.Error(w, "summarization service unavailable", http.StatusServiceUnavailable)
		return
	}
	if gc, isGC := summarizer.(*GeminiClient); isGC && gc == nil {
		http.Error(w, "summarization service unavailable", http.StatusServiceUnavailable)
		return
	}

	title, summary, err := summarizer.SummarizeTranscript(ctx, transcript, summaryModelOverride)
	if err != nil {
		log.Printf("[handleResummarizeSession] Failed to resummarize session %s: %v", id, err)
		http.Error(w, "failed to resummarize session", http.StatusInternalServerError)
		return
	}

	if cleanTitle := strings.TrimSpace(title); cleanTitle != "" {
		session.Title = cleanTitle
	}
	session.Summary = strings.TrimSpace(summary)

	if err := s.store.SaveSession(ctx, session); err != nil {
		log.Printf("[handleResummarizeSession] Failed to save resummarized session %s: %v", id, err)
		http.Error(w, "failed to save session", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, &SessionDetail{
		Session:  *session,
		Segments: labeledSegments,
	})
}

type SaveSegmentsRequest struct {
	Segments []Segment     `json:"segments"`
	Title    string        `json:"title,omitempty"`
	Summary  string        `json:"summary,omitempty"`
	Status   SessionStatus `json:"status,omitempty"`
}

func (s *Server) handleSaveSegments(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if !isValidSessionID(id) {
		http.Error(w, "missing or invalid session id", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	var req SaveSegmentsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if len(req.Segments) > maxSegmentsPerSession {
		http.Error(w, fmt.Sprintf("too many segments: %d exceeds maximum of %d", len(req.Segments), maxSegmentsPerSession), http.StatusRequestEntityTooLarge)
		return
	}

	targetStatus := StatusCompleted
	if req.Status == StatusFailed {
		targetStatus = StatusFailed
	}

	ctx := r.Context()
	session, err := s.store.GetSession(ctx, id)
	if err != nil {
		if !isSessionNotFoundError(err) {
			log.Printf("[handleSaveSegments] Failed to load session %s: %v", id, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		session = &Session{
			ID:         id,
			OwnerUID:   callerUID,
			OwnerEmail: callerEmail,
			Status:     targetStatus,
			StartedAt:  time.Now().UTC(),
		}
	} else if !canModifySession(session, callerUID, isAdmin) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	if req.Title != "" {
		session.Title = req.Title
	}
	if req.Summary != "" {
		session.Summary = req.Summary
	}
	session.Status = targetStatus
	if targetStatus == StatusCompleted {
		session.ErrorMessage = ""
	}
	now := time.Now().UTC()
	session.FinishedAt = &now

	if len(req.Segments) > 0 {
		session.DurationSeconds = req.Segments[len(req.Segments)-1].End
	}

	if err := s.store.SaveSession(ctx, session); err != nil {
		log.Printf("Failed to save session %s: %v", id, err)
		http.Error(w, "failed to save session", http.StatusInternalServerError)
		return
	}
	if err := s.store.SaveSegments(ctx, id, req.Segments); err != nil {
		if errors.Is(err, ErrTooManySegments) {
			http.Error(w, "too many segments", http.StatusRequestEntityTooLarge)
			return
		}
		log.Printf("Failed to save segments for session %s: %v", id, err)
		http.Error(w, "failed to save segments", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"status": session.Status,
		"count":  len(req.Segments),
	})
}

func (s *Server) handleUpdateSpeakers(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if !isValidSessionID(id) {
		http.Error(w, "missing or invalid session id", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	var req struct {
		SpeakerLabels map[string]string `json:"speaker_labels"`
		UserSpeakerID *int              `json:"user_speaker_id"`
		ClearUser     bool              `json:"clear_user,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	session, ok := s.loadModifiableSession(w, ctx, id, callerUID, callerEmail, isAdmin)
	if !ok {
		return
	}

	if req.SpeakerLabels != nil {
		if session.SpeakerLabels == nil {
			session.SpeakerLabels = make(map[string]string)
		}
		for rawID, rawName := range req.SpeakerLabels {
			speakerID, err := strconv.Atoi(strings.TrimSpace(rawID))
			if err != nil || speakerID < 0 {
				http.Error(w, fmt.Sprintf("invalid speaker_id key %q", rawID), http.StatusBadRequest)
				return
			}
			key := strconv.Itoa(speakerID)
			name := strings.TrimSpace(rawName)
			if len(name) > 80 {
				name = name[:80]
			}
			if name == "" {
				delete(session.SpeakerLabels, key)
			} else {
				session.SpeakerLabels[key] = name
			}
		}
		if len(session.SpeakerLabels) == 0 {
			session.SpeakerLabels = nil
		}
	}

	if req.ClearUser {
		session.UserSpeakerID = nil
	} else if req.UserSpeakerID != nil {
		if *req.UserSpeakerID < 0 {
			session.UserSpeakerID = nil
		} else {
			uid := *req.UserSpeakerID
			session.UserSpeakerID = &uid
		}
	}

	includeSegmentsParam := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("include_segments")))
	if includeSegmentsParam == "false" || includeSegmentsParam == "0" {
		if err := s.store.SaveSession(ctx, session); err != nil {
			log.Printf("[handleUpdateSpeakers] Failed to save speaker labels for session %s: %v", id, err)
			http.Error(w, "failed to save speaker labels", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusOK, session)
		return
	}

	opCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		saveErr     error
		segments    []Segment
		segmentsErr error
		wg          sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		saveErr = s.store.SaveSession(opCtx, session)
		if saveErr != nil {
			cancel()
		}
	}()
	go func() {
		defer wg.Done()
		segments, segmentsErr = s.store.GetSegments(opCtx, id)
		if segmentsErr != nil {
			cancel()
		}
	}()
	wg.Wait()

	if saveErr != nil && (segmentsErr == nil || !errors.Is(saveErr, context.Canceled) || errors.Is(segmentsErr, context.Canceled)) {
		log.Printf("[handleUpdateSpeakers] Failed to save speaker labels for session %s: %v", id, saveErr)
		http.Error(w, "failed to save speaker labels", http.StatusInternalServerError)
		return
	}
	if segmentsErr != nil {
		log.Printf("[handleUpdateSpeakers] Failed to load segments for session %s: %v", id, segmentsErr)
		http.Error(w, "failed to load updated session", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, &SessionDetail{
		Session:  *session,
		Segments: ApplySpeakerLabels(session, segments),
	})
}

func (s *Server) handleUpdateSharing(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if !isValidSessionID(id) {
		http.Error(w, "missing or invalid session id", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	var req struct {
		SharedWith []string `json:"shared_with"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	session, ok := s.loadModifiableSession(w, ctx, id, callerUID, callerEmail, isAdmin)
	if !ok {
		return
	}

	if len(req.SharedWith) > 100 {
		http.Error(w, "shared_with cannot exceed 100 recipients", http.StatusBadRequest)
		return
	}

	ownerEmail := strings.ToLower(strings.TrimSpace(session.OwnerEmail))
	if ownerEmail == "" && session.OwnerUID == callerUID {
		ownerEmail = callerEmail
	}

	seen := make(map[string]bool, len(req.SharedWith))
	normalized := make([]string, 0, len(req.SharedWith))
	for _, raw := range req.SharedWith {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		entry, valid := normalizeShareRecipient(raw)
		if !valid {
			http.Error(w, "invalid recipient in shared_with: must be a valid email address or UID", http.StatusBadRequest)
			return
		}
		if entry == ownerEmail || entry == session.OwnerUID {
			continue
		}
		if !seen[entry] {
			seen[entry] = true
			normalized = append(normalized, entry)
		}
	}

	if len(normalized) == 0 {
		session.SharedWith = nil
	} else {
		session.SharedWith = normalized
	}

	if err := s.store.SaveSession(ctx, session); err != nil {
		log.Printf("[handleUpdateSharing] Failed to update sharing for session %s: %v", id, err)
		http.Error(w, "failed to update sharing", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, session)
}

const audioCacheControl = "private, max-age=3600, must-revalidate"

type byteRangeSpec struct {
	start    int64
	end      int64
	hasEnd   bool
	suffix   int64
	isSuffix bool
}

func parseNonNegativeInt64(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil || v < 0 {
		return 0, false
	}
	return v, true
}

// parseSingleByteRange parses a single RFC 9110 Range header ("bytes=start-end",
// "bytes=start-", or "bytes=-suffix"). Multi-range headers and malformed syntax
// return ok=false so callers fall back to a full 200 OK response.
func parseSingleByteRange(raw string) (byteRangeSpec, bool) {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "bytes=") {
		return byteRangeSpec{}, false
	}
	spec := strings.TrimSpace(strings.TrimPrefix(trimmed, "bytes="))
	if spec == "" || strings.Contains(spec, ",") {
		return byteRangeSpec{}, false
	}
	startStr, endStr, found := strings.Cut(spec, "-")
	if !found {
		return byteRangeSpec{}, false
	}
	startStr = strings.TrimSpace(startStr)
	endStr = strings.TrimSpace(endStr)
	if startStr == "" && endStr == "" {
		return byteRangeSpec{}, false
	}
	if startStr == "" {
		suffix, ok := parseNonNegativeInt64(endStr)
		if !ok {
			return byteRangeSpec{}, false
		}
		return byteRangeSpec{suffix: suffix, isSuffix: true}, true
	}
	start, ok := parseNonNegativeInt64(startStr)
	if !ok {
		return byteRangeSpec{}, false
	}
	if endStr == "" {
		return byteRangeSpec{start: start, hasEnd: false}, true
	}
	end, ok := parseNonNegativeInt64(endStr)
	if !ok || start > end {
		return byteRangeSpec{}, false
	}
	return byteRangeSpec{start: start, end: end, hasEnd: true}, true
}

// resolveByteRange maps a parsed single byte-range spec onto inclusive [start, end]
// bounds for a known positive totalSize. Returns ok=false if unsatisfiable (416).
func resolveByteRange(spec byteRangeSpec, totalSize int64) (start, end int64, ok bool) {
	if totalSize <= 0 {
		return 0, 0, false
	}
	if spec.isSuffix {
		if spec.suffix <= 0 {
			return 0, 0, false
		}
		if spec.suffix >= totalSize {
			return 0, totalSize - 1, true
		}
		return totalSize - spec.suffix, totalSize - 1, true
	}
	if spec.start >= totalSize {
		return 0, 0, false
	}
	start = spec.start
	if !spec.hasEnd || spec.end >= totalSize {
		end = totalSize - 1
	} else {
		end = spec.end
	}
	return start, end, true
}

func audioETag(sha256Hex string) string {
	h := strings.TrimSpace(sha256Hex)
	if h == "" {
		return ""
	}
	return fmt.Sprintf("%q", h)
}

// ifNoneMatchMatches evaluates an HTTP If-None-Match header list against a strong
// quoted ETag using RFC 9110 weak comparison.
func ifNoneMatchMatches(headers []string, etag string) bool {
	if etag == "" || len(headers) == 0 {
		return false
	}
	for _, h := range headers {
		for part := range strings.SplitSeq(h, ",") {
			candidate := strings.TrimSpace(part)
			if candidate == "" {
				continue
			}
			if candidate == "*" {
				return true
			}
			candidate = strings.TrimPrefix(candidate, "W/")
			if candidate == etag {
				return true
			}
		}
	}
	return false
}

func setAudioCacheHeaders(w http.ResponseWriter, etag string) {
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", audioCacheControl)
	addVaryHeader(w.Header(), "Authorization")
	if etag != "" {
		w.Header().Set("ETag", etag)
	}
}

func writeRangeNotSatisfiable(w http.ResponseWriter, totalSize int64) {
	w.Header().Set("Accept-Ranges", "bytes")
	if totalSize >= 0 {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", totalSize))
	} else {
		w.Header().Set("Content-Range", "bytes */*")
	}
	w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
}

func (s *Server) handleDownloadAudio(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if !isValidSessionID(id) {
		http.Error(w, "missing or invalid session id", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	session, ok := s.loadReadableSession(w, ctx, id, callerUID, callerEmail, isAdmin)
	if !ok {
		return
	}
	if !session.HasAudio {
		http.Error(w, "audio not found", http.StatusNotFound)
		return
	}

	etag := audioETag(session.AudioSHA256)
	if ifNoneMatchMatches(r.Header.Values("If-None-Match"), etag) {
		setAudioCacheHeaders(w, etag)
		w.WriteHeader(http.StatusNotModified)
		return
	}

	if rangeHeader := r.Header.Get("Range"); rangeHeader != "" {
		if spec, valid := parseSingleByteRange(rangeHeader); valid {
			var offset, length int64
			if session.AudioBytes > 0 {
				start, end, satisfiable := resolveByteRange(spec, session.AudioBytes)
				if !satisfiable {
					writeRangeNotSatisfiable(w, session.AudioBytes)
					return
				}
				offset = start
				length = end - start + 1
			} else {
				// Legacy session without persisted AudioBytes: delegate range resolution to storage.
				if spec.isSuffix {
					if spec.suffix <= 0 {
						offset = 0
						length = 0
					} else {
						offset = -spec.suffix
						length = -1
					}
				} else if !spec.hasEnd {
					offset = spec.start
					length = -1
				} else {
					offset = spec.start
					length = spec.end - spec.start + 1
				}
			}

			reader, rng, err := s.audioStore.DownloadWAVRange(ctx, id, offset, length)
			if err != nil {
				var rangeErr *RangeNotSatisfiableError
				if errors.As(err, &rangeErr) {
					total := rangeErr.TotalSize
					if total < 0 && session.AudioBytes > 0 {
						total = session.AudioBytes
					}
					writeRangeNotSatisfiable(w, total)
					return
				}
				log.Printf("[handleDownloadAudio] Failed to download audio range for session %s: %v", id, err)
				if isAudioNotFoundError(err) {
					http.Error(w, "audio not found", http.StatusNotFound)
					return
				}
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			defer func() { _ = reader.Close() }()

			total := rng.TotalSize
			if total <= 0 {
				total = session.AudioBytes
			}
			start := rng.Start
			sliceLen := rng.Length
			if sliceLen <= 0 && length > 0 {
				sliceLen = length
			}
			if sliceLen <= 0 || total <= 0 {
				writeRangeNotSatisfiable(w, total)
				return
			}
			end := start + sliceLen - 1

			setAudioCacheHeaders(w, etag)
			w.Header().Set("Content-Type", "audio/wav")
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, total))
			w.Header().Set("Content-Length", strconv.FormatInt(sliceLen, 10))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = io.Copy(w, reader)
			return
		}
	}

	reader, size, err := s.audioStore.DownloadWAV(ctx, id)
	if err != nil {
		log.Printf("[handleDownloadAudio] Failed to download audio for session %s: %v", id, err)
		if isAudioNotFoundError(err) {
			http.Error(w, "audio not found", http.StatusNotFound)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer func() { _ = reader.Close() }()

	setAudioCacheHeaders(w, etag)
	w.Header().Set("Content-Type", "audio/wav")
	if size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, reader)
}

func buildDuplicateSessionID(baseID, audioHash string) string {
	suffix := "_dup_" + audioHash[:6]
	maxBase := 64 - len(suffix)
	if len(baseID) > maxBase {
		baseID = baseID[:maxBase]
	}
	return baseID + suffix
}

func (s *Server) handleResolveDuplicate(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, isAdmin, ok := s.requireCaller(w, r)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)

	var req struct {
		KeepIDs   []string `json:"keep_ids"`
		DeleteIDs []string `json:"delete_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}
	if len(req.KeepIDs) == 0 && len(req.DeleteIDs) == 0 {
		http.Error(w, "keep_ids or delete_ids is required", http.StatusBadRequest)
		return
	}
	maxIDs := s.maxResolveDuplicateIDs
	if maxIDs <= 0 {
		maxIDs = defaultMaxResolveDuplicateIDs
	}
	if len(req.KeepIDs) > maxIDs || len(req.DeleteIDs) > maxIDs {
		http.Error(w, fmt.Sprintf("keep_ids and delete_ids may each contain at most %d ids", maxIDs), http.StatusBadRequest)
		return
	}

	deleteSet := make(map[string]bool, len(req.DeleteIDs))
	deleteIDs := make([]string, 0, len(req.DeleteIDs))
	for _, id := range req.DeleteIDs {
		if !isValidSessionID(id) {
			http.Error(w, "invalid session id in delete_ids", http.StatusBadRequest)
			return
		}
		if !deleteSet[id] {
			deleteSet[id] = true
			deleteIDs = append(deleteIDs, id)
		}
	}
	keepSet := make(map[string]bool, len(req.KeepIDs))
	keepIDs := make([]string, 0, len(req.KeepIDs))
	for _, id := range req.KeepIDs {
		if !isValidSessionID(id) {
			http.Error(w, "invalid session id in keep_ids", http.StatusBadRequest)
			return
		}
		if deleteSet[id] {
			http.Error(w, "session id cannot appear in both keep_ids and delete_ids", http.StatusBadRequest)
			return
		}
		if !keepSet[id] {
			keepSet[id] = true
			keepIDs = append(keepIDs, id)
		}
	}

	// Phase 1: Fetch all target sessions concurrently under a bounded worker pool
	// and verify existence + ownership before deleting or mutating any session.
	ctx := r.Context()
	allIDs := make([]string, 0, len(deleteIDs)+len(keepIDs))
	allIDs = append(allIDs, deleteIDs...)
	allIDs = append(allIDs, keepIDs...)

	type fetchResult struct {
		session *Session
		err     error
		fetched bool
	}
	results := make([]fetchResult, len(allIDs))

	fetchCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	fetchJobs := make(chan int, len(allIDs))
	for i := range allIDs {
		fetchJobs <- i
	}
	close(fetchJobs)

	fetchWorkers := min(resolveDuplicateMaxConcurrency, len(allIDs))
	var fetchWG sync.WaitGroup
	fetchWG.Add(fetchWorkers)
	for range fetchWorkers {
		go func() {
			defer fetchWG.Done()
			for idx := range fetchJobs {
				if fetchCtx.Err() != nil {
					return
				}
				sess, err := s.store.GetSession(fetchCtx, allIDs[idx])
				results[idx] = fetchResult{
					session: sess,
					err:     err,
					fetched: true,
				}
				if err != nil || !canModifySession(sess, callerUID, isAdmin) {
					cancel()
				}
			}
		}()
	}
	fetchWG.Wait()

	// Evaluate existence and ownership deterministically in input order (delete_ids then keep_ids).
	// Prefer non-canceled errors over sibling context.Canceled / gRPC codes.Canceled errors caused
	// by fail-fast cancellation.
	for i, id := range allIDs {
		res := results[i]
		if !res.fetched {
			continue
		}
		if res.err != nil && isCanceledErr(res.err) {
			continue
		}
		if !s.checkModifiableSession(w, id, res.session, res.err, callerUID, callerEmail, isAdmin) {
			return
		}
	}
	for i, id := range allIDs {
		res := results[i]
		if !res.fetched {
			log.Printf("[handleResolveDuplicate] Fetch aborted before starting for session %s: %v", id, ctx.Err())
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if !s.checkModifiableSession(w, id, res.session, res.err, callerUID, callerEmail, isAdmin) {
			return
		}
	}

	// Phase 2: Run per-ID delete tasks (DeleteSession followed by best-effort DeleteWAV
	// only after DeleteSession succeeds) and modified SaveSession calls concurrently
	// under a bounded worker pool.
	deleteErrs := make([]error, len(deleteIDs))
	saveErrs := make([]error, len(keepIDs))

	tasks := make([]func(), 0, len(deleteIDs)+len(keepIDs))
	for i, id := range deleteIDs {
		idx, sessID := i, id
		tasks = append(tasks, func() {
			if err := s.store.DeleteSession(ctx, sessID); err != nil {
				deleteErrs[idx] = err
				return
			}
			if s.audioStore != nil {
				if err := s.audioStore.DeleteWAV(ctx, sessID); err != nil {
					log.Printf("[handleResolveDuplicate] Failed deleting audio for %s: %v", sessID, err)
				}
			}
		})
	}

	for i, id := range keepIDs {
		session := results[len(deleteIDs)+i].session
		if session == nil {
			continue
		}
		changed := false
		if session.DuplicateOf != "" && (deleteSet[session.DuplicateOf] || len(keepIDs) > 1) {
			session.DuplicateOf = ""
			changed = true
		}
		if len(keepIDs) > 1 {
			dismissed := make(map[string]struct{}, len(session.DuplicateDismissedIDs)+len(keepIDs))
			for _, existingID := range session.DuplicateDismissedIDs {
				dismissed[existingID] = struct{}{}
			}
			for _, otherID := range keepIDs {
				if otherID == id {
					continue
				}
				if _, exists := dismissed[otherID]; !exists {
					dismissed[otherID] = struct{}{}
					session.DuplicateDismissedIDs = append(session.DuplicateDismissedIDs, otherID)
					changed = true
				}
			}
		}
		if changed {
			idx, sess := i, session
			tasks = append(tasks, func() {
				saveErrs[idx] = s.store.SaveSession(ctx, sess)
			})
		}
	}

	if len(tasks) > 0 {
		taskCh := make(chan func(), len(tasks))
		for _, task := range tasks {
			taskCh <- task
		}
		close(taskCh)

		writeWorkers := min(resolveDuplicateMaxConcurrency, len(tasks))
		var writeWG sync.WaitGroup
		writeWG.Add(writeWorkers)
		for range writeWorkers {
			go func() {
				defer writeWG.Done()
				for task := range taskCh {
					task()
				}
			}()
		}
		writeWG.Wait()
	}

	// Report any store errors deterministically in input order (delete_ids then keep_ids).
	for i, id := range deleteIDs {
		if deleteErrs[i] != nil {
			log.Printf("[handleResolveDuplicate] Failed deleting session %s: %v", id, deleteErrs[i])
			http.Error(w, "failed to delete session", http.StatusInternalServerError)
			return
		}
	}
	for i, id := range keepIDs {
		if saveErrs[i] != nil {
			log.Printf("[handleResolveDuplicate] Failed updating session %s: %v", id, saveErrs[i])
			http.Error(w, "failed to update session", http.StatusInternalServerError)
			return
		}
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"kept":    keepIDs,
		"deleted": deleteIDs,
	})
}

func generateCSPNonce() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	// Use RawURLEncoding ([A-Za-z0-9_-]): valid CSP3 base64-value that avoids
	// '+' being HTML-escaped to '&#43;' by html/template in attribute context.
	return base64.RawURLEncoding.EncodeToString(buf[:]), nil
}

func buildSPACSP(nonce, authDomain string) string {
	scriptSrc := "'self' https://www.gstatic.com https://apis.google.com"
	if nonce != "" {
		scriptSrc = fmt.Sprintf("'self' 'nonce-%s' https://www.gstatic.com https://apis.google.com", nonce)
	}

	connectSrc := "'self' https://*.googleapis.com https://*.firebaseio.com"
	frameSrc := "'self' https://*.firebaseapp.com https://*.web.app https://accounts.google.com"

	trimmedDomain := strings.TrimSpace(authDomain)
	if validAuthDomainRe.MatchString(trimmedDomain) {
		origin := "https://" + trimmedDomain
		connectSrc += " " + origin
		frameSrc += " " + origin
	}

	directives := []string{
		"default-src 'self'",
		"base-uri 'self'",
		"object-src 'none'",
		"frame-ancestors 'none'",
		"form-action 'self'",
		"script-src " + scriptSrc,
		"style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net",
		"font-src 'self' https://cdn.jsdelivr.net data:",
		"img-src 'self' data: blob:",
		"media-src 'self' blob:",
		"connect-src " + connectSrc,
		"frame-src " + frameSrc,
	}
	return strings.Join(directives, "; ")
}

func (s *Server) handleWebSPA(w http.ResponseWriter, _ *http.Request) {
	tmpl := s.spaTmpl
	if s.webDevDir != "" {
		var err error
		tmpl, err = web.ParseTemplatesFromFS(web.AssetsFS(s.webDevDir))
		if err != nil {
			log.Printf("Failed to parse SPA template from WEB_DEV_DIR %q: %v", s.webDevDir, err)
			http.Error(w, "failed to load web template", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
	}
	if tmpl == nil {
		log.Printf("SPA template is not configured")
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	nonce, err := generateCSPNonce()
	if err != nil {
		log.Printf("Failed to generate CSP nonce: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	cfg := s.webConfig
	cfg.CSPNonce = nonce

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, cfg); err != nil {
		log.Printf("Template render error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", buildSPACSP(nonce, s.webConfig.AuthDomain))
	_, _ = w.Write(buf.Bytes())
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
