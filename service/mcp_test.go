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
		if got := resp.Header.Get("WWW-Authenticate"); !strings.HasPrefix(got, "Bearer ") || !strings.Contains(got, "/.well-known/oauth-protected-resource/mcp") {
			t.Errorf("WWW-Authenticate = %q, want Bearer challenge with RFC 9728 resource_metadata URL", got)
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
	for _, want := range []string{"get_whoami", "list_sessions", "search_sessions", "get_session", "get_sessions"} {
		if _, ok := toolNames[want]; !ok {
			t.Errorf("missing expected tool %q (got %v)", want, toolNames)
		}
	}
	if len(toolsResp.Tools) != 5 {
		t.Errorf("tool count = %d, want 5 read-only tools", len(toolsResp.Tools))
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
	decodeMCPToolText(t, whoRes, &who)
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
	decodeMCPToolText(t, listRes, &listed)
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
	decodeMCPToolText(t, ownRes, &ownList)
	if ownList.Count != 1 || ownList.Sessions[0].ID != "sess_bob_own" {
		t.Errorf("include_shared=false returned %+v, want only sess_bob_own", ownList.Sessions)
	}

	// 5. get_session defaults to compact lines format and supports raw segments pagination.
	linesRes, err := bobSession.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_session",
		Arguments: map[string]any{
			"session_id":     "sess_alice_shared",
			"segment_offset": 0,
			"segment_limit":  2,
		},
	})
	if err != nil {
		t.Fatalf("CallTool(get_session lines): %v", err)
	}
	if linesRes.IsError {
		t.Fatalf("get_session lines returned error: %+v", linesRes.Content)
	}
	var linesDetail mcpGetSessionOutput
	decodeMCPToolText(t, linesRes, &linesDetail)
	if linesDetail.Format != mcpFormatLines || len(linesDetail.Segments) != 0 {
		t.Errorf("default format = %q segments len = %d, want lines / 0", linesDetail.Format, len(linesDetail.Segments))
	}
	if !strings.Contains(linesDetail.Transcript, "[00:00] Alice (You): Let's keep MCP read-only first.") ||
		!strings.Contains(linesDetail.Transcript, "[00:03] Bob: Agreed, no delete or share tools.") {
		t.Errorf("unexpected lines transcript: %q", linesDetail.Transcript)
	}
	if !linesDetail.HasMore || !linesDetail.Truncated || linesDetail.NextSegmentOffset == nil || *linesDetail.NextSegmentOffset != 2 {
		t.Errorf("lines pagination = hasMore:%v truncated:%v next:%v, want true/true/2", linesDetail.HasMore, linesDetail.Truncated, linesDetail.NextSegmentOffset)
	}

	getRes, err := bobSession.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_session",
		Arguments: map[string]any{
			"session_id":               "sess_alice_shared",
			"format":                   "segments",
			"segment_offset":           0,
			"segment_limit":            2,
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
	decodeMCPToolText(t, getRes, &detail)
	if detail.Format != mcpFormatSegments || detail.TotalSegments != 3 || len(detail.Segments) != 2 || !detail.HasMore {
		t.Errorf("pagination = format:%q total:%d len:%d hasMore:%v, want segments/3/2/true", detail.Format, detail.TotalSegments, len(detail.Segments), detail.HasMore)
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
	decodeMCPToolText(t, res, &who)
	if who.UID != "dev-user-uid" || who.Email != "dev-user@localhost" || who.Role != "admin" {
		t.Errorf("dev whoami = %+v, want dev-user-uid/dev-user@localhost/admin", who)
	}
}

func TestMCP_GetSessionFormatsAndMaxChars(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, nil, nil)
	ctx := t.Context()
	now := time.Now().UTC()
	userSpk := 0

	if err := store.SaveSession(ctx, &Session{
		ID:              "sess_long_turns",
		OwnerUID:        "uid-alice",
		OwnerEmail:      "alice@example.com",
		Title:           "Architecture Deep Dive",
		Summary:         "Discussed compact MCP rendering and paging budgets.",
		Status:          StatusCompleted,
		DurationSeconds: 600,
		SpeakerLabels:   map[string]string{"0": "Alice", "1": "Bob"},
		UserSpeakerID:   &userSpk,
		SmartTranscript: "Alice and Bob discussed compact rendering.",
		StartedAt:       now,
		CreatedAt:       now,
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}
	longChunk := strings.Repeat("word ", 120) // ~600 chars per segment
	segs := []Segment{
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Opening remark.", Start: 0, End: 2},
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Immediate continuation.", Start: 2, End: 5},
		{Speaker: "Speaker 2", SpeakerID: 1, Text: "First big turn: " + longChunk, Start: 5, End: 20},
		{Speaker: "Speaker 1", SpeakerID: 0, Text: "Second big turn: " + longChunk, Start: 20, End: 40},
		{Speaker: "Speaker 2", SpeakerID: 1, Text: "Final closing remark.", Start: 40, End: 45},
	}
	_ = store.SaveSegments(ctx, "sess_long_turns", segs)

	alice := connectMCPClient(t, ts.URL, "tok-alice")

	// 1. Default format=lines merges adjacent same-speaker turns and honors max_chars cleanly.
	page1Res, err := alice.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_session",
		Arguments: map[string]any{
			"session_id": "sess_long_turns",
			"max_chars":  1000,
		},
	})
	if err != nil {
		t.Fatalf("get_session page1: %v", err)
	}
	if page1Res.IsError {
		t.Fatalf("get_session page1 error: %+v", page1Res.Content)
	}
	var page1 mcpGetSessionOutput
	decodeMCPToolText(t, page1Res, &page1)
	if page1.Format != mcpFormatLines {
		t.Fatalf("page1.Format = %q, want lines", page1.Format)
	}
	if !strings.Contains(page1.Transcript, "[00:00] Alice (You): Opening remark. Immediate continuation.") {
		t.Errorf("expected merged consecutive same-speaker turns, got:\n%s", page1.Transcript)
	}
	if !page1.Truncated || !page1.HasMore || page1.NextSegmentOffset == nil {
		t.Fatalf("expected max_chars truncation on page1, got truncated=%v hasMore=%v next=%v", page1.Truncated, page1.HasMore, page1.NextSegmentOffset)
	}
	if len(page1.Transcript) > 1000 {
		t.Errorf("page1.Transcript len = %d, exceeds max_chars 1000", len(page1.Transcript))
	}

	// Resume from next_segment_offset and confirm we reach the final closing remark.
	page2Res, err := alice.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_session",
		Arguments: map[string]any{
			"session_id":     "sess_long_turns",
			"segment_offset": *page1.NextSegmentOffset,
			"max_chars":      2000,
		},
	})
	if err != nil {
		t.Fatalf("get_session page2: %v", err)
	}
	var page2 mcpGetSessionOutput
	decodeMCPToolText(t, page2Res, &page2)
	if page2.HasMore {
		t.Errorf("expected page2 to finish remaining segments, got hasMore=true next=%v", page2.NextSegmentOffset)
	}
	if !strings.Contains(page2.Transcript, "Final closing remark.") {
		t.Errorf("page2 missing final remark:\n%s", page2.Transcript)
	}

	// 2. format=markdown returns full Markdown directly from get_session.
	mdRes, err := alice.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_session",
		Arguments: map[string]any{
			"session_id": "sess_long_turns",
			"format":     "markdown",
		},
	})
	if err != nil {
		t.Fatalf("get_session markdown: %v", err)
	}
	var mdOut mcpGetSessionOutput
	decodeMCPToolText(t, mdRes, &mdOut)
	if mdOut.Format != mcpFormatMarkdown || mdOut.Transcript != "" || len(mdOut.Segments) != 0 {
		t.Fatalf("unexpected markdown output shape: format=%q transcriptLen=%d segs=%d", mdOut.Format, len(mdOut.Transcript), len(mdOut.Segments))
	}
	for _, want := range []string{"# Architecture Deep Dive", "## Summary", "## Smart Transcript", "## Transcript", "**Alice (You)**"} {
		if !strings.Contains(mdOut.Markdown, want) {
			t.Errorf("markdown missing %q:\n%s", want, mdOut.Markdown)
		}
	}

	// 3. Invalid format returns a tool error.
	badFmtRes, err := alice.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_session",
		Arguments: map[string]any{
			"session_id": "sess_long_turns",
			"format":     "xml",
		},
	})
	if err != nil {
		t.Fatalf("get_session bad format: %v", err)
	}
	if !badFmtRes.IsError {
		t.Fatalf("expected IsError=true for invalid format")
	}
}

