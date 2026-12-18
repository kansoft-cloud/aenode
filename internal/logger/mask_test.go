package logger

import (
	"strings"
	"testing"
)

func TestMaskJSON(t *testing.T) {
	raw := `{"username":"admin","password":"secretpassword123","nested":{"token":"jwt-token-val","name":"test"}}`
	masked := string(MaskJSON([]byte(raw)))

	if strings.Contains(masked, "secretpassword123") {
		t.Errorf("expected password to be masked, got: %s", masked)
	}
	if strings.Contains(masked, "jwt-token-val") {
		t.Errorf("expected token to be masked, got: %s", masked)
	}
	if !strings.Contains(masked, `"password":"***"`) {
		t.Errorf("expected password:***, got: %s", masked)
	}
	if !strings.Contains(masked, `"token":"***"`) {
		t.Errorf("expected token:***, got: %s", masked)
	}
	if !strings.Contains(masked, `"username":"admin"`) {
		t.Errorf("expected non-sensitive field preserved, got: %s", masked)
	}
}

func TestMaskNonJSON(t *testing.T) {
	plain := "password=mysecret123&token=abc"
	masked := string(MaskJSON([]byte(plain)))

	if strings.Contains(masked, "mysecret123") {
		t.Errorf("expected fallback regex to mask password, got: %s", masked)
	}
}
