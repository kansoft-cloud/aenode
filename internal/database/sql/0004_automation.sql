-- Automation Scenes
CREATE TABLE IF NOT EXISTS scenes (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    actions_json TEXT NOT NULL DEFAULT '[]',
    resume_on_reboot INTEGER NOT NULL DEFAULT 0,
    resume_delay_sec INTEGER NOT NULL DEFAULT 60,
    is_running INTEGER NOT NULL DEFAULT 0,
    current_step INTEGER NOT NULL DEFAULT 0,
    started_at TEXT,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_scenes_name ON scenes(name);
CREATE INDEX IF NOT EXISTS idx_scenes_display_order ON scenes(display_order ASC, id DESC);
