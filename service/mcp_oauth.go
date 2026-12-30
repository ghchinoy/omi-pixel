package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/ghchinoy/mcpkit/authutil"
	"github.com/ghchinoy/mcpkit/netsec"
	sdkauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"omi-pixel-service/web"
)

const (
	mcpOAuthCodePrefix       = "omi_oc_"
	mcpOAuthAccessPrefix     = "omi_oat_"
	mcpOAuthRefreshPrefix    = "omi_ort_"
	mcpOAuthClientPrefix     = "omi_dcr_"
	mcpOAuthCodeCollection   = "mcp_oauth_codes"
	mcpOAuthTokCollection    = "mcp_oauth_tokens"
	mcpOAuthClientCollection = "mcp_oauth_clients"

	mcpOAuthCodeTTL       = 5 * time.Minute
	mcpOAuthAccessTTL     = 1 * time.Hour
	mcpOAuthRefreshTTL    = 30 * 24 * time.Hour
	mcpOAuthClientTTL     = 90 * 24 * time.Hour
	maxMemoryDCRClients   = 4096
	mcpOAuthMaxBodyBytes  = 64 * 1024
	mcpOAuthAuthorizePath = "/oauth/authorize"
	mcpOAuthTokenPath     = "/oauth/token"
	mcpOAuthRegisterPath  = "/oauth/register"
)

var (
	ErrMCPOAuthCodeNotFound   = errors.New("mcp oauth code not found")
	ErrMCPOAuthCodeConsumed   = errors.New("mcp oauth code already consumed or expired")
	ErrMCPOAuthTokenNotFound  = errors.New("mcp oauth token not found")
	ErrMCPOAuthTokenConsumed  = errors.New("mcp oauth refresh token already consumed, revoked, or expired")
	ErrMCPOAuthClientNotFound = errors.New("mcp oauth client not found or expired")
)

// MCPOAuthClient stores a bounded-TTL RFC 7591 dynamically registered public OAuth 2.1 client.
type MCPOAuthClient struct {
	ClientID     string    `firestore:"client_id"`
	ClientName   string    `firestore:"client_name"`
	RedirectURIs []string  `firestore:"redirect_uris"`
	CreatedAt    time.Time `firestore:"created_at"`
	ExpiresAt    time.Time `firestore:"expires_at"`
}

// MCPOAuthCode stores a hashed, single-use OAuth 2.1 authorization code with PKCE S256 state.
type MCPOAuthCode struct {
	CodeHash            string     `firestore:"code_hash"`
	ClientID            string     `firestore:"client_id"`
	ClientName          string     `firestore:"client_name"`
	RedirectURI         string     `firestore:"redirect_uri"`
	CodeChallenge       string     `firestore:"code_challenge"`
	CodeChallengeMethod string     `firestore:"code_challenge_method"`
	Resource            string     `firestore:"resource"`
	Scopes              []string   `firestore:"scopes"`
	OwnerUID            string     `firestore:"owner_uid"`
	OwnerEmail          string     `firestore:"owner_email"`
	CreatedAt           time.Time  `firestore:"created_at"`
	ExpiresAt           time.Time  `firestore:"expires_at"`
	ConsumedAt          *time.Time `firestore:"consumed_at,omitempty"`
}

// MCPOAuthToken stores a hashed opaque OAuth 2.1 access token (omi_oat_...) or
// single-use rotating refresh token (omi_ort_...) bound to an RFC 8707 resource.
type MCPOAuthToken struct {
	ID         string     `firestore:"id"`
	TokenHash  string     `firestore:"token_hash"`
	Kind       string     `firestore:"kind"` // "access" or "refresh"
	ClientID   string     `firestore:"client_id"`
	ClientName string     `firestore:"client_name"`
	OwnerUID   string     `firestore:"owner_uid"`
	OwnerEmail string     `firestore:"owner_email"`
	Scopes     []string   `firestore:"scopes"`
	Resource   string     `firestore:"resource"`
	CreatedAt  time.Time  `firestore:"created_at"`
	ExpiresAt  time.Time  `firestore:"expires_at"`
	RevokedAt  *time.Time `firestore:"revoked_at,omitempty"`
	ConsumedAt *time.Time `firestore:"consumed_at,omitempty"`
}

// MCPOAuthStore persists hashed OAuth 2.1 authorization codes, access/refresh tokens,
// and bounded-TTL RFC 7591 public clients with atomic transactional redemption.
type MCPOAuthStore interface {
	SaveMCPOAuthCode(ctx context.Context, code *MCPOAuthCode) error
	ConsumeMCPOAuthCode(ctx context.Context, codeHash string, now time.Time) (*MCPOAuthCode, error)
	SaveMCPOAuthToken(ctx context.Context, tok *MCPOAuthToken) error
	GetMCPOAuthTokenByHash(ctx context.Context, tokenHash string) (*MCPOAuthToken, error)
	ConsumeMCPOAuthRefreshToken(ctx context.Context, tokenHash string, now time.Time) (*MCPOAuthToken, error)
	SaveMCPOAuthClient(ctx context.Context, client *MCPOAuthClient) error
	GetMCPOAuthClient(ctx context.Context, clientID string) (*MCPOAuthClient, error)
}

func cloneMCPOAuthClient(c *MCPOAuthClient) *MCPOAuthClient {
	if c == nil {
		return nil
	}
	cp := *c
	cp.RedirectURIs = slices.Clone(c.RedirectURIs)
	return &cp
}

