package controller

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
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
	return upsertControllerConfig(ctx, r.db, cfg)
}

type configExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func upsertControllerConfig(ctx context.Context, exec configExecer, cfg *ControllerConfig) error {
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

	_, err := exec.ExecContext(ctx, query,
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

type autoPointCandidate struct {
	chMap      map[string]any
	name       string
	role       string
	dataType   string
	accessMode string
}

var ioCodeDigitsRegex = regexp.MustCompile(`^IO-(\d+)$`)

func jsonStr(v any) string {
	s, _ := v.(string)
	return s
}

func jsonNumInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	default:
		return 0
	}
}

func collectAutoPointCandidates(root map[string]any) []autoPointCandidate {
	var out []autoPointCandidate
	add := func(chMap map[string]any, role, dataType, accessMode, fallbackName string) {
		autoCreate, _ := chMap["auto_create_point"].(bool)
		if !autoCreate || strings.TrimSpace(jsonStr(chMap["point_id"])) != "" {
			return
		}
		name := strings.TrimSpace(jsonStr(chMap["point_name"]))
		if name == "" {
			name = strings.TrimSpace(fallbackName)
		}
		if name == "" {
			return
		}
		out = append(out, autoPointCandidate{
			chMap:      chMap,
			name:       name,
			role:       role,
			dataType:   dataType,
			accessMode: accessMode,
		})
	}

	if relays, ok := root["relays"].(map[string]any); ok {
		if channels, ok := relays["channels"].([]any); ok {
			for i, ch := range channels {
				if chMap, ok := ch.(map[string]any); ok {
					add(chMap, "switch_control", "boolean", "read_write", fmt.Sprintf("Relay %d", i+1))
				}
			}
		}
	}
	if di, ok := root["digital_inputs"].(map[string]any); ok {
		if channels, ok := di["channels"].([]any); ok {
			for i, ch := range channels {
				if chMap, ok := ch.(map[string]any); ok {
					add(chMap, "status", "boolean", "read", fmt.Sprintf("DI %d", i+1))
				}
			}
		}
	}
	if slaves, ok := root["rs485_slaves"].([]any); ok {
		for _, s := range slaves {
			sMap, ok := s.(map[string]any)
			if !ok {
				continue
			}
			slaveName := strings.TrimSpace(jsonStr(sMap["name"]))
			regs, ok := sMap["registers"].([]any)
			if !ok {
				continue
			}
			for _, reg := range regs {
				rMap, ok := reg.(map[string]any)
				if !ok {
					continue
				}
				fc := jsonNumInt(rMap["function_code"])
				isWrite := fc == 5 || fc == 6 || fc == 16
				dtRaw := jsonStr(rMap["data_type"])
				dt := "integer"
				if dtRaw == "bool" {
					dt = "boolean"
				} else if strings.Contains(dtRaw, "float") {
					dt = "float"
				}
				role := "sensor"
				if dt == "boolean" {
					if isWrite {
						role = "switch_control"
					} else {
						role = "status"
					}
				}
				accessMode := "read"
				if isWrite {
					accessMode = "read_write"
				}
				addr := jsonNumInt(rMap["address"])
				add(rMap, role, dt, accessMode, fmt.Sprintf("%s %d", slaveName, addr))
			}
		}
	}
	if canSignals, ok := root["can_signals"].([]any); ok {
		for i, sig := range canSignals {
			if sigMap, ok := sig.(map[string]any); ok {
				isTx := jsonStr(sigMap["direction"]) == "tx"
				role := "sensor"
				accessMode := "read"
				if isTx {
					role = "level_control"
					accessMode = "read_write"
				}
				fallback := strings.TrimSpace(jsonStr(sigMap["name"]))
				if fallback == "" {
					fallback = fmt.Sprintf("Signal %d", i+1)
				}
				add(sigMap, role, "float", accessMode, fallback)
			}
		}
	}
	type sliceSpec struct {
		key        string
		role       string
		accessMode string
		prefix     string
	}
	for _, spec := range []sliceSpec{
		{"analog_inputs", "sensor", "read", "AI"},
		{"analog_outputs", "level_control", "read_write", "AO"},
		{"pulse_counters", "sensor", "read", "PCNT"},
		{"onewire_sensors", "sensor", "read", "DS18B20"},
	} {
		if items, ok := root[spec.key].([]any); ok {
			for i, item := range items {
				if itemMap, ok := item.(map[string]any); ok {
					fallback := strings.TrimSpace(jsonStr(itemMap["name"]))
					if fallback == "" {
						fallback = fmt.Sprintf("%s %d", spec.prefix, i+1)
					}
					add(itemMap, spec.role, "float", spec.accessMode, fallback)
				}
			}
		}
	}
	return out
}

