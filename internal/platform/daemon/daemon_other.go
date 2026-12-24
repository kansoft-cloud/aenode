//go:build !darwin && !linux && !windows

package daemon

import "fmt"

func startService() error {
	return fmt.Errorf("service mode is not supported on this OS")
}

func stopService() error {
	return fmt.Errorf("service mode is not supported on this OS")
}

func statusService() error {
	return fmt.Errorf("service mode is not supported on this OS")
}

func installService() error {
	return fmt.Errorf("install is not supported on this OS")
}

func uninstallService() error {
	return fmt.Errorf("uninstall is not supported on this OS")
}

func IsServiceRunning() bool {
	return false
}

func RunMode() string {
	return "foreground"
}

func IsSupervisedService() bool {
	return false
}

func ReexecNewBinary(_ string) error {
	return fmt.Errorf("reexec is not supported on this OS")
}
