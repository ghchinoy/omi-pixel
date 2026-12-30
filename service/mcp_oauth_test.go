package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"firebase.google.com/go/v4/auth"
	"github.com/ghchinoy/mcpkit/authutil"
	mcpskills "github.com/ghchinoy/mcpkit/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"omi-pixel-service/web"
)

func pkceS256Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func newTestMCPOAuthEnv(t *testing.T, cimdHTTPClient *http.Client, staticClients map[string]authutil.ClientMetadata) (*httptest.Server, *Server, *allowlistStore) {
	t.Helper()
	store := newAllowlistStore("alice@example.com", "bob@example.com")

	verifier := &mockTokenVerifier{
		fn: func(_ context.Context, idToken string) (*auth.Token, error) {
			switch idToken {
			case "tok-alice":
				return &auth.Token{
					UID:    "uid-alice",
					Claims: map[string]any{"email": "alice@example.com", "email_verified": true},
				}, nil
			case "tok-outsider":
				return &auth.Token{
					UID:    "uid-outsider",
					Claims: map[string]any{"email": "outsider@example.com", "email_verified": true},
				}, nil
			case "tok-unverified":
				return &auth.Token{
					UID:    "uid-unverified",
					Claims: map[string]any{"email": "alice@example.com", "email_verified": false},
				}, nil
			default:
				return nil, errors.New("invalid token")
			}
		},
	}

	authenticator := &Authenticator{
		authClient: verifier,
		store:      store,
		disabled:   false,
		cache:      make(map[string]authCacheEntry),
		lastFlush:  time.Now(),
	}

	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates: %v", err)
	}
	consentTmpl, err := web.ParseConsentTemplate()
	if err != nil {
		t.Fatalf("ParseConsentTemplate: %v", err)
	}

	srv := NewServer(store, &NoopAudioStore{}, nil, nil, authenticator, spaTmpl, web.DefaultWebConfig)
	srv.oauthConsentTmpl = consentTmpl
	srv.mcpCIMDHTTPClient = cimdHTTPClient
	srv.SetMCPEnabled(true)
	srv.SetMCPTrustedProxyHops(1)
	if staticClients != nil {
		srv.SetMCPStaticOAuthClients(staticClients)
	}

	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(ts.Close)
	return ts, srv, store
}