func (r *sqlRepository) SaveControllerConfigWithAutoPoints(
	ctx context.Context,
	cfg *ControllerConfig,
	compileFn func(boardProfile, configJSON string) (string, error),
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin save config tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var root map[string]any
	if err := json.Unmarshal([]byte(cfg.ConfigJSON), &root); err == nil && root != nil {
		candidates := collectAutoPointCandidates(root)
		if len(candidates) > 0 {
			rows, err := tx.QueryContext(ctx, `SELECT code FROM io_points WHERE controller_id = ?`, cfg.ControllerID)
			if err != nil {
				return fmt.Errorf("query existing io point codes: %w", err)
			}
			usedCodes := make(map[string]struct{})
			maxNum := 0
			for rows.Next() {
				var code string
				if scanErr := rows.Scan(&code); scanErr != nil {
					continue
				}
				usedCodes[strings.ToLower(code)] = struct{}{}
				if matches := ioCodeDigitsRegex.FindStringSubmatch(code); len(matches) == 2 {
					if num, convErr := strconv.Atoi(matches[1]); convErr == nil && num > maxNum {
						maxNum = num
					}
				}
			}
			_ = rows.Close()
			if err := rows.Err(); err != nil {
				return fmt.Errorf("iterate existing io point codes: %w", err)
			}

			var nextOrder int
			if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(display_order), -1) + 1 FROM io_points WHERE controller_id = ?`, cfg.ControllerID).Scan(&nextOrder); err != nil {
				return fmt.Errorf("query next display order: %w", err)
			}

			insertPointQuery := `
				INSERT INTO io_points (id, controller_id, device_id, code, name, role, data_type, access_mode, unit, last_value, last_seen_at, config, display_order, created_at, updated_at)
				VALUES (?, ?, NULL, ?, ?, ?, ?, ?, NULL, NULL, NULL, '{}', ?, ?, ?)
			`
			for _, c := range candidates {
				var candidateCode string
				for {
					maxNum++
					candidateCode = fmt.Sprintf("IO-%03d", maxNum)
					if _, exists := usedCodes[strings.ToLower(candidateCode)]; !exists {
						usedCodes[strings.ToLower(candidateCode)] = struct{}{}
						break
					}
				}
				id, err := uuid.NewV7()
				if err != nil {
					return fmt.Errorf("generate io point id: %w", err)
				}
				if _, err := tx.ExecContext(ctx, insertPointQuery,
					id.String(),
					cfg.ControllerID,
					candidateCode,
					c.name,
					c.role,
					c.dataType,
					c.accessMode,
					nextOrder,
					cfg.UpdatedAt,
					cfg.UpdatedAt,
				); err != nil {
					return fmt.Errorf("insert auto io point %s: %w", candidateCode, err)
				}
				nextOrder++
				c.chMap["point_id"] = id.String()
				c.chMap["point_code"] = candidateCode
				c.chMap["point_name"] = c.name
				c.chMap["auto_create_point"] = false
			}

			hydratedBytes, err := json.Marshal(root)
			if err != nil {
				return fmt.Errorf("marshal hydrated config: %w", err)
			}
			cfg.ConfigJSON = string(hydratedBytes)
			sum := sha256.Sum256([]byte(cfg.ConfigJSON))
			shaStr := hex.EncodeToString(sum[:])
			cfg.ConfigSHA256 = &shaStr
		}
	}

	if compileFn != nil {
		runtimeJSON, err := compileFn(cfg.BoardProfile, cfg.ConfigJSON)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
		}
		if runtimeJSON != "" {
			cfg.RuntimeJSON = &runtimeJSON
		}
	}

	if err := upsertControllerConfig(ctx, tx, cfg); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit save config tx: %w", err)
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
