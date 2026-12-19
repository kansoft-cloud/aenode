package http

import (
	"bytes"
	"compress/gzip"
	"html"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

func newSPAHandler(distFS fs.FS) http.HandlerFunc {
	if distFS == nil {
		return func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		}
	}

	fileServer := http.FileServer(http.FS(distFS))

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}

		reqPath := r.URL.Path
		if reqPath == "/api" || strings.HasPrefix(reqPath, "/api/") || reqPath == "/health" {
			http.NotFound(w, r)
			return
		}

		cleanPath := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
		if cleanPath != "" && cleanPath != "index.html" {
			if info, err := fs.Stat(distFS, cleanPath); err == nil && !info.IsDir() {
				if strings.HasPrefix(cleanPath, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				if isCompressibleAsset(cleanPath) {
					w.Header().Add("Vary", "Accept-Encoding")
					if acceptsGzip(r) {
						f, err := distFS.Open(cleanPath)
						if err == nil {
							defer f.Close()
							contentType := mime.TypeByExtension(path.Ext(cleanPath))
							if contentType == "" {
								contentType = "application/octet-stream"
							}
							w.Header().Set("Content-Type", contentType)
							w.Header().Set("Content-Encoding", "gzip")
							w.WriteHeader(http.StatusOK)
							gz := gzip.NewWriter(w)
							_, _ = io.Copy(gz, f)
							_ = gz.Close()
							return
						}
					}
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		indexHTML, err := fs.ReadFile(distFS, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}

		// Inject <base href="..."> so relative ./assets/... resolve under /t/<id>/ tunnels and root /
		baseHref := "/"
		if tunnelID := sanitizeTunnelID(r.Header.Get("X-Tunnel-ID")); tunnelID != "" {
			baseHref = "/t/" + tunnelID + "/"
		}
		rendered := bytes.Replace(
			indexHTML,
			[]byte("<head>"),
			[]byte(`<head><base href="`+html.EscapeString(baseHref)+`" />`),
			1,
		)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Add("Vary", "Accept-Encoding")
		if acceptsGzip(r) {
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(http.StatusOK)
			if r.Method != http.MethodHead {
				gz := gzip.NewWriter(w)
				_, _ = gz.Write(rendered)
				_ = gz.Close()
			}
			return
		}
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write(rendered)
		}
	}
}

func acceptsGzip(r *http.Request) bool {
	return r.Method == http.MethodGet && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
}

func isCompressibleAsset(cleanPath string) bool {
	switch strings.ToLower(path.Ext(cleanPath)) {
	case ".js", ".mjs", ".css", ".svg", ".json", ".html", ".txt", ".xml":
		return true
	default:
		return false
	}
}

func sanitizeTunnelID(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	for _, r := range raw {
		isValid := (r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '-' || r == '_'
		if !isValid {
			return ""
		}
	}
	return raw
}
