package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func decodeMCPToolText(t *testing.T, res *mcp.CallToolResult, dst any) {
	t.Helper()
	if res == nil || len(res.Content) == 0 {
		t.Fatalf("empty MCP tool result")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected *mcp.TextContent, got %T", res.Content[0])
	}
	// Verify concise 1-line Content summary (prevents MCP 2026-07-28 DUAL_EMIT_OVERHEAD).
	if strings.TrimSpace(tc.Text) == "" {
		t.Fatalf("empty Content[0].Text summary")
	}
	if len(tc.Text) > 512 {
		t.Errorf("Content[0].Text length = %d (> 512 bytes); expected concise 1-line summary to avoid dual-emit bloat: %q", len(tc.Text), tc.Text)
	}
	if res.StructuredContent == nil {
		t.Fatalf("missing StructuredContent on MCP tool result (text=%q)", tc.Text)
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal StructuredContent: %v", err)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("unmarshal StructuredContent %q: %v", string(raw), err)
	}
}

func createPATViaREST(t *testing.T, baseURL, firebaseToken, name string, ttlDays int) (string, MCPToken) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"name":            name,
		"expires_in_days": ttlDays,
		"scopes":          []string{mcpScopeRead},
	})
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, baseURL+"/api/mcp/tokens", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+firebaseToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/mcp/tokens: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/mcp/tokens status = %d, want 201", resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}

	var parsed struct {
		Token  string   `json:"token"`
		Record MCPToken `json:"record"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		t.Fatalf("decode token response: %v", err)
	}
	if !strings.HasPrefix(parsed.Token, mcpPATPrefix) {
		t.Fatalf("plaintext token %q missing prefix %q", parsed.Token, mcpPATPrefix)
	}
	if parsed.Record.TokenHash != "" {
		t.Fatalf("TokenHash must never be serialized in JSON response")
	}
	return parsed.Token, parsed.Record
}

func TestMCPPersonalAccessTokenLifecycleAndAuth(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, nil, nil)
	seedTestMCPSessions(t, store)

	// 1. /api/me advertises mcp_enabled=true when MCP is active.
	meReq, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL+"/api/me", nil)
	meReq.Header.Set("Authorization", "Bearer tok-alice")
	meResp, err := http.DefaultClient.Do(meReq)
	if err != nil {
		t.Fatalf("GET /api/me: %v", err)
	}
	defer meResp.Body.Close()
	var meBody map[string]any
	if err := json.NewDecoder(meResp.Body).Decode(&meBody); err != nil {
		t.Fatalf("decode /api/me: %v", err)
	}
	if enabled, ok := meBody["mcp_enabled"].(bool); !ok || !enabled {
		t.Fatalf("/api/me mcp_enabled = %v, want true", meBody["mcp_enabled"])
	}

	// 2. Mint PAT as Alice via Firebase-authenticated REST endpoint.
	patSecret, patRecord := createPATViaREST(t, ts.URL, "tok-alice", "Agent Workbench", 30)
	if patRecord.OwnerUID != "uid-alice" || patRecord.Name != "Agent Workbench" {
		t.Fatalf("unexpected PAT record: %+v", patRecord)
	}

	// Verify only SHA-256 hash is stored (not plaintext).
	stored, err := store.GetMCPTokenByHash(t.Context(), hashMCPToken(patSecret))
	if err != nil {
		t.Fatalf("GetMCPTokenByHash: %v", err)
	}
	if stored.ID != patRecord.ID || stored.TokenHash == patSecret {
		t.Fatalf("unexpected stored PAT hash/id: %+v", stored)
	}

	// 3. PAT must NEVER authenticate standard REST API endpoints (strict surface separation).
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/sessions"},
		{http.MethodGet, "/api/mcp/tokens"},
		{http.MethodDelete, "/api/sessions/sess_alice_private"},
	} {
		req, _ := http.NewRequestWithContext(t.Context(), tc.method, ts.URL+tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+patSecret)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("PAT on REST %s %s: status = %d, want 401", tc.method, tc.path, resp.StatusCode)
		}
	}

	// 4. PAT works seamlessly on /mcp and reports auth_method="pat" + token_id.
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	alicePATSession := connectMCPClient(t, ts.URL, patSecret)

	whoRes, err := alicePATSession.CallTool(ctx, &mcp.CallToolParams{Name: "get_whoami"})
	if err != nil {
		t.Fatalf("get_whoami via PAT: %v", err)
	}
	if whoRes.IsError {
		t.Fatalf("get_whoami via PAT returned error: %+v", whoRes.Content)
	}
	var who mcpWhoAmIOutput
	decodeMCPToolText(t, whoRes, &who)
	if who.UID != "uid-alice" || who.Email != "alice@example.com" || who.AuthMethod != "pat" || who.TokenID != patRecord.ID {
		t.Fatalf("unexpected PAT whoami: %+v", who)
	}

	// 5. Bob cannot list or revoke Alice's PAT.
	listBobReq, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL+"/api/mcp/tokens", nil)
	listBobReq.Header.Set("Authorization", "Bearer tok-bob")
	listBobResp, err := http.DefaultClient.Do(listBobReq)
	if err != nil {
		t.Fatalf("GET /api/mcp/tokens as Bob: %v", err)
	}
	defer listBobResp.Body.Close()
	var bobList struct {
		Tokens []MCPToken `json:"tokens"`
	}
	if err := json.NewDecoder(listBobResp.Body).Decode(&bobList); err != nil {
		t.Fatalf("decode Bob token list: %v", err)
	}
	if len(bobList.Tokens) != 0 {
		t.Fatalf("Bob saw %d tokens, want 0", len(bobList.Tokens))
	}

	revokeBobReq, _ := http.NewRequestWithContext(t.Context(), http.MethodDelete, ts.URL+"/api/mcp/tokens/"+patRecord.ID, nil)
	revokeBobReq.Header.Set("Authorization", "Bearer tok-bob")
	revokeBobResp, err := http.DefaultClient.Do(revokeBobReq)
	if err != nil {
		t.Fatalf("DELETE Alice PAT as Bob: %v", err)
	}
	revokeBobResp.Body.Close()
	if revokeBobResp.StatusCode != http.StatusNotFound {
		t.Fatalf("Bob revoking Alice's PAT status = %d, want 404", revokeBobResp.StatusCode)
	}

	// 6. Revoking Alice's PAT immediately invalidates it on /mcp.
	revokeAliceReq, _ := http.NewRequestWithContext(t.Context(), http.MethodDelete, ts.URL+"/api/mcp/tokens/"+patRecord.ID, nil)
	revokeAliceReq.Header.Set("Authorization", "Bearer tok-alice")
	revokeAliceResp, err := http.DefaultClient.Do(revokeAliceReq)
	if err != nil {
		t.Fatalf("DELETE Alice PAT: %v", err)
	}
	revokeAliceResp.Body.Close()
	if revokeAliceResp.StatusCode != http.StatusOK {
		t.Fatalf("Alice revoking own PAT status = %d, want 200", revokeAliceResp.StatusCode)
	}

	// Subsequent /mcp call with revoked PAT must fail with 401.
	revokedReq, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	revokedReq.Header.Set("Authorization", "Bearer "+patSecret)
	revokedReq.Header.Set("Content-Type", "application/json")
	revokedResp, err := http.DefaultClient.Do(revokedReq)
	if err != nil {
		t.Fatalf("revoked PAT request: %v", err)
	}
	revokedResp.Body.Close()
	if revokedResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("revoked PAT status = %d, want 401", revokedResp.StatusCode)
	}
}

func TestMCPPATExpiredDeauthorizedAndValidation(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, nil, nil)

	// 1. Validation rejections on POST /api/mcp/tokens.
	for _, tc := range []struct {
		desc    string
		payload map[string]any
	}{
		{"empty name", map[string]any{"name": "   ", "expires_in_days": 30}},
		{"name too long", map[string]any{"name": strings.Repeat("a", 81), "expires_in_days": 30}},
		{"ttl too low", map[string]any{"name": "bad-ttl", "expires_in_days": 0}},
		{"ttl too high", map[string]any{"name": "bad-ttl", "expires_in_days": 366}},
		{"unsupported write scope", map[string]any{"name": "elevated", "expires_in_days": 30, "scopes": []string{"omi:write"}}},
		{"wildcard scope rejected", map[string]any{"name": "wildcard", "expires_in_days": 30, "scopes": []string{"*"}}},
	} {
		body, _ := json.Marshal(tc.payload)
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/api/mcp/tokens", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer tok-alice")
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", tc.desc, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", tc.desc, resp.StatusCode)
		}
	}

	// 2. Expired PAT is rejected with 401.
	expiredSecret := mcpPATPrefix + "expired-secret-for-test-only"
	past := time.Now().UTC().Add(-1 * time.Minute)
	if err := store.SaveMCPToken(t.Context(), &MCPToken{
		ID:         "pat_0000000000000001",
		TokenHash:  hashMCPToken(expiredSecret),
		Prefix:     expiredSecret[:16],
		Name:       "Expired",
		OwnerUID:   "uid-alice",
		OwnerEmail: "alice@example.com",
		Scopes:     []string{mcpScopeRead},
		CreatedAt:  past.Add(-24 * time.Hour),
		ExpiresAt:  &past,
	}); err != nil {
		t.Fatalf("SaveMCPToken expired: %v", err)
	}
	expReq, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	expReq.Header.Set("Authorization", "Bearer "+expiredSecret)
	expReq.Header.Set("Content-Type", "application/json")
	expResp, err := http.DefaultClient.Do(expReq)
	if err != nil {
		t.Fatalf("expired PAT request: %v", err)
	}
	expResp.Body.Close()
	if expResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expired PAT status = %d, want 401", expResp.StatusCode)
	}

	// 3. PAT belonging to a user not on authorized_users is blocked with 403 Forbidden.
	deauthSecret := mcpPATPrefix + "deauthorized-user-secret-for-test"
	future := time.Now().UTC().Add(24 * time.Hour)
	if err := store.SaveMCPToken(t.Context(), &MCPToken{
		ID:         "pat_0000000000000002",
		TokenHash:  hashMCPToken(deauthSecret),
		Prefix:     deauthSecret[:16],
		Name:       "Deauthorized User CLI",
		OwnerUID:   "uid-outsider",
		OwnerEmail: "outsider@example.com",
		Scopes:     []string{mcpScopeRead},
		CreatedAt:  time.Now().UTC(),
		ExpiresAt:  &future,
	}); err != nil {
		t.Fatalf("SaveMCPToken deauth: %v", err)
	}
	deauthReq, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	deauthReq.Header.Set("Authorization", "Bearer "+deauthSecret)
	deauthReq.Header.Set("Content-Type", "application/json")
	deauthResp, err := http.DefaultClient.Do(deauthReq)
	if err != nil {
		t.Fatalf("deauthorized PAT request: %v", err)
	}
	deauthResp.Body.Close()
	if deauthResp.StatusCode != http.StatusForbidden {
		t.Fatalf("deauthorized user's PAT status = %d, want 403", deauthResp.StatusCode)
	}

	// 4. Max active tokens cap (20 per user) returns 409 Conflict on 21st token.
	for i := range maxMCPTokensPerUser {
		createPATViaREST(t, ts.URL, "tok-bob", "Token "+string(rune('A'+i)), 7)
	}
	overBody, _ := json.Marshal(map[string]any{"name": "Too Many", "expires_in_days": 7})
	overReq, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/api/mcp/tokens", bytes.NewReader(overBody))
	overReq.Header.Set("Authorization", "Bearer tok-bob")
	overReq.Header.Set("Content-Type", "application/json")
	overResp, err := http.DefaultClient.Do(overReq)
	if err != nil {
		t.Fatalf("over-cap PAT request: %v", err)
	}
	overResp.Body.Close()
	if overResp.StatusCode != http.StatusConflict {
		t.Fatalf("over-cap PAT status = %d, want 409", overResp.StatusCode)
	}
}

func TestMCPSearchSessionsDateFiltersAndMarkdownResource(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, nil, nil)
	seedTestMCPSessions(t, store)

	// Add an older session with a distinctive Smart transcript for date & search testing.
	oldTime := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	if err := store.SaveSession(t.Context(), &Session{
		ID:                "sess_alice_old_smart",
		OwnerUID:          "uid-alice",
		OwnerEmail:        "alice@example.com",
		Title:             "Quarterly Roadmap",
		Summary:           "Budget planning for wearable audio",
		Status:            StatusCompleted,
		Language:          "en",
		TranscriptionMode: "smart",
		SmartTranscript:   "We decided to benchmark Zephyr Bluetooth throughput before shipping v0.7.",
		DurationSeconds:   95,
		StartedAt:         oldTime,
		CreatedAt:         oldTime,
	}); err != nil {
		t.Fatalf("SaveSession old smart: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	aliceSession := connectMCPClient(t, ts.URL, "tok-alice")
	bobSession := connectMCPClient(t, ts.URL, "tok-bob")

	// 1. list_sessions with after/before date filters.
	dateRes, err := aliceSession.CallTool(ctx, &mcp.CallToolParams{
		Name: "list_sessions",
		Arguments: map[string]any{
			"after":  "2026-11-01",
			"before": "2026-11-30",
		},
	})
	if err != nil {
		t.Fatalf("list_sessions with dates: %v", err)
	}
	var dateList mcpListSessionsOutput
	decodeMCPToolText(t, dateRes, &dateList)
	if dateList.Count != 1 || dateList.Sessions[0].ID != "sess_alice_old_smart" {
		t.Fatalf("date-filtered list_sessions = %+v, want only sess_alice_old_smart", dateList)
	}

	// Invalid date range returns tool error.
	badDateRes, err := aliceSession.CallTool(ctx, &mcp.CallToolParams{
		Name: "list_sessions",
		Arguments: map[string]any{
			"after":  "2026-12-30",
			"before": "2026-11-01",
		},
	})
	if err != nil {
		t.Fatalf("list_sessions bad dates RPC: %v", err)
	}
	if !badDateRes.IsError {
		t.Fatalf("expected IsError for inverted date range")
	}

	// 2. search_sessions across Smart transcript (Alice finds it).
	searchSmartRes, err := aliceSession.CallTool(ctx, &mcp.CallToolParams{
		Name: "search_sessions",
		Arguments: map[string]any{
			"query": "Zephyr Bluetooth",
		},
	})
	if err != nil {
		t.Fatalf("search_sessions smart: %v", err)
	}
	var smartMatches mcpSearchSessionsOutput
	decodeMCPToolText(t, searchSmartRes, &smartMatches)
	if smartMatches.Count != 1 || smartMatches.Matches[0].Session.ID != "sess_alice_old_smart" {
		t.Fatalf("expected match on sess_alice_old_smart, got %+v", smartMatches)
	}
	if len(smartMatches.Matches[0].Snippets) == 0 || !strings.Contains(smartMatches.Matches[0].Snippets[0].Text, "Zephyr") {
		t.Fatalf("expected transcript snippet containing Zephyr, got %+v", smartMatches.Matches[0].Snippets)
	}

	// 3. search_sessions ACL isolation: Bob searching for Alice's private keywords gets 0 matches.
	bobPrivateSearch, err := bobSession.CallTool(ctx, &mcp.CallToolParams{
		Name: "search_sessions",
		Arguments: map[string]any{
			"query": "Private",
		},
	})
	if err != nil {
		t.Fatalf("Bob search_sessions private: %v", err)
	}
	var bobPrivMatches mcpSearchSessionsOutput
	decodeMCPToolText(t, bobPrivateSearch, &bobPrivMatches)
	if bobPrivMatches.Count != 0 {
		t.Fatalf("Bob leaked private session in search_sessions: %+v", bobPrivMatches)
	}

	// Bob searching for shared session content succeeds and matches speaker label / transcript.
	bobSharedSearch, err := bobSession.CallTool(ctx, &mcp.CallToolParams{
		Name: "search_sessions",
		Arguments: map[string]any{
			"query": "Phase 1 MCP",
		},
	})
	if err != nil {
		t.Fatalf("Bob search_sessions shared: %v", err)
	}
	var bobSharedMatches mcpSearchSessionsOutput
	decodeMCPToolText(t, bobSharedSearch, &bobSharedMatches)
	if bobSharedMatches.Count != 1 || bobSharedMatches.Matches[0].Session.ID != "sess_alice_shared" {
		t.Fatalf("Bob shared search = %+v, want sess_alice_shared", bobSharedMatches)
	}

	// 4. Resource Template discovery and omi://sessions/{id}/markdown reading.
	templates, err := aliceSession.ListResourceTemplates(ctx, nil)
	if err != nil {
		t.Fatalf("ListResourceTemplates: %v", err)
	}
	foundTemplate := false
	for _, tmpl := range templates.ResourceTemplates {
		if tmpl.URITemplate == "omi://sessions/{id}/markdown" && tmpl.MIMEType == "text/markdown" {
			foundTemplate = true
			break
		}
	}
	if !foundTemplate {
		t.Fatalf("expected resource template omi://sessions/{id}/markdown, got %+v", templates.ResourceTemplates)
	}

	// Alice reads her own session Markdown resource.
	mdRes, err := aliceSession.ReadResource(ctx, &mcp.ReadResourceParams{
		URI: "omi://sessions/sess_alice_shared/markdown",
	})
	if err != nil {
		t.Fatalf("Alice ReadResource shared: %v", err)
	}
	if len(mdRes.Contents) != 1 || mdRes.Contents[0].MIMEType != "text/markdown" {
		t.Fatalf("unexpected ReadResource contents: %+v", mdRes.Contents)
	}
	mdText := mdRes.Contents[0].Text
	for _, want := range []string{"# Design Review", "## Summary", "Agreed on Phase 1 MCP scope", "## Transcript", "**Alice (You)**"} {
		if !strings.Contains(mdText, want) {
			t.Errorf("Markdown resource missing %q:\n%s", want, mdText)
		}
	}

	// Bob reads Alice's shared session Markdown resource (includes Shared by).
	bobMDRes, err := bobSession.ReadResource(ctx, &mcp.ReadResourceParams{
		URI: "omi://sessions/sess_alice_shared/markdown",
	})
	if err != nil {
		t.Fatalf("Bob ReadResource shared: %v", err)
	}
	if !strings.Contains(bobMDRes.Contents[0].Text, "**Shared by:** alice@example.com") {
		t.Errorf("Bob shared Markdown missing Shared by line:\n%s", bobMDRes.Contents[0].Text)
	}

	// Bob reading Alice's private session Markdown resource fails cleanly (ResourceNotFound).
	if _, err := bobSession.ReadResource(ctx, &mcp.ReadResourceParams{
		URI: "omi://sessions/sess_alice_private/markdown",
	}); err == nil {
		t.Fatalf("expected error when Bob reads Alice's private session markdown resource")
	}
}

func TestMCPResourceScopeEnforcement(t *testing.T) {
	ts, store := newTestMCPServerEnv(t, []string{"other:scope"}, nil)
	seedTestMCPSessions(t, store)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	aliceSession := connectMCPClient(t, ts.URL, "tok-alice")
	if _, err := aliceSession.ReadResource(ctx, &mcp.ReadResourceParams{
		URI: "omi://sessions/sess_alice_private/markdown",
	}); err == nil {
		t.Fatalf("expected permission denied error when reading markdown resource without omi:read scope")
	}
}
