package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"firebase.google.com/go/v4/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"omi-pixel-service/web"
)

type bearerRoundTripper struct {
	base  http.RoundTripper
	token string
}

func (b *bearerRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	clone := r.Clone(r.Context())
	if b.token != "" {
		clone.Header.Set("Authorization", "Bearer "+b.token)
	}
	return b.base.RoundTrip(clone)
}

func newTestMCPServerEnv(t *testing.T, scopesOverride []string, allowedOrigins []string) (*httptest.Server, *allowlistStore) {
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
			case "tok-bob":
				return &auth.Token{
					UID:    "uid-bob",
					Claims: map[string]any{"email": "bob@example.com", "email_verified": true},
				}, nil
			case "tok-outsider":
				return &auth.Token{
					UID:    "uid-outsider",
					Claims: map[string]any{"email": "outsider@example.com", "email_verified": true},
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

	srv := NewServer(store, &NoopAudioStore{}, nil, nil, authenticator, spaTmpl, web.DefaultWebConfig)
	srv.SetAllowedOrigins(allowedOrigins)
	srv.SetMCPEnabled(true)
	srv.SetMCPTrustedProxyHops(1)
	if scopesOverride != nil {
		srv.mcpGrantedScopes = scopesOverride
	}

	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(ts.Close)
	return ts, store
}

func seedTestMCPSessions(t *testing.T, store *allowlistStore) {
	t.Helper()
	ctx := t.Context()
	now := time.Now().UTC()
	userSpk := 0

	// 1. Alice's private session (must NEVER be visible to Bob).
	if err := store.SaveSession(ctx, &Session{
		ID:              "sess_alice_private",
		OwnerUID:        "uid-alice",
		OwnerEmail:      "alice@example.com",
		Title:           "Alice Private Notes",
		Summary:         "Top secret personal reflection",
		Status:          StatusCompleted,
		DurationSeconds: 120,
		SmartTranscript: "Private smart transcript text",
		StartedAt:       now.Add(-2 * time.Hour),
		CreatedAt:       now.Add(-2 * time.Hour),
	}); err != nil {
		t.Fatalf("SaveSession alice private: %v", err)
	}
	_ = store.SaveSegments(ctx, "sess_alice_private", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Private line", Start: 0, End: 2},
	})

	// 2. Alice's session explicitly shared with Bob (read-only visible to Bob).
	if err := store.SaveSession(ctx, &Session{
		ID:              "sess_alice_shared",
		OwnerUID:        "uid-alice",
		OwnerEmail:      "alice@example.com",
		SharedWith:      []string{"bob@example.com"},
		Title:           "Design Review",
		Summary:         "Agreed on Phase 1 MCP scope",
		Status:          StatusCompleted,
		DurationSeconds: 300,
		SpeakerLabels:   map[string]string{"0": "Alice", "1": "Bob"},
		UserSpeakerID:   &userSpk,
		SmartTranscript: "Alice and Bob agreed on the read-only MCP spike.",
		StartedAt:       now.Add(-1 * time.Hour),
		CreatedAt:       now.Add(-1 * time.Hour),
	}); err != nil {
		t.Fatalf("SaveSession alice shared: %v", err)
	}
	_ = store.SaveSegments(ctx, "sess_alice_shared", []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Let's keep MCP read-only first.", Start: 0, End: 3},
		{Speaker: "Speaker 2", SpeakerID: 1, Text: "Agreed, no delete or share tools.", Start: 3, End: 6},
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Great, ship the spike!", Start: 6, End: 9},
	})

	// 3. Bob's own processing session.
	if err := store.SaveSession(ctx, &Session{
		ID:              "sess_bob_own",
		OwnerUID:        "uid-bob",
		OwnerEmail:      "bob@example.com",
		Title:           "Bob Standup",
		Status:          StatusProcessing,
		DurationSeconds: 60,
		StartedAt:       now.Add(-10 * time.Minute),
		CreatedAt:       now.Add(-10 * time.Minute),
	}); err != nil {
		t.Fatalf("SaveSession bob own: %v", err)
	}
}

func connectMCPClient(t *testing.T, serverURL, bearerToken string) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)

	client := mcp.NewClient(&mcp.Implementation{Name: "omi-test-client", Version: "0.0.1"}, nil)
	httpClient := &http.Client{
		Transport: &bearerRoundTripper{
			base:  http.DefaultTransport,
			token: bearerToken,
		},
	}
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   serverURL + "/mcp",
		HTTPClient: httpClient,
	}, nil)
	if err != nil {
		t.Fatalf("mcp client.Connect failed: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func TestMCP_DisabledByDefault(t *testing.T) {
	store := NewMemoryStore()
	authenticator, err := NewAuthenticator(t.Context(), "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates: %v", err)
	}

	srv := NewServer(store, &NoopAudioStore{}, nil, nil, authenticator, spaTmpl, web.DefaultWebConfig)
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST /mcp when disabled status = %d, want 404", rec.Code)
	}
}