func cloneMCPOAuthCode(c *MCPOAuthCode) *MCPOAuthCode {
	if c == nil {
		return nil
	}
	cp := *c
	cp.Scopes = slices.Clone(c.Scopes)
	cp.ConsumedAt = cloneTimePtr(c.ConsumedAt)
	return &cp
}

func cloneMCPOAuthToken(t *MCPOAuthToken) *MCPOAuthToken {
	if t == nil {
		return nil
	}
	cp := *t
	cp.Scopes = slices.Clone(t.Scopes)
	cp.RevokedAt = cloneTimePtr(t.RevokedAt)
	cp.ConsumedAt = cloneTimePtr(t.ConsumedAt)
	return &cp
}

func generateMCPOAuthSecret(prefix, idPrefix string) (plaintext, tokenHash, publicID string, err error) {
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return "", "", "", fmt.Errorf("generate oauth entropy: %w", err)
	}
	idBytes := make([]byte, 8)
	if _, err := rand.Read(idBytes); err != nil {
		return "", "", "", fmt.Errorf("generate oauth id: %w", err)
	}
	plaintext = prefix + base64.RawURLEncoding.EncodeToString(secretBytes)
	tokenHash = hashMCPToken(plaintext)
	publicID = idPrefix + hex.EncodeToString(idBytes)
	return plaintext, tokenHash, publicID, nil
}

// --- MemoryStore MCPOAuthStore implementation ---

func (m *MemoryStore) SaveMCPOAuthCode(_ context.Context, code *MCPOAuthCode) error {
	if code == nil || strings.TrimSpace(code.CodeHash) == "" {
		return errors.New("invalid oauth code")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.oauthCodes == nil {
		m.oauthCodes = make(map[string]*MCPOAuthCode)
	}
	m.oauthCodes[code.CodeHash] = cloneMCPOAuthCode(code)
	return nil
}

func (m *MemoryStore) ConsumeMCPOAuthCode(_ context.Context, codeHash string, now time.Time) (*MCPOAuthCode, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.oauthCodes[codeHash]
	if !ok {
		return nil, ErrMCPOAuthCodeNotFound
	}
	if rec.ConsumedAt != nil || !now.Before(rec.ExpiresAt) {
		return nil, ErrMCPOAuthCodeConsumed
	}
	consumed := now.UTC()
	rec.ConsumedAt = &consumed
	return cloneMCPOAuthCode(rec), nil
}

func (m *MemoryStore) SaveMCPOAuthToken(_ context.Context, tok *MCPOAuthToken) error {
	if tok == nil || strings.TrimSpace(tok.TokenHash) == "" {
		return errors.New("invalid oauth token")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.oauthTokens == nil {
		m.oauthTokens = make(map[string]*MCPOAuthToken)
	}
	m.oauthTokens[tok.TokenHash] = cloneMCPOAuthToken(tok)
	return nil
}

func (m *MemoryStore) GetMCPOAuthTokenByHash(_ context.Context, tokenHash string) (*MCPOAuthToken, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.oauthTokens[tokenHash]
	if !ok {
		return nil, ErrMCPOAuthTokenNotFound
	}
	return cloneMCPOAuthToken(rec), nil
}

func (m *MemoryStore) ConsumeMCPOAuthRefreshToken(_ context.Context, tokenHash string, now time.Time) (*MCPOAuthToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.oauthTokens[tokenHash]
	if !ok {
		return nil, ErrMCPOAuthTokenNotFound
	}
	if rec.Kind != "refresh" || rec.RevokedAt != nil || rec.ConsumedAt != nil || !now.Before(rec.ExpiresAt) {
		return nil, ErrMCPOAuthTokenConsumed
	}
	consumed := now.UTC()
	rec.ConsumedAt = &consumed
	return cloneMCPOAuthToken(rec), nil
}

func (m *MemoryStore) SaveMCPOAuthClient(_ context.Context, client *MCPOAuthClient) error {
	if client == nil || strings.TrimSpace(client.ClientID) == "" {
		return errors.New("invalid oauth client")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.oauthClients == nil {
		m.oauthClients = make(map[string]*MCPOAuthClient)
	}
	now := time.Now().UTC()
	if len(m.oauthClients) >= maxMemoryDCRClients {
		for id, existing := range m.oauthClients {
			if !now.Before(existing.ExpiresAt) {
				delete(m.oauthClients, id)
			}
		}
		if len(m.oauthClients) >= maxMemoryDCRClients {
			// Evict oldest entry to stay strictly bounded in memory.
			var oldestID string
			var oldestTime time.Time
			for id, existing := range m.oauthClients {
				if oldestID == "" || existing.CreatedAt.Before(oldestTime) {
					oldestID = id
					oldestTime = existing.CreatedAt
				}
			}
			if oldestID != "" {
				delete(m.oauthClients, oldestID)
			}
		}
	}
	m.oauthClients[client.ClientID] = cloneMCPOAuthClient(client)
	return nil
}

func (m *MemoryStore) GetMCPOAuthClient(_ context.Context, clientID string) (*MCPOAuthClient, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.oauthClients[clientID]
	if !ok {
		return nil, ErrMCPOAuthClientNotFound
	}
	return cloneMCPOAuthClient(rec), nil
}

// --- FirestoreStore MCPOAuthStore implementation ---

func (f *FirestoreStore) SaveMCPOAuthCode(ctx context.Context, code *MCPOAuthCode) error {
	if code == nil || strings.TrimSpace(code.CodeHash) == "" {
		return errors.New("invalid oauth code")
	}
	_, err := f.client.Collection(mcpOAuthCodeCollection).Doc(code.CodeHash).Set(ctx, code)
	return err
}

func (f *FirestoreStore) ConsumeMCPOAuthCode(ctx context.Context, codeHash string, now time.Time) (*MCPOAuthCode, error) {
	ref := f.client.Collection(mcpOAuthCodeCollection).Doc(codeHash)
	var consumedCode *MCPOAuthCode
	err := f.client.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		doc, err := tx.Get(ref)
		if err != nil {
			if status.Code(err) == codes.NotFound {
				return ErrMCPOAuthCodeNotFound
			}
			return err
		}
		var rec MCPOAuthCode
		if err := doc.DataTo(&rec); err != nil {
			return err
		}
		if rec.ConsumedAt != nil || !now.Before(rec.ExpiresAt) {
			return ErrMCPOAuthCodeConsumed
		}
		consumedAt := now.UTC()
		rec.ConsumedAt = &consumedAt
		if err := tx.Update(ref, []firestore.Update{{Path: "consumed_at", Value: consumedAt}}); err != nil {
			return err
		}
		consumedCode = &rec
		return nil
	})
	if err != nil {
		return nil, err
	}
	return consumedCode, nil
}

func (f *FirestoreStore) SaveMCPOAuthToken(ctx context.Context, tok *MCPOAuthToken) error {
	if tok == nil || strings.TrimSpace(tok.TokenHash) == "" {
		return errors.New("invalid oauth token")
	}
	_, err := f.client.Collection(mcpOAuthTokCollection).Doc(tok.TokenHash).Set(ctx, tok)
	return err
}

func (f *FirestoreStore) GetMCPOAuthTokenByHash(ctx context.Context, tokenHash string) (*MCPOAuthToken, error) {
	doc, err := f.client.Collection(mcpOAuthTokCollection).Doc(tokenHash).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, ErrMCPOAuthTokenNotFound
		}
		return nil, err
	}
	var tok MCPOAuthToken
	if err := doc.DataTo(&tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

func (f *FirestoreStore) ConsumeMCPOAuthRefreshToken(ctx context.Context, tokenHash string, now time.Time) (*MCPOAuthToken, error) {
	ref := f.client.Collection(mcpOAuthTokCollection).Doc(tokenHash)
	var consumedTok *MCPOAuthToken
	err := f.client.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		doc, err := tx.Get(ref)
		if err != nil {
			if status.Code(err) == codes.NotFound {
				return ErrMCPOAuthTokenNotFound
			}
			return err
		}
		var rec MCPOAuthToken
		if err := doc.DataTo(&rec); err != nil {
			return err
		}
		if rec.Kind != "refresh" || rec.RevokedAt != nil || rec.ConsumedAt != nil || !now.Before(rec.ExpiresAt) {
			return ErrMCPOAuthTokenConsumed
		}
		consumedAt := now.UTC()
		rec.ConsumedAt = &consumedAt
		if err := tx.Update(ref, []firestore.Update{{Path: "consumed_at", Value: consumedAt}}); err != nil {
			return err
		}
		consumedTok = &rec
		return nil
	})
	if err != nil {
		return nil, err
	}
	return consumedTok, nil
}

