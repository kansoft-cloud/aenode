-- Roles and Users
CREATE TABLE IF NOT EXISTS roles (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    permissions TEXT NOT NULL DEFAULT '{}',
    is_system INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    display_name TEXT NOT NULL,
    role_id TEXT NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_users_role_id ON users(role_id);

-- Settings
CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

-- Zones
CREATE TABLE IF NOT EXISTS zone_types (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS zones (
    id TEXT PRIMARY KEY,
    code TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    type_id TEXT REFERENCES zone_types(id) ON DELETE SET NULL,
    parent_id TEXT REFERENCES zones(id) ON DELETE SET NULL,
    metadata TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_zones_code ON zones(code);
CREATE INDEX IF NOT EXISTS idx_zones_type_id ON zones(type_id);
CREATE INDEX IF NOT EXISTS idx_zones_parent_id ON zones(parent_id);

-- Controllers
CREATE TABLE IF NOT EXISTS controller_types (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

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
    metadata TEXT,
    last_seen_at TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_controllers_code ON controllers(code);
CREATE INDEX IF NOT EXISTS idx_controllers_type_id ON controllers(type_id);
CREATE INDEX IF NOT EXISTS idx_controllers_zone_id ON controllers(zone_id);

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