func TestMCP_SearchSessionsSnippetSegmentIndex(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, nil, nil)
	seedTestMCPSessions(t, store)

	ctx := t.Context()
	bob := connectMCPClient(t, ts.URL, "tok-bob")

	res, err := bob.CallTool(ctx, &mcp.CallToolParams{
		Name:      "search_sessions",
		Arguments: map[string]any{"query": "no delete"},
	})
	if err != nil {
		t.Fatalf("search_sessions: %v", err)
	}
	var out mcpSearchSessionsOutput
	decodeMCPToolText(t, res, &out)
	if out.Count != 1 || len(out.Matches[0].Snippets) != 1 {
		t.Fatalf("expected 1 match with 1 snippet, got %+v", out)
	}
	snip := out.Matches[0].Snippets[0]
	if snip.SegmentIndex == nil || *snip.SegmentIndex != 1 {
		t.Fatalf("snippet.SegmentIndex = %v, want 1", snip.SegmentIndex)
	}

	// Jump directly to the hit using segment_offset = *snip.SegmentIndex.
	jumpRes, err := bob.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_session",
		Arguments: map[string]any{
			"session_id":     out.Matches[0].Session.ID,
			"segment_offset": *snip.SegmentIndex,
			"segment_limit":  1,
		},
	})
	if err != nil {
		t.Fatalf("get_session jump: %v", err)
	}
	var jumped mcpGetSessionOutput
	decodeMCPToolText(t, jumpRes, &jumped)
	if !strings.Contains(jumped.Transcript, "Agreed, no delete or share tools.") {
		t.Errorf("jumped transcript = %q, want segment 1 text", jumped.Transcript)
	}
	if len(jumped.SegmentRange) != 2 || jumped.SegmentRange[0] != 1 || jumped.SegmentRange[1] != 1 {
		t.Errorf("jumped.SegmentRange = %v, want [1 1]", jumped.SegmentRange)
	}
}