func (f *FirestoreStore) SaveMCPOAuthClient(ctx context.Context, client *MCPOAuthClient) error {
	if client == nil || strings.TrimSpace(client.ClientID) == "" {
		return errors.New("invalid oauth client")
	}
	_, err := f.client.Collection(mcpOAuthClientCollection).Doc(client.ClientID).Set(ctx, client)
	return err
}

func (f *FirestoreStore) GetMCPOAuthClient(ctx context.Context, clientID string) (*MCPOAuthClient, error) {
	doc, err := f.client.Collection(mcpOAuthClientCollection).Doc(clientID).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, ErrMCPOAuthClientNotFound
		}
		return nil, err
	}
	var rec MCPOAuthClient
	if err := doc.DataTo(&rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

// --- Static Client Parsing & OAuth 2.1 Authorization Server ---

// parseStaticMCPOAuthClients parses optional MCP_OAUTH_CLIENTS_JSON containing a JSON
// array of static public OAuth clients:
//
//	[{"client_id":"my-cli","client_name":"My CLI","redirect_uris":["http://127.0.0.1/callback"]}]
func parseStaticMCPOAuthClients(raw string) map[string]authutil.ClientMetadata {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	var list []authutil.ClientMetadata
	if err := json.Unmarshal([]byte(trimmed), &list); err != nil {
		log.Printf("Warning: ignoring invalid MCP_OAUTH_CLIENTS_JSON: %v", err)
		return nil
	}
	clients := make(map[string]authutil.ClientMetadata, len(list))
	for _, c := range list {
		id := strings.TrimSpace(c.ClientID)
		if id == "" || len(c.RedirectURIs) == 0 {
			continue
		}
		valid := true
		for _, u := range c.RedirectURIs {
			if !authutil.IsValidRedirectURIFormat(u) {
				valid = false
				break
			}
		}
		if !valid {
			log.Printf("Warning: skipping static OAuth client %q with invalid redirect_uri", id)
			continue
		}
		c.ClientID = id
		clients[id] = c
	}
	return clients
}

type mcpOAuthConsentData struct {
	web.WebConfig
	ClientID            string
	ClientName          string
	ClientHost          string
	IsCIMD              bool
	RedirectURI         string
	State               string
	Scope               string
	Resource            string
	CodeChallenge       string
	CodeChallengeMethod string
}

func isMCPOAuthPublicCORSPath(path string) bool {
	return path == "/.well-known/oauth-authorization-server" ||
		path == "/.well-known/oauth-protected-resource" ||
		path == "/.well-known/oauth-protected-resource/mcp" ||
		path == "/.well-known/oauth-protected-resource/sse" ||
		path == mcpOAuthTokenPath ||
		path == mcpOAuthRegisterPath
}

func (s *Server) mcpRequestBaseURL(r *http.Request) string {
	hops := s.mcpTrustedProxyHops
	if hops < 0 {
		hops = 0
	}
	return authutil.RequestBaseURLWithProxyHops(r, s.mcpPublicBaseURL, hops)
}

func (s *Server) mcpProtectedResourceMetadataURL(r *http.Request) string {
	base := s.mcpRequestBaseURL(r)
	if r != nil && strings.TrimRight(r.URL.Path, "/") == "/sse" {
		return base + "/.well-known/oauth-protected-resource/sse"
	}
	return base + "/.well-known/oauth-protected-resource/mcp"
}

func (s *Server) mcpProtectedResourceMetadataHandler(resourcePath string) http.Handler {
	return authutil.ProtectedResourceMetadataHandler(func(r *http.Request) *oauthex.ProtectedResourceMetadata {
		base := s.mcpRequestBaseURL(r)
		return &oauthex.ProtectedResourceMetadata{
			Resource:               base + resourcePath,
			AuthorizationServers:   []string{base},
			ScopesSupported:        []string{mcpScopeRead},
			BearerMethodsSupported: []string{"header"},
		}
	})
}

func (s *Server) mcpAuthServerMetadataHandler() http.Handler {
	return authutil.AuthServerMetadataHandler(func(r *http.Request) *oauthex.AuthServerMeta {
		base := s.mcpRequestBaseURL(r)
		return &oauthex.AuthServerMeta{
			Issuer:                                     base,
			AuthorizationEndpoint:                      base + mcpOAuthAuthorizePath,
			TokenEndpoint:                              base + mcpOAuthTokenPath,
			RegistrationEndpoint:                       base + mcpOAuthRegisterPath,
			ResponseTypesSupported:                     []string{"code"},
			GrantTypesSupported:                        []string{"authorization_code", "refresh_token"},
			CodeChallengeMethodsSupported:              []string{"S256"},
			TokenEndpointAuthMethodsSupported:          []string{"none"},
			ScopesSupported:                            []string{mcpScopeRead},
			AuthorizationResponseIssParameterSupported: true,
			ClientIDMetadataDocumentSupported:          true,
		}
	})
}

func (s *Server) mcpCIMDCache() *authutil.CIMDCache {
	s.mcpCIMDOnce.Do(func() {
		if s.mcpCIMD != nil {
			return
		}
		s.mcpCIMD = authutil.NewCIMDCache(&authutil.CIMDCacheOptions{
			Client: s.mcpCIMDHTTPClient,
		})
	})
	return s.mcpCIMD
}

func (s *Server) resolveMCPOAuthClient(ctx context.Context, clientID string) (meta authutil.ClientMetadata, isCIMD bool, err error) {
	id := strings.TrimSpace(clientID)
	if id == "" {
		return authutil.ClientMetadata{}, false, errors.New("missing client_id")
	}
	if staticMeta, ok := s.mcpStaticOAuthClients[id]; ok {
		return staticMeta, false, nil
	}
	if strings.HasPrefix(id, "https://") {
		resolved, err := s.mcpCIMDCache().Resolve(ctx, id)
		if err != nil {
			return authutil.ClientMetadata{}, true, fmt.Errorf("failed to resolve client metadata document: %w", err)
		}
		return resolved, true, nil
	}
	if strings.HasPrefix(id, mcpOAuthClientPrefix) {
		oauthStore, ok := s.store.(MCPOAuthStore)
		if !ok {
			return authutil.ClientMetadata{}, false, errors.New("dynamic client store unavailable")
		}
		rec, err := oauthStore.GetMCPOAuthClient(ctx, id)
		if err != nil {
			return authutil.ClientMetadata{}, false, errors.New("unknown or expired registered client_id")
		}
		now := time.Now().UTC()
		if s.auth != nil {
			now = s.auth.now().UTC()
		}
		if rec == nil || !now.Before(rec.ExpiresAt) || len(rec.RedirectURIs) == 0 {
			return authutil.ClientMetadata{}, false, errors.New("expired registered client_id")
		}
		return authutil.ClientMetadata{
			ClientID:     rec.ClientID,
			ClientName:   rec.ClientName,
			RedirectURIs: slices.Clone(rec.RedirectURIs),
		}, false, nil
	}
	return authutil.ClientMetadata{}, false, errors.New("unknown client_id (use an HTTPS CIMD URL, register via /oauth/register, or use a configured static client)")
}

func (s *Server) handleMCPOAuthRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST, OPTIONS")
		authutil.WriteOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "POST required")
		return
	}

	oauthStore, ok := s.store.(MCPOAuthStore)
	if !ok {
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "OAuth registration store unavailable")
		return
	}

	var meta oauthex.ClientRegistrationMetadata
	if err := json.NewDecoder(r.Body).Decode(&meta); err != nil {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "invalid JSON registration payload")
		return
	}

	if err := authutil.ValidatePublicClientRegistration(&meta, &authutil.PublicClientRegistrationOptions{
		AllowedGrantTypes:    []string{"authorization_code", "refresh_token"},
		AllowedResponseTypes: []string{"code"},
	}); err != nil {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", err.Error())
		return
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		authutil.WriteOAuthError(w, http.StatusInternalServerError, "server_error", "failed to generate client_id")
		return
	}
	clientID := mcpOAuthClientPrefix + hex.EncodeToString(idBytes)

	now := time.Now().UTC()
	if s.auth != nil {
		now = s.auth.now().UTC()
	}

	clientName := strings.TrimSpace(meta.ClientName)
	if clientName == "" {
		clientName = "MCP Public Client"
	}

	if err := oauthStore.SaveMCPOAuthClient(r.Context(), &MCPOAuthClient{
		ClientID:     clientID,
		ClientName:   clientName,
		RedirectURIs: slices.Clone(meta.RedirectURIs),
		CreatedAt:    now,
		ExpiresAt:    now.Add(mcpOAuthClientTTL),
	}); err != nil {
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "failed to persist client registration")
		return
	}

	grantTypes := meta.GrantTypes
	if len(grantTypes) == 0 {
		grantTypes = []string{"authorization_code", "refresh_token"}
	}
	responseTypes := meta.ResponseTypes
	if len(responseTypes) == 0 {
		responseTypes = []string{"code"}
	}

	resp := oauthex.ClientRegistrationResponse{
		ClientRegistrationMetadata: oauthex.ClientRegistrationMetadata{
			RedirectURIs:            slices.Clone(meta.RedirectURIs),
			TokenEndpointAuthMethod: "none",
			GrantTypes:              grantTypes,
			ResponseTypes:           responseTypes,
			ClientName:              clientName,
			Scope:                   mcpScopeRead,
		},
		ClientID:         clientID,
		ClientIDIssuedAt: now,
	}
	respondJSON(w, http.StatusCreated, &resp)
}

