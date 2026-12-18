package controller_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
)

type stubFirmwareDispatcher struct {
	code string
	sha  string
	size int64
	err  error
}

func (d *stubFirmwareDispatcher) DispatchFirmwareUpdate(_ context.Context, controllerCode, sha256Str string, size int64) error {
	d.code = controllerCode
	d.sha = sha256Str
	d.size = size
	return d.err
}

func TestUploadAndOpenFirmwareBinary(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	svc := controller.NewService(repo, nil, nil, nil, nil)
	ctrl := &controller.Controller{
		ID:       "ctrl-fw-1",
		Code:     "CTL-FW-01",
		Name:     "FW Ctrl",
		Protocol: "mqtt",
		IsOnline: true,
	}
	if err := repo.CreateController(context.Background(), ctrl); err != nil {
		t.Fatalf("create controller: %v", err)
	}

	disp := &stubFirmwareDispatcher{}
	svc.SetFirmwareDispatcher(disp)

	// Invalid magic byte should be rejected
	if _, err := svc.UploadFirmware(context.Background(), ctrl.ID, bytes.NewReader([]byte("not-esp32"))); !errors.Is(err, controller.ErrFirmwareInvalid) {
		t.Fatalf("expected ErrFirmwareInvalid, got %v", err)
	}

	// Valid ESP32 image magic byte (0xE9)
	payload := append([]byte{0xE9, 0x01, 0x02}, bytes.Repeat([]byte{0xAA}, 1024)...)
	expectedSum := sha256.Sum256(payload)
	expectedHex := hex.EncodeToString(expectedSum[:])

	res, err := svc.UploadFirmware(context.Background(), ctrl.ID, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("upload firmware: %v", err)
	}
	if res.SHA256 != expectedHex || res.Size != int64(len(payload)) {
		t.Fatalf("unexpected upload result: %+v", res)
	}
	if disp.code != ctrl.Code || disp.sha != expectedHex || disp.size != int64(len(payload)) {
		t.Fatalf("unexpected mqtt dispatch: %+v", disp)
	}

	filePath, size, cleanup, err := svc.OpenFirmwareBinary(ctrl.ID)
	if err != nil {
		t.Fatalf("open firmware binary: %v", err)
	}
	if size != int64(len(payload)) {
		t.Fatalf("expected size %d, got %d", len(payload), size)
	}

	// While downloading, a second upload is rejected with 409 conflict
	if _, err := svc.UploadFirmware(context.Background(), ctrl.ID, bytes.NewReader(payload)); !errors.Is(err, controller.ErrFirmwareUpdateInProgress) {
		t.Fatalf("expected ErrFirmwareUpdateInProgress, got %v", err)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("read temp file: %v", err)
	}
	if !bytes.Equal(data, payload) {
		t.Fatalf("temp file content mismatch")
	}

	cleanup(true)

	// After completed download, temp file is removed and OpenFirmwareBinary returns ErrFirmwareNotFound
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Fatalf("expected temp file to be deleted, stat err=%v", err)
	}
	if _, _, _, err := svc.OpenFirmwareBinary(ctrl.ID); !errors.Is(err, controller.ErrFirmwareNotFound) {
		t.Fatalf("expected ErrFirmwareNotFound after cleanup, got %v", err)
	}
}

func TestUploadFirmware_RejectsOfflineAndOversized(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := controller.NewRepository(db)
	svc := controller.NewService(repo, nil, nil, nil, nil)
	ctrl := &controller.Controller{
		ID:       "ctrl-fw-off",
		Code:     "CTL-FW-OFF",
		Name:     "Offline Ctrl",
		Protocol: "mqtt",
		IsOnline: false,
	}
	if err := repo.CreateController(context.Background(), ctrl); err != nil {
		t.Fatalf("create controller: %v", err)
	}
	svc.SetFirmwareDispatcher(&stubFirmwareDispatcher{})

	if _, err := svc.UploadFirmware(context.Background(), ctrl.ID, bytes.NewReader([]byte{0xE9})); !errors.Is(err, controller.ErrControllerOffline) {
		t.Fatalf("expected ErrControllerOffline, got %v", err)
	}

	_ = repo.UpdateOnlineStatus(context.Background(), ctrl.ID, true, "2026-12-17T00:00:00Z")
	oversized := io.MultiReader(
		bytes.NewReader([]byte{0xE9}),
		io.LimitReader(bytes.NewReader(bytes.Repeat([]byte{0}, controller.MaxFirmwareSize+10)), controller.MaxFirmwareSize+10),
	)
	if _, err := svc.UploadFirmware(context.Background(), ctrl.ID, oversized); !errors.Is(err, controller.ErrFirmwareTooLarge) {
		t.Fatalf("expected ErrFirmwareTooLarge, got %v", err)
	}
}
