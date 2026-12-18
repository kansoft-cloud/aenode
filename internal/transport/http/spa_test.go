package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSPAHandler(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><html><head><title>AE</title></head><body>ok</body></html>")},
		"assets/app.js": {Data: []byte("console.log('ok')")},
	}
	h := newSPAHandler(fsys)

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
}
