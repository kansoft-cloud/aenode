package user

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kansoft-cloud/aenode/internal/modules/auditlog"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

type AuditRecorder interface {
	RecordFromRequest(r *http.Request, params auditlog.RecordParams) error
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

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{id}", h.Get)
	r.Put("/{id}", h.Update)
	r.Put("/{id}/password", h.ResetPassword)
	r.Delete("/{id}", h.Delete)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	cursor, limit := response.ParseCursorParams(r)
	search := r.URL.Query().Get("search")
	users, meta, err := h.svc.List(r.Context(), cursor, limit, search)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.CursorSuccess(w, http.StatusOK, users, meta)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	u, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, "user_not_found", "user not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	response.Success(w, http.StatusOK, u)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input CreateUserInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}

	created, err := h.svc.Create(r.Context(), input)
	if err != nil {
		statusCode, errCode, errMsg := mapUserServiceError(err)
		var resName *string
		if input.Username != "" {
			resName = &input.Username
		}
		h.recordFailureAudit(r, "create", nil, resName, errCode, errMsg)
		response.Error(w, statusCode, errCode, errMsg)
		return
	}

	if h.audit != nil && created != nil {
		_ = h.audit.RecordFromRequest(r, auditlog.RecordParams{
			Action:       "create",
			ResourceType: "user",
			ResourceID:   &created.ID,
			ResourceName: &created.Username,
			Status:       "success",
			AfterData:    created,
		})
	}

	response.Success(w, http.StatusCreated, created)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input UpdateUserInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}

	updated, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		statusCode, errCode, errMsg := mapUserServiceError(err)
		var resName *string
		if input.Username != "" {
			resName = &input.Username
		}
		h.recordFailureAudit(r, "update", &id, resName, errCode, errMsg)
		response.Error(w, statusCode, errCode, errMsg)
		return
	}

	if h.audit != nil && updated != nil {
		_ = h.audit.RecordFromRequest(r, auditlog.RecordParams{
			Action:       "update",
			ResourceType: "user",
			ResourceID:   &updated.ID,
			ResourceName: &updated.Username,
			Status:       "success",
			AfterData:    updated,
		})
	}

	response.Success(w, http.StatusOK, updated)
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input ResetPasswordInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}

	updated, err := h.svc.ResetPassword(r.Context(), id, input.NewPassword)
	if err != nil {
		statusCode, errCode, errMsg := mapUserServiceError(err)
		h.recordFailureAudit(r, "reset_password", &id, nil, errCode, errMsg)
		response.Error(w, statusCode, errCode, errMsg)
		return
	}

	if h.audit != nil && updated != nil {
		_ = h.audit.RecordFromRequest(r, auditlog.RecordParams{
			Action:       "reset_password",
			ResourceType: "user",
			ResourceID:   &updated.ID,
			ResourceName: &updated.Username,
			Status:       "success",
		})
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "password updated successfully"})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := h.svc.Delete(r.Context(), id)
	if err != nil {
		statusCode, errCode, errMsg := mapUserServiceError(err)
		if errors.Is(err, ErrAdminUserProtected) {
			errMsg = "cannot delete default admin user"
		}
		h.recordFailureAudit(r, "delete", &id, nil, errCode, errMsg)
		response.Error(w, statusCode, errCode, errMsg)
		return
	}

	if h.audit != nil {
		_ = h.audit.RecordFromRequest(r, auditlog.RecordParams{
			Action:       "delete",
			ResourceType: "user",
			ResourceID:   &id,
			Status:       "success",
		})
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "user deleted"})
}

func (h *Handler) recordFailureAudit(r *http.Request, action string, resourceID, resourceName *string, errCode, errMsg string) {
	if h.audit == nil {
		return
	}
	_ = h.audit.RecordFromRequest(r, auditlog.RecordParams{
		Action:       action,
		ResourceType: "user",
		ResourceID:   resourceID,
		ResourceName: resourceName,
		Status:       "failure",
		ErrorCode:    &errCode,
		Reason:       &errMsg,
	})
}

func mapUserServiceError(err error) (int, string, string) {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound, "user_not_found", "user not found"
	case errors.Is(err, ErrAdminUserProtected):
		return http.StatusForbidden, "admin_user_protected", "cannot modify or delete default system user"
	case errors.Is(err, ErrAdminRoleProtected):
		return http.StatusForbidden, "admin_role_protected", "cannot change role of default admin user"
	case errors.Is(err, ErrAdminUsernameProtected):
		return http.StatusForbidden, "admin_username_protected", "cannot rename default admin user"
	case errors.Is(err, ErrAdminStatusProtected):
		return http.StatusForbidden, "admin_status_protected", "cannot deactivate default admin user"
	case errors.Is(err, ErrConflict):
		return http.StatusConflict, "username_exists", "username already exists"
	case errors.Is(err, ErrRoleNotFound):
		return http.StatusBadRequest, "role_not_found", "assigned role not found"
	case errors.Is(err, ErrUsernameRequired):
		return http.StatusBadRequest, "username_required", err.Error()
	case errors.Is(err, ErrInvalidUsername):
		return http.StatusBadRequest, "invalid_username", err.Error()
	case errors.Is(err, ErrDisplayNameRequired):
		return http.StatusBadRequest, "display_name_required", err.Error()
	case errors.Is(err, ErrInvalidInput):
		return http.StatusBadRequest, "invalid_input", err.Error()
	case errors.Is(err, ErrInvalidPassword):
		return http.StatusBadRequest, "invalid_password", err.Error()
	default:
		return http.StatusInternalServerError, "internal_error", err.Error()
	}
}
