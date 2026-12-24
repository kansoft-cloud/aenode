package http

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSPAHandler(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":        {Data: []byte("<!doctype html><html><head><title>AE</title></head><body>ok</body></html>")},
		"assets/app.js":     {Data: []byte("console.log('ok')")},
		"assets/font.woff2": {Data: []byte("fontbytes")},
		"sw.js":             {Data: []byte("self.addEventListener('fetch', () => {})")},
	}
	h := newSPAHandler(fsys, "Test Node")

	// 1. Unknown /api/* must return 404, never index.html
	req := httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for /api/*, got %d", rec.Code)
	}

	// 2. Static asset serves with immutable cache
	req = httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected 200 + immutable cache for asset, got %d %q", rec.Code, rec.Header().Get("Cache-Control"))
	}

	// 3. SPA route fallback injects <base href="/" />
	req = httptest.NewRequest(http.MethodGet, "/operations", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `<base href="/" />`) {
		t.Fatalf("expected root base href, got %d %s", rec.Code, rec.Body.String())
	}

	// 4. Cloud tunnel X-Tunnel-ID injects <base href="/t/<id>/" />
	req = httptest.NewRequest(http.MethodGet, "/operations", nil)
	req.Header.Set("X-Tunnel-ID", "node-abc_1")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `<base href="/t/node-abc_1/" />`) {
		t.Fatalf("expected tunnel base href, got %s", rec.Body.String())
	}

	// 5. Malicious X-Tunnel-ID is sanitized to /
	req = httptest.NewRequest(http.MethodGet, "/operations", nil)
	req.Header.Set("X-Tunnel-ID", `"><script>`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `<base href="/" />`) {
		t.Fatalf("expected sanitized root base href, got %s", rec.Body.String())
	}

	// 6. Compressible static asset serves gzip when Accept-Encoding includes gzip
	req = httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip encoding for asset, got %d %q", rec.Code, rec.Header().Get("Content-Encoding"))
	}
	if rec.Header().Get("Content-Length") == "" {
		t.Fatalf("expected Content-Length header on precompressed asset")
	}
	if !strings.Contains(rec.Header().Get("Vary"), "Accept-Encoding") || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected Vary + immutable cache, got vary=%q cache=%q", rec.Header().Get("Vary"), rec.Header().Get("Cache-Control"))
	}
	if got := mustGunzip(t, rec.Body.Bytes()); got != "console.log('ok')" {
		t.Fatalf("unexpected gunzipped asset body: %q", got)
	}

	// 7. SPA fallback serves gzip when Accept-Encoding includes gzip
	req = httptest.NewRequest(http.MethodGet, "/operations", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip encoding for SPA HTML, got %d %q", rec.Code, rec.Header().Get("Content-Encoding"))
	}
	if got := mustGunzip(t, rec.Body.Bytes()); !strings.Contains(got, `<base href="/" />`) {
		t.Fatalf("expected root base href in gunzipped HTML, got %q", got)
	}

	// 8. Binary font asset is not gzip-compressed
	req = httptest.NewRequest(http.MethodGet, "/assets/font.woff2", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected no gzip for woff2, got %d %q", rec.Code, rec.Header().Get("Content-Encoding"))
	}

	// 9. Root manifest.webmanifest returns root scope and node name
	req = httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "application/manifest+json") {
		t.Fatalf("expected 200 manifest+json, got %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var rootManifest webManifest
	if err := json.Unmarshal(rec.Body.Bytes(), &rootManifest); err != nil {
		t.Fatalf("decode root manifest: %v", err)
	}
	if rootManifest.Scope != "/" || rootManifest.StartURL != "/" || rootManifest.Name != "Test Node" {
		t.Fatalf("unexpected root manifest: %+v", rootManifest)
	}
	if rootManifest.BackgroundColor != "" || rootManifest.ThemeColor != "" {
		t.Fatalf("expected omitted manifest colors, got bg=%q theme=%q", rootManifest.BackgroundColor, rootManifest.ThemeColor)
	}
	rawManifest := rec.Body.String()
	if strings.Contains(rawManifest, "theme_color") || strings.Contains(rawManifest, "background_color") {
		t.Fatalf("expected manifest JSON to omit theme_color/background_color, got %s", rawManifest)
	}
	if len(rootManifest.Icons) != 4 || rootManifest.Icons[0].Src != "/pwa-64x64.png" {
		t.Fatalf("unexpected root manifest icons: %+v", rootManifest.Icons)
	}

	// 10. Tunnel manifest.webmanifest scopes to /t/<id>/
	req = httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil)
	req.Header.Set("X-Tunnel-ID", "node-abc_1")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 tunnel manifest, got %d", rec.Code)
	}
	var tunnelManifest webManifest
	if err := json.Unmarshal(rec.Body.Bytes(), &tunnelManifest); err != nil {
		t.Fatalf("decode tunnel manifest: %v", err)
	}
	if tunnelManifest.Scope != "/t/node-abc_1/" || tunnelManifest.StartURL != "/t/node-abc_1/" {
		t.Fatalf("unexpected tunnel manifest scope/start_url: %+v", tunnelManifest)
	}
	if tunnelManifest.Icons[1].Src != "/t/node-abc_1/pwa-192x192.png" {
		t.Fatalf("unexpected tunnel manifest icon src: %+v", tunnelManifest.Icons)
	}

	// 11. Service worker sw.js serves with Cache-Control: no-cache
	req = httptest.NewRequest(http.MethodGet, "/sw.js", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("expected 200 + no-cache for sw.js, got %d %q", rec.Code, rec.Header().Get("Cache-Control"))
	}

	// 12. Missing /assets/* returns 404, not index.html
	req = httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing asset, got %d", rec.Code)
	}
}

func mustGunzip(t *testing.T, data []byte) string {
	t.Helper()
	r, err := gzip.NewReader(strings.NewReader(string(data)))
	if err != nil {
		t.Fatalf("gzip.NewReader failed: %v", err)
	}
	defer r.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("gunzip read failed: %v", err)
	}
	return string(out)
}
