package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/discovery"
)

type RuntimeSyncRequest struct {
	FirmwareVersion string  `json:"firmware_version"`
	IPAddress       string  `json:"ip_address"`
	ConfigSHA256    *string `json:"config_sha256,omitempty"`
}

type RuntimeSyncResponse struct {
	ServerTimeUnix int64          `json:"server_time_unix"`
	Workspace      map[string]any `json:"workspace"`
	Controller     map[string]any `json:"controller"`
	MQTT           map[string]any `json:"mqtt"`
}

type RuntimeConfigCurrentResponse struct {
	ServerTimeUnix int64          `json:"server_time_unix"`
	RuntimeConfig  map[string]any `json:"runtime_config"`
}

type RuntimeApplyResultRequest struct {
	Status        string `json:"status"`
	FailureReason string `json:"failure_reason,omitempty"`
	ConfigSHA256  string `json:"config_sha256,omitempty"`
}

func (s *Service) SyncRuntimeConfig(ctx context.Context, controllerID string, req RuntimeSyncRequest, remoteIP net.IP) (*RuntimeSyncResponse, error) {
	ctrl, err := s.repo.GetControllerByID(ctx, controllerID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrControllerNotFound
		}
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_ = s.repo.UpdateOnlineStatus(ctx, ctrl.ID, true, now)

	if req.FirmwareVersion != "" || req.IPAddress != "" {
		metaMap := make(map[string]any)
		if ctrl.Metadata != nil && *ctrl.Metadata != "" {
			_ = json.Unmarshal([]byte(*ctrl.Metadata), &metaMap)
		}
		if req.FirmwareVersion != "" {
			metaMap["firmware"] = req.FirmwareVersion
		}
		if req.IPAddress != "" {
			metaMap["ip"] = req.IPAddress
		}
		metaBytes, _ := json.Marshal(metaMap)
		metaStr := string(metaBytes)
		ctrl.Metadata = &metaStr
		ctrl.UpdatedAt = now
		_ = s.repo.UpdateController(ctx, ctrl)
	}

	brokerURL := s.mqttBrokerURL
	if brokerURL == "" {
		advertisedIP := discovery.SelectAdvertisedIP(remoteIP)
		brokerURL = fmt.Sprintf("tcp://%s:1883", advertisedIP)
	}

	resp := &RuntimeSyncResponse{
		ServerTimeUnix: time.Now().UTC().Unix(),
		Workspace: map[string]any{
			"code": "default",
		},
		Controller: map[string]any{
			"id":   ctrl.ID,
			"code": ctrl.Code,
		},
		MQTT: map[string]any{
			"broker_url": brokerURL,
			"port":       1883,
			"client_id":  ctrl.Code,
			"username":   ctrl.Code,
		},
	}
	return resp, nil
}

func (s *Service) GetRuntimeConfigCurrent(ctx context.Context, controllerID string) (*RuntimeConfigCurrentResponse, error) {
	if _, err := s.repo.GetControllerByID(ctx, controllerID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrControllerNotFound
		}
		return nil, err
	}

	cfg, err := s.repo.GetControllerConfig(ctx, controllerID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrConfigNotFound
		}
		return nil, err
	}

	var shaStr string
	if cfg.ConfigSHA256 != nil && *cfg.ConfigSHA256 != "" {
		shaStr = *cfg.ConfigSHA256
	} else {
		sum := sha256.Sum256([]byte(cfg.ConfigJSON))
		shaStr = hex.EncodeToString(sum[:])
	}

	var runtimeJSON string
	if cfg.RuntimeJSON != nil && *cfg.RuntimeJSON != "" {
		runtimeJSON = *cfg.RuntimeJSON
	} else {
		compiled, compErr := CompileRuntimeConfig(cfg.BoardProfile, cfg.ConfigJSON)
		if compErr != nil {
			return nil, fmt.Errorf("compile runtime config: %w", compErr)
		}
		runtimeJSON = compiled
	}

	var runtimeObj any
	if err := json.Unmarshal([]byte(runtimeJSON), &runtimeObj); err != nil {
		return nil, fmt.Errorf("unmarshal runtime json: %w", err)
	}

	resp := &RuntimeConfigCurrentResponse{
		ServerTimeUnix: time.Now().UTC().Unix(),
		RuntimeConfig: map[string]any{
			"yaml_sha256": shaStr,
			"runtime":     runtimeObj,
		},
	}
	return resp, nil
}

func (s *Service) ReportRuntimeConfigApplyResult(ctx context.Context, controllerID string, req RuntimeApplyResultRequest) error {
	if _, err := s.repo.GetControllerByID(ctx, controllerID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrControllerNotFound
		}
		return err
	}

	if reqSHA := strings.TrimSpace(req.ConfigSHA256); reqSHA != "" {
		if cfg, cfgErr := s.repo.GetControllerConfig(ctx, controllerID); cfgErr == nil && cfg != nil && cfg.ConfigSHA256 != nil && *cfg.ConfigSHA256 != "" && *cfg.ConfigSHA256 != reqSHA {
			return nil
		}
	}

	s.stopApplyWatchdog(controllerID)

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != "applied" && status != "failed" {
		return fmt.Errorf("invalid apply status: %s", req.Status)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if status == "applied" {
		_ = s.repo.UpdateControllerConfigApplyStatus(ctx, controllerID, "applied", nil, &now, nil)
		s.publishConfigStatusEvent(controllerID, "applied", &now, nil)
	} else {
		errStr := req.FailureReason
		if errStr == "" {
			errStr = "controller reported apply failure"
		}
		_ = s.repo.UpdateControllerConfigApplyStatus(ctx, controllerID, "failed", nil, nil, &errStr)
		s.publishConfigStatusEvent(controllerID, "failed", nil, &errStr)
	}
	return nil
}
