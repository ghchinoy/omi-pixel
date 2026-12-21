package main

import (
	"log"
	"net/http"
	"net/url"
	"strings"
)

// parseAllowedOrigins parses a comma-separated list of allowed HTTP/WebSocket origins
// (e.g. "https://app.example.com, http://localhost:3000") into canonical "scheme://host"
// entries. Empty entries, wildcards ("*"), glob patterns, and malformed origins are ignored.
func parseAllowedOrigins(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return sanitizeAllowedOrigins(strings.Split(raw, ","))
}

// sanitizeAllowedOrigins validates, normalizes, and deduplicates a slice of origin strings.
// Wildcard or malformed entries are rejected and logged.
func sanitizeAllowedOrigins(entries []string) []string {
	if len(entries) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(entries))
	allowed := make([]string, 0, len(entries))
	for _, raw := range entries {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		canonical, ok := normalizeOrigin(trimmed)
		if !ok {
			log.Printf("Warning: Ignoring invalid or wildcard ALLOWED_ORIGINS entry %q", trimmed)
			continue
		}
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		allowed = append(allowed, canonical)
	}
	if len(allowed) == 0 {
		return nil
	}
	return allowed
}

// normalizeOrigin validates an origin string and returns its canonical "scheme://host" form.
// Only concrete http/https origins without wildcards, userinfo, paths, queries, or fragments
// are accepted. A single trailing slash is tolerated and stripped.
func normalizeOrigin(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, "*?\\ \t\r\n") {
		return "", false
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", false
	}
	if u.Host == "" || u.Hostname() == "" || u.User != nil {
		return "", false
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	if u.Path != "" && u.Path != "/" {
		return "", false
	}
	return scheme + "://" + strings.ToLower(u.Host), true
}

// isAllowedOrigin checks whether rawOrigin matches an explicit entry in allowedOrigins.
// It returns the canonical origin string when matched.
func isAllowedOrigin(rawOrigin string, allowedOrigins []string) (string, bool) {
	if len(allowedOrigins) == 0 {
		return "", false
	}
	canonical, ok := normalizeOrigin(rawOrigin)
	if !ok {
		return "", false
	}
	for _, allowed := range allowedOrigins {
		if canonical == allowed {
			return canonical, true
		}
	}
	return "", false
}

// isSameOriginRequest reports whether rawOrigin shares the request host (case-insensitive).
func isSameOriginRequest(r *http.Request, rawOrigin string) bool {
	canonical, ok := normalizeOrigin(rawOrigin)
	if !ok || r == nil || r.Host == "" {
		return false
	}
	u, err := url.Parse(canonical)
	if err != nil {
		return false
	}
	return strings.EqualFold(r.Host, u.Host)
}

// websocketOriginPatterns converts canonical allowed origins into github.com/coder/websocket
// AcceptOptions.OriginPatterns values. When empty, nil is returned so websocket.Accept
// enforces default same-origin verification while still permitting requests without Origin.
func websocketOriginPatterns(allowedOrigins []string) []string {
	if len(allowedOrigins) == 0 {
		return nil
	}
	patterns := make([]string, 0, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		// Escape '[' for IPv6 literal hosts (e.g. http://[::1]:3000) because
		// coder/websocket matches OriginPatterns using path.Match.
		escaped := strings.ReplaceAll(origin, "[", `\[`)
		patterns = append(patterns, escaped)
	}
	return patterns
}
