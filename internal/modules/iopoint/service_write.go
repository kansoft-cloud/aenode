package iopoint

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/middleware"
	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
)

func (s *Service) Write(ctx context.Context, id string, val any) error {
	start := time.Now()
	point, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if point.AccessMode != AccessModeReadWrite {
		return ErrNotWritable
	}

	ctrl, err := s.ctrlRepo.GetControllerByID(ctx, point.ControllerID)
	if err != nil {
		return err
	}
	if !ctrl.IsEnabled {
		return ErrControllerDisabled
	}
	if !ctrl.IsOnline {
		return ErrControllerOffline
	}

	if s.dispatcher == nil {
		return errors.New("command dispatcher unavailable")
	}

	currVal, _ := s.store.Get(point.ID)

	// 1. Deduplication: skip MQTT dispatch if value is unchanged (except momentary buttons)
	if point.Role != RoleButtonControl {
		if currVal != nil {
			if isSameValue(currVal, val, point.DataType) {
				return nil
			}
		}
	}

	// 2. In-flight lock per point to prevent flood/duplicate writes
	if _, loaded := s.inFlight.LoadOrStore(point.ID, struct{}{}); loaded {
		return ErrCommandInFlight
	}
	defer s.inFlight.Delete(point.ID)

	var pulseMS uint32
	var resetVal any
	if point.Role == RoleButtonControl {
		pulseMS, resetVal = ParseButtonPulseParams(point.Config, point.DataType, val)
	}

	dispatchVal := ProcessWriteValue(val, point.DataType, point.Config)
	if err := s.dispatcher.DispatchPointWrite(ctx, ctrl.Code, point.Code, point.DataType, dispatchVal, pulseMS, resetVal); err != nil {
		if s.activityRecorder != nil {
			if u := middleware.GetUserFromContext(ctx); u != nil {
				var devID, devName string
				if point.Device != nil {
					devID = point.Device.ID
					devName = point.Device.Name
				}
				errMsg := err.Error()
				errCode := activitylog.ClassifyErrorCode(err)
				_ = s.activityRecorder.Record(ctx, &activitylog.ActivityLog{
					SourceType: activitylog.SourceTypeManual,
					SourceID:   &u.ID,
					SourceName: u.DisplayName,
					ActionType: activitylog.ActionTypePointWrite,
					TargetType: activitylog.TargetTypeIOPoint,
					TargetID:   &point.ID,
					TargetName: &point.Name,
					Details: &activitylog.ActivityDetails{
						User: &activitylog.UserSnapshot{
							ID:          u.ID,
							Username:    u.Username,
							DisplayName: u.DisplayName,
						},
						PreviousValue:  currVal,
						PreviousLabel:  ResolveValueLabel(point.Config, currVal),
						NewValue:       val,
						NewLabel:       ResolveValueLabel(point.Config, val),
						PointCode:      point.Code,
						ControllerName: ctrl.Name,
						DeviceID:       devID,
						DeviceName:     devName,
					},
					Status:       activitylog.StatusFailed,
					ErrorCode:    &errCode,
					ErrorMessage: &errMsg,
					DurationMs:   time.Since(start).Milliseconds(),
					CreatedAt:    time.Now().UTC().Format(time.RFC3339),
				})
			}
		}
		return err
	}

	if s.activityRecorder != nil {
		if u := middleware.GetUserFromContext(ctx); u != nil {
			var devID, devName string
			if point.Device != nil {
				devID = point.Device.ID
				devName = point.Device.Name
			}
			_ = s.activityRecorder.Record(ctx, &activitylog.ActivityLog{
				SourceType: activitylog.SourceTypeManual,
				SourceID:   &u.ID,
				SourceName: u.DisplayName,
				ActionType: activitylog.ActionTypePointWrite,
				TargetType: activitylog.TargetTypeIOPoint,
				TargetID:   &point.ID,
				TargetName: &point.Name,
				Details: &activitylog.ActivityDetails{
					User: &activitylog.UserSnapshot{
						ID:          u.ID,
						Username:    u.Username,
						DisplayName: u.DisplayName,
					},
					PreviousValue:  currVal,
					PreviousLabel:  ResolveValueLabel(point.Config, currVal),
					NewValue:       val,
					NewLabel:       ResolveValueLabel(point.Config, val),
					PointCode:      point.Code,
					ControllerName: ctrl.Name,
					DeviceID:       devID,
					DeviceName:     devName,
				},
				Status:     activitylog.StatusSuccess,
				DurationMs: time.Since(start).Milliseconds(),
				CreatedAt:  time.Now().UTC().Format(time.RFC3339),
			})
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	valStr := fmt.Sprintf("%v", val)
	s.store.SetWithController(point.ID, point.ControllerID, val, now)
	_ = s.repo.UpdateValue(ctx, point.ID, valStr, now)

	s.publishState(point, val, now)

	if pulseMS > 0 && resetVal != nil {
		go func(pt *IOPoint, rVal any, pDuration time.Duration) {
			time.Sleep(pDuration + 1000*time.Millisecond)
			currVal, ok := s.store.Get(pt.ID)
			if ok && !isSameValue(currVal, rVal, pt.DataType) {
				resetNow := time.Now().UTC().Format(time.RFC3339)
				s.store.Set(pt.ID, rVal, resetNow)
				_ = s.repo.UpdateValue(context.Background(), pt.ID, fmt.Sprintf("%v", rVal), resetNow)
				s.publishState(pt, rVal, resetNow)
			}
		}(point, resetVal, time.Duration(pulseMS)*time.Millisecond)
	}

	return nil
}

func (s *Service) SimulateValue(ctx context.Context, id string, val any) error {
	point, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	ctrl, err := s.ctrlRepo.GetControllerByID(ctx, point.ControllerID)
	if err != nil {
		return err
	}
	if !ctrl.IsEnabled {
		return ErrControllerDisabled
	}
	if !ctrl.SimulationMode {
		return ErrSimulationNotEnabled
	}
	if !ctrl.IsOnline {
		return ErrControllerOffline
	}
	if s.simInjector == nil {
		return errors.New("simulation injector unavailable")
	}

	rawVal := ProcessWriteValue(val, point.DataType, point.Config)
	return s.simInjector.DispatchSimulatedPointValue(ctx, ctrl.ID, ctrl.Code, point.Code, rawVal)
}

func isSameValue(curr, target any, dataType string) bool {
	switch dataType {
	case DataTypeBoolean:
		return toBool(curr) == toBool(target)
	case DataTypeInteger:
		v1, ok1 := toInt64(curr)
		v2, ok2 := toInt64(target)
		return ok1 && ok2 && v1 == v2
	case DataTypeFloat:
		f1, ok1 := toFloat(curr)
		f2, ok2 := toFloat(target)
		return ok1 && ok2 && math.Abs(f1-f2) < 1e-6
	default:
		return fmt.Sprintf("%v", curr) == fmt.Sprintf("%v", target)
	}
}

func toInt64(v any) (int64, bool) {
	switch val := v.(type) {
	case int:
		return int64(val), true
	case int64:
		return val, true
	case float64:
		return int64(math.Round(val)), true
	case string:
		i, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
		if err == nil {
			return i, true
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
		if err == nil {
			return int64(math.Round(f)), true
		}
		return 0, false
	default:
		return 0, false
	}
}

func (s *Service) publishState(point *IOPoint, val any, reportedAt string) {
	if s.bus == nil || point == nil {
		return
	}
	payload := map[string]any{
		"point_id":      point.ID,
		"controller_id": point.ControllerID,
		"device_id":     point.DeviceID,
		"code":          point.Code,
		"value":         val,
		"changed":       true,
		"reported_at":   reportedAt,
	}
	s.bus.Publish("iopoint.state", payload)
	s.bus.Publish("iopoint.state."+point.ID, payload)
	if point.ControllerID != "" {
		s.bus.Publish("iopoint.controller."+point.ControllerID, payload)
	}
}
