//go:build darwin

package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const launchdLabel = "cloud.kansoft.aenode"

func plistPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", launchdLabel+".plist"), nil
}

func launchdTarget() string {
	return fmt.Sprintf("gui/%d/%s", os.Getuid(), launchdLabel)
}

func launchdDomain() string {
	return fmt.Sprintf("gui/%d", os.Getuid())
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
	plist, err := plistPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(plist), 0o755); err != nil {
		return err
	}

	content := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
	</array>
	<key>WorkingDirectory</key>
	<string>%s</string>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<true/>
	<key>StandardOutPath</key>
	<string>%s</string>
	<key>StandardErrorPath</key>
	<string>%s</string>
</dict>
</plist>
`, launchdLabel, exe, dir, logFile, logFile)

	if err := os.WriteFile(plist, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write launchd plist: %w", err)
	}

	_ = exec.Command("launchctl", "bootout", launchdTarget()).Run()
	if out, err := exec.Command("launchctl", "bootstrap", launchdDomain(), plist).CombinedOutput(); err != nil {
		if loadOut, loadErr := exec.Command("launchctl", "load", "-w", plist).CombinedOutput(); loadErr != nil {
			return fmt.Errorf("launchctl start failed: %s / %s", strings.TrimSpace(string(out)), strings.TrimSpace(string(loadOut)))
		}
	}

	fmt.Printf("aenode đã khởi chạy dạng service (log: %s)\n", logFile)
	return nil
}

func stopService() error {
	plist, err := plistPath()
	if err != nil {
		return err
	}
	_ = exec.Command("launchctl", "bootout", launchdTarget()).Run()
	_ = exec.Command("launchctl", "unload", "-w", plist).Run()
	if err := os.Remove(plist); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove plist: %w", err)
	}
	fmt.Println("aenode service đã dừng.")
	return nil
}

func statusService() error {
	out, err := exec.Command("launchctl", "print", launchdTarget()).CombinedOutput()
	if err == nil {
		fmt.Println("aenode service: running")
		var pidLine, stateLine string
		for _, line := range strings.Split(string(out), "\n") {
			trimmed := strings.TrimSpace(line)
			if pidLine == "" && strings.HasPrefix(trimmed, "pid =") {
				pidLine = trimmed
			} else if stateLine == "" && strings.HasPrefix(trimmed, "state =") {
				stateLine = trimmed
			}
			if pidLine != "" && stateLine != "" {
				break
			}
		}
		if pidLine != "" {
			fmt.Println(pidLine)
		}
		if stateLine != "" {
			fmt.Println(stateLine)
		}
		return nil
	}
	if _, statErr := os.Stat(func() string { p, _ := plistPath(); return p }()); statErr == nil {
		fmt.Println("aenode service: stopped (plist exists)")
	} else {
		fmt.Println("aenode service: stopped")
	}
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

func IsServiceRunning() bool {
	return exec.Command("launchctl", "print", launchdTarget()).Run() == nil
}

func RunMode() string {
	if IsServiceRunning() {
		return "launchd"
	}
	return "foreground"
}

func IsSupervisedService() bool {
	return IsServiceRunning()
}
