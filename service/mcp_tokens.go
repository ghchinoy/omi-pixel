package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	mcpPATPrefix             = "omi_pat_"
	mcpTokenCollection       = "mcp_tokens"
	maxMCPTokensPerUser      = 20
	maxMCPTokenNameLength    = 80
	defaultMCPTokenTTLDays   = 90
	maxMCPTokenTTLDays       = 365
	mcpTokenLastUsedThrottle = 5 * time.Minute
)

var ErrMCPTokenNotFound = errors.New("mcp token not found")

// MCPToken represents a scoped, hashed per-user Personal Access Token for MCP endpoints.
// The plaintext secret is returned once at creation time and is never persisted; only its
// SHA-256 hex digest is stored as TokenHash (and as the Firestore document ID).
type MCPToken struct {
	ID         string     `json:"id" firestore:"id"`
	TokenHash  string     `json:"-" firestore:"token_hash"`
	Prefix     string     `json:"prefix" firestore:"prefix"`
	Name       string     `json:"name" firestore:"name"`
	OwnerUID   string     `json:"owner_uid" firestore:"owner_uid"`
	OwnerEmail string     `json:"owner_email" firestore:"owner_email"`
	Scopes     []string   `json:"scopes" firestore:"scopes"`
	CreatedAt  time.Time  `json:"created_at" firestore:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty" firestore:"expires_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty" firestore:"last_used_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty" firestore:"revoked_at,omitempty"`
}

// MCPTokenStore persists hashed MCP Personal Access Tokens for per-user MCP clients.
type MCPTokenStore interface {
	SaveMCPToken(ctx context.Context, token *MCPToken) error
	GetMCPTokenByHash(ctx context.Context, tokenHash string) (*MCPToken, error)
	ListMCPTokens(ctx context.Context, ownerUID string) ([]*MCPToken, error)
	RevokeMCPToken(ctx context.Context, ownerUID, tokenID string, revokedAt time.Time) error
	TouchMCPTokenLastUsed(ctx context.Context, tokenHash string, usedAt time.Time) error
}

func cloneTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := *t
	return &v
}

func cloneMCPToken(t *MCPToken) *MCPToken {
	if t == nil {
		return nil
	}
	cp := *t
	if t.Scopes != nil {
		cp.Scopes = slices.Clone(t.Scopes)
	}
	cp.ExpiresAt = cloneTimePtr(t.ExpiresAt)
	cp.LastUsedAt = cloneTimePtr(t.LastUsedAt)
	cp.RevokedAt = cloneTimePtr(t.RevokedAt)
	return &cp
}

func hashMCPToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

func generateMCPToken() (plaintext, tokenHash, prefix, publicID string, err error) {
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return "", "", "", "", fmt.Errorf("generate token entropy: %w", err)
	}
	idBytes := make([]byte, 8)
	if _, err := rand.Read(idBytes); err != nil {
		return "", "", "", "", fmt.Errorf("generate token id: %w", err)
	}

	plaintext = mcpPATPrefix + base64.RawURLEncoding.EncodeToString(secretBytes)
	tokenHash = hashMCPToken(plaintext)
	prefix = plaintext[:min(len(plaintext), 16)]
	publicID = "pat_" + hex.EncodeToString(idBytes)
	return plaintext, tokenHash, prefix, publicID, nil
}