func TestMCPOAuth_DiscoveryMetadataAndPathScopedChallenges(t *testing.T) {
	ts, _, _ := newTestMCPOAuthEnv(t, nil, nil)

	// 1. RFC 9728 Protected Resource Metadata on root, /mcp, and /sse.
	for _, tc := range []struct {
		path         string
		wantResource string
	}{
		{"/.well-known/oauth-protected-resource", ts.URL + "/mcp"},
		{"/.well-known/oauth-protected-resource/mcp", ts.URL + "/mcp"},
		{"/.well-known/oauth-protected-resource/sse", ts.URL + "/sse"},
	} {
		resp, err := http.Get(ts.URL + tc.path)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.path, err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			t.Fatalf("GET %s status = %d, want 200", tc.path, resp.StatusCode)
		}
		var doc map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
			resp.Body.Close()
			t.Fatalf("decode %s: %v", tc.path, err)
		}
		resp.Body.Close()
		if doc["resource"] != tc.wantResource {
			t.Errorf("GET %s resource = %v, want %q", tc.path, doc["resource"], tc.wantResource)
		}
		if acao := resp.Header.Get("Access-Control-Allow-Origin"); acao != "*" {
			t.Errorf("GET %s ACAO = %q, want *", tc.path, acao)
		}
	}

	// 2. RFC 8414 Authorization Server Metadata advertises CIMD + PKCE S256 + RFC 9207 iss and omits jwks_uri.
	asResp, err := http.Get(ts.URL + "/.well-known/oauth-authorization-server")
	if err != nil {
		t.Fatalf("GET oauth-authorization-server: %v", err)
	}
	defer asResp.Body.Close()
	if asResp.StatusCode != http.StatusOK {
		t.Fatalf("AS metadata status = %d, want 200", asResp.StatusCode)
	}
	var asDoc map[string]any
	if err := json.NewDecoder(asResp.Body).Decode(&asDoc); err != nil {
		t.Fatalf("decode AS metadata: %v", err)
	}
	if asDoc["issuer"] != ts.URL {
		t.Errorf("issuer = %v, want %q", asDoc["issuer"], ts.URL)
	}
	if asDoc["authorization_endpoint"] != ts.URL+"/oauth/authorize" {
		t.Errorf("authorization_endpoint = %v", asDoc["authorization_endpoint"])
	}
	if asDoc["token_endpoint"] != ts.URL+"/oauth/token" {
		t.Errorf("token_endpoint = %v", asDoc["token_endpoint"])
	}
	if asDoc["client_id_metadata_document_supported"] != true {
		t.Errorf("client_id_metadata_document_supported = %v, want true", asDoc["client_id_metadata_document_supported"])
	}
	if asDoc["authorization_response_iss_parameter_supported"] != true {
		t.Errorf("authorization_response_iss_parameter_supported = %v, want true", asDoc["authorization_response_iss_parameter_supported"])
	}
	if _, hasJWKS := asDoc["jwks_uri"]; hasJWKS {
		t.Errorf("jwks_uri should be omitted for opaque token server, got %v", asDoc["jwks_uri"])
	}
	if asDoc["registration_endpoint"] != ts.URL+"/oauth/register" {
		t.Errorf("registration_endpoint = %v, want %q", asDoc["registration_endpoint"], ts.URL+"/oauth/register")
	}

	// 3. 401 challenge on /sse advertises the /sse protected resource metadata URL.
	sseResp, err := http.Post(ts.URL+"/sse", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST /sse: %v", err)
	}
	sseResp.Body.Close()
	if sseResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("POST /sse status = %d, want 401", sseResp.StatusCode)
	}
	if got := sseResp.Header.Get("WWW-Authenticate"); !strings.Contains(got, "/.well-known/oauth-protected-resource/sse") {
		t.Errorf("/sse WWW-Authenticate = %q, want /sse resource_metadata URL", got)
	}
}

