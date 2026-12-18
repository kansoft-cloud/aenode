ALTER TABLE zone_types ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;
ALTER TABLE device_types ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;
ALTER TABLE controller_types ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_zone_types_order ON zone_types(display_order, id DESC);
CREATE INDEX IF NOT EXISTS idx_device_types_order ON device_types(display_order, id DESC);
CREATE INDEX IF NOT EXISTS idx_controller_types_order ON controller_types(display_order, id DESC);