func (s *Server) validateMCPOAuthResource(r *http.Request, rawResource string) (string, error) {
	base := s.mcpRequestBaseURL(r)
	canonicalMCP := base + "/mcp"
	canonicalSSE := base + "/sse"
	trimmed := strings.TrimSpace(rawResource)
	if trimmed == "" {
		return canonicalMCP, nil
	}
	if !authutil.MatchesAnyResource([]string{trimmed}, canonicalMCP, canonicalSSE, base) {
		return "", errors.New("resource does not match this MCP server")
	}
	return trimmed, nil
}

func parseMCPOAuthScopeString(raw string) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []string{mcpScopeRead}, nil
	}
	return validateMCPTokenScopes(strings.Fields(trimmed))
}

func buildMCPOAuthErrorRedirect(redirectURI, errorCode, description, state, issuer string) (string, error) {
	if !authutil.IsValidRedirectURIFormat(redirectURI) {
		return "", errors.New("invalid redirect_uri")
	}
	u, err := url.Parse(redirectURI)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("error", errorCode)
	if strings.TrimSpace(description) != "" {
		q.Set("error_description", description)
	}
	if strings.TrimSpace(state) != "" {
		q.Set("state", state)
	}
	if strings.TrimSpace(issuer) != "" {
		q.Set("iss", issuer)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func clientHostLabel(clientID string) string {
	if parsed, err := url.Parse(clientID); err == nil && parsed.Host != "" {
		return parsed.Host
	}
	return clientID
}

func (s *Server) handleMCPOAuthAuthorizeGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	authReq, err := authutil.ParseAuthorizeRequest(r.URL.Query())
	if err != nil {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	clientMeta, isCIMD, err := s.resolveMCPOAuthClient(r.Context(), authReq.ClientID)
	if err != nil {
		// Never redirect when client_id cannot be verified.
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_client", err.Error())
		return
	}
	if !authutil.ClientAllowsRedirectURI(clientMeta.RedirectURIs, authReq.RedirectURI) {
		// Never redirect to an unregistered redirect_uri.
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", "redirect_uri is not registered for this client")
		return
	}

	issuer := s.mcpRequestBaseURL(r)
	resource, err := s.validateMCPOAuthResource(r, authReq.Resource)
	if err != nil {
		if target, rerr := buildMCPOAuthErrorRedirect(authReq.RedirectURI, "invalid_target", err.Error(), authReq.State, issuer); rerr == nil {
			http.Redirect(w, r, target, http.StatusFound)
			return
		}
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_target", err.Error())
		return
	}

	scopes, err := parseMCPOAuthScopeString(authReq.Scope)
	if err != nil {
		if target, rerr := buildMCPOAuthErrorRedirect(authReq.RedirectURI, "invalid_scope", err.Error(), authReq.State, issuer); rerr == nil {
			http.Redirect(w, r, target, http.StatusFound)
			return
		}
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_scope", err.Error())
		return
	}

	tmpl := s.oauthConsentTmpl
	if s.webDevDir != "" {
		var terr error
		tmpl, terr = web.ParseConsentTemplateFromFS(web.AssetsFS(s.webDevDir))
		if terr != nil {
			log.Printf("Failed to parse OAuth consent template from WEB_DEV_DIR %q: %v", s.webDevDir, terr)
			http.Error(w, "failed to load consent template", http.StatusInternalServerError)
			return
		}
	}
	if tmpl == nil {
		var terr error
		tmpl, terr = web.ParseConsentTemplate()
		if terr != nil {
			log.Printf("Failed to parse embedded OAuth consent template: %v", terr)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	nonce, err := generateCSPNonce()
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	clientName := strings.TrimSpace(clientMeta.ClientName)
	if clientName == "" {
		clientName = clientHostLabel(authReq.ClientID)
	}

	data := mcpOAuthConsentData{
		WebConfig:           s.webConfig,
		ClientID:            authReq.ClientID,
		ClientName:          clientName,
		ClientHost:          clientHostLabel(authReq.ClientID),
		IsCIMD:              isCIMD,
		RedirectURI:         authReq.RedirectURI,
		State:               authReq.State,
		Scope:               strings.Join(scopes, " "),
		Resource:            resource,
		CodeChallenge:       authReq.CodeChallenge,
		CodeChallengeMethod: authReq.CodeChallengeMethod,
	}
	data.CSPNonce = nonce

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		log.Printf("OAuth consent template render error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", buildSPACSP(nonce, s.webConfig.AuthDomain))
	_, _ = w.Write(buf.Bytes())
}

type mcpOAuthConsentSubmission struct {
	Decision            string `json:"decision"` // "approve" or "deny"
	FirebaseIDToken     string `json:"firebase_id_token"`
	ClientID            string `json:"client_id"`
	RedirectURI         string `json:"redirect_uri"`
	State               string `json:"state"`
	Scope               string `json:"scope"`
	Resource            string `json:"resource"`
	CodeChallenge       string `json:"code_challenge"`
	CodeChallengeMethod string `json:"code_challenge_method"`
}

func (s *Server) handleMCPOAuthAuthorizePost(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	oauthStore, ok := s.store.(MCPOAuthStore)
	if !ok {
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "OAuth store is not configured")
		return
	}

	var sub mcpOAuthConsentSubmission
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", "invalid JSON request body")
		return
	}

	vals := url.Values{
		"response_type":         {"code"},
		"client_id":             {sub.ClientID},
		"redirect_uri":          {sub.RedirectURI},
		"state":                 {sub.State},
		"scope":                 {sub.Scope},
		"resource":              {sub.Resource},
		"code_challenge":        {sub.CodeChallenge},
		"code_challenge_method": {sub.CodeChallengeMethod},
	}
	authReq, err := authutil.ParseAuthorizeRequest(vals)
	if err != nil {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	clientMeta, _, err := s.resolveMCPOAuthClient(r.Context(), authReq.ClientID)
	if err != nil {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_client", err.Error())
		return
	}
	if !authutil.ClientAllowsRedirectURI(clientMeta.RedirectURIs, authReq.RedirectURI) {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", "redirect_uri is not registered for this client")
		return
	}

	issuer := s.mcpRequestBaseURL(r)

	decision := strings.ToLower(strings.TrimSpace(sub.Decision))
	if decision == "deny" {
		target, err := buildMCPOAuthErrorRedirect(authReq.RedirectURI, "access_denied", "user denied access", authReq.State, issuer)
		if err != nil {
			authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"redirect_url": target})
		return
	}
	if decision != "approve" {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", "decision must be approve or deny")
		return
	}

	resource, err := s.validateMCPOAuthResource(r, authReq.Resource)
	if err != nil {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_target", err.Error())
		return
	}
	scopes, err := parseMCPOAuthScopeString(authReq.Scope)
	if err != nil {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_scope", err.Error())
		return
	}

	if s.auth == nil {
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "authentication service not configured")
		return
	}

	// Verify Firebase ID token (enforces email_verified == true and non-revoked user)
	// and check Firestore authorized_users allowlist.
	email, uid, err := s.auth.VerifyToken(r.Context(), strings.TrimSpace(sub.FirebaseIDToken))
	if err != nil || strings.TrimSpace(uid) == "" {
		authutil.WriteOAuthError(w, http.StatusUnauthorized, "access_denied", "valid Google Sign-In session required")
		return
	}
	authorized, _, err := s.auth.AuthorizeUser(r.Context(), email)
	if err != nil {
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "unable to verify account allowlist")
		return
	}
	if !authorized {
		authutil.WriteOAuthError(w, http.StatusForbidden, "access_denied", "account is not on the authorized users allowlist")
		return
	}

	codePlain, codeHash, _, err := generateMCPOAuthSecret(mcpOAuthCodePrefix, "oc_")
	if err != nil {
		authutil.WriteOAuthError(w, http.StatusInternalServerError, "server_error", "failed to generate authorization code")
		return
	}
	now := s.auth.now().UTC()
	clientName := strings.TrimSpace(clientMeta.ClientName)
	if clientName == "" {
		clientName = clientHostLabel(authReq.ClientID)
	}

	if err := oauthStore.SaveMCPOAuthCode(r.Context(), &MCPOAuthCode{
		CodeHash:            codeHash,
		ClientID:            authReq.ClientID,
		ClientName:          clientName,
		RedirectURI:         authReq.RedirectURI,
		CodeChallenge:       authReq.CodeChallenge,
		CodeChallengeMethod: authReq.CodeChallengeMethod,
		Resource:            resource,
		Scopes:              scopes,
		OwnerUID:            uid,
		OwnerEmail:          email,
		CreatedAt:           now,
		ExpiresAt:           now.Add(mcpOAuthCodeTTL),
	}); err != nil {
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "failed to persist authorization code")
		return
	}

	redirectURL, err := authutil.BuildAuthorizationRedirect(authReq.RedirectURI, codePlain, authReq.State, issuer)
	if err != nil {
		authutil.WriteOAuthError(w, http.StatusInternalServerError, "server_error", "failed to build authorization redirect")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"redirect_url": redirectURL})
}

