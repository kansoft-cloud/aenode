//go:build linux

package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func systemdUnitPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "systemd", "user", serviceName+".service"), nil
}

func hasSystemdUser() bool {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return false
	}
	return exec.Command("systemctl", "--user", "status").Run() == nil ||
		exec.Command("systemctl", "--user", "list-units").Run() == nil
}

func pidFilePath(dir string) string {
	return filepath.Join(dir, "data", "aenode.pid")
}

func startService() error {
	exe, dir, err := resolveExe()
	if err != nil {
		return err
	}
	logFile, err := serviceLogPath(dir)
	if err != nil {
		return err
	}

	if hasSystemdUser() {
		unit, err := systemdUnitPath()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(unit), 0o755); err != nil {
			return err
		}
		content := fmt.Sprintf(`[Unit]
Description=Automation Engine Node
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=%s
WorkingDirectory=%s
Restart=always
RestartSec=5
StandardOutput=append:%s
StandardError=append:%s

[Install]
WantedBy=default.target
`, exe, dir, logFile, logFile)

		if err := os.WriteFile(unit, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write systemd unit: %w", err)
		}
		if out, err := exec.Command("systemctl", "--user", "daemon-reload").CombinedOutput(); err != nil {
			return fmt.Errorf("systemctl daemon-reload: %s", strings.TrimSpace(string(out)))
		}
		if out, err := exec.Command("systemctl", "--user", "enable", "--now", serviceName+".service").CombinedOutput(); err != nil {
			return fmt.Errorf("systemctl enable --now: %s", strings.TrimSpace(string(out)))
		}
		if user := os.Getenv("USER"); user != "" {
			_ = exec.Command("loginctl", "enable-linger", user).Run()
		}
		fmt.Printf("aenode đã khởi chạy dạng systemd user service (log: %s)\n", logFile)
		return nil
	}

	// Fallback: background process + PID file when systemd --user is unavailable (e.g. WSL/container).
	pidPath := pidFilePath(dir)
	if pid, alive := readAlivePID(pidPath); alive {
		fmt.Printf("aenode đang chạy (PID %d).\n", pid)
		return nil
	}
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	cmd := exec.Command(exe)
	cmd.Dir = dir
	cmd.Stdout = f
	cmd.Stderr = f
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start background process: %w", err)
	}
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(cmd.Process.Pid)), 0o644); err != nil {
		return err
	}
	fmt.Printf("aenode đã chạy nền (PID %d, log: %s). Lưu ý: không có systemd --user nên không tự khởi động khi reboot.\n", cmd.Process.Pid, logFile)
	return nil
}

func stopService() error {
	if hasSystemdUser() {
		_ = exec.Command("systemctl", "--user", "disable", "--now", serviceName+".service").Run()
		if unit, err := systemdUnitPath(); err == nil {
			_ = os.Remove(unit)
			_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
		}
		fmt.Println("aenode service đã dừng.")
		return nil
	}

	_, dir, err := resolveExe()
	if err != nil {
		return err
	}
	pidPath := pidFilePath(dir)
	if pid, alive := readAlivePID(pidPath); alive {
		if proc, err := os.FindProcess(pid); err == nil {
			_ = proc.Signal(syscall.SIGTERM)
		}
	}
	_ = os.Remove(pidPath)
	fmt.Println("aenode đã dừng.")
	return nil
}

func statusService() error {
	if hasSystemdUser() {
		cmd := exec.Command("systemctl", "--user", "status", serviceName+".service", "--no-pager")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	_, dir, err := resolveExe()
	if err != nil {
		return err
	}
	if pid, alive := readAlivePID(pidFilePath(dir)); alive {
		fmt.Printf("aenode: running (PID %d)\n", pid)
		return nil
	}
	fmt.Println("aenode: stopped")
	return nil
}

func uninstallService() error {
	if err := stopService(); err != nil {
		return err
	}
	exe, dir, err := resolveExe()
	if err == nil {
		removeSymlinkIfOwned(unixSymlinkPath, exe)
		removePathMarkersFromProfiles(dir)
		fmt.Printf("Đã gỡ service, symlink và PATH của aenode.\nThư mục dữ liệu (data) vẫn được giữ nguyên tại: %s\n", filepath.Join(dir, "data"))
	} else {
		fmt.Println("Đã gỡ service của aenode.")
	}
	return nil
}

func readAlivePID(pidPath string) (int, bool) {
	raw, err := os.ReadFile(pidPath)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 0 {
		return 0, false
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return 0, false
	}
	if err := proc.Signal(syscall.Signal(0)); err != nil {
		return 0, false
	}
	return pid, true
}
