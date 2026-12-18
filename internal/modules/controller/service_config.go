package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrConfigNotFound    = errors.New("controller config not found")
	ErrConfigEmpty       = errors.New("config json is required")
	ErrBoardRequired     = errors.New("board profile is required")
	ErrInvalidConfig     = errors.New("invalid controller config")
	ErrControllerOffline = errors.New("controller is offline")
)

type ConfigApplyDispatcher interface {
	DispatchConfigApply(ctx context.Context, controllerCode, configID, sha256Str string) error
}

func (s *Service) SetConfigApplyDispatcher(d ConfigApplyDispatcher) {
	s.configApplyDispatcher = d
}

func (s *Service) GetConfig(ctx context.Context, controllerID string) (*ControllerConfig, error) {
	if _, err := s.repo.GetControllerByID(ctx, controllerID); err != nil {
		return nil, err
	}
	cfg, err := s.repo.GetControllerConfig(ctx, controllerID)
	if errors.Is(err, ErrNotFound) {
		return nil, ErrConfigNotFound
	}
	return cfg, err
}

func (s *Service) SaveConfig(ctx context.Context, controllerID string, input SaveControllerConfigInput) (*ControllerConfig, error) {
	if _, err := s.repo.GetControllerByID(ctx, controllerID); err != nil {
		return nil, err
	}

	boardProfile := strings.TrimSpace(input.BoardProfile)
	if boardProfile == "" {
		return nil, ErrBoardRequired
	}
	configJSON := strings.TrimSpace(input.ConfigJSON)
	if configJSON == "" {
		return nil, ErrConfigEmpty
	}

	sum := sha256.Sum256([]byte(configJSON))
	shaStr := hex.EncodeToString(sum[:])
	now := time.Now().UTC().Format(time.RFC3339)

	existing, err := s.repo.GetControllerConfig(ctx, controllerID)
	var configID string
	if err == nil && existing != nil {
		configID = existing.ID
	} else {
		u, _ := uuid.NewV7()
		configID = u.String()
	}

	runtimeJSON, err := CompileRuntimeConfig(boardProfile, configJSON)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}
	var runtimePtr *string
	if runtimeJSON != "" {
		runtimePtr = &runtimeJSON
	}

	cfg := &ControllerConfig{
		ID:           configID,
		ControllerID: controllerID,
		BoardProfile: boardProfile,
		ConfigJSON:   configJSON,
		ConfigSHA256: &shaStr,
		RuntimeJSON:  runtimePtr,
		ApplyStatus:  "unapplied",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.SaveControllerConfig(ctx, cfg); err != nil {
		return nil, err
	}

	return s.repo.GetControllerConfig(ctx, controllerID)
}

func (s *Service) ApplyConfig(ctx context.Context, controllerID string) (*ControllerConfig, error) {
	ctrl, err := s.repo.GetControllerByID(ctx, controllerID)
	if err != nil {
		return nil, err
	}
	if !ctrl.IsOnline {
		return nil, ErrControllerOffline
	}

	cfg, err := s.repo.GetControllerConfig(ctx, controllerID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrConfigNotFound
		}
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_ = s.repo.UpdateControllerConfigApplyStatus(ctx, controllerID, "pending", &now, nil, nil)

	var shaStr string
	if cfg.ConfigSHA256 != nil && *cfg.ConfigSHA256 != "" {
		shaStr = *cfg.ConfigSHA256
	} else {
		sum := sha256.Sum256([]byte(cfg.ConfigJSON))
		shaStr = hex.EncodeToString(sum[:])
	}

	if s.configApplyDispatcher == nil {
		errStr := "config apply dispatcher not configured"
		_ = s.repo.UpdateControllerConfigApplyStatus(ctx, controllerID, "failed", nil, nil, &errStr)
		s.publishConfigStatusEvent(controllerID, "failed", nil, &errStr)
		return nil, fmt.Errorf("%s", errStr)
	}

	dispatchErr := s.configApplyDispatcher.DispatchConfigApply(ctx, ctrl.Code, cfg.ID, shaStr)
	if dispatchErr != nil {
		errStr := dispatchErr.Error()
		_ = s.repo.UpdateControllerConfigApplyStatus(ctx, controllerID, "failed", nil, nil, &errStr)
		s.publishConfigStatusEvent(controllerID, "failed", nil, &errStr)
		return s.repo.GetControllerConfig(ctx, controllerID)
	}

	s.publishConfigStatusEvent(controllerID, "pending", nil, nil)
	s.startApplyWatchdog(controllerID)

	return s.repo.GetControllerConfig(ctx, controllerID)
}

func (s *Service) publishConfigStatusEvent(controllerID, status string, appliedAt, applyError *string) {
	if s.bus == nil {
		return
	}
	s.bus.Publish("controller.config", map[string]any{
		"controller_id": controllerID,
		"apply_status":  status,
		"applied_at":    appliedAt,
		"apply_error":   applyError,
	})
}

func (s *Service) startApplyWatchdog(controllerID string) {
	s.watchdogsMu.Lock()
	defer s.watchdogsMu.Unlock()

	if timer, ok := s.applyWatchdogs[controllerID]; ok {
		timer.Stop()
	}

	s.applyWatchdogs[controllerID] = time.AfterFunc(15*time.Second, func() {
		s.handleApplyTimeout(controllerID)
	})
}

func (s *Service) stopApplyWatchdog(controllerID string) {
	s.watchdogsMu.Lock()
	defer s.watchdogsMu.Unlock()

	if timer, ok := s.applyWatchdogs[controllerID]; ok {
		timer.Stop()
		delete(s.applyWatchdogs, controllerID)
	}
}

func (s *Service) handleApplyTimeout(controllerID string) {
	s.watchdogsMu.Lock()
	delete(s.applyWatchdogs, controllerID)
	s.watchdogsMu.Unlock()

	ctx := context.Background()
	cfg, err := s.repo.GetControllerConfig(ctx, controllerID)
	if err != nil || cfg.ApplyStatus != "pending" {
		return
	}

	errMsg := "apply timed out after 15s"
	_ = s.repo.UpdateControllerConfigApplyStatus(ctx, controllerID, "failed", nil, nil, &errMsg)
	s.publishConfigStatusEvent(controllerID, "failed", nil, &errMsg)
}
