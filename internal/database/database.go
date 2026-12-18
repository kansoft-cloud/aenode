package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func Open(dbPath string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	dsn := fmt.Sprintf("%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	db.SetMaxOpenConns(1) // SQLite works best with 1 writer connection in WAL mode
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable foreign_keys: %w", err)
	}

	if err := RunMigrations(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return db, nil
}

func SeedInitialAdmin(db *sql.DB, defaultUsername, defaultPassword string) error {
	username := strings.ToLower(strings.TrimSpace(defaultUsername))
	if username == "" {
		username = "admin"
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count); err != nil {
		return fmt.Errorf("check existing admin: %w", err)
	}
	if count > 0 {
		return nil
	}

	now := time.Now().UTC().Format(time.RFC3339)

	var adminRoleID string
	err := db.QueryRow("SELECT id FROM roles WHERE name = 'Admin'").Scan(&adminRoleID)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("check admin role: %w", err)
	}

	if adminRoleID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate role id: %w", err)
		}
		adminRoleID = id.String()
		_, err = db.Exec(
			`INSERT INTO roles (id, name, description, permissions, is_system, created_at, updated_at)
			 VALUES (?, ?, ?, ?, 1, ?, ?)`,
			adminRoleID, "Admin", "Quản trị viên hệ thống", `{"*":"*"}`, now, now,
		)
		if err != nil {
			return fmt.Errorf("seed admin role: %w", err)
		}
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash default password: %w", err)
	}

	userID, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("generate user id: %w", err)
	}

	_, err = db.Exec(
		`INSERT INTO users (id, username, password_hash, display_name, role_id, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, 'active', ?, ?)`,
		userID.String(), username, string(hashed), "System Admin", adminRoleID, now, now,
	)
	if err != nil {
		return fmt.Errorf("seed admin user: %w", err)
	}

	return nil
}

func GetSetting(db *sql.DB, key string) (string, error) {
	var val string
	err := db.QueryRow("SELECT value FROM settings WHERE key = ?;", key).Scan(&val)
	return val, err
}

func SetSetting(db *sql.DB, key, value string) error {
	_, err := db.Exec("INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value;", key, value)
	return err
}

func GetOrSetSetting(db *sql.DB, key, defaultValue string) (string, error) {
	var val string
	err := db.QueryRow("SELECT value FROM settings WHERE key = ?;", key).Scan(&val)
	if err == nil {
		return val, nil
	}

	_, err = db.Exec("INSERT INTO settings (key, value) VALUES (?, ?);", key, defaultValue)
	if err != nil {
		if readErr := db.QueryRow("SELECT value FROM settings WHERE key = ?;", key).Scan(&val); readErr == nil {
			return val, nil
		}
		return "", fmt.Errorf("set setting %s: %w", key, err)
	}

	return defaultValue, nil
}