func (s *Server) handleMCPOAuthToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST, OPTIONS")
		authutil.WriteOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "POST required")
		return
	}

	oauthStore, ok := s.store.(MCPOAuthStore)
	if !ok || s.auth == nil {
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "OAuth token service unavailable")
		return
	}

	if err := r.ParseForm(); err != nil {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", "invalid form-encoded token request")
		return
	}

	grantType := strings.TrimSpace(r.PostFormValue("grant_type"))
	switch grantType {
	case "authorization_code":
		s.handleMCPOAuthCodeExchange(w, r, oauthStore)
	case "refresh_token":
		s.handleMCPOAuthRefreshExchange(w, r, oauthStore)
	default:
		authutil.WriteOAuthError(w, http.StatusBadRequest, "unsupported_grant_type", "supported grant_type values: authorization_code, refresh_token")
	}
}

func (s *Server) issueMCPOAuthTokenPair(
	ctx context.Context,
	w http.ResponseWriter,
	oauthStore MCPOAuthStore,
	clientID, clientName, ownerUID, ownerEmail, resource string,
	scopes []string,
) {
	now := s.auth.now().UTC()
	accessPlain, accessHash, accessID, err := generateMCPOAuthSecret(mcpOAuthAccessPrefix, "oat_")
	if err != nil {
		authutil.WriteOAuthError(w, http.StatusInternalServerError, "server_error", "failed to issue access token")
		return
	}
	refreshPlain, refreshHash, refreshID, err := generateMCPOAuthSecret(mcpOAuthRefreshPrefix, "ort_")
	if err != nil {
		authutil.WriteOAuthError(w, http.StatusInternalServerError, "server_error", "failed to issue refresh token")
		return
	}

	if err := oauthStore.SaveMCPOAuthToken(ctx, &MCPOAuthToken{
		ID:         accessID,
		TokenHash:  accessHash,
		Kind:       "access",
		ClientID:   clientID,
		ClientName: clientName,
		OwnerUID:   ownerUID,
		OwnerEmail: ownerEmail,
		Scopes:     slices.Clone(scopes),
		Resource:   resource,
		CreatedAt:  now,
		ExpiresAt:  now.Add(mcpOAuthAccessTTL),
	}); err != nil {
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "failed to persist access token")
		return
	}

	if err := oauthStore.SaveMCPOAuthToken(ctx, &MCPOAuthToken{
		ID:         refreshID,
		TokenHash:  refreshHash,
		Kind:       "refresh",
		ClientID:   clientID,
		ClientName: clientName,
		OwnerUID:   ownerUID,
		OwnerEmail: ownerEmail,
		Scopes:     slices.Clone(scopes),
		Resource:   resource,
		CreatedAt:  now,
		ExpiresAt:  now.Add(mcpOAuthRefreshTTL),
	}); err != nil {
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "failed to persist refresh token")
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"access_token":  accessPlain,
		"token_type":    "Bearer",
		"expires_in":    int(mcpOAuthAccessTTL.Seconds()),
		"refresh_token": refreshPlain,
		"scope":         strings.Join(scopes, " "),
	})
}

