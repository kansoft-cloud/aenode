-- Migration: Revert automation rules from items_json back to flat conditions_json and actions_json
ALTER TABLE rules ADD COLUMN conditions_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE rules ADD COLUMN actions_json TEXT NOT NULL DEFAULT '[]';

UPDATE rules
SET
    conditions_json = COALESCE(json_extract(items_json, '$[0].conditions'), '[]'),
    actions_json = COALESCE(json_extract(items_json, '$[0].actions'), '[]')
WHERE items_json IS NOT NULL AND json_valid(items_json);

ALTER TABLE rules DROP COLUMN items_json;
