CREATE TABLE IF NOT EXISTS controller_configs (
    id TEXT PRIMARY KEY,
    controller_id TEXT NOT NULL REFERENCES controllers(id) ON DELETE CASCADE,
    board_profile TEXT NOT NULL,
    config_json TEXT NOT NULL,
    config_sha256 TEXT,
    apply_status TEXT NOT NULL DEFAULT 'unapplied',
    apply_requested_at TEXT,
    applied_at TEXT,
    apply_error TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_controller_configs_controller_id ON controller_configs(controller_id);
