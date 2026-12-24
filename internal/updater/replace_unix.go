//go:build !windows

package updater

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func ApplyBinary(exePath, stagedBinPath, stagedEnvPath string) (string, error) {
	backupPath := exePath + ".bak"
	if err := copyFilePreserveMode(exePath, backupPath); err != nil {
		return "", fmt.Errorf("backup current binary: %w", err)
	}
	if err := os.Rename(stagedBinPath, exePath); err != nil {
		_ = os.Remove(backupPath)
		return "", fmt.Errorf("replace binary: %w", err)
	}
	if err := syncEnvFiles(filepath.Dir(exePath), stagedEnvPath); err != nil {
		return backupPath, err
	}
	return backupPath, nil
}

func RollbackBinary(exePath, backupPath string) error {
	if backupPath == "" {
		return nil
	}
	if _, err := os.Stat(backupPath); err != nil {
		return err
	}
	return os.Rename(backupPath, exePath)
}

func copyFilePreserveMode(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
