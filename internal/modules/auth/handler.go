package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kansoft-cloud/aenode/internal/middleware"
	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

type AuditRecorder interface {
	RecordFromRequest(r *http.Request, params auditlog.RecordParams) error
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type UpdateProfileRequest struct {
	DisplayName string `json:"display_name"`
}

type Handler struct {
	svc   *Service
	audit AuditRecorder
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) SetAuditRecorder(a AuditRecorder) {
	h.audit = a
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Post("/login", h.Login)
	r.Post("/logout", h.Logout)
}

func (h *Handler) RegisterProtectedRoutes(r chi.Router) {
	r.Get("/me", h.Me)
	r.Patch("/profile", h.UpdateProfile)
	r.Put("/profile", h.UpdateProfile)
	r.Post("/change-password", h.ChangePassword)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}

	result, err := h.svc.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		statusCode := http.StatusInternalServerError
		errCode := "internal_error"
		errMsg := err.Error()
		if errors.Is(err, ErrInvalidCredentials) {
			statusCode = http.StatusUnauthorized
			errCode = "invalid_credentials"
			errMsg = "invalid username or password"
		} else if errors.Is(err, ErrAccountDisabled) {
			statusCode = http.StatusForbidden
			errCode = "account_disabled"
			errMsg = "account is disabled"
		}
		if h.audit != nil {
			reason := err.Error()
			uName := req.Username
			_ = h.audit.RecordFromRequest(r, auditlog.RecordParams{
				ActorType:       "user",
				ActorName:       uName,
				ActorIdentifier: &uName,
				Action:          "login",
				ResourceType:    "auth",
				ResourceName:    &uName,
				Status:          "failure",
				ErrorCode:       &errCode,
				Reason:          &reason,
			})
		}
		response.Error(w, statusCode, errCode, errMsg)
		return
	}

	if h.audit != nil && result != nil {
		name := result.User.Username
		if result.User.DisplayName != "" {
			name = result.User.DisplayName
		}
		uName := result.User.Username
		uID := result.User.ID
		_ = h.audit.RecordFromRequest(r, auditlog.RecordParams{
			ActorType:       "user",
			ActorID:         &uID,
			ActorName:       name,
			ActorIdentifier: &uName,
			Action:          "login",
			ResourceType:    "auth",
			ResourceID:      &uID,
			ResourceName:    &uName,
			Status:          "success",
		})
	}

	response.Success(w, http.StatusOK, result)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUserFromContext(r.Context())
	if u == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}
	response.Success(w, http.StatusOK, map[string]any{
		"id":           u.ID,
		"username":     u.Username,
		"display_name": u.DisplayName,
		"role_id":      u.RoleID,
		"role":         u.Role,
		"status":       u.Status,
		"created_at":   u.CreatedAt,
		"updated_at":   u.UpdatedAt,
		"user":         u,
	})
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUserFromContext(r.Context())
	if u == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}

	err := h.svc.ChangePassword(r.Context(), u.ID, req.OldPassword, req.NewPassword)
	if err != nil {
		statusCode := http.StatusInternalServerError
		errCode := "internal_error"
		errMsg := err.Error()
		if errors.Is(err, ErrInvalidCredentials) {
			statusCode = http.StatusBadRequest
			errCode = "incorrect_password"
			errMsg = "incorrect old password"
		} else if errors.Is(err, ErrInvalidPassword) {
			statusCode = http.StatusBadRequest
			errCode = "invalid_password"
		}
		h.recordActorAudit(r, u.ID, u.Username, u.DisplayName, "change_password", "user", "failure", &errCode, &errMsg)
		response.Error(w, statusCode, errCode, errMsg)
		return
	}

	h.recordActorAudit(r, u.ID, u.Username, u.DisplayName, "change_password", "user", "success", nil, nil)

	response.Success(w, http.StatusOK, map[string]string{"message": "password updated successfully"})
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUserFromContext(r.Context())
	if u == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}

	updated, err := h.svc.UpdateProfile(r.Context(), u.ID, req.DisplayName)
	if err != nil {
		statusCode := http.StatusInternalServerError
		errCode := "internal_error"
		errMsg := err.Error()
		if errors.Is(err, ErrDisplayNameRequired) {
			statusCode = http.StatusBadRequest
			errCode = "display_name_required"
		}
		h.recordActorAudit(r, u.ID, u.Username, u.DisplayName, "update_profile", "user", "failure", &errCode, &errMsg)
		response.Error(w, statusCode, errCode, errMsg)
		return
	}

	displayName := u.DisplayName
	if updated != nil && updated.DisplayName != "" {
		displayName = updated.DisplayName
	}
	h.recordActorAudit(r, u.ID, u.Username, displayName, "update_profile", "user", "success", nil, nil)

	response.Success(w, http.StatusOK, updated)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if u := middleware.GetUserFromContext(r.Context()); u != nil {
		h.recordActorAudit(r, u.ID, u.Username, u.DisplayName, "logout", "auth", "success", nil, nil)
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "logged out successfully"})
}

func (h *Handler) recordActorAudit(r *http.Request, userID, username, displayName, action, resourceType, status string, errCode, reason *string) {
	if h.audit == nil {
		return
	}
	name := username
	if displayName != "" {
		name = displayName
	}
	_ = h.audit.RecordFromRequest(r, auditlog.RecordParams{
		ActorType:       "user",
		ActorID:         &userID,
		ActorName:       name,
		ActorIdentifier: &username,
		Action:          action,
		ResourceType:    resourceType,
		ResourceID:      &userID,
		ResourceName:    &username,
		Status:          status,
		ErrorCode:       errCode,
		Reason:          reason,
	})
}