func TestMCPOAuth_FullCIMDFlowPKCEAndRefreshRotation(t *testing.T) {
	// Start a local TLS CIMD metadata host serving a valid Client ID Metadata Document.
	var cimdURL string
	cimdSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/client.json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "max-age=60")
		_ = json.NewEncoder(w).Encode(authutil.ClientMetadata{
			ClientID:     cimdURL,
			ClientName:   "Agent Workbench Test",
			RedirectURIs: []string{"http://127.0.0.1/callback"},
		})
	}))
	defer cimdSrv.Close()
	cimdURL = cimdSrv.URL + "/client.json"

	ts, _, store := newTestMCPOAuthEnv(t, cimdSrv.Client(), nil)
	seedTestMCPSessions(t, store)

	verifier := "abcdefghijklmnopqrstuvwxyz0123456789-._~ABCD123456789"
	challenge := pkceS256Challenge(verifier)
	redirectURI := "http://127.0.0.1:49210/callback" // RFC 8252 loopback port agnosticism
	state := "state-xyz-123"
	resource := ts.URL + "/mcp"

	// 1. GET /oauth/authorize renders strict-CSP consent HTML showing CIMD client info.
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {cimdURL},
		"redirect_uri":          {redirectURI},
		"state":                 {state},
		"scope":                 {mcpScopeRead},
		"resource":              {resource},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}
	getResp, err := http.Get(ts.URL + "/oauth/authorize?" + q.Encode())
	if err != nil {
		t.Fatalf("GET /oauth/authorize: %v", err)
	}
	var htmlBuf bytes.Buffer
	_, _ = htmlBuf.ReadFrom(getResp.Body)
	getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /oauth/authorize status = %d, want 200 (body=%s)", getResp.StatusCode, htmlBuf.String())
	}
	if cc := getResp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
	if csp := getResp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "nonce-") {
		t.Errorf("missing nonce in CSP header: %q", csp)
	}
	htmlBody := htmlBuf.String()
	for _, want := range []string{"Agent Workbench Test", "CIMD third-party app", "omi:read", "/static/oauth-consent.js"} {
		if !strings.Contains(htmlBody, want) {
			t.Errorf("consent HTML missing %q", want)
		}
	}
	if strings.Contains(htmlBody, "style=") {
		t.Errorf("consent HTML must not contain inline style= attributes")
	}

	// 2. POST /oauth/authorize with Alice's verified Firebase ID token issues RFC 9207 iss-bound code.
	consentPayload, _ := json.Marshal(mcpOAuthConsentSubmission{
		Decision:            "approve",
		FirebaseIDToken:     "tok-alice",
		ClientID:            cimdURL,
		RedirectURI:         redirectURI,
		State:               state,
		Scope:               mcpScopeRead,
		Resource:            resource,
		CodeChallenge:       challenge,
		CodeChallengeMethod: "S256",
	})
	postResp, err := http.Post(ts.URL+"/oauth/authorize", "application/json", bytes.NewReader(consentPayload))
	if err != nil {
		t.Fatalf("POST /oauth/authorize: %v", err)
	}
	var consentOut struct {
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.NewDecoder(postResp.Body).Decode(&consentOut); err != nil {
		postResp.Body.Close()
		t.Fatalf("decode consent response: %v", err)
	}
	postResp.Body.Close()
	if postResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /oauth/authorize status = %d, want 200", postResp.StatusCode)
	}

	parsedRedirect, err := url.Parse(consentOut.RedirectURL)
	if err != nil {
		t.Fatalf("parse redirect_url %q: %v", consentOut.RedirectURL, err)
	}
	code := parsedRedirect.Query().Get("code")
	if !strings.HasPrefix(code, mcpOAuthCodePrefix) {
		t.Fatalf("unexpected code %q", code)
	}
	if parsedRedirect.Query().Get("state") != state {
		t.Errorf("redirect state = %q, want %q", parsedRedirect.Query().Get("state"), state)
	}
	if parsedRedirect.Query().Get("iss") != ts.URL {
		t.Errorf("RFC 9207 iss = %q, want %q", parsedRedirect.Query().Get("iss"), ts.URL)
	}

	// 3. Exchange authorization code with valid PKCE verifier -> mints access + refresh tokens.
	tokForm := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {cimdURL},
		"redirect_uri":  {redirectURI},
		"code_verifier": {verifier},
		"resource":      {resource},
	}
	tokResp, err := http.PostForm(ts.URL+"/oauth/token", tokForm)
	if err != nil {
		t.Fatalf("POST /oauth/token: %v", err)
	}
	var tokOut struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
	}
	if err := json.NewDecoder(tokResp.Body).Decode(&tokOut); err != nil {
		tokResp.Body.Close()
		t.Fatalf("decode token response: %v", err)
	}
	tokResp.Body.Close()
	if tokResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /oauth/token status = %d, want 200", tokResp.StatusCode)
	}
	if !strings.HasPrefix(tokOut.AccessToken, mcpOAuthAccessPrefix) || !strings.HasPrefix(tokOut.RefreshToken, mcpOAuthRefreshPrefix) {
		t.Fatalf("unexpected token prefixes: %+v", tokOut)
	}
	if tokOut.TokenType != "Bearer" || tokOut.Scope != mcpScopeRead || tokOut.ExpiresIn != 3600 {
		t.Errorf("unexpected token metadata: %+v", tokOut)
	}

	// 4. Replaying the same authorization code must fail atomically with 400 invalid_grant.
	replayResp, err := http.PostForm(ts.URL+"/oauth/token", tokForm)
	if err != nil {
		t.Fatalf("replay POST /oauth/token: %v", err)
	}
	replayResp.Body.Close()
	if replayResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("code replay status = %d, want 400", replayResp.StatusCode)
	}

	// 5. OAuth access token works on /mcp (reports auth_method="oauth") and is rejected on REST /api/sessions.
	restReq, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL+"/api/sessions", nil)
	restReq.Header.Set("Authorization", "Bearer "+tokOut.AccessToken)
	restResp, err := http.DefaultClient.Do(restReq)
	if err != nil {
		t.Fatalf("GET /api/sessions with OAuth token: %v", err)
	}
	restResp.Body.Close()
	if restResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("OAuth token on REST /api/sessions status = %d, want 401", restResp.StatusCode)
	}

	aliceOAuthSession := connectMCPClient(t, ts.URL, tokOut.AccessToken)
	whoRes, err := aliceOAuthSession.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_whoami"})
	if err != nil {
		t.Fatalf("get_whoami via OAuth: %v", err)
	}
	var who mcpWhoAmIOutput
	decodeMCPToolText(t, whoRes, &who)
	if who.UID != "uid-alice" || who.Email != "alice@example.com" || who.AuthMethod != "oauth" {
		t.Fatalf("unexpected OAuth whoami: %+v", who)
	}

	// 6. Refresh token rotation mints new tokens and invalidates the old refresh token.
	refForm := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {tokOut.RefreshToken},
		"client_id":     {cimdURL},
		"resource":      {resource},
	}
	refResp, err := http.PostForm(ts.URL+"/oauth/token", refForm)
	if err != nil {
		t.Fatalf("refresh POST /oauth/token: %v", err)
	}
	var refOut struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(refResp.Body).Decode(&refOut); err != nil {
		refResp.Body.Close()
		t.Fatalf("decode refresh response: %v", err)
	}
	refResp.Body.Close()
	if refResp.StatusCode != http.StatusOK || refOut.AccessToken == tokOut.AccessToken || refOut.RefreshToken == tokOut.RefreshToken {
		t.Fatalf("expected fresh rotated tokens, status=%d out=%+v", refResp.StatusCode, refOut)
	}

	// Replaying the consumed refresh token must fail with 400.
	refReplayResp, err := http.PostForm(ts.URL+"/oauth/token", refForm)
	if err != nil {
		t.Fatalf("replay refresh token: %v", err)
	}
	refReplayResp.Body.Close()
	if refReplayResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("refresh token replay status = %d, want 400", refReplayResp.StatusCode)
	}
}