func (s *Server) handleMCPOAuthCodeExchange(w http.ResponseWriter, r *http.Request, oauthStore MCPOAuthStore) {
	code := strings.TrimSpace(r.PostFormValue("code"))
	clientID := strings.TrimSpace(r.PostFormValue("client_id"))
	redirectURI := strings.TrimSpace(r.PostFormValue("redirect_uri"))
	codeVerifier := strings.TrimSpace(r.PostFormValue("code_verifier"))
	requestedResource := strings.TrimSpace(r.PostFormValue("resource"))

	if code == "" || clientID == "" || redirectURI == "" || !authutil.IsValidPKCEVerifier(codeVerifier) {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", "code, client_id, redirect_uri, and valid PKCE code_verifier are required")
		return
	}

	now := s.auth.now().UTC()
	codeRec, err := oauthStore.ConsumeMCPOAuthCode(r.Context(), hashMCPToken(code), now)
	if err != nil {
		if errors.Is(err, ErrMCPOAuthCodeNotFound) || errors.Is(err, ErrMCPOAuthCodeConsumed) {
			authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_grant", "invalid, expired, or already used authorization code")
			return
		}
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "failed to redeem authorization code")
		return
	}

	if codeRec.ClientID != clientID || codeRec.RedirectURI != redirectURI {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_grant", "client_id or redirect_uri mismatch")
		return
	}
	if !authutil.VerifyPKCEVerifier(codeVerifier, codeRec.CodeChallenge) {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_grant", "PKCE code_verifier verification failed")
		return
	}
	if requestedResource != "" && !authutil.MatchesAnyResource([]string{requestedResource}, codeRec.Resource) {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_target", "resource does not match authorized audience")
		return
	}

	authorized, _, err := s.auth.AuthorizeUser(r.Context(), codeRec.OwnerEmail)
	if err != nil {
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "unable to verify account allowlist")
		return
	}
	if !authorized {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "access_denied", "account is no longer authorized")
		return
	}

	s.issueMCPOAuthTokenPair(
		r.Context(), w, oauthStore,
		codeRec.ClientID, codeRec.ClientName, codeRec.OwnerUID, codeRec.OwnerEmail, codeRec.Resource, codeRec.Scopes,
	)
}

