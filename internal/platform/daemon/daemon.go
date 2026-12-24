package daemon

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/version"
)

const serviceName = "aenode"

// HandleCLI processes service management subcommands when passed on the command line.
// It returns handled=true when the caller should exit instead of starting the foreground server.
func HandleCLI(args []string) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}

	switch args[0] {
	case "-h", "--help", "help":
		printUsage()
		return true, nil
	case "version", "-v", "--version":
		fmt.Println(version.Info())
		return true, nil
	case "start":
		return true, startService()
	case "stop":
		return true, stopService()
	case "restart":
		if err := stopService(); err != nil {
			return true, err
		}
		return true, startService()
	case "status":
		return true, statusService()
	case "install":
		return true, installService()
	case "uninstall":
		return true, uninstallService()
	case "update":
		return true, updateCommand(args[1:])
	default:
		printUsage()
		return true, fmt.Errorf("unknown command: %s", args[0])
	}
}

func printUsage() {
	fmt.Println(`Usage: aenode [command]

Commands:
  (none)      Chạy trực tiếp trên terminal (foreground)
  start       Khởi chạy dạng service nền (tự chạy lại khi khởi động máy)
  stop        Dừng service và tắt tự khởi động
  restart     Khởi động lại service
  status      Kiểm tra trạng thái service
  install     Tạo lại symlink/PATH cho aenode
  uninstall   Dừng service, gỡ symlink/PATH và xóa cấu hình service
  update      Kiểm tra và cập nhật aenode lên phiên bản mới
  version     Hiển thị phiên bản aenode`)
}

func resolveExe() (exePath string, exeDir string, err error) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", fmt.Errorf("resolve executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, filepath.Dir(exe), nil
}

func serviceLogPath(exeDir string) (string, error) {
	logDir := filepath.Join(exeDir, "data", "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return "", fmt.Errorf("create log dir: %w", err)
	}
	return filepath.Join(logDir, "service.log"), nil
}

func removePathMarkersFromProfiles(installDir string) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return
	}
	profiles := []string{
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".bash_profile"),
		filepath.Join(home, ".profile"),
	}
	needle := fmt.Sprintf("export PATH=\"%s:$PATH\"", installDir)
	for _, p := range profiles {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		filtered := make([]string, 0, len(lines))
		changed := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "# aenode" || trimmed == needle {
				changed = true
				continue
			}
			filtered = append(filtered, line)
		}
		if changed {
			_ = os.WriteFile(p, []byte(strings.Join(filtered, "\n")), 0o644)
		}
	}
}