func TestMCPOAuth_SecurityGuardrailsAndOutage503(t *testing.T) {
	staticClients := map[string]authutil.ClientMetadata{
		"static-cli": {
			ClientID:     "static-cli",
			ClientName:   "Static CLI",
			RedirectURIs: []string{"http://127.0.0.1/callback"},
		},
	}
	ts, _, store := newTestMCPOAuthEnv(t, nil, staticClients)

	verifier := "abcdefghijklmnopqrstuvwxyz0123456789-._~EFGH123456789"
	challenge := pkceS256Challenge(verifier)

	// 1. Unknown client_id or mismatched redirect_uri must return 400 directly (never 302 redirect).
	noRedirectClient := &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	for _, tc := range []struct {
		name     string
		clientID string
		redirect string
	}{
		{"unknown_client", "nonexistent-client", "http://127.0.0.1/callback"},
		{"mismatched_redirect", "static-cli", "https://evil.example.com/steal"},
	} {
		q := url.Values{
			"response_type":         {"code"},
			"client_id":             {tc.clientID},
			"redirect_uri":          {tc.redirect},
			"code_challenge":        {challenge},
			"code_challenge_method": {"S256"},
		}
		resp, err := noRedirectClient.Get(ts.URL + "/oauth/authorize?" + q.Encode())
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400 (must never redirect)", tc.name, resp.StatusCode)
		}
	}

	// 2. Deny returns RFC 9207 iss-bound access_denied redirect.
	denyBody, _ := json.Marshal(mcpOAuthConsentSubmission{
		Decision:            "deny",
		ClientID:            "static-cli",
		RedirectURI:         "http://127.0.0.1:9999/callback",
		State:               "deny-state",
		CodeChallenge:       challenge,
		CodeChallengeMethod: "S256",
	})
	denyResp, err := http.Post(ts.URL+"/oauth/authorize", "application/json", bytes.NewReader(denyBody))
	if err != nil {
		t.Fatalf("deny POST: %v", err)
	}
	var denyOut struct {
		RedirectURL string `json:"redirect_url"`
	}
	_ = json.NewDecoder(denyResp.Body).Decode(&denyOut)
	denyResp.Body.Close()
	if denyResp.StatusCode != http.StatusOK || !strings.Contains(denyOut.RedirectURL, "error=access_denied") || !strings.Contains(denyOut.RedirectURL, "iss=") {
		t.Errorf("unexpected deny response: status=%d redirect=%q", denyResp.StatusCode, denyOut.RedirectURL)
	}

	// 3. Unverified email token & non-allowlisted user are rejected on POST /oauth/authorize.
	for _, tc := range []struct {
		name     string
		token    string
		wantCode int
	}{
		{"unverified_email", "tok-unverified", http.StatusUnauthorized},
		{"non_allowlisted", "tok-outsider", http.StatusForbidden},
	} {
		body, _ := json.Marshal(mcpOAuthConsentSubmission{
			Decision:            "approve",
			FirebaseIDToken:     tc.token,
			ClientID:            "static-cli",
			RedirectURI:         "http://127.0.0.1:9999/callback",
			Scope:               mcpScopeRead,
			CodeChallenge:       challenge,
			CodeChallengeMethod: "S256",
		})
		resp, err := http.Post(ts.URL+"/oauth/authorize", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.wantCode {
			t.Errorf("%s: status = %d, want %d", tc.name, resp.StatusCode, tc.wantCode)
		}
	}

	// 4. Token bound to wrong RFC 8707 resource is rejected with 401 on /mcp.
	wrongAudPlain := mcpOAuthAccessPrefix + "wrong-audience-test-token"
	_ = store.SaveMCPOAuthToken(t.Context(), &MCPOAuthToken{
		ID:         "oat_wrongaud",
		TokenHash:  hashMCPToken(wrongAudPlain),
		Kind:       "access",
		ClientID:   "static-cli",
		OwnerUID:   "uid-alice",
		OwnerEmail: "alice@example.com",
		Scopes:     []string{mcpScopeRead},
		Resource:   "https://other-server.example.com/mcp",
		CreatedAt:  time.Now().UTC(),
		ExpiresAt:  time.Now().UTC().Add(time.Hour),
	})
	audReq, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	audReq.Header.Set("Authorization", "Bearer "+wrongAudPlain)
	audReq.Header.Set("Content-Type", "application/json")
	audResp, err := http.DefaultClient.Do(audReq)
	if err != nil {
		t.Fatalf("wrong audience request: %v", err)
	}
	audResp.Body.Close()
	if audResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong audience token status = %d, want 401", audResp.StatusCode)
	}
}

