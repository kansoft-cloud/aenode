package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/database"
	"github.com/kansoft-cloud/aenode/internal/modules/apikey"
	"github.com/kansoft-cloud/aenode/internal/modules/auth"
	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/modules/role"
	"github.com/kansoft-cloud/aenode/internal/modules/user"
	"github.com/kansoft-cloud/aenode/internal/modules/zone"
	"github.com/kansoft-cloud/aenode/internal/platform/pki"
	"github.com/kansoft-cloud/aenode/internal/version"
	transporthttp "github.com/kansoft-cloud/aenode/internal/transport/http"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type apiResponse struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *apiError       `json:"error"`
}

func setupTestApp(t *testing.T) (http.Handler, func()) {
	tmpDir, err := os.MkdirTemp("", "node_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	dbPath := filepath.Join(tmpDir, "test.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	if err := database.SeedInitialAdmin(db, "admin", "admin123"); err != nil {
		t.Fatalf("failed to seed admin: %v", err)
	}

	jwtSecret := "test-secret-key-123"

	roleRepo := role.NewRepository(db)
	userRepo := user.NewRepository(db)
	zoneRepo := zone.NewRepository(db)
	controllerRepo := controller.NewRepository(db)
	apiKeyRepo := apikey.NewRepository(db)

	pkiDir := filepath.Join(tmpDir, "pki")
	ca, err := pki.NewCA(pkiDir)
	if err != nil {
		t.Fatalf("failed to init test pki: %v", err)
	}
	pairingStore := controller.NewPairingStore()

	roleSvc := role.NewService(roleRepo)
	userSvc := user.NewService(userRepo, roleRepo)
	authSvc := auth.NewService(userRepo, jwtSecret)
	zoneSvc := zone.NewService(zoneRepo)
	apiKeySvc := apikey.NewService(apiKeyRepo)
	controllerSvc := controller.NewService(controllerRepo, zoneRepo, pairingStore, ca, apiKeySvc)

	roleHandler := role.NewHandler(roleSvc)
	userHandler := user.NewHandler(userSvc)
	authHandler := auth.NewHandler(authSvc)
	zoneHandler := zone.NewHandler(zoneSvc)
	controllerHandler := controller.NewHandler(controllerSvc)

	router := transporthttp.NewRouter(transporthttp.RouterConfig{
		JWTSecret:         jwtSecret,
		NodeName:          "Test Edge Node",
		ServerID:          "test-server-id-uuid",
		UserRepo:          userRepo,
		APIKeyRepo:        apiKeyRepo,
		AuthHandler:       authHandler,
		UserHandler:       userHandler,
		RoleHandler:       roleHandler,
		ZoneHandler:       zoneHandler,
		ControllerHandler: controllerHandler,
	})

	cleanup := func() {
		pairingStore.Close()
		_ = db.Close()
		_ = os.RemoveAll(tmpDir)
	}

	return router, cleanup
}

func TestServerFlow(t *testing.T) {
	router, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Health check (/health and /api/v1/health)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected health status 200, got %d", rec.Code)
	}
	var healthData map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &healthData)
	if healthData["server_id"] != "test-server-id-uuid" || healthData["name"] != "Test Edge Node" || healthData["version"] != version.Current() {
		t.Fatalf("health response mismatch: %+v", healthData)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected /api/v1/health status 200, got %d", rec.Code)
	}

	// 2. Admin Login
	loginBody, _ := json.Marshal(map[string]string{
		"username": "admin",
		"password": "admin123",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("admin login failed, status: %d, body: %s", rec.Code, rec.Body.String())
	}

	var loginResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &loginResp)
	if !loginResp.Success {
		t.Fatalf("expected login success, got error: %+v", loginResp.Error)
	}

	var authData struct {
		Token string     `json:"token"`
		User  *user.User `json:"user"`
	}
	_ = json.Unmarshal(loginResp.Data, &authData)
	adminToken := authData.Token
	if adminToken == "" {
		t.Fatalf("expected non-empty admin token")
	}
	if authData.User.Role == nil || authData.User.Role.Name != "Admin" {
		t.Fatalf("expected role Admin, got: %+v", authData.User.Role)
	}

	// 3. /me check
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get /me failed: %d", rec.Code)
	}

	// 4. Create Role Operator with user:read
	createRoleBody, _ := json.Marshal(map[string]any{
		"name": "Operator",
		"permissions": map[string]string{
			"user": "read",
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/roles", bytes.NewReader(createRoleBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create role failed: %d, body: %s", rec.Code, rec.Body.String())
	}

	var createdRoleResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &createdRoleResp)
	var opRole role.Role
	_ = json.Unmarshal(createdRoleResp.Data, &opRole)

	// 5. Create User Operator
	createUserBody, _ := json.Marshal(map[string]any{
		"username":     "operator1",
		"password":     "oppass123",
		"display_name": "Operator One",
		"role_id":      opRole.ID,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(createUserBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create user failed: %d, body: %s", rec.Code, rec.Body.String())
	}

	// 6. Login as Operator
	opLoginBody, _ := json.Marshal(map[string]string{
		"username": "operator1",
		"password": "oppass123",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(opLoginBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("operator login failed: %d", rec.Code)
	}
	var opLoginResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &opLoginResp)
	var opAuthData struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(opLoginResp.Data, &opAuthData)
	opToken := opAuthData.Token

	// 7. Operator can GET /api/v1/users (user:read allowed)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer "+opToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("operator should be allowed to GET /api/v1/users, got: %d", rec.Code)
	}

	// 8. Operator CANNOT POST /api/v1/users (user:manage required -> 403 with code insufficient_permission)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(createUserBody))
	req.Header.Set("Authorization", "Bearer "+opToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("operator should be forbidden to POST /api/v1/users, got: %d", rec.Code)
	}
	var forbiddenResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &forbiddenResp)
	if forbiddenResp.Error == nil || forbiddenResp.Error.Code != "insufficient_permission" {
		t.Fatalf("expected error code insufficient_permission, got: %+v", forbiddenResp.Error)
	}

	// 9. Admin CANNOT delete system role Admin -> 403 with code system_role_protected
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/roles/"+authData.User.RoleID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("delete system role should be forbidden, got: %d", rec.Code)
	}
	var sysRoleResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &sysRoleResp)
	if sysRoleResp.Error == nil || sysRoleResp.Error.Code != "system_role_protected" {
		t.Fatalf("expected error code system_role_protected, got: %+v", sysRoleResp.Error)
	}

	// 10. Admin CANNOT delete admin user -> 403 with code admin_user_protected
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/users/"+authData.User.ID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("delete admin user should be forbidden, got: %d", rec.Code)
	}
	var delAdminResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &delAdminResp)
	if delAdminResp.Error == nil || delAdminResp.Error.Code != "admin_user_protected" {
		t.Fatalf("expected error code admin_user_protected, got: %+v", delAdminResp.Error)
	}

	// 11. Admin CANNOT change role of default admin user -> 403 with code admin_role_protected
	updateRoleBody, _ := json.Marshal(map[string]any{
		"display_name": "New Admin Name",
		"role_id":      opRole.ID,
		"status":       "active",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/users/"+authData.User.ID, bytes.NewReader(updateRoleBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("changing admin role should be forbidden, got: %d", rec.Code)
	}
	var updateRoleResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &updateRoleResp)
	if updateRoleResp.Error == nil || updateRoleResp.Error.Code != "admin_user_protected" {
		t.Fatalf("expected error code admin_user_protected, got: %+v", updateRoleResp.Error)
	}

	// 12. Admin CANNOT deactivate default admin user -> 403 with code admin_status_protected
	deactivateBody, _ := json.Marshal(map[string]any{
		"display_name": "New Admin Name",
		"role_id":      authData.User.RoleID,
		"status":       "disabled",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/users/"+authData.User.ID, bytes.NewReader(deactivateBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("deactivating admin should be forbidden, got: %d", rec.Code)
	}
	var deactResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &deactResp)
	if deactResp.Error == nil || deactResp.Error.Code != "admin_user_protected" {
		t.Fatalf("expected error code admin_user_protected, got: %+v", deactResp.Error)
	}
}
