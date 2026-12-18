package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// MaxFirmwareSize matches the 4MB ota_0/ota_1 partition size in controller/partitions_16MB.csv.
const (
	MaxFirmwareSize = 4 * 1024 * 1024
	FirmwareTTL     = 10 * time.Minute
	esp32ImageMagic = 0xE9
)

var (
	ErrFirmwareUpdateInProgress = errors.New("firmware update already in progress")
	ErrFirmwareInvalid          = errors.New("invalid firmware binary")
	ErrFirmwareTooLarge         = errors.New("firmware binary exceeds 4MB limit")
	ErrFirmwareNotFound         = errors.New("firmware binary not found or expired")
	ErrFirmwareDispatcherUnset  = errors.New("firmware dispatcher unavailable")
)

type FirmwareDispatcher interface {
	DispatchFirmwareUpdate(ctx context.Context, controllerCode, sha256Str string, size int64) error
}

type FirmwareUploadResult struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type firmwareUploadEntry struct {
	filePath    string
	sha256      string
	size        int64
	expiresAt   time.Time
	downloading bool
}

func (s *Service) SetFirmwareDispatcher(d FirmwareDispatcher) {
	s.firmwareDispatcher = d
}

func (s *Service) UploadFirmware(ctx context.Context, controllerID string, src io.Reader) (*FirmwareUploadResult, error) {
	ctrl, err := s.repo.GetControllerByID(ctx, controllerID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrControllerNotFound
		}
		return nil, err
	}
	if !ctrl.IsOnline {
		return nil, ErrControllerOffline
	}
	if s.firmwareDispatcher == nil {
		return nil, ErrFirmwareDispatcherUnset
	}

	s.firmwareMu.Lock()
	if existing, ok := s.firmwareUploads[controllerID]; ok {
		if existing.downloading && time.Now().Before(existing.expiresAt) {
			s.firmwareMu.Unlock()
			return nil, ErrFirmwareUpdateInProgress
		}
		_ = os.Remove(existing.filePath)
		delete(s.firmwareUploads, controllerID)
	}
	s.firmwareMu.Unlock()

	tmpDir := filepath.Join(os.TempDir(), "ae-firmware")
	if err := os.MkdirAll(tmpDir, 0o750); err != nil {
		return nil, fmt.Errorf("create firmware temp dir: %w", err)
	}

	tmpPath := filepath.Join(tmpDir, fmt.Sprintf("fw-%s-%d.bin", controllerID, time.Now().UnixNano()))
	dst, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create firmware temp file: %w", err)
	}

	cleanupFile := true
	defer func() {
		if cleanupFile {
			_ = os.Remove(tmpPath)
		}
	}()

	hasher := sha256.New()
	limited := io.LimitReader(src, MaxFirmwareSize+1)
	written, err := io.Copy(io.MultiWriter(dst, hasher), limited)
	closeErr := dst.Close()
	if err != nil {
		return nil, fmt.Errorf("read firmware upload: %w", err)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close firmware temp file: %w", closeErr)
	}
	if written == 0 {
		return nil, ErrFirmwareInvalid
	}
	if written > MaxFirmwareSize {
		return nil, ErrFirmwareTooLarge
	}

	var magic [1]byte
	f, err := os.Open(tmpPath)
	if err != nil {
		return nil, err
	}
	n, readErr := f.Read(magic[:])
	_ = f.Close()
	if readErr != nil || n != 1 || magic[0] != esp32ImageMagic {
		return nil, ErrFirmwareInvalid
	}

	shaHex := hex.EncodeToString(hasher.Sum(nil))
	entry := &firmwareUploadEntry{
		filePath:  tmpPath,
		sha256:    shaHex,
		size:      written,
		expiresAt: time.Now().Add(FirmwareTTL),
	}

	s.firmwareMu.Lock()
	if s.firmwareUploads == nil {
		s.firmwareUploads = make(map[string]*firmwareUploadEntry)
	}
	s.firmwareUploads[controllerID] = entry
	s.firmwareMu.Unlock()

	if err := s.firmwareDispatcher.DispatchFirmwareUpdate(ctx, ctrl.Code, shaHex, written); err != nil {
		s.firmwareMu.Lock()
		if cur, ok := s.firmwareUploads[controllerID]; ok && cur == entry {
			delete(s.firmwareUploads, controllerID)
		}
		s.firmwareMu.Unlock()
		return nil, fmt.Errorf("dispatch firmware update: %w", err)
	}

	cleanupFile = false
	return &FirmwareUploadResult{
		SHA256: shaHex,
		Size:   written,
	}, nil
}

func (s *Service) OpenFirmwareBinary(controllerID string) (string, int64, func(completed bool), error) {
	s.firmwareMu.Lock()
	defer s.firmwareMu.Unlock()

	entry, ok := s.firmwareUploads[controllerID]
	if !ok {
		return "", 0, nil, ErrFirmwareNotFound
	}
	if time.Now().After(entry.expiresAt) {
		_ = os.Remove(entry.filePath)
		delete(s.firmwareUploads, controllerID)
		return "", 0, nil, ErrFirmwareNotFound
	}

	entry.downloading = true
	cleanup := func(completed bool) {
		s.firmwareMu.Lock()
		defer s.firmwareMu.Unlock()
		cur, exists := s.firmwareUploads[controllerID]
		if !exists || cur != entry {
			return
		}
		if completed {
			_ = os.Remove(entry.filePath)
			delete(s.firmwareUploads, controllerID)
		} else {
			entry.downloading = false
		}
	}

	return entry.filePath, entry.size, cleanup, nil
}