func TestMCP_GetSessionsBatchAndBudget(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, nil, nil)
	seedTestMCPSessions(t, store)

	// Add bulky segments to Bob's session so we can exercise batch char budgeting.
	ctx := t.Context()
	bigSegs := make([]Segment, 8)
	for i := range bigSegs {
		bigSegs[i] = Segment{
			Speaker:   "Speaker 1",
			SpeakerID: 0,
			Text:      strings.Repeat("alpha beta gamma ", 30),
			Start:     float64(i * 10),
			End:       float64(i*10 + 9),
		}
	}
	_ = store.SaveSegments(ctx, "sess_bob_own", bigSegs)

	bob := connectMCPClient(t, ts.URL, "tok-bob")

	// 1. Mixed batch preserves order, deduplicates IDs, and isolates private/missing IDs.
	batchRes, err := bob.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_sessions",
		Arguments: map[string]any{
			"session_ids": []string{
				"sess_alice_shared",
				"sess_alice_private",
				"sess_bob_own",
				"sess_alice_shared", // duplicate
				"sess_does_not_exist",
			},
			"max_total_chars": 2000,
		},
	})
	if err != nil {
		t.Fatalf("get_sessions: %v", err)
	}
	if batchRes.IsError {
		t.Fatalf("get_sessions returned error: %+v", batchRes.Content)
	}
	var batch mcpGetSessionsOutput
	decodeMCPToolText(t, batchRes, &batch)

	if batch.Count != 4 || len(batch.Items) != 4 {
		t.Fatalf("batch count = %d, want 4 deduplicated items", batch.Count)
	}
	if batch.Items[0].SessionID != "sess_alice_shared" || batch.Items[0].Result == nil || batch.Items[0].Error != "" {
		t.Errorf("item[0] = %+v, want sess_alice_shared result", batch.Items[0])
	}
	if batch.Items[1].SessionID != "sess_alice_private" || batch.Items[1].Error != "session not found" || batch.Items[1].Result != nil {
		t.Errorf("ACL violation or bad error for private session: %+v", batch.Items[1])
	}
	if batch.Items[2].SessionID != "sess_bob_own" || batch.Items[2].Result == nil {
		t.Errorf("item[2] = %+v, want sess_bob_own result", batch.Items[2])
	}
	if batch.Items[3].SessionID != "sess_does_not_exist" || batch.Items[3].Error != "session not found" {
		t.Errorf("item[3] = %+v, want indistinguishable session not found", batch.Items[3])
	}
	if !batch.BudgetTruncated {
		t.Errorf("expected budget_truncated=true under tight 2000-char cap")
	}

	// 2. Empty or >10 IDs rejected cleanly.
	tooMany := make([]string, maxMCPBatchSessionIDs+1)
	for i := range tooMany {
		tooMany[i] = "sess_alice_shared"
	}
	for _, ids := range [][]string{{}, tooMany} {
		errRes, err := bob.CallTool(ctx, &mcp.CallToolParams{
			Name:      "get_sessions",
			Arguments: map[string]any{"session_ids": ids},
		})
		if err != nil {
			t.Fatalf("get_sessions invalid ids: %v", err)
		}
		if !errRes.IsError {
			t.Errorf("expected IsError=true for %d session_ids", len(ids))
		}
	}
}