func TestMCP_AuthAndOriginEnforcement(t *testing.T) {
	ts, _ := newTestMCPServerEnv(t, nil, []string{"https://inspector.example.com"})

	t.Run("missing_bearer_returns_401_with_www_authenticate", func(t *testing.T) {
		resp, err := http.Post(ts.URL+"/mcp", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
		if err != nil {
			t.Fatalf("POST /mcp: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", resp.StatusCode)
		}
		if got := resp.Header.Get("WWW-Authenticate"); got != "Bearer" {
			t.Errorf("WWW-Authenticate = %q, want %q", got, "Bearer")
		}
	})

	t.Run("invalid_token_returns_401", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer bogus-token")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST /mcp: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", resp.StatusCode)
		}
	})

	t.Run("non_allowlisted_user_returns_403", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer tok-outsider")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST /mcp: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", resp.StatusCode)
		}
	})

	t.Run("disallowed_origin_rejected_with_403", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
		req.Header.Set("Origin", "https://evil.example.com")
		req.Header.Set("Authorization", "Bearer tok-bob")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST /mcp: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("disallowed Origin status = %d, want 403", resp.StatusCode)
		}
	})

	t.Run("allowed_origin_preflight_exposes_mcp_headers", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodOptions, ts.URL+"/mcp", nil)
		req.Header.Set("Origin", "https://inspector.example.com")
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "Authorization, MCP-Protocol-Version")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("OPTIONS /mcp: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("OPTIONS /mcp status = %d, want 204", resp.StatusCode)
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://inspector.example.com" {
			t.Errorf("Access-Control-Allow-Origin = %q, want inspector origin", got)
		}
		if got := resp.Header.Get("Access-Control-Allow-Headers"); !strings.Contains(got, "MCP-Protocol-Version") {
			t.Errorf("Access-Control-Allow-Headers = %q, want MCP-Protocol-Version", got)
		}
	})
}

func TestMCP_ReadOnlyEndToEndAndACLs(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, nil, nil)
	seedTestMCPSessions(t, store)

	ctx := t.Context()
	bobSession := connectMCPClient(t, ts.URL, "tok-bob")

	// 1. Verify only read-only tools are exposed.
	toolsResp, err := bobSession.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	toolNames := make(map[string]*mcp.Tool, len(toolsResp.Tools))
	for _, tool := range toolsResp.Tools {
		toolNames[tool.Name] = tool
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q must declare ReadOnlyHint=true", tool.Name)
		}
	}
	for _, want := range []string{"get_whoami", "list_sessions", "search_sessions", "get_session"} {
		if _, ok := toolNames[want]; !ok {
			t.Errorf("missing expected tool %q (got %v)", want, toolNames)
		}
	}
	if len(toolsResp.Tools) != 4 {
		t.Errorf("tool count = %d, want 4 read-only tools", len(toolsResp.Tools))
	}

	// 2. get_whoami reflects Bob's identity and omi:read scope.
	whoRes, err := bobSession.CallTool(ctx, &mcp.CallToolParams{Name: "get_whoami"})
	if err != nil {
		t.Fatalf("CallTool(get_whoami): %v", err)
	}
	if whoRes.IsError {
		t.Fatalf("get_whoami returned error: %+v", whoRes.Content)
	}
	var who mcpWhoAmIOutput
	if err := json.Unmarshal([]byte(whoRes.Content[0].(*mcp.TextContent).Text), &who); err != nil {
		t.Fatalf("decode get_whoami: %v", err)
	}
	if who.UID != "uid-bob" || who.Email != "bob@example.com" {
		t.Errorf("whoami = %+v, want uid-bob / bob@example.com", who)
	}
	if len(who.Scopes) != 1 || who.Scopes[0] != mcpScopeRead {
		t.Errorf("whoami.Scopes = %v, want [%s]", who.Scopes, mcpScopeRead)
	}

	// 3. list_sessions returns Bob's own + Alice's shared session, NEVER Alice's private session.
	listRes, err := bobSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_sessions",
		Arguments: map[string]any{"limit": 10},
	})
	if err != nil {
		t.Fatalf("CallTool(list_sessions): %v", err)
	}
	var listed mcpListSessionsOutput
	if err := json.Unmarshal([]byte(listRes.Content[0].(*mcp.TextContent).Text), &listed); err != nil {
		t.Fatalf("decode list_sessions: %v", err)
	}
	if listed.Count != 2 {
		t.Fatalf("list_sessions count = %d, want 2 (sessions=%+v)", listed.Count, listed.Sessions)
	}
	seenIDs := map[string]bool{}
	for _, s := range listed.Sessions {
		seenIDs[s.ID] = true
	}
	if seenIDs["sess_alice_private"] {
		t.Fatal("ACL violation: Bob saw Alice's private session in list_sessions")
	}
	if !seenIDs["sess_alice_shared"] || !seenIDs["sess_bob_own"] {
		t.Errorf("expected sess_alice_shared and sess_bob_own, got %v", seenIDs)
	}

	// 4. list_sessions with include_shared=false excludes Alice's shared session.
	ownRes, err := bobSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_sessions",
		Arguments: map[string]any{"include_shared": false},
	})
	if err != nil {
		t.Fatalf("CallTool(list_sessions include_shared=false): %v", err)
	}
	var ownList mcpListSessionsOutput
	if err := json.Unmarshal([]byte(ownRes.Content[0].(*mcp.TextContent).Text), &ownList); err != nil {
		t.Fatalf("decode ownList: %v", err)
	}
	if ownList.Count != 1 || ownList.Sessions[0].ID != "sess_bob_own" {
		t.Errorf("include_shared=false returned %+v, want only sess_bob_own", ownList.Sessions)
	}

	// 5. get_session on shared session applies speaker labels and paginates segments.
	getRes, err := bobSession.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_session",
		Arguments: map[string]any{
			"session_id":              "sess_alice_shared",
			"segment_offset":          0,
			"segment_limit":           2,
			"include_smart_transcript": true,
		},
	})
	if err != nil {
		t.Fatalf("CallTool(get_session shared): %v", err)
	}
	if getRes.IsError {
		t.Fatalf("get_session shared returned error: %+v", getRes.Content)
	}
	var detail mcpGetSessionOutput
	if err := json.Unmarshal([]byte(getRes.Content[0].(*mcp.TextContent).Text), &detail); err != nil {
		t.Fatalf("decode get_session: %v", err)
	}
	if detail.TotalSegments != 3 || len(detail.Segments) != 2 || !detail.HasMore {
		t.Errorf("pagination = total:%d len:%d hasMore:%v, want 3/2/true", detail.TotalSegments, len(detail.Segments), detail.HasMore)
	}
	if detail.Segments[0].Speaker != "Alice" || !detail.Segments[0].IsUser {
		t.Errorf("segment[0] = %+v, want Speaker=Alice IsUser=true", detail.Segments[0])
	}
	if detail.Segments[1].Speaker != "Bob" || detail.Segments[1].IsUser {
		t.Errorf("segment[1] = %+v, want Speaker=Bob IsUser=false", detail.Segments[1])
	}
	if detail.SmartText != "Alice and Bob agreed on the read-only MCP spike." {
		t.Errorf("SmartText = %q, want smart transcript", detail.SmartText)
	}

	// 6. get_session on Alice's private session returns indistinguishable "session not found".
	privRes, err := bobSession.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_session",
		Arguments: map[string]any{"session_id": "sess_alice_private"},
	})
	if err != nil {
		t.Fatalf("CallTool(get_session private): %v", err)
	}
	if !privRes.IsError {
		t.Fatal("ACL violation: Bob was able to read Alice's private session")
	}
	if got := privRes.Content[0].(*mcp.TextContent).Text; got != "session not found" {
		t.Errorf("private session error = %q, want %q", got, "session not found")
	}
}

