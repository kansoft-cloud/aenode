//go:build darwin || linux

package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const unixSymlinkPath = "/usr/local/bin/aenode"

func installService() error {
	exe, dir, err := resolveExe()
	if err != nil {
		return err
	}

	if err := symlinkBinary(exe, unixSymlinkPath); err == nil {
		fmt.Printf("Đã tạo symlink: %s -> %s\n", unixSymlinkPath, exe)
		return nil
	}

	if profile := addPathToShellProfile(dir); profile != "" {
		fmt.Printf("Đã thêm %s vào PATH trong %s (mở terminal mới để dùng `aenode`).\n", dir, profile)
		return nil
	}

	return fmt.Errorf("không thể tạo symlink %s hoặc cập nhật PATH", unixSymlinkPath)
}

func symlinkBinary(exe, linkPath string) error {
	_ = os.Remove(linkPath)
	if err := os.Symlink(exe, linkPath); err == nil {
		return nil
	}
	if _, err := exec.LookPath("sudo"); err == nil {
		cmd := exec.Command("sudo", "ln", "-sf", exe, linkPath)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	return fmt.Errorf("permission denied creating %s", linkPath)
}

func addPathToShellProfile(installDir string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	var profile string
	switch {
	case fileExists(filepath.Join(home, ".zshrc")) || strings.Contains(os.Getenv("SHELL"), "zsh"):
		profile = filepath.Join(home, ".zshrc")
	case fileExists(filepath.Join(home, ".bashrc")):
		profile = filepath.Join(home, ".bashrc")
	case fileExists(filepath.Join(home, ".profile")):
		profile = filepath.Join(home, ".profile")
	default:
		return ""
	}

	line := fmt.Sprintf(`export PATH="%s:$PATH"`, installDir)
	if data, err := os.ReadFile(profile); err == nil && strings.Contains(string(data), line) {
		return profile
	}
	f, err := os.OpenFile(profile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return ""
	}
	defer f.Close()
	if _, err := fmt.Fprintf(f, "\n# aenode\n%s\n", line); err != nil {
		return ""
	}
	return profile
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func removeSymlinkIfOwned(linkPath, exePath string) {
	target, err := filepath.EvalSymlinks(linkPath)
	if err != nil || target != exePath {
		return
	}
	if err := os.Remove(linkPath); err != nil && os.IsPermission(err) {
		cmd := exec.Command("sudo", "rm", "-f", linkPath)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		_ = cmd.Run()
	}
}