func TestMCP_ListSessionsKeysetCursorPagination(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, nil, nil)
	ctx := t.Context()
	base := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	// Seed 5 sessions for Alice, including two sharing an identical CreatedAt timestamp
	// to verify deterministic (created_at DESC, id DESC) cursor tie-breaking.
	seeded := []struct {
		id string
		at time.Time
	}{
		{"sess_p5", base.Add(3 * time.Hour)},
		{"sess_p4_b", base.Add(2 * time.Hour)},
		{"sess_p4_a", base.Add(2 * time.Hour)}, // same timestamp as sess_p4_b
		{"sess_p2", base.Add(1 * time.Hour)},
		{"sess_p1", base},
	}
	for _, s := range seeded {
		if err := store.SaveSession(ctx, &Session{
			ID:         s.id,
			OwnerUID:   "uid-alice",
			OwnerEmail: "alice@example.com",
			Title:      "Title " + s.id,
			Status:     StatusCompleted,
			StartedAt:  s.at,
			CreatedAt:  s.at,
		}); err != nil {
			t.Fatalf("SaveSession %s: %v", s.id, err)
		}
	}

	alice := connectMCPClient(t, ts.URL, "tok-alice")
	var gotIDs []string
	cursor := ""
	pages := 0
	for {
		args := map[string]any{"limit": 2}
		if cursor != "" {
			args["cursor"] = cursor
		}
		res, err := alice.CallTool(ctx, &mcp.CallToolParams{Name: "list_sessions", Arguments: args})
		if err != nil {
			t.Fatalf("list_sessions page %d: %v", pages, err)
		}
		if res.IsError {
			t.Fatalf("list_sessions page %d error: %+v", pages, res.Content)
		}
		var page mcpListSessionsOutput
		decodeMCPToolText(t, res, &page)
		for _, s := range page.Sessions {
			gotIDs = append(gotIDs, s.ID)
		}
		pages++
		if !page.HasMore {
			if page.NextCursor != "" {
				t.Errorf("last page should omit next_cursor, got %q", page.NextCursor)
			}
			break
		}
		if page.NextCursor == "" {
			t.Fatalf("page %d has_more=true but empty next_cursor", pages)
		}
		cursor = page.NextCursor
		if pages > 5 {
			t.Fatalf("pagination did not terminate")
		}
	}

	wantOrder := []string{"sess_p5", "sess_p4_b", "sess_p4_a", "sess_p2", "sess_p1"}
	if pages != 3 || len(gotIDs) != len(wantOrder) {
		t.Fatalf("pages=%d got=%v, want 3 pages / %v", pages, gotIDs, wantOrder)
	}
	for i := range wantOrder {
		if gotIDs[i] != wantOrder[i] {
			t.Errorf("gotIDs[%d] = %q, want %q (all=%v)", i, gotIDs[i], wantOrder[i], gotIDs)
		}
	}

	// Malformed cursor returns tool error.
	badCurRes, err := alice.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_sessions",
		Arguments: map[string]any{"cursor": "!!!not-base64!!!"},
	})
	if err != nil {
		t.Fatalf("bad cursor call: %v", err)
	}
	if !badCurRes.IsError {
		t.Fatalf("expected IsError=true for malformed cursor")
	}
}

type failingAuthStore struct {
	*allowlistStore
	failTokenLookup bool
	failAllowlist   bool
}

func (f *failingAuthStore) GetMCPTokenByHash(ctx context.Context, tokenHash string) (*MCPToken, error) {
	if f.failTokenLookup {
		return nil, errors.New("firestore unavailable: deadline exceeded")
	}
	return f.allowlistStore.GetMCPTokenByHash(ctx, tokenHash)
}

func (f *failingAuthStore) GetAuthorizedUserRole(ctx context.Context, email string) (string, bool, error) {
	if f.failAllowlist {
		return "", false, errors.New("firestore unavailable: deadline exceeded")
	}
	return f.allowlistStore.GetAuthorizedUserRole(ctx, email)
}

