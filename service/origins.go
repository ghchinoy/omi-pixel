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

// requestScheme derives the effective request scheme, accounting for TLS termination
// proxies such as Cloud Run (X-Forwarded-Proto).
func requestScheme(r *http.Request) string {
	if r == nil {
		return "http"
	}
	if r.TLS != nil {
		return "https"
	}
	if xfp := r.Header.Get("X-Forwarded-Proto"); xfp != "" {
		first, _, _ := strings.Cut(xfp, ",")
		switch strings.ToLower(strings.TrimSpace(first)) {
		case "https":
			return "https"
		case "http":
			return "http"
		}
	}
	return "http"
}

// parseHostWithDefaultPort parses a host[:port] value for the given http/https scheme
// and returns the lowercased hostname and effective port (defaulting to 443/80).
func parseHostWithDefaultPort(rawHost, scheme string) (hostname, port string, ok bool) {
	trimmed := strings.TrimSpace(rawHost)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n") {
		return "", "", false
	}
	u, err := url.Parse(scheme + "://" + trimmed)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", "", false
	}
	hostname = strings.ToLower(u.Hostname())
	port = u.Port()
	if port == "" {
		switch scheme {
		case "https":
			port = "443"
		case "http":
			port = "80"
		default:
			return "", "", false
		}
	}
	return hostname, port, true
}

// isSameOriginRequest reports whether rawOrigin matches both the effective request scheme
// (derived from r.TLS or the first token of X-Forwarded-Proto) and the request host
// (case-insensitive, normalizing default :443/:80 ports).
func isSameOriginRequest(r *http.Request, rawOrigin string) bool {
	canonical, ok := normalizeOrigin(rawOrigin)
	if !ok || r == nil || r.Host == "" {
		return false
	}
	originURL, err := url.Parse(canonical)
	if err != nil {
		return false
	}
	expectedScheme := requestScheme(r)
	if originURL.Scheme != expectedScheme {
		return false
	}
	originHost, originPort, ok := parseHostWithDefaultPort(originURL.Host, originURL.Scheme)
	if !ok {
		return false
	}
	reqHost, reqPort, ok := parseHostWithDefaultPort(r.Host, expectedScheme)
	if !ok {
		return false
	}
	return originHost == reqHost && originPort == reqPort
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