func isValidMCPTokenID(id string) bool {
	if !strings.HasPrefix(id, "pat_") || len(id) < 12 || len(id) > 64 {
		return false
	}
	for i := 4; i < len(id); i++ {
		c := id[i]
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

func validateMCPTokenScopes(requested []string) ([]string, error) {
	if len(requested) == 0 {
		return []string{mcpScopeRead}, nil
	}
	seen := make(map[string]bool, len(requested))
	out := make([]string, 0, len(requested))
	for _, raw := range requested {
		scope := strings.TrimSpace(raw)
		if scope == "" {
			continue
		}
		if scope != mcpScopeRead {
			return nil, fmt.Errorf("unsupported scope %q (Phase 1 supports %q only)", scope, mcpScopeRead)
		}
		if !seen[scope] {
			seen[scope] = true
			out = append(out, scope)
		}
	}
	if len(out) == 0 {
		return []string{mcpScopeRead}, nil
	}
	return out, nil
}

func isMCPTokenActive(tok *MCPToken, now time.Time) bool {
	if tok == nil || tok.RevokedAt != nil {
		return false
	}
	if tok.ExpiresAt != nil && !now.Before(*tok.ExpiresAt) {
		return false
	}
	return true
}

// --- MemoryStore MCPTokenStore implementation ---

func (m *MemoryStore) SaveMCPToken(_ context.Context, token *MCPToken) error {
	if token == nil || strings.TrimSpace(token.TokenHash) == "" {
		return errors.New("invalid mcp token")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.mcpTokens == nil {
		m.mcpTokens = make(map[string]*MCPToken)
	}
	m.mcpTokens[token.TokenHash] = cloneMCPToken(token)
	return nil
}

func (m *MemoryStore) GetMCPTokenByHash(_ context.Context, tokenHash string) (*MCPToken, error) {
	tokenHash = strings.TrimSpace(tokenHash)
	if tokenHash == "" {
		return nil, ErrMCPTokenNotFound
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	tok, ok := m.mcpTokens[tokenHash]
	if !ok {
		return nil, ErrMCPTokenNotFound
	}
	return cloneMCPToken(tok), nil
}

func (m *MemoryStore) ListMCPTokens(_ context.Context, ownerUID string) ([]*MCPToken, error) {
	ownerUID = strings.TrimSpace(ownerUID)
	if ownerUID == "" {
		return []*MCPToken{}, nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []*MCPToken
	for _, tok := range m.mcpTokens {
		if tok == nil || tok.OwnerUID != ownerUID || tok.RevokedAt != nil {
			continue
		}
		list = append(list, cloneMCPToken(tok))
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})
	if list == nil {
		return []*MCPToken{}, nil
	}
	return list, nil
}

func (m *MemoryStore) RevokeMCPToken(_ context.Context, ownerUID, tokenID string, revokedAt time.Time) error {
	ownerUID = strings.TrimSpace(ownerUID)
	tokenID = strings.TrimSpace(tokenID)
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, tok := range m.mcpTokens {
		if tok != nil && tok.OwnerUID == ownerUID && tok.ID == tokenID && tok.RevokedAt == nil {
			ts := revokedAt.UTC()
			tok.RevokedAt = &ts
			return nil
		}
	}
	return ErrMCPTokenNotFound
}

func (m *MemoryStore) TouchMCPTokenLastUsed(_ context.Context, tokenHash string, usedAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if tok, ok := m.mcpTokens[tokenHash]; ok && tok != nil {
		ts := usedAt.UTC()
		tok.LastUsedAt = &ts
	}
	return nil
}

// --- FirestoreStore MCPTokenStore implementation ---

func (f *FirestoreStore) SaveMCPToken(ctx context.Context, token *MCPToken) error {
	if token == nil || strings.TrimSpace(token.TokenHash) == "" {
		return errors.New("invalid mcp token")
	}
	_, err := f.client.Collection(mcpTokenCollection).Doc(token.TokenHash).Set(ctx, token)
	return err
}

func (f *FirestoreStore) GetMCPTokenByHash(ctx context.Context, tokenHash string) (*MCPToken, error) {
	tokenHash = strings.TrimSpace(tokenHash)
	if tokenHash == "" {
		return nil, ErrMCPTokenNotFound
	}
	doc, err := f.client.Collection(mcpTokenCollection).Doc(tokenHash).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, ErrMCPTokenNotFound
		}
		return nil, fmt.Errorf("failed to load mcp token: %w", err)
	}
	var tok MCPToken
	if err := doc.DataTo(&tok); err != nil {
		return nil, fmt.Errorf("failed to decode mcp token: %w", err)
	}
	return &tok, nil
}

func (f *FirestoreStore) ListMCPTokens(ctx context.Context, ownerUID string) ([]*MCPToken, error) {
	ownerUID = strings.TrimSpace(ownerUID)
	if ownerUID == "" {
		return []*MCPToken{}, nil
	}
	iter := f.client.Collection(mcpTokenCollection).Where("owner_uid", "==", ownerUID).Documents(ctx)
	defer iter.Stop()

	var list []*MCPToken
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to list mcp tokens: %w", err)
		}
		var tok MCPToken
		if err := doc.DataTo(&tok); err != nil {
			continue
		}
		if tok.RevokedAt != nil {
			continue
		}
		list = append(list, &tok)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})
	if list == nil {
		return []*MCPToken{}, nil
	}
	return list, nil
}

func (f *FirestoreStore) RevokeMCPToken(ctx context.Context, ownerUID, tokenID string, revokedAt time.Time) error {
	ownerUID = strings.TrimSpace(ownerUID)
	tokenID = strings.TrimSpace(tokenID)
	iter := f.client.Collection(mcpTokenCollection).Where("owner_uid", "==", ownerUID).Documents(ctx)
	defer iter.Stop()

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to find mcp token for revoke: %w", err)
		}
		var tok MCPToken
		if err := doc.DataTo(&tok); err != nil {
			continue
		}
		if tok.ID == tokenID && tok.RevokedAt == nil {
			_, err := doc.Ref.Update(ctx, []firestore.Update{
				{Path: "revoked_at", Value: revokedAt.UTC()},
			})
			return err
		}
	}
	return ErrMCPTokenNotFound
}

func (f *FirestoreStore) TouchMCPTokenLastUsed(ctx context.Context, tokenHash string, usedAt time.Time) error {
	tokenHash = strings.TrimSpace(tokenHash)
	if tokenHash == "" {
		return nil
	}
	_, err := f.client.Collection(mcpTokenCollection).Doc(tokenHash).Update(ctx, []firestore.Update{
		{Path: "last_used_at", Value: usedAt.UTC()},
	})
	if status.Code(err) == codes.NotFound {
		return nil
	}
	return err
}

// --- REST API Handlers for Per-User MCP Personal Access Tokens ---
// Mounted exclusively behind Firebase Auth (Authenticator.Middleware), never callable with a PAT.

