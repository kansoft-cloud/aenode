ALTER TABLE zones ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_zones_parent_order ON zones(parent_id, display_order, id DESC);
