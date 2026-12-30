package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"strings"
)

// WebConfig holds public client-side Firebase configuration injected via environment variables.
type WebConfig struct {
	APIKey            string
	AppID             string
	MessagingSenderID string
	ProjectID         string
	AuthDomain        string
	StorageBucket     string
	AuthDisabled      bool
	CSPNonce          string
}

var DefaultWebConfig = WebConfig{}

//go:embed assets/*
var embeddedAssets embed.FS

// AssetsFS returns the filesystem containing the Web SPA assets (index.html, app.css, app.js).
// When devDir is non-empty, assets are read directly from disk for live-reload during development.
func AssetsFS(devDir string) fs.FS {
	if trimmed := strings.TrimSpace(devDir); trimmed != "" {
		return os.DirFS(trimmed)
	}
	sub, err := fs.Sub(embeddedAssets, "assets")
	if err != nil {
		panic(err)
	}
	return sub
}

// ParseTemplatesFromFS parses the SPA HTML shell template (index.html) from fsys.
func ParseTemplatesFromFS(fsys fs.FS) (*template.Template, error) {
	data, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		return nil, fmt.Errorf("read index.html: %w", err)
	}
	return template.New("spa").Parse(string(data))
}

// ParseTemplates returns the parsed embedded SPA HTML template.
func ParseTemplates() (*template.Template, error) {
	return ParseTemplatesFromFS(AssetsFS(""))
}

// ParseConsentTemplateFromFS parses the OAuth 2.1 consent HTML template (oauth-consent.html) from fsys.
func ParseConsentTemplateFromFS(fsys fs.FS) (*template.Template, error) {
	data, err := fs.ReadFile(fsys, "oauth-consent.html")
	if err != nil {
		return nil, fmt.Errorf("read oauth-consent.html: %w", err)
	}
	return template.New("oauth-consent").Parse(string(data))
}

// ParseConsentTemplate returns the parsed embedded OAuth 2.1 consent template.
func ParseConsentTemplate() (*template.Template, error) {
	return ParseConsentTemplateFromFS(AssetsFS(""))
}