func TestMCP_SEP2640EmbeddedOmiPixelSkill(t *testing.T) {
	reg, err := loadOmiSkillRegistry()
	if err != nil || reg == nil {
		t.Fatalf("loadOmiSkillRegistry failed: %v", err)
	}
	skillsList := reg.Skills()
	if len(skillsList) != 1 || skillsList[0].URI != "skill://omi-pixel/SKILL.md" {
		t.Fatalf("unexpected embedded skills: %+v", skillsList)
	}

	ts, _, store := newTestMCPOAuthEnv(t, nil, nil)
	seedTestMCPSessions(t, store)

	// Connect over Streamable HTTP and verify skill://omi-pixel/SKILL.md resource + SHA-256 digest.
	aliceSession := connectMCPClient(t, ts.URL, "tok-alice")
	ctx := t.Context()

	resList, err := aliceSession.ListResources(ctx, &mcp.ListResourcesParams{})
	if err != nil {
		t.Fatalf("ListResources: %v", err)
	}
	foundSkillRes := false
	for _, r := range resList.Resources {
		if r.URI == "skill://omi-pixel/SKILL.md" {
			foundSkillRes = true
			break
		}
	}
	if !foundSkillRes {
		t.Fatalf("expected skill://omi-pixel/SKILL.md in resources/list, got %+v", resList.Resources)
	}

	readRes, err := aliceSession.ReadResource(ctx, &mcp.ReadResourceParams{
		URI: "skill://omi-pixel/SKILL.md",
	})
	if err != nil {
		t.Fatalf("ReadResource(skill://omi-pixel/SKILL.md): %v", err)
	}
	if len(readRes.Contents) != 1 || readRes.Contents[0].MIMEType != "text/markdown" {
		t.Fatalf("unexpected skill resource contents: %+v", readRes.Contents)
	}
	text := readRes.Contents[0].Text
	if !strings.Contains(text, "Omi-Pixel Transcript Assistant Skill") {
		t.Errorf("skill content missing expected title:\n%s", text)
	}
	gotHash := sha256.Sum256([]byte(text))
	if len(skillsList[0].Resources) == 0 {
		t.Fatalf("expected skill resources in manifest, got none")
	}
	wantDigest := skillsList[0].Resources[0].Digest
	if hex.EncodeToString(gotHash[:]) != strings.TrimPrefix(wantDigest, "sha256:") {
		t.Errorf("skill SHA-256 mismatch: got %x, manifest %q", gotHash, wantDigest)
	}
	if int64(len(text)) != skillsList[0].Resources[0].Size {
		t.Errorf("skill byte size mismatch: got %d, manifest %d", len(text), skillsList[0].Resources[0].Size)
	}

	// Verify SEP-2640 custom RPC methods skills/list and skills/get over HTTP JSON-RPC.
	rpcCall := func(method string, params any) map[string]any {
		t.Helper()
		payload, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  method,
			"params":  params,
		})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/mcp", bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer tok-alice")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("MCP-Protocol-Version", "2025-11-25")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("RPC %s: %v", method, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("RPC %s status = %d, want 200", method, resp.StatusCode)
		}
		var bodyBuf bytes.Buffer
		_, _ = bodyBuf.ReadFrom(resp.Body)
		rawBody := strings.TrimSpace(bodyBuf.String())
		if strings.HasPrefix(rawBody, "event:") || strings.HasPrefix(rawBody, "data:") {
			for line := range strings.SplitSeq(rawBody, "\n") {
				if after, ok := strings.CutPrefix(strings.TrimSpace(line), "data:"); ok {
					rawBody = strings.TrimSpace(after)
					break
				}
			}
		}
		var out map[string]any
		if err := json.Unmarshal([]byte(rawBody), &out); err != nil {
			t.Fatalf("decode RPC %s (%q): %v", method, rawBody, err)
		}
		return out
	}

	listOut := rpcCall("skills/list", mcpskills.ListSkillsParams{})
	result, ok := listOut["result"].(map[string]any)
	if !ok {
		t.Fatalf("skills/list missing result: %+v", listOut)
	}
	arr, ok := result["skills"].([]any)
	if !ok || len(arr) != 1 {
		t.Fatalf("skills/list returned %+v, want 1 skill", result)
	}

	getOut := rpcCall("skills/get", mcpskills.GetSkillParams{URI: "skill://omi-pixel/SKILL.md"})
	getResult, ok := getOut["result"].(map[string]any)
	if !ok || getResult["skill"] == nil {
		t.Fatalf("skills/get returned %+v, want skill object", getOut)
	}
}

