ALTER TABLE rules ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_rules_display_order ON rules(display_order ASC, id DESC);

ALTER TABLE scenes ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_scenes_display_order ON scenes(display_order ASC, id DESC);

ALTER TABLE io_points ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_io_points_controller_display_order ON io_points(controller_id, display_order ASC, id DESC);