func (s *Server) mcpTokenStore() (MCPTokenStore, bool) {
	ts, ok := s.store.(MCPTokenStore)
	return ts, ok
}

func (s *Server) handleListMCPTokens(w http.ResponseWriter, r *http.Request) {
	callerUID, _, _, ok := s.requireCaller(w, r)
	if !ok {
		return
	}
	tokenStore, ok := s.mcpTokenStore()
	if !ok {
		http.Error(w, "MCP token storage is not supported by this backend", http.StatusNotImplemented)
		return
	}

	tokens, err := tokenStore.ListMCPTokens(r.Context(), callerUID)
	if err != nil {
		log.Printf("[handleListMCPTokens] Failed to list tokens for %s: %v", callerUID, err)
		http.Error(w, "failed to list tokens", http.StatusInternalServerError)
		return
	}
	if tokens == nil {
		tokens = []*MCPToken{}
	}

	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, map[string]any{
		"mcp_enabled": s.mcpEnabled,
		"tokens":      tokens,
	})
}

func (s *Server) handleCreateMCPToken(w http.ResponseWriter, r *http.Request) {
	callerUID, callerEmail, _, ok := s.requireCaller(w, r)
	if !ok {
		return
	}
	tokenStore, ok := s.mcpTokenStore()
	if !ok {
		http.Error(w, "MCP token storage is not supported by this backend", http.StatusNotImplemented)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	var req struct {
		Name          string   `json:"name"`
		ExpiresInDays *int     `json:"expires_in_days,omitempty"`
		Scopes        []string `json:"scopes,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		http.Error(w, "token name is required", http.StatusBadRequest)
		return
	}
	if len(name) > maxMCPTokenNameLength {
		http.Error(w, fmt.Sprintf("token name must be %d characters or fewer", maxMCPTokenNameLength), http.StatusBadRequest)
		return
	}

	ttlDays := defaultMCPTokenTTLDays
	if req.ExpiresInDays != nil {
		ttlDays = *req.ExpiresInDays
	}
	if ttlDays < 1 || ttlDays > maxMCPTokenTTLDays {
		http.Error(w, fmt.Sprintf("expires_in_days must be between 1 and %d", maxMCPTokenTTLDays), http.StatusBadRequest)
		return
	}

	scopes, err := validateMCPTokenScopes(req.Scopes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	existing, err := tokenStore.ListMCPTokens(ctx, callerUID)
	if err != nil {
		log.Printf("[handleCreateMCPToken] Failed to count tokens for %s: %v", callerUID, err)
		http.Error(w, "failed to check existing tokens", http.StatusInternalServerError)
		return
	}
	now := time.Now().UTC()
	activeCount := 0
	for _, tok := range existing {
		if isMCPTokenActive(tok, now) {
			activeCount++
		}
	}
	if activeCount >= maxMCPTokensPerUser {
		http.Error(w, fmt.Sprintf("maximum of %d active MCP tokens reached; revoke an unused token first", maxMCPTokensPerUser), http.StatusConflict)
		return
	}

	plaintext, tokenHash, prefix, publicID, err := generateMCPToken()
	if err != nil {
		log.Printf("[handleCreateMCPToken] Token generation failed: %v", err)
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	expiresAt := now.Add(time.Duration(ttlDays) * 24 * time.Hour)
	record := &MCPToken{
		ID:         publicID,
		TokenHash:  tokenHash,
		Prefix:     prefix,
		Name:       name,
		OwnerUID:   callerUID,
		OwnerEmail: callerEmail,
		Scopes:     scopes,
		CreatedAt:  now,
		ExpiresAt:  &expiresAt,
	}

	if err := tokenStore.SaveMCPToken(ctx, record); err != nil {
		log.Printf("[handleCreateMCPToken] Failed to persist token %s for %s: %v", publicID, callerUID, err)
		http.Error(w, "failed to save token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusCreated, map[string]any{
		"token":  plaintext,
		"record": record,
	})
}

func (s *Server) handleRevokeMCPToken(w http.ResponseWriter, r *http.Request) {
	callerUID, _, _, ok := s.requireCaller(w, r)
	if !ok {
		return
	}
	tokenStore, ok := s.mcpTokenStore()
	if !ok {
		http.Error(w, "MCP token storage is not supported by this backend", http.StatusNotImplemented)
		return
	}

	tokenID := strings.TrimSpace(r.PathValue("id"))
	if !isValidMCPTokenID(tokenID) {
		http.Error(w, "invalid token id", http.StatusBadRequest)
		return
	}

	err := tokenStore.RevokeMCPToken(r.Context(), callerUID, tokenID, time.Now().UTC())
	if err != nil {
		if errors.Is(err, ErrMCPTokenNotFound) {
			http.Error(w, "token not found", http.StatusNotFound)
			return
		}
		log.Printf("[handleRevokeMCPToken] Failed to revoke token %s for %s: %v", tokenID, callerUID, err)
		http.Error(w, "failed to revoke token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, map[string]string{
		"status": "revoked",
		"id":     tokenID,
	})
}
