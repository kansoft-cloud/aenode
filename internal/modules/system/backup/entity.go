package backup

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrCloudNotLinked       = errors.New("backup_cloud_not_linked")
	ErrUploadInProgress     = errors.New("backup_upload_in_progress")
	ErrBackupNotAllowed     = errors.New("backup_not_allowed")
	ErrBackupSizeExceeded   = errors.New("backup_size_exceeded")
	ErrBackupCooldown       = errors.New("backup_cooldown_active")
	ErrBackupTooManyUploads = errors.New("backup_too_many_uploads")
	ErrCloudUnreachable     = errors.New("backup_cloud_unreachable")
)

type CloudBackupError struct {
	Err           error
	Code          string
	Message       string
	RetryAfterSec int
	MaxSizeBytes  int64
	ActualBytes   int64
}

func (e *CloudBackupError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Code
}

func (e *CloudBackupError) Unwrap() error {
	return e.Err
}

func FormatCloudSizeError(actualBytes, maxSizeBytes int64) string {
	actualMB := float64(actualBytes) / (1024 * 1024)
	maxMB := float64(maxSizeBytes) / (1024 * 1024)
	return fmt.Sprintf("Snapshot size %.1f MB exceeds plan limit (%.0f MB)", actualMB, maxMB)
}

type ExportResult struct {
	FileName            string    `json:"file_name"`
	SizeBytes           int64     `json:"size_bytes"`
	CompressedSizeBytes int64     `json:"compressed_size_bytes"`
	SHA256              string    `json:"sha256"`
	CreatedAt           time.Time `json:"created_at"`
}

type CloudPolicy struct {
	Enabled               bool       `json:"enabled"`
	PlanCode              string     `json:"plan_code"`
	MaxSizeBytes          int64      `json:"max_size_bytes"`
	MaxBackups            int        `json:"max_backups"`
	AutoIntervalHours     int        `json:"auto_interval_hours"`
	AutoLeewayMinutes     int        `json:"auto_leeway_minutes"`
	ManualCooldownMinutes int        `json:"manual_cooldown_minutes"`
	NextAutoDueAt         *time.Time `json:"next_auto_due_at,omitempty"`
	ManualCooldownUntil   *time.Time `json:"manual_cooldown_until,omitempty"`
	LastSHA256            string     `json:"last_sha256,omitempty"`
	InGracePeriod         bool       `json:"in_grace_period"`
}

type CloudStatus struct {
	CloudLinked     bool         `json:"cloud_linked"`
	AutoEnabled     bool         `json:"auto_enabled"`
	InProgress      bool         `json:"in_progress"`
	DBSizeBytes     int64        `json:"db_size_bytes"`
	Policy          *CloudPolicy `json:"policy,omitempty"`
	PolicyFetchedAt *time.Time   `json:"policy_fetched_at,omitempty"`
	PolicyError     string       `json:"policy_error,omitempty"`
	LastPushedAt    *time.Time   `json:"last_pushed_at,omitempty"`
	LastPushedSHA   string       `json:"last_pushed_sha256,omitempty"`
	LastSizeBytes   int64        `json:"last_size_bytes"`
	LastError       string       `json:"last_error,omitempty"`
	LastErrorAt     *time.Time   `json:"last_error_at,omitempty"`
}

type CloudPushResult struct {
	FileName     string    `json:"file_name"`
	SizeBytes    int64     `json:"size_bytes"`
	SHA256       string    `json:"sha256"`
	Deduplicated bool      `json:"deduplicated"`
	CreatedAt    time.Time `json:"created_at"`
}

type UpdateCloudSettingsRequest struct {
	AutoEnabled bool `json:"auto_enabled"`
}
