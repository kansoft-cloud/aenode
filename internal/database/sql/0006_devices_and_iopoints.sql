-- Device Types
CREATE TABLE IF NOT EXISTS device_types (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- Devices
CREATE TABLE IF NOT EXISTS devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    type_id TEXT REFERENCES device_types(id) ON DELETE SET NULL,
    zone_id TEXT REFERENCES zones(id) ON DELETE SET NULL,
    is_enabled INTEGER NOT NULL DEFAULT 1,
    display_order INTEGER NOT NULL DEFAULT 0,
    mode TEXT NOT NULL DEFAULT 'manual',
    primary_feedback_io_point_id TEXT,
    primary_command_io_point_id TEXT,
    metadata TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_devices_type_id ON devices(type_id);
CREATE INDEX IF NOT EXISTS idx_devices_zone_id ON devices(zone_id);

-- IO Points
CREATE TABLE IF NOT EXISTS io_points (
    id TEXT PRIMARY KEY,
    controller_id TEXT NOT NULL REFERENCES controllers(id) ON DELETE CASCADE,
    device_id TEXT REFERENCES devices(id) ON DELETE SET NULL,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    role TEXT NOT NULL,
    data_type TEXT NOT NULL DEFAULT 'boolean',
    access_mode TEXT NOT NULL DEFAULT 'read',
    unit TEXT,
    last_value TEXT,
    last_seen_at TEXT,
    config TEXT DEFAULT '{}',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_io_points_ctrl_code ON io_points(controller_id, LOWER(code));
CREATE INDEX IF NOT EXISTS idx_io_points_controller_id ON io_points(controller_id);
CREATE INDEX IF NOT EXISTS idx_io_points_device_id ON io_points(device_id);
