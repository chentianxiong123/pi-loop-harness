// Package web serves the compiled React application embedded in the Go binary.
package web

import (
	"bytes"
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

// public contains the build output created by `make frontend-build`.
// The README file keeps the embed target valid before the first frontend build.
//
//go:embed public
var files embed.FS

// Handler serves static assets and falls back to index.html for client-side routes.
func Handler() http.Handler {
	public, err := fs.Sub(files, "public")
	if err != nil {
		panic(err)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		assetName := path.Join("build", name)
		content, err := fs.ReadFile(public, assetName)
		if err != nil {
			if strings.HasPrefix(name, "api/") || strings.HasPrefix(name, "assets/") || name == "favicon.ico" {
				http.NotFound(w, r)
				return
			}
			name = "index.html"
			assetName = path.Join("build", name)
			content, err = fs.ReadFile(public, assetName)
			if err != nil {
				http.Error(w, "frontend assets are not built; run make frontend-build", http.StatusServiceUnavailable)
				return
			}
		}

		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		if contentType := mime.TypeByExtension(path.Ext(assetName)); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		http.ServeContent(w, r, assetName, time.Time{}, bytes.NewReader(content))
	})
}
