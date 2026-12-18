package auditlog

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

type Service struct {
	repo          Repository
	retentionDays int
	logger        *slog.Logger
	stopPruner    chan struct{}
	prunerDone    chan struct{}
	closeOnce     sync.Once
}

func NewService(repo Repository, retentionDays int, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}

	s := &Service{
		repo:          repo,
		retentionDays: retentionDays,
		logger:        logger.With("component", "audit_service"),
	}

	if retentionDays > 0 {
		s.stopPruner = make(chan struct{})
		s.prunerDone = make(chan struct{})
		go s.pruneLoop()
	}

	return s
}

func (s *Service) Record(ctx context.Context, params RecordParams) error {
	id := ""
	if v7, err := uuid.NewV7(); err == nil {
		id = v7.String()
	} else {
		id = uuid.NewString()
	}

	status := strings.TrimSpace(params.Status)
	if status == "" {
		status = "success"
	}

	actorType := strings.TrimSpace(params.ActorType)
	if actorType == "" {
		actorType = "system"
	}

	actorName := strings.TrimSpace(params.ActorName)
	if actorName == "" {
		actorName = "System"
	}

	beforeJSON := redactAndMarshal(params.BeforeData)
	afterJSON := redactAndMarshal(params.AfterData)

	var metadataJSON *string
	if params.Metadata != nil {
		if raw, err := json.Marshal(params.Metadata); err == nil && len(raw) > 0 {
			str := string(raw)
			metadataJSON = &str
		}
	}

	log := &AuditLog{
		ID:              id,
		ActorType:       actorType,
		ActorID:         params.ActorID,
		ActorName:       actorName,
		ActorIdentifier: params.ActorIdentifier,
		Action:          params.Action,
		ResourceType:    params.ResourceType,
		ResourceID:      params.ResourceID,
		ResourceName:    params.ResourceName,
		Status:          status,
		ErrorCode:       params.ErrorCode,
		Reason:          params.Reason,
		BeforeDataJSON:  beforeJSON,
		AfterDataJSON:   afterJSON,
		MetadataJSON:    metadataJSON,
		CreatedAt:       time.Now().UTC().Format(time.RFC3339),
	}

	if err := s.repo.Create(ctx, log); err != nil {
		s.logger.Error("record audit log failed", "error", err, "action", params.Action, "resource_type", params.ResourceType)
		return err
	}
	return nil
}

type actorContextKey struct{}

func WithActor(ctx context.Context, actorType, id, name, identifier string) context.Context {
	return context.WithValue(ctx, actorContextKey{}, &AuditLog{
		ActorType:       actorType,
		ActorID:         &id,
		ActorName:       name,
		ActorIdentifier: &identifier,
	})
}

func GetActor(ctx context.Context) (actorType, id, name, identifier string, ok bool) {
	if val, exists := ctx.Value(actorContextKey{}).(*AuditLog); exists && val != nil {
		idStr := ""
		if val.ActorID != nil {
			idStr = *val.ActorID
		}
		identStr := ""
		if val.ActorIdentifier != nil {
			identStr = *val.ActorIdentifier
		}
		return val.ActorType, idStr, val.ActorName, identStr, true
	}
	return "", "", "", "", false
}

func (s *Service) RecordFromRequest(r *http.Request, params RecordParams) error {
	ctx := r.Context()

	if params.ActorType == "" {
		if aType, aID, aName, aIdent, ok := GetActor(ctx); ok {
			params.ActorType = aType
			params.ActorID = &aID
			params.ActorName = aName
			params.ActorIdentifier = &aIdent
		} else {
			params.ActorType = "system"
			params.ActorName = "System"
		}
	}

	// Capture client IP and User-Agent into metadata
	metaMap := make(map[string]any)
	if params.Metadata != nil {
		if b, err := json.Marshal(params.Metadata); err == nil {
			_ = json.Unmarshal(b, &metaMap)
		}
	}

	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.Header.Get("X-Real-IP")
	}
	if ip == "" {
		ip = r.RemoteAddr
	}
	if ip != "" {
		metaMap["ip_address"] = ip
	}

	if ua := r.Header.Get("User-Agent"); ua != "" {
		metaMap["user_agent"] = ua
	}

	if tunnelID := r.Header.Get("X-Tunnel-ID"); tunnelID != "" {
		metaMap["via"] = "tunnel"
		metaMap["tunnel_id"] = tunnelID
	}

	if len(metaMap) > 0 {
		params.Metadata = metaMap
	}

	return s.Record(ctx, params)
}

func (s *Service) List(ctx context.Context, filter ListFilter) ([]*AuditLog, response.CursorMeta, error) {
	return s.repo.List(ctx, filter)
}

func (s *Service) GetByID(ctx context.Context, id string) (*AuditLog, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Close() error {
	s.closeOnce.Do(func() {
		if s.stopPruner != nil {
			close(s.stopPruner)
			<-s.prunerDone
		}
	})
	return nil
}

func (s *Service) pruneLoop() {
	defer close(s.prunerDone)

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()

	select {
	case <-s.stopPruner:
		return
	case <-timer.C:
		s.pruneOldLogs()
	}

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopPruner:
			return
		case <-ticker.C:
			s.pruneOldLogs()
		}
	}
}

func (s *Service) pruneOldLogs() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pruned, err := s.repo.PruneOlderThan(ctx, s.retentionDays)
	if err != nil {
		s.logger.Warn("prune old audit logs failed", "error", err)
	} else if pruned > 0 {
		s.logger.Info("pruned old audit logs", "deleted_count", pruned, "retention_days", s.retentionDays)
	}
}

// Sensitive data redaction helper
func redactAndMarshal(data any) *string {
	if data == nil {
		return nil
	}

	raw, err := json.Marshal(data)
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		return nil
	}

	var parsed any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		s := string(raw)
		return &s
	}

	clean := sanitizeValue(parsed)
	cleanedRaw, err := json.Marshal(clean)
	if err != nil {
		return nil
	}
	res := string(cleanedRaw)
	return &res
}

func sanitizeValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		cleaned := make(map[string]any, len(val))
		for k, item := range val {
			lowerK := strings.ToLower(k)
			if strings.Contains(lowerK, "password") ||
				strings.Contains(lowerK, "secret") ||
				strings.Contains(lowerK, "token") ||
				strings.Contains(lowerK, "api_key") {
				cleaned[k] = "***"
			} else {
				cleaned[k] = sanitizeValue(item)
			}
		}
		return cleaned
	case []any:
		cleaned := make([]any, len(val))
		for i, item := range val {
			cleaned[i] = sanitizeValue(item)
		}
		return cleaned
	default:
		return v
	}
}
