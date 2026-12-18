ALTER TABLE controllers ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_controllers_display_order ON controllers(display_order ASC, id DESC);
