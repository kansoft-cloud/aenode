//go:build windows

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

const (
	createNoWindow  = 0x08000000
	detachedProcess = 0x00000008
	runRegKey       = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
)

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
	pidPath := pidFilePath(dir)

	if pid, alive := readAlivePID(pidPath); alive {
		fmt.Printf("aenode đang chạy (PID %d).\n", pid)
	} else {
		f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()

		cmd := exec.Command(exe)
		cmd.Dir = dir
		cmd.Stdout = f
		cmd.Stderr = f
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CreationFlags: createNoWindow | detachedProcess,
		}
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("start background process: %w", err)
		}
		if err := os.WriteFile(pidPath, []byte(strconv.Itoa(cmd.Process.Pid)), 0o644); err != nil {
			return err
		}
		fmt.Printf("aenode đã khởi chạy nền (PID %d, log: %s)\n", cmd.Process.Pid, logFile)
	}

	regVal := fmt.Sprintf(`"%s" start`, exe)
	_ = exec.Command("reg", "add", runRegKey, "/v", serviceName, "/t", "REG_SZ", "/d", regVal, "/f").Run()
	return nil
}

func stopService() error {
	_, dir, err := resolveExe()
	if err != nil {
		return err
	}
	pidPath := pidFilePath(dir)
	if pid, alive := readAlivePID(pidPath); alive {
		_ = exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F").Run()
	}
	_ = os.Remove(pidPath)
	_ = exec.Command("reg", "delete", runRegKey, "/v", serviceName, "/f").Run()
	fmt.Println("aenode service đã dừng.")
	return nil
}

func statusService() error {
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

func installService() error {
	_, dir, err := resolveExe()
	if err != nil {
		return err
	}
	psCmd := fmt.Sprintf(`$d='%s'; $p=[Environment]::GetEnvironmentVariable('Path','User'); $parts=if($p){$p -split ';'}else{@()}; if($parts -notcontains $d){ $n=if($p){"$p;$d"}else{$d}; [Environment]::SetEnvironmentVariable('Path',$n,'User') }`, strings.ReplaceAll(dir, "'", "''"))
	if out, err := exec.Command("powershell", "-NoProfile", "-Command", psCmd).CombinedOutput(); err != nil {
		return fmt.Errorf("update user PATH: %s", strings.TrimSpace(string(out)))
	}
	fmt.Printf("Đã thêm %s vào User PATH (mở terminal mới để gọi `aenode`).\n", dir)
	return nil
}

func uninstallService() error {
	if err := stopService(); err != nil {
		return err
	}
	_, dir, err := resolveExe()
	if err == nil {
		psCmd := fmt.Sprintf(`$d='%s'; $p=[Environment]::GetEnvironmentVariable('Path','User'); if($p){ $n=($p -split ';' | Where-Object { $_ -and $_ -ne $d }) -join ';'; [Environment]::SetEnvironmentVariable('Path',$n,'User') }`, strings.ReplaceAll(dir, "'", "''"))
		_ = exec.Command("powershell", "-NoProfile", "-Command", psCmd).Run()
		fmt.Printf("Đã gỡ service và PATH của aenode.\nThư mục dữ liệu (data) vẫn được giữ nguyên tại: %s\n", filepath.Join(dir, "data"))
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
	out, err := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/NH").CombinedOutput()
	if err != nil {
		return 0, false
	}
	if strings.Contains(string(out), strconv.Itoa(pid)) {
		return pid, true
	}
	return 0, false
}

func IsServiceRunning() bool {
	return RunMode() != "foreground"
}

func RunMode() string {
	_, dir, err := resolveExe()
	if err != nil {
		return "foreground"
	}
	if _, alive := readAlivePID(pidFilePath(dir)); alive {
		return "windows_background"
	}
	return "foreground"
}

func IsSupervisedService() bool {
	return false
}

func ReexecNewBinary(exePath string) error {
	dir := filepath.Dir(exePath)
	cmd := exec.Command(exePath, os.Args[1:]...)
	cmd.Dir = dir

	if RunMode() == "windows_background" {
		logFile, err := serviceLogPath(dir)
		if err != nil {
			return err
		}
		f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		cmd.Stdout = f
		cmd.Stderr = f
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CreationFlags: createNoWindow | detachedProcess,
		}
		if err := cmd.Start(); err != nil {
			return err
		}
		return os.WriteFile(pidFilePath(dir), []byte(strconv.Itoa(cmd.Process.Pid)), 0o644)
	}

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Start()
}
