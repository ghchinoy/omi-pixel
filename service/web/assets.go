package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed static/*
var staticFS embed.FS

// StaticHandler returns an http.Handler serving embedded static assets
// (expected to be mounted under /static/ via http.StripPrefix).
func StaticHandler() http.Handler {
	return StaticHandlerWithDevDir("")
}

// StaticHandlerWithDevDir returns an http.Handler serving both vendored versioned bundles
// (service/web/static/*) and SPA assets (service/web/assets/*, or devDir when non-empty).
// Vendored bundles are served with immutable caching; SPA assets use no-store in dev mode
// and no-cache in embedded mode. Missing assets and directories return 404 without Cache-Control.
func StaticHandlerWithDevDir(devDir string) http.Handler {
	vendoredSub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	vendoredServer := http.FileServer(http.FS(vendoredSub))

	trimmedDevDir := strings.TrimSpace(devDir)
	assetsFS := AssetsFS(trimmedDevDir)
	assetsServer := http.FileServer(http.FS(assetsFS))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		cleanPath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if cleanPath == "" || !fs.ValidPath(cleanPath) {
			http.NotFound(w, r)
			return
		}

		// 1. Check vendored versioned bundles first (e.g. lustrous-lit-0.3.1.bundle.js).
		if info, err := fs.Stat(vendoredSub, cleanPath); err == nil && !info.IsDir() {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			vendoredServer.ServeHTTP(w, r)
			return
		}

		// 2. Check SPA static assets (app.css, app.js, etc.), never exposing raw Go HTML templates.
		if strings.HasSuffix(strings.ToLower(cleanPath), ".html") {
			http.NotFound(w, r)
			return
		}
		if info, err := fs.Stat(assetsFS, cleanPath); err == nil && !info.IsDir() {
			if trimmedDevDir != "" {
				w.Header().Set("Cache-Control", "no-store")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			assetsServer.ServeHTTP(w, r)
			return
		}

		http.NotFound(w, r)
	})
}
