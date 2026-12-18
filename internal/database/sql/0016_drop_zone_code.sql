DROP INDEX IF EXISTS idx_zones_code;

CREATE TABLE zones_new (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    type_id TEXT REFERENCES zone_types(id) ON DELETE SET NULL,
    parent_id TEXT REFERENCES zones(id) ON DELETE SET NULL,
    metadata TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

INSERT INTO zones_new (id, name, description, type_id, parent_id, metadata, created_at, updated_at)
SELECT id, name, description, type_id, parent_id, metadata, created_at, updated_at FROM zones;

DROP TABLE zones;
ALTER TABLE zones_new RENAME TO zones;

CREATE INDEX IF NOT EXISTS idx_zones_type_id ON zones(type_id);
CREATE INDEX IF NOT EXISTS idx_zones_parent_id ON zones(parent_id);