func TestMCP_AuthStoreOutageReturns503Not401(t *testing.T) {
	base := newAllowlistStore("alice@example.com")
	store := &failingAuthStore{allowlistStore: base}

	verifier := &mockTokenVerifier{
		fn: func(_ context.Context, idToken string) (*auth.Token, error) {
			if idToken == "tok-alice" {
				return &auth.Token{
					UID:    "uid-alice",
					Claims: map[string]any{"email": "alice@example.com", "email_verified": true},
				}, nil
			}
			return nil, errors.New("invalid token")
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
	srv.SetMCPEnabled(true)
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	// 1. Transient Firestore outage on PAT lookup must return 503 + Retry-After (never 401).
	store.failTokenLookup = true
	req1, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	req1.Header.Set("Authorization", "Bearer "+mcpPATPrefix+"valid-looking-token-during-outage")
	req1.Header.Set("Content-Type", "application/json")
	resp1, err := http.DefaultClient.Do(req1)
	if err != nil {
		t.Fatalf("PAT outage request: %v", err)
	}
	resp1.Body.Close()
	if resp1.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("PAT store outage status = %d, want 503", resp1.StatusCode)
	}
	if resp1.Header.Get("Retry-After") == "" {
		t.Errorf("PAT store outage missing Retry-After header")
	}
	if resp1.Header.Get("WWW-Authenticate") != "" {
		t.Errorf("PAT store outage must not emit WWW-Authenticate, got %q", resp1.Header.Get("WWW-Authenticate"))
	}

	// 2. Transient Firestore outage on allowlist check must also return 503 + Retry-After.
	store.failTokenLookup = false
	store.failAllowlist = true
	req2, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	req2.Header.Set("Authorization", "Bearer tok-alice")
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatalf("allowlist outage request: %v", err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("allowlist store outage status = %d, want 503", resp2.StatusCode)
	}
	if resp2.Header.Get("Retry-After") == "" {
		t.Errorf("allowlist store outage missing Retry-After header")
	}
}

func TestMCP_NoDualEmitAndBoundedDefaultBatchWireSize(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, nil, nil)
	ctx := t.Context()
	now := time.Now().UTC()

	// Seed 10 large sessions (each ~10 KB of transcript + ~6 KB smart transcript)
	// and verify default get_sessions stays well under 32 KiB with zero dual-emit bloat.
	ids := make([]string, 0, maxMCPBatchSessionIDs)
	bigText := strings.Repeat("discussion about latency and budgets ", 20)
	for i := range maxMCPBatchSessionIDs {
		id := "sess_big_" + string(rune('a'+i))
		ids = append(ids, id)
		_ = store.SaveSession(ctx, &Session{
			ID:              id,
			OwnerUID:        "uid-alice",
			OwnerEmail:      "alice@example.com",
			Title:           "Big Meeting " + string(rune('A'+i)),
			Summary:         strings.Repeat("Summary sentence. ", 40),
			Status:          StatusCompleted,
			SmartTranscript: strings.Repeat("Smart prose sentence. ", 250),
			StartedAt:       now.Add(-time.Duration(i) * time.Minute),
			CreatedAt:       now.Add(-time.Duration(i) * time.Minute),
		})
		segs := make([]Segment, 12)
		for j := range segs {
			segs[j] = Segment{
				Speaker:   "Speaker 1",
				SpeakerID: j % 2,
				Text:      bigText,
				Start:     float64(j * 5),
				End:       float64(j*5 + 4),
			}
		}
		_ = store.SaveSegments(ctx, id, segs)
	}

	alice := connectMCPClient(t, ts.URL, "tok-alice")
	res, err := alice.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_sessions",
		Arguments: map[string]any{
			"session_ids":              ids,
			"include_smart_transcript": true,
		},
	})
	if err != nil {
		t.Fatalf("get_sessions default batch: %v", err)
	}
	if res.IsError {
		t.Fatalf("get_sessions default batch error: %+v", res.Content)
	}

	var out mcpGetSessionsOutput
	decodeMCPToolText(t, res, &out) // asserts Content[0].Text <= 512 bytes

	textBytes := len(res.Content[0].(*mcp.TextContent).Text)
	structuredBytes, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structuredContent: %v", err)
	}
	totalRawBytes := textBytes + len(structuredBytes)
	if totalRawBytes > 30*1024 {
		t.Errorf("default get_sessions total raw bytes = %d (text=%d, structured=%d), want <= 30 KiB to prevent client truncation",
			totalRawBytes, textBytes, len(structuredBytes))
	}
	if !out.BudgetTruncated {
		t.Errorf("expected budget_truncated=true for 10 large sessions under default 24 KB budget")
	}
}
