//go:build darwin || linux

package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddPathToShellProfileCreatesAndCleansProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/ash")

	installDir := "/opt/aenode"
	profile := addPathToShellProfile(installDir)
	wantProfile := filepath.Join(home, ".profile")
	if profile != wantProfile {
		t.Fatalf("got profile %q, want %q", profile, wantProfile)
	}

	// Idempotent on second call
	if second := addPathToShellProfile(installDir); second != wantProfile {
		t.Fatalf("second call got %q, want %q", second, wantProfile)
	}

	data, err := os.ReadFile(wantProfile)
	if err != nil {
		t.Fatalf("read profile: %v", err)
	}
	wantLine := `export PATH="/opt/aenode:$PATH"`
	if strings.Count(string(data), wantLine) != 1 {
		t.Fatalf("expected 1 PATH line, got:\n%s", string(data))
	}

	removePathMarkersFromProfiles(installDir)
	after, err := os.ReadFile(wantProfile)
	if err != nil {
		t.Fatalf("read profile after remove: %v", err)
	}
	if strings.Contains(string(after), wantLine) || strings.Contains(string(after), "# aenode") {
		t.Fatalf("markers were not removed:\n%s", string(after))
	}
}