func (s *Server) handleMCPOAuthRefreshExchange(w http.ResponseWriter, r *http.Request, oauthStore MCPOAuthStore) {
	refreshToken := strings.TrimSpace(r.PostFormValue("refresh_token"))
	clientID := strings.TrimSpace(r.PostFormValue("client_id"))
	requestedResource := strings.TrimSpace(r.PostFormValue("resource"))

	if refreshToken == "" || clientID == "" {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_request", "refresh_token and client_id are required")
		return
	}

	now := s.auth.now().UTC()
	rec, err := oauthStore.ConsumeMCPOAuthRefreshToken(r.Context(), hashMCPToken(refreshToken), now)
	if err != nil {
		if errors.Is(err, ErrMCPOAuthTokenNotFound) || errors.Is(err, ErrMCPOAuthTokenConsumed) {
			authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_grant", "invalid, expired, or already rotated refresh token")
			return
		}
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "failed to rotate refresh token")
		return
	}

	if rec.ClientID != clientID {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_grant", "client_id mismatch")
		return
	}
	if requestedResource != "" && !authutil.MatchesAnyResource([]string{requestedResource}, rec.Resource) {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "invalid_target", "resource does not match authorized audience")
		return
	}

	authorized, _, err := s.auth.AuthorizeUser(r.Context(), rec.OwnerEmail)
	if err != nil {
		w.Header().Set("Retry-After", "5")
		authutil.WriteOAuthError(w, http.StatusServiceUnavailable, "temporarily_unavailable", "unable to verify account allowlist")
		return
	}
	if !authorized {
		authutil.WriteOAuthError(w, http.StatusBadRequest, "access_denied", "account is no longer authorized")
		return
	}

	s.issueMCPOAuthTokenPair(
		r.Context(), w, oauthStore,
		rec.ClientID, rec.ClientName, rec.OwnerUID, rec.OwnerEmail, rec.Resource, rec.Scopes,
	)
}

