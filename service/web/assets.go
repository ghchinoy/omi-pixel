package web

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
)

//go:embed static/*
var staticFS embed.FS

var (
	embeddedAssetETagsOnce sync.Once
	embeddedAssetETags     map[string]string
)

func getEmbeddedAssetETags() map[string]string {
	embeddedAssetETagsOnce.Do(func() {
		etags := make(map[string]string)
		assetsFS := AssetsFS("")
		err := fs.WalkDir(assetsFS, ".", func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || strings.HasSuffix(strings.ToLower(p), ".html") {
				return nil
			}
			data, err := fs.ReadFile(assetsFS, p)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			etags[p] = fmt.Sprintf(`"%x"`, sum)
			return nil
		})
		if err != nil {
			panic(err)
		}
		embeddedAssetETags = etags
	})
	return embeddedAssetETags
}

// ifNoneMatchMatches evaluates RFC 9110 weak comparison for an If-None-Match header
// against a strong quoted ETag (e.g. `"abc123"`). It handles wildcard `*`, weak
// prefixes (`W/"..."`), and comma-separated ETag lists.
func ifNoneMatchMatches(headerVal, etag string) bool {
	if headerVal == "" || etag == "" {
		return false
	}
	wantTag := strings.TrimPrefix(etag, "W/")
	for part := range strings.SplitSeq(headerVal, ",") {
		candidate := strings.TrimSpace(part)
		if candidate == "" {
			continue
		}
		if candidate == "*" {
			return true
		}
		if strings.TrimPrefix(candidate, "W/") == wantTag {
			return true
		}
	}
	return false
}

// StaticHandler returns an http.Handler serving embedded static assets
// (expected to be mounted under /static/ via http.StripPrefix).
func StaticHandler() http.Handler {
	return StaticHandlerWithDevDir("")
}

// StaticHandlerWithDevDir returns an http.Handler serving both vendored versioned bundles
// (service/web/static/*) and SPA assets (service/web/assets/*, or devDir when non-empty).
// Vendored bundles are served with immutable caching; SPA assets use no-store in dev mode
// and no-cache with strong SHA-256 ETags (304 Not Modified on If-None-Match) in embedded mode.
// Missing assets and directories return 404 without Cache-Control.
func StaticHandlerWithDevDir(devDir string) http.Handler {
	vendoredSub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	vendoredServer := http.FileServer(http.FS(vendoredSub))

	trimmedDevDir := strings.TrimSpace(devDir)
	assetsFS := AssetsFS(trimmedDevDir)
	assetsServer := http.FileServer(http.FS(assetsFS))
	var etags map[string]string
	if trimmedDevDir == "" {
		etags = getEmbeddedAssetETags()
	}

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

		// 1. Check vendored versioned bundles first (e.g. lustrous-lit-0.8.0.bundle.js).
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
				// Strip conditional cache validators so http.FileServer never returns 304 in dev mode.
				devReq := r.Clone(r.Context())
				devReq.Header.Del("If-None-Match")
				devReq.Header.Del("If-Modified-Since")
				assetsServer.ServeHTTP(w, devReq)
				return
			}
			w.Header().Set("Cache-Control", "no-cache")
			if etag, ok := etags[cleanPath]; ok {
				w.Header().Set("ETag", etag)
				if (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
					ifNoneMatchMatches(r.Header.Get("If-None-Match"), etag) {
					w.WriteHeader(http.StatusNotModified)
					return
				}
			}
			assetsServer.ServeHTTP(w, r)
			return
		}

		http.NotFound(w, r)
	})
}
