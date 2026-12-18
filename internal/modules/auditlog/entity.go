package auditlog

import (
	"encoding/json"
	"time"
)

type AuditLog struct {
	ID              string          `json:"id" db:"id"`
	ActorType       string          `json:"actor_type" db:"actor_type"`
	ActorID         *string         `json:"actor_id,omitempty" db:"actor_id"`
	ActorName       string          `json:"actor_name" db:"actor_name"`
	ActorIdentifier *string         `json:"actor_identifier,omitempty" db:"actor_identifier"`
	Action          string          `json:"action" db:"action"`
	ResourceType    string          `json:"resource_type" db:"resource_type"`
	ResourceID      *string         `json:"resource_id,omitempty" db:"resource_id"`
	ResourceName    *string         `json:"resource_name,omitempty" db:"resource_name"`
	Status          string          `json:"status" db:"status"`
	ErrorCode       *string         `json:"error_code,omitempty" db:"error_code"`
	Reason          *string         `json:"reason,omitempty" db:"reason"`
	BeforeData      json.RawMessage `json:"before_data,omitempty" db:"-"`
	BeforeDataJSON  *string         `json:"-" db:"before_data"`
	AfterData       json.RawMessage `json:"after_data,omitempty" db:"-"`
	AfterDataJSON   *string         `json:"-" db:"after_data"`
	Metadata        json.RawMessage `json:"metadata,omitempty" db:"-"`
	MetadataJSON    *string         `json:"-" db:"metadata"`
	CreatedAt       string          `json:"created_at" db:"created_at"`
}

type ListFilter struct {
	ResourceType string
	Action       string
	Status       string
	ActorID      string
	FromDate     *time.Time
	ToDate       *time.Time
	Cursor       string
	Limit        int
}

type RecordParams struct {
	ActorType       string
	ActorID         *string
	ActorName       string
	ActorIdentifier *string
	Action          string
	ResourceType    string
	ResourceID      *string
	ResourceName    *string
	Status          string // "success" or "failure"
	ErrorCode       *string
	Reason          *string
	BeforeData      any
	AfterData       any
	Metadata        any
}