func (a *Authenticator) verifyMCPOAuthAccessToken(ctx context.Context, r *http.Request, rawToken string, baseURL string) (*sdkauth.TokenInfo, error) {
	oauthStore, ok := a.store.(MCPOAuthStore)
	if !ok {
		return nil, fmt.Errorf("%w: oauth tokens are not supported", sdkauth.ErrInvalidToken)
	}

	tok, err := oauthStore.GetMCPOAuthTokenByHash(ctx, hashMCPToken(rawToken))
	if err != nil {
		if errors.Is(err, ErrMCPOAuthTokenNotFound) {
			return nil, fmt.Errorf("%w: invalid or revoked oauth access token", sdkauth.ErrInvalidToken)
		}
		return nil, fmt.Errorf("%w: %v", authutil.ErrTemporarilyUnavailable, err)
	}

	now := a.now().UTC()
	if tok == nil || tok.Kind != "access" || tok.RevokedAt != nil || !now.Before(tok.ExpiresAt) ||
		strings.TrimSpace(tok.OwnerUID) == "" || strings.TrimSpace(tok.OwnerEmail) == "" {
		return nil, fmt.Errorf("%w: expired or revoked oauth access token", sdkauth.ErrInvalidToken)
	}

	if baseURL != "" && tok.Resource != "" {
		if !authutil.MatchesAnyResource([]string{tok.Resource}, baseURL+"/mcp", baseURL+"/sse", baseURL) {
			return nil, fmt.Errorf("%w: token resource audience mismatch", sdkauth.ErrInvalidToken)
		}
	}

	return &sdkauth.TokenInfo{
		UserID:     tok.OwnerUID,
		Scopes:     slices.Clone(tok.Scopes),
		Expiration: tok.ExpiresAt,
		Extra: map[string]any{
			"email":       tok.OwnerEmail,
			"auth_method": "oauth",
			"token_id":    tok.ID,
			"client_id":   tok.ClientID,
		},
	}, nil
}

func (s *Server) registerMCPOAuthRoutes(mux *http.ServeMux) {
	hops := s.mcpTrustedProxyHops
	if hops < 0 {
		hops = 0
	}
	limiters := netsec.DefaultRateLimiters()
	rateLimit := func(name string, h http.Handler) http.Handler {
		return limiters.MCP.Middleware(name, 2, netsec.WithTrustedProxyHops(hops))(h)
	}

	// RFC 9728 Protected Resource Metadata (root + path-scoped /mcp and /sse)
	mux.Handle("/.well-known/oauth-protected-resource", s.mcpProtectedResourceMetadataHandler("/mcp"))
	mux.Handle("/.well-known/oauth-protected-resource/mcp", s.mcpProtectedResourceMetadataHandler("/mcp"))
	mux.Handle("/.well-known/oauth-protected-resource/sse", s.mcpProtectedResourceMetadataHandler("/sse"))

	// RFC 8414 Authorization Server Metadata (CIMD + PKCE S256 + RFC 9207 iss; no DCR)
	mux.Handle("/.well-known/oauth-authorization-server", s.mcpAuthServerMetadataHandler())

	// Interactive Consent UI (GET) + CSRF-protected Approval/Denial (POST)
	authorizePost := http.NewCrossOriginProtection().Handler(
		netsec.MaxBodyBytes(mcpOAuthMaxBodyBytes)(
			rateLimit("oauth-authorize-post", http.HandlerFunc(s.handleMCPOAuthAuthorizePost)),
		),
	)
	authorizeGet := rateLimit("oauth-authorize-get", http.HandlerFunc(s.handleMCPOAuthAuthorizeGet))
	mux.Handle("GET "+mcpOAuthAuthorizePath, authorizeGet)
	mux.Handle("POST "+mcpOAuthAuthorizePath, authorizePost)

	// Token Exchange & Refresh Token Rotation (POST + OPTIONS CORS)
	tokenHandler := netsec.MaxBodyBytes(mcpOAuthMaxBodyBytes)(
		rateLimit("oauth-token", http.HandlerFunc(s.handleMCPOAuthToken)),
	)
	mux.Handle(mcpOAuthTokenPath, tokenHandler)

	// Bounded RFC 7591 Public-Client Dynamic Registration (POST + OPTIONS CORS)
	registerHandler := netsec.MaxBodyBytes(mcpOAuthMaxBodyBytes)(
		limiters.MCP.Middleware("oauth-register", 1, netsec.WithTrustedProxyHops(hops))(
			http.HandlerFunc(s.handleMCPOAuthRegister),
		),
	)
	mux.Handle(mcpOAuthRegisterPath, registerHandler)
}
