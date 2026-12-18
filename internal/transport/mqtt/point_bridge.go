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

type PointIngester interface {
	IngestData(ctx context.Context, controllerID string, pointsData map[string]any, reportedAt string)
}

type ackResult struct {
	ok   bool
	code string
	msg  string
}

func (b *Broker) SetPointIngester(ingester PointIngester) {
	b.pointIngester = ingester
}

func (b *Broker) DispatchPointWrite(ctx context.Context, controllerCode, pointCode, dataType string, value any, pulseMS uint32, resetVal any) error {
	if strings.TrimSpace(controllerCode) == "" {
		return errors.New("controller code is required")
	}
	if strings.TrimSpace(pointCode) == "" {
		return errors.New("point code is required")
	}
	if b.server == nil {
		return errors.New("mqtt broker is not running")
	}

	u, _ := uuid.NewV7()
	cmdID := "pw-" + u.String()

	cmdPayload := map[string]any{
		"set": map[string]any{
			pointCode: value,
		},
	}
	if pulseMS > 0 {
		cmdPayload["pulse_ms"] = map[string]any{
			pointCode: pulseMS,
		}
		if resetVal != nil {
			cmdPayload["reset"] = map[string]any{
				pointCode: resetVal,
			}
		}
	}

	payload, err := json.Marshal(map[string]any{
		"type":    "point_write",
		"id":      cmdID,
		"ts":      time.Now().Unix(),
		"payload": cmdPayload,
	})
	if err != nil {
		return fmt.Errorf("marshal command: %w", err)
	}

	ackCh := make(chan ackResult, 1)
	b.pendingAcks.Store(cmdID, ackCh)
	defer b.pendingAcks.Delete(cmdID)

	topic := "c/" + controllerCode + "/cmd"
	if err := b.server.Publish(topic, payload, false, 1); err != nil {
		return fmt.Errorf("publish command: %w", err)
	}

	select {
	case res := <-ackCh:
		if !res.ok {
			return fmt.Errorf("controller rejected point write: %s (%s)", res.msg, res.code)
		}
		return nil
	case <-time.After(3 * time.Second):
		return errors.New("point write command timed out waiting for controller ack")
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *Broker) DispatchSetTestMode(ctx context.Context, controllerCode string, enabled bool) error {
	if strings.TrimSpace(controllerCode) == "" {
		return errors.New("controller code is required")
	}
	if b.server == nil {
		return errors.New("mqtt broker is not running")
	}

	u, _ := uuid.NewV7()
	cmdID := "stm-" + u.String()

	payload, err := json.Marshal(map[string]any{
		"type": "set_test_mode",
		"id":   cmdID,
		"ts":   time.Now().Unix(),
		"payload": map[string]any{
			"enabled": enabled,
		},
	})
	if err != nil {
		return fmt.Errorf("marshal set_test_mode command: %w", err)
	}

	topic := "c/" + controllerCode + "/cmd"
	return b.server.Publish(topic, payload, false, 1)
}

func extractPointsData(payload []byte) map[string]any {
	if len(payload) == 0 {
		return nil
	}
	var raw struct {
		Points map[string]any `json:"p"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil
	}
	return raw.Points
}

func parseLWTOnline(payload []byte) bool {
	if len(payload) == 0 {
		return false
	}
	var raw struct {
		On any `json:"on"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		return false
	}
	switch v := raw.On.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case int:
		return v != 0
	default:
		return false
	}
}
