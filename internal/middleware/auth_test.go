package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthenticate_CloudTokenHash(t *testing.T) {
	token := "ae-ntk-dc184611644d0f26f743316a80e4dc47"
	h := sha256.Sum256([]byte(token))
	validHash := hex.EncodeToString(h[:])

	verifier := func(hash string) bool {
		return hash == validHash
	}

	handler := Authenticate("secret", nil, nil, verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	// Case 1: Valid Hash
	req := httptest.NewRequest(http.MethodGet, "/api/v1/system/backup/export", nil)
	req.Header.Set("X-Cloud-Node-Token-Hash", validHash)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	// Case 2: Invalid Hash
	reqInvalid := httptest.NewRequest(http.MethodGet, "/api/v1/system/backup/export", nil)
	reqInvalid.Header.Set("X-Cloud-Node-Token-Hash", "wronghash")
	recInvalid := httptest.NewRecorder()
	handler.ServeHTTP(recInvalid, reqInvalid)

	if recInvalid.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", recInvalid.Code)
	}
}

func TestCheckPermissions(t *testing.T) {
	if !checkPermissions(map[string]string{"*": "*"}, "system", "manage") {
		t.Fatal("expected wildcard *:* to allow manage")
	}
	if !checkPermissions(map[string]string{"automation": "operate"}, "automation", "read") {
		t.Fatal("expected operate to allow read")
	}
	if !checkPermissions(map[string]string{"automation": "operate"}, "automation", "operate") {
		t.Fatal("expected operate to allow operate")
	}
	if checkPermissions(map[string]string{"automation": "operate"}, "automation", "manage") {
		t.Fatal("expected operate to deny manage")
	}
	if checkPermissions(map[string]string{"device": "none"}, "device", "read") {
		t.Fatal("expected none to deny read")
	}
}
