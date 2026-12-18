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
