-- Controllers
CREATE TABLE IF NOT EXISTS controller_types (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_controller_types_order ON controller_types(display_order, id DESC);

CREATE TABLE IF NOT EXISTS controllers (
    id TEXT PRIMARY KEY,
    code TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    type_id TEXT REFERENCES controller_types(id) ON DELETE SET NULL,
    zone_id TEXT REFERENCES zones(id) ON DELETE SET NULL,
    protocol TEXT NOT NULL DEFAULT 'mqtt',
    is_enabled INTEGER NOT NULL DEFAULT 1,
    is_online INTEGER NOT NULL DEFAULT 0,
    display_order INTEGER NOT NULL DEFAULT 0,
    metadata TEXT,
    last_seen_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_controllers_code ON controllers(code);
CREATE INDEX IF NOT EXISTS idx_controllers_type_id ON controllers(type_id);
CREATE INDEX IF NOT EXISTS idx_controllers_zone_id ON controllers(zone_id);
CREATE INDEX IF NOT EXISTS idx_controllers_display_order ON controllers(display_order ASC, id DESC);

CREATE TABLE IF NOT EXISTS controller_connections (
    id TEXT PRIMARY KEY,
    controller_id TEXT NOT NULL REFERENCES controllers(id) ON DELETE CASCADE,
    protocol TEXT NOT NULL DEFAULT 'mqtt',
    device_id TEXT,
    endpoint TEXT,
    credentials TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    paired_at TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_controller_connections_controller_id ON controller_connections(controller_id);
CREATE INDEX IF NOT EXISTS idx_controller_connections_device_id ON controller_connections(device_id);
CREATE INDEX IF NOT EXISTS idx_controller_connections_status ON controller_connections(status);

CREATE TABLE IF NOT EXISTS controller_configs (
    id TEXT PRIMARY KEY,
    controller_id TEXT NOT NULL REFERENCES controllers(id) ON DELETE CASCADE,
    board_profile TEXT NOT NULL,
    config_json TEXT NOT NULL,
    runtime_json TEXT,
    config_sha256 TEXT,
    apply_status TEXT NOT NULL DEFAULT 'unapplied',
    apply_requested_at TEXT,
    applied_at TEXT,
    apply_error TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_controller_configs_controller_id ON controller_configs(controller_id);

-- Device Types
CREATE TABLE IF NOT EXISTS device_types (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_device_types_order ON device_types(display_order, id DESC);

-- Devices
CREATE TABLE IF NOT EXISTS devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    type_id TEXT REFERENCES device_types(id) ON DELETE SET NULL,
    zone_id TEXT REFERENCES zones(id) ON DELETE SET NULL,
    is_enabled INTEGER NOT NULL DEFAULT 1,
    display_order INTEGER NOT NULL DEFAULT 0,
    primary_feedback_io_point_id TEXT,
    primary_command_io_point_id TEXT,
    metadata TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_devices_type_id ON devices(type_id);
CREATE INDEX IF NOT EXISTS idx_devices_zone_id ON devices(zone_id);
CREATE INDEX IF NOT EXISTS idx_devices_primary_command ON devices(primary_command_io_point_id);
CREATE INDEX IF NOT EXISTS idx_devices_primary_feedback ON devices(primary_feedback_io_point_id);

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
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_io_points_ctrl_code ON io_points(controller_id, LOWER(code));
CREATE INDEX IF NOT EXISTS idx_io_points_controller_id ON io_points(controller_id);
CREATE INDEX IF NOT EXISTS idx_io_points_device_id ON io_points(device_id);
CREATE INDEX IF NOT EXISTS idx_io_points_controller_display_order ON io_points(controller_id, display_order ASC, id DESC);

-- Trigger to clean up devices' primary IO point references when an IO point is deleted
CREATE TRIGGER IF NOT EXISTS trg_io_points_on_delete_devices_primary_points
AFTER DELETE ON io_points
FOR EACH ROW
BEGIN
    UPDATE devices SET primary_command_io_point_id = NULL WHERE primary_command_io_point_id = OLD.id;
    UPDATE devices SET primary_feedback_io_point_id = NULL WHERE primary_feedback_io_point_id = OLD.id;
END;
