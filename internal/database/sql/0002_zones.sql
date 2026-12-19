-- Zones
CREATE TABLE IF NOT EXISTS zone_types (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_zone_types_order ON zone_types(display_order, id DESC);

CREATE TABLE IF NOT EXISTS zones (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    type_id TEXT REFERENCES zone_types(id) ON DELETE SET NULL,
    parent_id TEXT REFERENCES zones(id) ON DELETE SET NULL,
    display_order INTEGER NOT NULL DEFAULT 0,
    metadata TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_zones_type_id ON zones(type_id);
CREATE INDEX IF NOT EXISTS idx_zones_parent_id ON zones(parent_id);
CREATE INDEX IF NOT EXISTS idx_zones_parent_order ON zones(parent_id, display_order, id DESC);
