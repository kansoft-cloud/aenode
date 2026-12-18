package mqtt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (b *Broker) DispatchFirmwareUpdate(_ context.Context, controllerCode, sha256Str string, size int64) error {
	if strings.TrimSpace(controllerCode) == "" {
		return errors.New("controller code is required")
	}
	if b.server == nil {
		return errors.New("mqtt broker is not running")
	}

	u, _ := uuid.NewV7()
	cmdID := "fw-" + u.String()

	payload, err := json.Marshal(map[string]any{
		"type": "firmware_update",
		"id":   cmdID,
		"ts":   time.Now().Unix(),
		"payload": map[string]any{
			"sha":  sha256Str,
			"size": size,
		},
	})
	if err != nil {
		return fmt.Errorf("marshal firmware_update command: %w", err)
	}

	topic := "c/" + controllerCode + "/cmd"
	if err := b.server.Publish(topic, payload, false, 1); err != nil {
		return fmt.Errorf("publish firmware_update command: %w", err)
	}

	return nil
}
