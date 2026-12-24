//go:build windows

package updater

import (
	"fmt"
	"os"
	"path/filepath"
)

func ApplyBinary(exePath, stagedBinPath, stagedEnvPath string) (string, error) {
	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)

	if err := os.Rename(exePath, oldPath); err != nil {
		return "", fmt.Errorf("move running binary aside: %w", err)
	}
	if err := os.Rename(stagedBinPath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath)
		return "", fmt.Errorf("place new binary: %w", err)
	}
	if err := syncEnvFiles(filepath.Dir(exePath), stagedEnvPath); err != nil {
		return oldPath, err
	}
	return oldPath, nil
}

func RollbackBinary(exePath, backupPath string) error {
	if backupPath == "" {
		return nil
	}
	if _, err := os.Stat(backupPath); err != nil {
		return err
	}
	brokenPath := exePath + ".broken"
	_ = os.Remove(brokenPath)
	_ = os.Rename(exePath, brokenPath)
	if err := os.Rename(backupPath, exePath); err != nil {
		return err
	}
	_ = os.Remove(brokenPath)
	return nil
}