func TestMCP_RequireScopeDeniesInsufficientScope(t *testing.T) {
	ts, _ := newTestMCPServerEnv(t, []string{"omi:other"}, nil)
	bobSession := connectMCPClient(t, ts.URL, "tok-bob")

	res, err := bobSession.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_whoami"})
	if err != nil {
		t.Fatalf("CallTool(get_whoami): %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError=true when caller lacks omi:read scope")
	}
	msg := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(msg, "Permission Denied") || !strings.Contains(msg, mcpScopeRead) {
		t.Errorf("scope error = %q, want Permission Denied mentioning %q", msg, mcpScopeRead)
	}
}

func TestMCP_AuthDisabledLocalDevMode(t *testing.T) {
	store := NewMemoryStore()
	authenticator, err := NewAuthenticator(t.Context(), "test-proj", store, true)
	if err != nil {
		t.Fatalf("NewAuthenticator: %v", err)
	}
	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		t.Fatalf("ParseTemplates: %v", err)
	}

	srv := NewServer(store, &NoopAudioStore{}, nil, nil, authenticator, spaTmpl, web.DefaultWebConfig)
	srv.SetMCPEnabled(true)
	srv.SetMCPAllowLoopbackOrigins(true)

	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	// Connect with empty bearer token when AUTH_DISABLED=true (local no-auth dev).
	session := connectMCPClient(t, ts.URL, "")
	res, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_whoami"})
	if err != nil {
		t.Fatalf("CallTool(get_whoami): %v", err)
	}
	if res.IsError {
		t.Fatalf("get_whoami error in dev mode: %+v", res.Content)
	}
	var who mcpWhoAmIOutput
	if err := json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &who); err != nil {
		t.Fatalf("decode get_whoami: %v", err)
	}
	if who.UID != "dev-user-uid" || who.Email != "dev-user@localhost" || who.Role != "admin" {
		t.Errorf("dev whoami = %+v, want dev-user-uid/dev-user@localhost/admin", who)
	}
}
