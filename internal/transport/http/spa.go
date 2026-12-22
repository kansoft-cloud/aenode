package http

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"html"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
)

type precompressedAsset struct {
	data        []byte
	contentType string
}

type webManifest struct {
	ID              string             `json:"id"`
	Name            string             `json:"name"`
	ShortName       string             `json:"short_name"`
	Description     string             `json:"description"`
	StartURL        string             `json:"start_url"`
	Scope           string             `json:"scope"`
	Display         string             `json:"display"`
	Orientation     string             `json:"orientation"`
	BackgroundColor string             `json:"background_color"`
	ThemeColor      string             `json:"theme_color"`
	Icons           []webManifestIcon  `json:"icons"`
}

type webManifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose,omitempty"`
}

func newSPAHandler(distFS fs.FS, nodeName string) http.HandlerFunc {
	if distFS == nil {
		return func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		}
	}

	appName := strings.TrimSpace(nodeName)
	if appName == "" {
		appName = "Automation Engine"
	}
	shortName := appName
	if len([]rune(shortName)) > 12 {
		shortName = "AE"
	}

	gzCache := buildPrecompressedCache(distFS)
	rootIndexHTML, rootIndexHTMLGz := loadRootIndex(distFS)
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

		if cleanPath == "manifest.webmanifest" {
			serveWebManifest(w, r, appName, shortName)
			return
		}

		if cleanPath != "" && cleanPath != "index.html" {
			if info, err := fs.Stat(distFS, cleanPath); err == nil && !info.IsDir() {
				if strings.HasPrefix(cleanPath, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else if cleanPath == "sw.js" {
					w.Header().Set("Cache-Control", "no-cache")
				}
				if entry, ok := gzCache[cleanPath]; ok {
					w.Header().Add("Vary", "Accept-Encoding")
					if acceptsGzip(r) {
						w.Header().Set("Content-Type", entry.contentType)
						w.Header().Set("Content-Encoding", "gzip")
						w.Header().Set("Content-Length", strconv.Itoa(len(entry.data)))
						w.WriteHeader(http.StatusOK)
						_, _ = w.Write(entry.data)
						return
					}
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		if strings.HasPrefix(cleanPath, "assets/") {
			http.NotFound(w, r)
			return
		}

		tunnelID := sanitizeTunnelID(r.Header.Get("X-Tunnel-ID"))
		if tunnelID == "" && len(rootIndexHTML) > 0 {
			serveHTMLBytes(w, r, rootIndexHTML, rootIndexHTMLGz)
			return
		}

		indexHTML, err := fs.ReadFile(distFS, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}

		baseHref := "/"
		if tunnelID != "" {
			baseHref = "/t/" + tunnelID + "/"
		}
		rendered := injectBaseHref(indexHTML, baseHref)
		serveHTMLBytes(w, r, rendered, gzipBytes(rendered))
	}
}

func buildPrecompressedCache(distFS fs.FS) map[string]precompressedAsset {
	cache := make(map[string]precompressedAsset)
	_ = fs.WalkDir(distFS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		cleanPath := strings.TrimPrefix(path.Clean("/"+p), "/")
		if cleanPath == "" || cleanPath == "index.html" || !isCompressibleAsset(cleanPath) {
			return nil
		}
		raw, readErr := fs.ReadFile(distFS, cleanPath)
		if readErr != nil {
			return nil
		}
		gz := gzipBytes(raw)
		if len(gz) == 0 {
			return nil
		}
		ct := mime.TypeByExtension(path.Ext(cleanPath))
		if ct == "" {
			ct = "application/octet-stream"
		}
		cache[cleanPath] = precompressedAsset{
			data:        gz,
			contentType: ct,
		}
		return nil
	})
	return cache
}

func loadRootIndex(distFS fs.FS) ([]byte, []byte) {
	raw, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		return nil, nil
	}
	rendered := injectBaseHref(raw, "/")
	return rendered, gzipBytes(rendered)
}

func injectBaseHref(indexHTML []byte, baseHref string) []byte {
	// Inject <base href="..."> so relative ./assets/... resolve under /t/<id>/ tunnels and root /
	return bytes.Replace(
		indexHTML,
		[]byte("<head>"),
		[]byte(`<head><base href="`+html.EscapeString(baseHref)+`" />`),
		1,
	)
}

func gzipBytes(raw []byte) []byte {
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil
	}
	if _, err := gz.Write(raw); err != nil {
		return nil
	}
	if err := gz.Close(); err != nil {
		return nil
	}
	return buf.Bytes()
}

func serveHTMLBytes(w http.ResponseWriter, r *http.Request, plain, gz []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Add("Vary", "Accept-Encoding")
	if acceptsGzip(r) && len(gz) > 0 {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Length", strconv.Itoa(len(gz)))
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write(gz)
		}
		return
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(plain)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(plain)
	}
}

func serveWebManifest(w http.ResponseWriter, r *http.Request, appName, shortName string) {
	basePath := "/"
	if tunnelID := sanitizeTunnelID(r.Header.Get("X-Tunnel-ID")); tunnelID != "" {
		basePath = "/t/" + tunnelID + "/"
	}

	manifest := webManifest{
		ID:              basePath,
		Name:            appName,
		ShortName:       shortName,
		Description:     "Automation Engine",
		StartURL:        basePath,
		Scope:           basePath,
		Display:         "standalone",
		Orientation:     "any",
		BackgroundColor: "#0a0a0a",
		ThemeColor:      "#059669",
		Icons: []webManifestIcon{
			{Src: basePath + "pwa-64x64.png", Sizes: "64x64", Type: "image/png"},
			{Src: basePath + "pwa-192x192.png", Sizes: "192x192", Type: "image/png"},
			{Src: basePath + "pwa-512x512.png", Sizes: "512x512", Type: "image/png"},
			{Src: basePath + "maskable-icon-512x512.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
		},
	}

	payload, err := json.Marshal(manifest)
	if err != nil {
		http.Error(w, "failed to encode manifest", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Add("Vary", "Accept-Encoding")
	if acceptsGzip(r) {
		if gz := gzipBytes(payload); len(gz) > 0 {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Content-Length", strconv.Itoa(len(gz)))
			w.WriteHeader(http.StatusOK)
			if r.Method != http.MethodHead {
				_, _ = w.Write(gz)
			}
			return
		}
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(payload)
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