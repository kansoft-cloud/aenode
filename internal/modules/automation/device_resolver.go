package automation

import (
	"context"
	"fmt"
	"strings"
)

type DeviceTargetInfo struct {
	ID                       string
	Name                     string
	IsEnabled                bool
	PrimaryFeedbackIOPointID string
	PrimaryCommandIOPointID  string
}

type DeviceResolver interface {
	GetDeviceTarget(ctx context.Context, deviceID string) (*DeviceTargetInfo, error)
}

func ResolveConditionPoint(ctx context.Context, resolver DeviceResolver, cond Condition) (pointID string, disabled bool, err error) {
	if resolver == nil {
		if strings.TrimSpace(cond.PointID) != "" {
			return cond.PointID, false, nil
		}
		return "", false, fmt.Errorf("device resolver is not initialized")
	}
	dev, err := resolver.GetDeviceTarget(ctx, cond.TargetID)
	if err != nil {
		return "", false, err
	}
	if !dev.IsEnabled {
		return "", true, ErrDeviceDisabled
	}
	if strings.TrimSpace(cond.PointID) != "" {
		return cond.PointID, false, nil
	}
	if dev.PrimaryFeedbackIOPointID != "" {
		return dev.PrimaryFeedbackIOPointID, false, nil
	}
	if dev.PrimaryCommandIOPointID != "" {
		return dev.PrimaryCommandIOPointID, false, nil
	}
	return "", false, ErrDevicePointUnresolved
}

func ResolveConditionPointForIndex(ctx context.Context, resolver DeviceResolver, cond Condition) (string, error) {
	if strings.TrimSpace(cond.PointID) != "" {
		return cond.PointID, nil
	}
	if resolver == nil {
		return "", fmt.Errorf("device resolver is not initialized")
	}
	dev, err := resolver.GetDeviceTarget(ctx, cond.TargetID)
	if err != nil {
		return "", err
	}
	if dev.PrimaryFeedbackIOPointID != "" {
		return dev.PrimaryFeedbackIOPointID, nil
	}
	if dev.PrimaryCommandIOPointID != "" {
		return dev.PrimaryCommandIOPointID, nil
	}
	return "", ErrDevicePointUnresolved
}

func ResolveActionPoint(ctx context.Context, resolver DeviceResolver, act Action) (string, error) {
	if resolver == nil {
		return "", fmt.Errorf("device resolver is not initialized")
	}
	dev, err := resolver.GetDeviceTarget(ctx, act.TargetID)
	if err != nil {
		return "", err
	}
	if !dev.IsEnabled {
		return "", ErrDeviceDisabled
	}
	if strings.TrimSpace(act.PointID) != "" {
		return act.PointID, nil
	}
	if dev.PrimaryCommandIOPointID != "" {
		return dev.PrimaryCommandIOPointID, nil
	}
	return "", ErrDevicePointUnresolved
}

func FormatDeviceTargetName(device, target *NamedRef, fallbackID string) string {
	devName := ""
	if device != nil {
		devName = strings.TrimSpace(device.Name)
	}
	ptName := ""
	if target != nil {
		ptName = strings.TrimSpace(target.Name)
	}
	if devName != "" && ptName != "" {
		return devName + " · " + ptName
	}
	if devName != "" {
		return devName
	}
	if ptName != "" {
		return ptName
	}
	return fallbackID
}
