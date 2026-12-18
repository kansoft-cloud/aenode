-- Migration: Convert automation rules from flat conditions/actions to items array
ALTER TABLE rules ADD COLUMN items_json TEXT NOT NULL DEFAULT '[]';

UPDATE rules
SET items_json = json_array(
    json_object(
        'id', id || '-item-1',
        'name', '',
        'is_enabled', json('true'),
        'conditions', json(CASE WHEN conditions_json IS NOT NULL AND json_valid(conditions_json) THEN conditions_json ELSE '[]' END),
        'actions', json(CASE WHEN actions_json IS NOT NULL AND json_valid(actions_json) THEN actions_json ELSE '[]' END)
    )
);

ALTER TABLE rules DROP COLUMN conditions_json;
ALTER TABLE rules DROP COLUMN actions_json;
