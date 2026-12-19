//go:build linux

package daemon

import (
	"strings"
	"testing"
)

func TestRenderOpenRCScriptRootAndUser(t *testing.T) {
	rootScript := renderOpenRCScript("/opt/aenode/aenode", "/opt/aenode", "/opt/aenode/data/logs/service.log", "")
	for _, want := range []string{
		"#!/sbin/openrc-run",
		`name="aenode"`,
		`command="/opt/aenode/aenode"`,
		`directory="/opt/aenode"`,
		`supervisor="supervise-daemon"`,
		`output_log="/opt/aenode/data/logs/service.log"`,
		`error_log="/opt/aenode/data/logs/service.log"`,
	} {
		if !strings.Contains(rootScript, want) {
			t.Fatalf("root script missing %q:\n%s", want, rootScript)
		}
	}
	if strings.Contains(rootScript, "command_user=") {
		t.Fatalf("root script should not set command_user:\n%s", rootScript)
	}

	explicitRoot := renderOpenRCScript("/opt/aenode/aenode", "/opt/aenode", "/opt/aenode/data/logs/service.log", "root")
	if strings.Contains(explicitRoot, "command_user=") {
		t.Fatalf("explicit root script should not set command_user:\n%s", explicitRoot)
	}

	userScript := renderOpenRCScript("/home/alice/aenode/aenode", "/home/alice/aenode", "/home/alice/aenode/data/logs/service.log", "alice")
	if !strings.Contains(userScript, `command_user="alice"`) {
		t.Fatalf("user script missing command_user:\n%s", userScript)
	}
}