func TestMCPOAuth_DCRRegistrationAndEndToEndFlow(t *testing.T) {
	ts, _, store := newTestMCPOAuthEnv(t, nil, nil)
	seedTestMCPSessions(t, store)

	// 1. Confidential client auth method or bad redirect_uri rejected with 400.
	for _, tc := range []struct {
		name string
		meta oauthex.ClientRegistrationMetadata
	}{
		{
			name: "confidential_client_rejected",
			meta: oauthex.ClientRegistrationMetadata{
				ClientName:              "Confidential App",
				RedirectURIs:            []string{"http://127.0.0.1/callback"},
				TokenEndpointAuthMethod: "client_secret_basic",
			},
		},
		{
			name: "invalid_redirect_uri_rejected",
			meta: oauthex.ClientRegistrationMetadata{
				ClientName:              "Bad Redirect",
				RedirectURIs:            []string{"javascript:alert(1)"},
				TokenEndpointAuthMethod: "none",
			},
		},
	} {
		body, _ := json.Marshal(tc.meta)
		resp, err := http.Post(ts.URL+"/oauth/register", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", tc.name, resp.StatusCode)
		}
	}

	// 2. Register a public PKCE client via official go-sdk/oauthex.RegisterClient.
	regResp, err := oauthex.RegisterClient(t.Context(), ts.URL+"/oauth/register", &oauthex.ClientRegistrationMetadata{
		ClientName:              "Agent Workbench DCR",
		RedirectURIs:            []string{"http://127.0.0.1/callback"},
		TokenEndpointAuthMethod: "none",
		GrantTypes:              []string{"authorization_code", "refresh_token"},
		ResponseTypes:           []string{"code"},
	}, ts.Client())
	if err != nil {
		t.Fatalf("oauthex.RegisterClient: %v", err)
	}
	if !strings.HasPrefix(regResp.ClientID, mcpOAuthClientPrefix) {
		t.Fatalf("registered client_id = %q, want prefix %q", regResp.ClientID, mcpOAuthClientPrefix)
	}

	// 3. Complete /oauth/authorize -> /oauth/token -> /mcp end-to-end with the DCR client_id.
	verifier := "dcr-pkce-verifier-0123456789-abcdefghijklmnopqrstuvwxyz"
	challenge := pkceS256Challenge(verifier)
	redirectURI := "http://127.0.0.1:51234/callback"
	resource := ts.URL + "/mcp"

	consentBody, _ := json.Marshal(mcpOAuthConsentSubmission{
		Decision:            "approve",
		FirebaseIDToken:     "tok-alice",
		ClientID:            regResp.ClientID,
		RedirectURI:         redirectURI,
		State:               "dcr-state",
		Scope:               mcpScopeRead,
		Resource:            resource,
		CodeChallenge:       challenge,
		CodeChallengeMethod: "S256",
	})
	authResp, err := http.Post(ts.URL+"/oauth/authorize", "application/json", bytes.NewReader(consentBody))
	if err != nil {
		t.Fatalf("POST /oauth/authorize: %v", err)
	}
	var authOut struct {
		RedirectURL string `json:"redirect_url"`
	}
	_ = json.NewDecoder(authResp.Body).Decode(&authOut)
	authResp.Body.Close()
	if authResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /oauth/authorize status = %d, want 200", authResp.StatusCode)
	}
	u, err := url.Parse(authOut.RedirectURL)
	if err != nil {
		t.Fatalf("parse redirect_url: %v", err)
	}
	code := u.Query().Get("code")

	tokResp, err := http.PostForm(ts.URL+"/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {regResp.ClientID},
		"redirect_uri":  {redirectURI},
		"code_verifier": {verifier},
		"resource":      {resource},
	})
	if err != nil {
		t.Fatalf("POST /oauth/token: %v", err)
	}
	var tokOut struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.NewDecoder(tokResp.Body).Decode(&tokOut)
	tokResp.Body.Close()
	if tokResp.StatusCode != http.StatusOK || !strings.HasPrefix(tokOut.AccessToken, mcpOAuthAccessPrefix) {
		t.Fatalf("token exchange failed: status=%d out=%+v", tokResp.StatusCode, tokOut)
	}

	session := connectMCPClient(t, ts.URL, tokOut.AccessToken)
	whoRes, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_whoami"})
	if err != nil {
		t.Fatalf("get_whoami via DCR OAuth: %v", err)
	}
	var who mcpWhoAmIOutput
	decodeMCPToolText(t, whoRes, &who)
	if who.UID != "uid-alice" || who.AuthMethod != "oauth" {
		t.Fatalf("unexpected DCR OAuth whoami: %+v", who)
	}
}
