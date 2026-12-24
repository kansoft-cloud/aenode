//go:build darwin || linux

package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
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

func canElevate() bool {
	if os.Geteuid() == 0 {
		return true
	}
	if _, err := exec.LookPath("sudo"); err == nil {
		return true
	}
	_, err := exec.LookPath("doas")
	return err == nil
}

func runPrivileged(args ...string) error {
	if len(args) == 0 {
		return nil
	}
	var cmd *exec.Cmd
	switch {
	case os.Geteuid() == 0:
		cmd = exec.Command(args[0], args[1:]...)
	case commandExists("sudo"):
		cmd = exec.Command("sudo", args...)
	case commandExists("doas"):
		cmd = exec.Command("doas", args...)
	default:
		return fmt.Errorf("cần quyền root (sudo hoặc doas) để chạy: %s", strings.Join(args, " "))
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func symlinkBinary(exe, linkPath string) error {
	_ = os.Remove(linkPath)
	if err := os.Symlink(exe, linkPath); err == nil {
		return nil
	}
	if canElevate() {
		return runPrivileged("ln", "-sf", exe, linkPath)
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
		profile = filepath.Join(home, ".profile")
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
		_ = runPrivileged("rm", "-f", linkPath)
	}
}

func ReexecNewBinary(exePath string) error {
	args := append([]string{exePath}, os.Args[1:]...)
	return syscall.Exec(exePath, args, os.Environ())
}
