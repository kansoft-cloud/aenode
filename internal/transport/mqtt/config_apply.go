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

func (b *Broker) DispatchConfigApply(ctx context.Context, controllerCode, configID, sha256Str string) error {
	if strings.TrimSpace(controllerCode) == "" {
		return errors.New("controller code is required")
	}
	if b.server == nil {
		return errors.New("mqtt broker is not running")
	}

	u, _ := uuid.NewV7()
	cmdID := "cfg-" + u.String()

	payload, err := json.Marshal(map[string]any{
		"type":      "config_apply",
		"id":        cmdID,
		"ts":        time.Now().Unix(),
		"config_id": configID,
		"sha256":    sha256Str,
		"payload": map[string]any{
			"config_id": configID,
			"sha256":    sha256Str,
		},
	})
	if err != nil {
		return fmt.Errorf("marshal config_apply command: %w", err)
	}

	ackCh := make(chan ackResult, 1)
	b.pendingAcks.Store(cmdID, ackCh)
	defer b.pendingAcks.Delete(cmdID)

	topic := "c/" + controllerCode + "/cmd"
	if err := b.server.Publish(topic, payload, false, 1); err != nil {
		return fmt.Errorf("publish config_apply command: %w", err)
	}

	select {
	case res := <-ackCh:
		if !res.ok {
			return fmt.Errorf("controller rejected config: %s (%s)", res.msg, res.code)
		}
		return nil
	case <-time.After(8 * time.Second):
		return errors.New("config apply command timed out waiting for controller ack")
	case <-ctx.Done():
		return ctx.Err()
	}
}
