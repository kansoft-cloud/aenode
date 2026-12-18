package controller

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

func (r *sqlRepository) GetControllerConfig(ctx context.Context, controllerID string) (*ControllerConfig, error) {
	query := `SELECT id, controller_id, board_profile, config_json, config_sha256, runtime_json, apply_status,
			apply_requested_at, applied_at, apply_error, created_at, updated_at
		FROM controller_configs
		WHERE controller_id = ?
		LIMIT 1;`

	var cfg ControllerConfig
	var sha, runt, reqAt, appAt, appErr sql.NullString

	err := r.db.QueryRowContext(ctx, query, controllerID).Scan(
		&cfg.ID,
		&cfg.ControllerID,
		&cfg.BoardProfile,
		&cfg.ConfigJSON,
		&sha,
		&runt,
		&cfg.ApplyStatus,
		&reqAt,
		&appAt,
		&appErr,
		&cfg.CreatedAt,
		&cfg.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get controller config: %w", err)
	}

	if sha.Valid {
		cfg.ConfigSHA256 = &sha.String
	}
	if runt.Valid {
		cfg.RuntimeJSON = &runt.String
	}
	if reqAt.Valid {
		cfg.ApplyRequestedAt = &reqAt.String
	}
	if appAt.Valid {
		cfg.AppliedAt = &appAt.String
	}
	if appErr.Valid {
		cfg.ApplyError = &appErr.String
	}

	return &cfg, nil
}

func (r *sqlRepository) SaveControllerConfig(ctx context.Context, cfg *ControllerConfig) error {
	query := `INSERT INTO controller_configs (
			id, controller_id, board_profile, config_json, config_sha256, runtime_json, apply_status,
			apply_requested_at, applied_at, apply_error, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(controller_id) DO UPDATE SET
			board_profile = excluded.board_profile,
			config_json = excluded.config_json,
			config_sha256 = excluded.config_sha256,
			runtime_json = excluded.runtime_json,
			apply_status = excluded.apply_status,
			apply_error = NULL,
			updated_at = excluded.updated_at;`

	_, err := r.db.ExecContext(ctx, query,
		cfg.ID,
		cfg.ControllerID,
		cfg.BoardProfile,
		cfg.ConfigJSON,
		cfg.ConfigSHA256,
		cfg.RuntimeJSON,
		cfg.ApplyStatus,
		cfg.ApplyRequestedAt,
		cfg.AppliedAt,
		cfg.ApplyError,
		cfg.CreatedAt,
		cfg.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("save controller config: %w", err)
	}
	return nil
}

func (r *sqlRepository) UpdateControllerConfigApplyStatus(
	ctx context.Context,
	controllerID, status string,
	requestedAt, appliedAt, applyError *string,
) error {
	query := `UPDATE controller_configs SET
			apply_status = ?,
			apply_requested_at = COALESCE(?, apply_requested_at),
			applied_at = COALESCE(?, applied_at),
			apply_error = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE controller_id = ?;`

	_, err := r.db.ExecContext(ctx, query,
		status,
		requestedAt,
		appliedAt,
		applyError,
		controllerID,
	)
	if err != nil {
		return fmt.Errorf("update controller config apply status: %w", err)
	}
	return nil
}

func (r *sqlRepository) UnbindIOPoint(ctx context.Context, controllerID, pointID string) error {
	cfg, err := r.GetControllerConfig(ctx, controllerID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}

	newJSON, modified := unbindPointFromJSON(cfg.ConfigJSON, pointID)
	if !modified {
		return nil
	}

	sum := sha256.Sum256([]byte(newJSON))
	shaStr := hex.EncodeToString(sum[:])
	now := time.Now().UTC().Format(time.RFC3339)

	cfg.ConfigJSON = newJSON
	cfg.ConfigSHA256 = &shaStr
	if compiled, compErr := CompileRuntimeConfig(cfg.BoardProfile, newJSON); compErr == nil && compiled != "" {
		cfg.RuntimeJSON = &compiled
	} else {
		cfg.RuntimeJSON = nil
	}
	cfg.ApplyStatus = "unapplied"
	cfg.UpdatedAt = now

	return r.SaveControllerConfig(ctx, cfg)
}

func unbindPointFromJSON(configJSON, pointID string) (string, bool) {
	if configJSON == "" || pointID == "" {
		return configJSON, false
	}

	var root map[string]any
	if err := json.Unmarshal([]byte(configJSON), &root); err != nil {
		return configJSON, false
	}

	modified := false

	// 1. relays.channels
	if relays, ok := root["relays"].(map[string]any); ok {
		if channels, ok := relays["channels"].([]any); ok {
			for _, ch := range channels {
				if chMap, ok := ch.(map[string]any); ok {
					if pID, ok := chMap["point_id"].(string); ok && pID == pointID {
						delete(chMap, "point_id")
						delete(chMap, "point_code")
						delete(chMap, "point_name")
						modified = true
					}
				}
			}
		}
	}

	// 2. digital_inputs.channels
	if di, ok := root["digital_inputs"].(map[string]any); ok {
		if channels, ok := di["channels"].([]any); ok {
			for _, ch := range channels {
				if chMap, ok := ch.(map[string]any); ok {
					if pID, ok := chMap["point_id"].(string); ok && pID == pointID {
						delete(chMap, "point_id")
						delete(chMap, "point_code")
						delete(chMap, "point_name")
						modified = true
					}
				}
			}
		}
	}

	// 3. rs485_slaves[].registers[]
	if slaves, ok := root["rs485_slaves"].([]any); ok {
		for _, s := range slaves {
			if sMap, ok := s.(map[string]any); ok {
				if regs, ok := sMap["registers"].([]any); ok {
					for _, r := range regs {
						if rMap, ok := r.(map[string]any); ok {
							if pID, ok := rMap["point_id"].(string); ok && pID == pointID {
								delete(rMap, "point_id")
								delete(rMap, "point_code")
								delete(rMap, "point_name")
								modified = true
							}
						}
					}
				}
			}
		}
	}

	// 4. can_signals[]
	if canSignals, ok := root["can_signals"].([]any); ok {
		for _, sig := range canSignals {
			if sigMap, ok := sig.(map[string]any); ok {
				if pID, ok := sigMap["point_id"].(string); ok && pID == pointID {
					delete(sigMap, "point_id")
					delete(sigMap, "point_code")
					delete(sigMap, "point_name")
					modified = true
				}
			}
		}
	}

	// 5. analog_inputs[], analog_outputs[], pulse_counters[], onewire_sensors[]
	for _, key := range []string{"analog_inputs", "analog_outputs", "pulse_counters", "onewire_sensors"} {
		if items, ok := root[key].([]any); ok {
			for _, item := range items {
				if itemMap, ok := item.(map[string]any); ok {
					if pID, ok := itemMap["point_id"].(string); ok && pID == pointID {
						delete(itemMap, "point_id")
						delete(itemMap, "point_code")
						delete(itemMap, "point_name")
						modified = true
					}
				}
			}
		}
	}

	if !modified {
		return configJSON, false
	}

	outBytes, err := json.Marshal(root)
	if err != nil {
		return configJSON, false
	}
	return string(outBytes), true
}
