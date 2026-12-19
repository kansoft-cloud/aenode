package version

import (
	"fmt"
	"strings"

	"github.com/kansoft-cloud/aenode"
)

var (
	Version   = ""
	Commit    = ""
	BuildDate = ""
)

func Current() string {
	if v := strings.TrimSpace(Version); v != "" {
		return v
	}
	if v := strings.TrimSpace(aenode.DefaultVersion); v != "" {
		return v
	}
	return "dev"
}

func CommitHash() string {
	c := strings.TrimSpace(Commit)
	if c == "" || c == "none" {
		return ""
	}
	return c
}

func BuiltAt() string {
	d := strings.TrimSpace(BuildDate)
	if d == "" || d == "unknown" {
		return ""
	}
	return d
}

func Info() string {
	commit := CommitHash()
	built := BuiltAt()
	if commit == "" && built == "" {
		return fmt.Sprintf("aenode %s", Current())
	}
	var parts []string
	if commit != "" {
		parts = append(parts, "commit: "+commit)
	}
	if built != "" {
		parts = append(parts, "built: "+built)
	}
	return fmt.Sprintf("aenode %s (%s)", Current(), strings.Join(parts, ", "))
}
