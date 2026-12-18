-- Migration: Unify Trigger into Conditions for Automation Rules
UPDATE rules
SET conditions_json = CASE
    WHEN json_extract(trigger_json, '$.type') = 'schedule' THEN
        json_insert(conditions_json, '$[#]', json_object(
            'type', 'schedule',
            'schedule', json(CASE WHEN json_extract(trigger_json, '$.schedule') IS NOT NULL THEN json_extract(trigger_json, '$.schedule') ELSE '{}' END),
            'value', json_extract(trigger_json, '$.value')
        ))
    WHEN json_extract(trigger_json, '$.type') = 'io_point_change' THEN
        json_insert(conditions_json, '$[#]', json_object(
            'type', 'io_point',
            'target_id', json_extract(trigger_json, '$.target_id'),
            'operator', json_extract(trigger_json, '$.operator'),
            'value', json_extract(trigger_json, '$.value')
        ))
    ELSE conditions_json
END
WHERE trigger_json IS NOT NULL AND json_valid(trigger_json);

ALTER TABLE rules DROP COLUMN trigger_json;
