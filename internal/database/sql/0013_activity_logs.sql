-- Activity Logs
CREATE TABLE IF NOT EXISTS activity_logs (
    id TEXT PRIMARY KEY,
    source_type TEXT NOT NULL,          -- 'manual' | 'automation_rule' | 'scene'
    source_id TEXT,                     -- user_id | rule_id | scene_id
    source_name TEXT NOT NULL,          -- User name / rule name / scene name
    action_type TEXT NOT NULL,          -- 'point_write' | 'rule_fire' | 'scene_execute'
    target_type TEXT NOT NULL,          -- 'io_point' | 'device' | 'rule' | 'scene'
    target_id TEXT,                     -- point_id | device_id | rule_id | scene_id
    target_name TEXT,                   -- snapshot of target name
    details TEXT NOT NULL DEFAULT '{}', -- JSON: user snapshot, conditions snapshot, actions snapshot
    status TEXT NOT NULL,               -- 'success' | 'failed' | 'skipped'
    error_message TEXT,
    duration_ms INTEGER DEFAULT 0,
    created_at TEXT NOT NULL            -- RFC3339 UTC
);

CREATE INDEX IF NOT EXISTS idx_activity_logs_created_at ON activity_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_activity_logs_source ON activity_logs(source_type, source_id);
CREATE INDEX IF NOT EXISTS idx_activity_logs_target ON activity_logs(target_type, target_id);
