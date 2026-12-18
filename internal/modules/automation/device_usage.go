package automation

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

type DeviceUsageChecker struct {
	db *sql.DB
}

func NewDeviceUsageChecker(db *sql.DB) *DeviceUsageChecker {
	return &DeviceUsageChecker{db: db}
}

func (c *DeviceUsageChecker) IsDeviceInUse(ctx context.Context, deviceID string) (bool, error) {
	if c == nil || c.db == nil || deviceID == "" {
		return false, nil
	}
	rules, scenes, err := c.loadAllDefinitions(ctx)
	if err != nil {
		return false, err
	}
	for _, conds := range rules.conditions {
		for _, cond := range conds {
			if strings.EqualFold(cond.Type, ConditionTypeDevice) && cond.TargetID == deviceID {
				return true, nil
			}
		}
	}
	for _, acts := range append(rules.actions, scenes...) {
		for _, act := range acts {
			if strings.EqualFold(act.Type, ActionTypeDeviceControl) && act.TargetID == deviceID {
				return true, nil
			}
			for _, cond := range act.Conditions {
				if strings.EqualFold(cond.Type, ConditionTypeDevice) && cond.TargetID == deviceID {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

func (c *DeviceUsageChecker) IsDevicePointInUse(
	ctx context.Context,
	deviceID, pointID string,
	primaryFeedbackID, primaryCommandID *string,
) (bool, error) {
	if c == nil || c.db == nil || deviceID == "" || pointID == "" {
		return false, nil
	}
	rules, scenes, err := c.loadAllDefinitions(ctx)
	if err != nil {
		return false, err
	}
	isPrimaryFb := primaryFeedbackID != nil && *primaryFeedbackID == pointID
	isPrimaryCmd := primaryCommandID != nil && *primaryCommandID == pointID
	hasFeedback := primaryFeedbackID != nil && *primaryFeedbackID != ""

	checkCond := func(cond Condition) bool {
		if !strings.EqualFold(cond.Type, ConditionTypeDevice) || cond.TargetID != deviceID {
			return false
		}
		if cond.PointID != "" {
			return cond.PointID == pointID
		}
		if isPrimaryFb {
			return true
		}
		return !hasFeedback && isPrimaryCmd
	}

	for _, conds := range rules.conditions {
		for _, cond := range conds {
			if checkCond(cond) {
				return true, nil
			}
		}
	}
	for _, acts := range append(rules.actions, scenes...) {
		for _, act := range acts {
			if strings.EqualFold(act.Type, ActionTypeDeviceControl) && act.TargetID == deviceID {
				if act.PointID != "" {
					if act.PointID == pointID {
						return true, nil
					}
				} else if isPrimaryCmd {
					return true, nil
				}
			}
			for _, cond := range act.Conditions {
				if checkCond(cond) {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

func (c *DeviceUsageChecker) IsDevicePrimaryClearBlocked(
	ctx context.Context,
	deviceID string,
	clearFeedback, clearCommand bool,
	currentFeedbackID, currentCommandID *string,
) (bool, error) {
	if clearFeedback && currentFeedbackID != nil && *currentFeedbackID != "" {
		inUse, err := c.IsDevicePointInUse(ctx, deviceID, *currentFeedbackID, currentFeedbackID, currentCommandID)
		if err != nil || inUse {
			return inUse, err
		}
	}
	if clearCommand && currentCommandID != nil && *currentCommandID != "" {
		inUse, err := c.IsDevicePointInUse(ctx, deviceID, *currentCommandID, currentFeedbackID, currentCommandID)
		if err != nil || inUse {
			return inUse, err
		}
	}
	return false, nil
}

type ruleDefs struct {
	conditions [][]Condition
	actions    [][]Action
}

func (c *DeviceUsageChecker) loadAllDefinitions(ctx context.Context) (ruleDefs, [][]Action, error) {
	var rd ruleDefs
	rows, err := c.db.QueryContext(ctx, "SELECT conditions_json, actions_json FROM rules")
	if err != nil {
		return rd, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cJSON, aJSON string
		if err := rows.Scan(&cJSON, &aJSON); err != nil {
			return rd, nil, err
		}
		var conds []Condition
		if err := json.Unmarshal([]byte(cJSON), &conds); err == nil {
			rd.conditions = append(rd.conditions, conds)
		}
		var acts []Action
		if err := json.Unmarshal([]byte(aJSON), &acts); err == nil {
			rd.actions = append(rd.actions, acts)
		}
	}
	if err := rows.Err(); err != nil {
		return rd, nil, err
	}

	var sceneActs [][]Action
	sRows, err := c.db.QueryContext(ctx, "SELECT actions_json FROM scenes")
	if err != nil {
		return rd, nil, err
	}
	defer sRows.Close()
	for sRows.Next() {
		var aJSON string
		if err := sRows.Scan(&aJSON); err != nil {
			return rd, nil, err
		}
		var acts []Action
		if err := json.Unmarshal([]byte(aJSON), &acts); err == nil {
			sceneActs = append(sceneActs, acts)
		}
	}
	return rd, sceneActs, sRows.Err()
}

type deviceLookupRow struct {
	name              string
	primaryFeedbackID string
	primaryCommandID  string
}

func enrichAutomationRelations(ctx context.Context, db *sql.DB, rules []*Rule, scenes []*Scene) error {
	if db == nil || (len(rules) == 0 && len(scenes) == 0) {
		return nil
	}

	pointIDs := make(map[string]bool)
	sceneIDs := make(map[string]bool)
	deviceIDs := make(map[string]bool)

	collectCond := func(c Condition) {
		if c.TargetID == "" {
			return
		}
		if strings.EqualFold(c.Type, ConditionTypeDevice) {
			deviceIDs[c.TargetID] = true
			if c.PointID != "" {
				pointIDs[c.PointID] = true
			}
		} else if c.Type == "" || strings.EqualFold(c.Type, ConditionTypeIOPoint) {
			pointIDs[c.TargetID] = true
		}
	}
	collectAct := func(a Action) {
		if a.TargetID != "" {
			if strings.EqualFold(a.Type, ActionTypeRunScene) {
				sceneIDs[a.TargetID] = true
			} else if strings.EqualFold(a.Type, ActionTypeIOWrite) {
				pointIDs[a.TargetID] = true
			} else if strings.EqualFold(a.Type, ActionTypeDeviceControl) {
				deviceIDs[a.TargetID] = true
				if a.PointID != "" {
					pointIDs[a.PointID] = true
				}
			}
		}
		for _, cond := range a.Conditions {
			collectCond(cond)
		}
	}

	for _, r := range rules {
		if r == nil {
			continue
		}
		for _, c := range r.Conditions {
			collectCond(c)
		}
		for _, a := range r.Actions {
			collectAct(a)
		}
	}
	for _, s := range scenes {
		if s == nil {
			continue
		}
		for _, a := range s.Actions {
			collectAct(a)
		}
	}

	devices := make(map[string]deviceLookupRow)
	if len(deviceIDs) > 0 {
		placeholders, args := buildInClause(deviceIDs)
		query := fmt.Sprintf(
			"SELECT id, name, COALESCE(primary_feedback_io_point_id, ''), COALESCE(primary_command_io_point_id, '') FROM devices WHERE id IN (%s)",
			placeholders,
		)
		if rows, err := db.QueryContext(ctx, query, args...); err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, name, fbID, cmdID string
				if err := rows.Scan(&id, &name, &fbID, &cmdID); err == nil {
					devices[id] = deviceLookupRow{name: name, primaryFeedbackID: fbID, primaryCommandID: cmdID}
					if fbID != "" {
						pointIDs[fbID] = true
					}
					if cmdID != "" {
						pointIDs[cmdID] = true
					}
				}
			}
		}
	}

	pointMeta := queryPointMetaMap(ctx, db, pointIDs)
	sceneNames := queryNameMap(ctx, db, "scenes", sceneIDs)

	applyCond := func(cond *Condition) {
		if cond.TargetID == "" {
			return
		}
		if strings.EqualFold(cond.Type, ConditionTypeDevice) {
			dev, hasDev := devices[cond.TargetID]
			devName := cond.TargetID
			if hasDev && dev.name != "" {
				devName = dev.name
			}
			cond.Device = &NamedRef{ID: cond.TargetID, Name: devName}
			ptID := cond.PointID
			if ptID == "" && hasDev {
				if dev.primaryFeedbackID != "" {
					ptID = dev.primaryFeedbackID
				} else {
					ptID = dev.primaryCommandID
				}
			}
			if ptID != "" {
				cond.Target = buildPointRef(pointMeta, ptID)
			}
			return
		}
		if cond.Type == "" || strings.EqualFold(cond.Type, ConditionTypeIOPoint) {
			cond.Target = buildPointRef(pointMeta, cond.TargetID)
		}
	}

	applyAct := func(act *Action) {
		if act.TargetID != "" {
			if strings.EqualFold(act.Type, ActionTypeRunScene) {
				name := act.TargetID
				if n, ok := sceneNames[act.TargetID]; ok && n != "" {
					name = n
				}
				act.Scene = &NamedRef{ID: act.TargetID, Name: name}
			} else if strings.EqualFold(act.Type, ActionTypeIOWrite) {
				act.Target = buildPointRef(pointMeta, act.TargetID)
			} else if strings.EqualFold(act.Type, ActionTypeDeviceControl) {
				dev, hasDev := devices[act.TargetID]
				devName := act.TargetID
				if hasDev && dev.name != "" {
					devName = dev.name
				}
				act.Device = &NamedRef{ID: act.TargetID, Name: devName}
				ptID := act.PointID
				if ptID == "" && hasDev {
					ptID = dev.primaryCommandID
				}
				if ptID != "" {
					act.Target = buildPointRef(pointMeta, ptID)
				}
			}
		}
		for j := range act.Conditions {
			applyCond(&act.Conditions[j])
		}
	}

	for _, r := range rules {
		if r == nil {
			continue
		}
		for i := range r.Conditions {
			applyCond(&r.Conditions[i])
		}
		for i := range r.Actions {
			applyAct(&r.Actions[i])
		}
	}
	for _, s := range scenes {
		if s == nil {
			continue
		}
		for i := range s.Actions {
			applyAct(&s.Actions[i])
		}
	}
	return nil
}

func buildInClause(idSet map[string]bool) (string, []any) {
	placeholders := make([]string, 0, len(idSet))
	args := make([]any, 0, len(idSet))
	for id := range idSet {
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	return strings.Join(placeholders, ","), args
}

func buildPointRef(pointMeta map[string]NamedRef, id string) *NamedRef {
	if ref, ok := pointMeta[id]; ok {
		if ref.Name == "" {
			ref.Name = id
		}
		return &ref
	}
	return &NamedRef{ID: id, Name: id}
}

func queryPointMetaMap(ctx context.Context, db *sql.DB, idSet map[string]bool) map[string]NamedRef {
	out := make(map[string]NamedRef)
	if len(idSet) == 0 {
		return out
	}
	placeholders, args := buildInClause(idSet)
	query := fmt.Sprintf(
		"SELECT id, name, COALESCE(role, ''), COALESCE(data_type, ''), COALESCE(unit, ''), COALESCE(config, '') FROM io_points WHERE id IN (%s)",
		placeholders,
	)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var ref NamedRef
		if err := rows.Scan(&ref.ID, &ref.Name, &ref.Role, &ref.DataType, &ref.Unit, &ref.Config); err == nil {
			out[ref.ID] = ref
		}
	}
	return out
}

func queryNameMap(ctx context.Context, db *sql.DB, table string, idSet map[string]bool) map[string]string {
	out := make(map[string]string)
	if len(idSet) == 0 {
		return out
	}
	placeholders, args := buildInClause(idSet)
	query := fmt.Sprintf("SELECT id, name FROM %s WHERE id IN (%s)", table, placeholders)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err == nil {
			out[id] = name
		}
	}
	return out
}
