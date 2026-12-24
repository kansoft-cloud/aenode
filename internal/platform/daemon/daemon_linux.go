//go:build linux

package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	openrcInitPath = "/etc/init.d/" + serviceName
	openrcRunDir   = "/run/openrc"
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

func hasOpenRC() bool {
	return commandExists("rc-service") &&
		commandExists("rc-update") &&
		fileExists(openrcRunDir) &&
		canElevate()
}

func renderOpenRCScript(exe, dir, logFile, runUser string) string {
	userLine := ""
	if runUser != "" && runUser != "root" {
		userLine = fmt.Sprintf("command_user=%q\n", runUser)
	}
	return fmt.Sprintf(`#!/sbin/openrc-run

name=%q
description="Automation Engine Node"
command=%q
directory=%q
%ssupervisor="supervise-daemon"
respawn_delay=5
respawn_max=0
output_log=%q
error_log=%q

depend() {
	need net
	after firewall
}
`, serviceName, exe, dir, userLine, logFile, logFile)
}

func installOpenRCScript(content string) error {
	if os.Geteuid() == 0 {
		return os.WriteFile(openrcInitPath, []byte(content), 0o755)
	}
	tmp, err := os.CreateTemp("", "aenode-openrc-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := runPrivileged("cp", tmpPath, openrcInitPath); err != nil {
		return err
	}
	return runPrivileged("chmod", "755", openrcInitPath)
}

func currentRunUser() string {
	if os.Geteuid() == 0 {
		return ""
	}
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return os.Getenv("USER")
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

	if hasOpenRC() {
		script := renderOpenRCScript(exe, dir, logFile, currentRunUser())
		if err := installOpenRCScript(script); err != nil {
			return fmt.Errorf("install openrc script: %w", err)
		}
		if err := runPrivileged("rc-update", "add", serviceName, "default"); err != nil {
			return fmt.Errorf("rc-update add: %w", err)
		}
		if err := runPrivileged("rc-service", serviceName, "start"); err != nil {
			return fmt.Errorf("rc-service start: %w", err)
		}
		fmt.Printf("aenode đã khởi chạy dạng OpenRC service (log: %s)\n", logFile)
		return nil
	}

	// Fallback: background process + PID file when systemd --user / OpenRC is unavailable (e.g. WSL/container).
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

	if hasOpenRC() && fileExists(openrcInitPath) {
		_ = runPrivileged("rc-service", serviceName, "stop")
		_ = runPrivileged("rc-update", "del", serviceName, "default")
		_ = runPrivileged("rm", "-f", openrcInitPath)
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
		waitPIDExit(pid, 10*time.Second)
	}
	_ = os.Remove(pidPath)
	fmt.Println("aenode đã dừng.")
	return nil
}

func waitPIDExit(pid int, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		proc, err := os.FindProcess(pid)
		if err != nil || proc.Signal(syscall.Signal(0)) != nil {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func IsServiceRunning() bool {
	return RunMode() != "foreground"
}

func RunMode() string {
	if hasSystemdUser() && exec.Command("systemctl", "--user", "is-active", "--quiet", serviceName+".service").Run() == nil {
		return "systemd"
	}
	if hasOpenRC() && fileExists(openrcInitPath) && exec.Command("rc-service", serviceName, "status").Run() == nil {
		return "openrc"
	}
	if _, dir, err := resolveExe(); err == nil {
		if _, alive := readAlivePID(pidFilePath(dir)); alive {
			return "pidfile"
		}
	}
	return "foreground"
}

func IsSupervisedService() bool {
	mode := RunMode()
	return mode == "systemd" || mode == "openrc"
}

func statusService() error {
	if hasSystemdUser() {
		cmd := exec.Command("systemctl", "--user", "status", serviceName+".service", "--no-pager")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	if hasOpenRC() && fileExists(openrcInitPath) {
		cmd := exec.Command("rc-service", serviceName, "status")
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
