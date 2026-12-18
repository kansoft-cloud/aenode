package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func FormatOrderCursor(order int, id string) string {
	return fmt.Sprintf("%d:%s", order, id)
}

func ParseOrderCursor(cursor string) (int, string, bool) {
	orderStr, id, ok := strings.Cut(cursor, ":")
	if !ok || id == "" {
		return 0, "", false
	}
	order, err := strconv.Atoi(orderStr)
	if err != nil {
		return 0, "", false
	}
	return order, id, true
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
}

type Envelope struct {
	Success bool      `json:"success"`
	Data    any       `json:"data,omitempty"`
	Meta    any       `json:"meta,omitempty"`
	Error   *APIError `json:"error,omitempty"`
}

type PaginationMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type CursorMeta struct {
	Limit      int    `json:"limit"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

const (
	DefaultCursorLimit = 50
	MaxCursorLimit     = 100
)

func ParseCursorParams(r *http.Request) (cursor string, limit int) {
	cursor = strings.TrimSpace(r.URL.Query().Get("cursor"))
	limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = DefaultCursorLimit
	} else if limit > MaxCursorLimit {
		limit = MaxCursorLimit
	}
	return cursor, limit
}

func SliceCursor[T any](items []T, limit int, getID func(T) string) ([]T, CursorMeta) {
	if limit <= 0 {
		limit = DefaultCursorLimit
	}
	if items == nil {
		items = []T{}
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	var nextCursor string
	if hasMore && len(items) > 0 {
		nextCursor = getID(items[len(items)-1])
	}
	return items, CursorMeta{
		Limit:      limit,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}
}

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func Success(w http.ResponseWriter, status int, data any) {
	JSON(w, status, Envelope{
		Success: true,
		Data:    data,
	})
}

func PagedSuccess(w http.ResponseWriter, status int, data any, meta PaginationMeta) {
	JSON(w, status, Envelope{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

func CursorSuccess(w http.ResponseWriter, status int, data any, meta CursorMeta) {
	JSON(w, status, Envelope{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

func Error(w http.ResponseWriter, status int, code string, message string) {
	JSON(w, status, Envelope{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
	})
}
