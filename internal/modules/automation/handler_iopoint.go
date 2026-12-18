package automation

import (
	"context"
	"fmt"
)

type PointWriter interface {
	Write(ctx context.Context, id string, val any) error
}

type IOWriteActionHandler struct {
	writer PointWriter
}

func NewIOWriteActionHandler(writer PointWriter) *IOWriteActionHandler {
	return &IOWriteActionHandler{
		writer: writer,
	}
}

func (h *IOWriteActionHandler) Type() string {
	return ActionTypeIOWrite
}

func (h *IOWriteActionHandler) Execute(ctx context.Context, action Action, execCtx ExecutionContext) error {
	if h.writer == nil {
		return fmt.Errorf("point writer is not initialized")
	}
	return h.writer.Write(ctx, action.TargetID, action.Value)
}
