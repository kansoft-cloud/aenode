package automation

import (
	"context"
	"fmt"
)

type DeviceControlActionHandler struct {
	writer   PointWriter
	resolver DeviceResolver
}

func NewDeviceControlActionHandler(writer PointWriter, resolver DeviceResolver) *DeviceControlActionHandler {
	return &DeviceControlActionHandler{
		writer:   writer,
		resolver: resolver,
	}
}

func (h *DeviceControlActionHandler) Type() string {
	return ActionTypeDeviceControl
}

func (h *DeviceControlActionHandler) Execute(ctx context.Context, action Action, execCtx ExecutionContext) error {
	if h.writer == nil {
		return fmt.Errorf("point writer is not initialized")
	}
	pointID, err := ResolveActionPoint(ctx, h.resolver, action)
	if err != nil {
		return err
	}
	return h.writer.Write(ctx, pointID, action.Value)
}
