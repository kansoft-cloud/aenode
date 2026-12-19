package version

import (
	"strings"
	"testing"

	"github.com/kansoft-cloud/aenode"
)

func resetVersionVars(v, c, b string) func() {
	oldV, oldC, oldB := Version, Commit, BuildDate
	Version, Commit, BuildDate = v, c, b
	return func() {
		Version, Commit, BuildDate = oldV, oldC, oldB
	}
}

func TestVersionDefaultsAndOverrides(t *testing.T) {
	t.Run("default embedded VERSION", func(t *testing.T) {
		defer resetVersionVars("", "", "")()
		want := strings.TrimSpace(aenode.DefaultVersion)
		if got := Current(); got != want {
			t.Fatalf("Current() = %q, want %q", got, want)
		}
		if got := Info(); got != "aenode "+want {
			t.Fatalf("Info() = %q, want %q", got, "aenode "+want)
		}
	})

	t.Run("ldflags override with commit and build date", func(t *testing.T) {
		defer resetVersionVars(" v1.2.3 ", "abc1234", "2026-12-19T00:00:00Z")()
		if got := Current(); got != "v1.2.3" {
			t.Fatalf("Current() = %q, want %q", got, "v1.2.3")
		}
		want := "aenode v1.2.3 (commit: abc1234, built: 2026-12-19T00:00:00Z)"
		if got := Info(); got != want {
			t.Fatalf("Info() = %q, want %q", got, want)
		}
	})

	t.Run("ignores none and unknown", func(t *testing.T) {
		defer resetVersionVars("v1.0.1", "none", "unknown")()
		if got := CommitHash(); got != "" {
			t.Fatalf("CommitHash() = %q, want empty", got)
		}
		if got := BuiltAt(); got != "" {
			t.Fatalf("BuiltAt() = %q, want empty", got)
		}
		if got := Info(); got != "aenode v1.0.1" {
			t.Fatalf("Info() = %q, want %q", got, "aenode v1.0.1")
		}
	})
}
