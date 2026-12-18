package tests

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/modules/controller"
	"github.com/kansoft-cloud/aenode/internal/modules/user"
)

func getAdminToken(t *testing.T, router http.Handler) string {
	loginBody, _ := json.Marshal(map[string]string{
		"username": "admin",
		"password": "admin123",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d, body: %s", rec.Code, rec.Body.String())
	}

	var resp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	var authData struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(resp.Data, &authData)
	return authData.Token
}

func TestControllerTypesCRUD(t *testing.T) {
	router, cleanup := setupTestApp(t)
	defer cleanup()

	token := getAdminToken(t, router)

	// 1. Create Type
	createBody, _ := json.Marshal(map[string]string{
		"name":        "ESP32 Relay",
		"description": "Standard 4-channel relay",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/controller-types", bytes.NewReader(createBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("create controller type failed: %d, body: %s", rec.Code, rec.Body.String())
	}
	var createResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &createResp)
	var createdType controller.ControllerType
	_ = json.Unmarshal(createResp.Data, &createdType)

	if createdType.ID == "" || createdType.Name != "ESP32 Relay" {
		t.Fatalf("unexpected created type: %+v", createdType)
	}

	// 2. List Types
	req = httptest.NewRequest(http.MethodGet, "/api/v1/controller-types", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list controller types failed: %d", rec.Code)
	}

	// 3. Get Type by ID
	req = httptest.NewRequest(http.MethodGet, "/api/v1/controller-types/"+createdType.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get controller type failed: %d", rec.Code)
	}

	// 4. Update Type
	updateBody, _ := json.Marshal(map[string]string{
		"name": "ESP32 8-Relay",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/controller-types/"+createdType.ID, bytes.NewReader(updateBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update controller type failed: %d", rec.Code)
	}

	// 5. Delete Type
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/controller-types/"+createdType.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete controller type failed: %d", rec.Code)
	}
}

func TestControllersCRUDAndRelations(t *testing.T) {
	router, cleanup := setupTestApp(t)
	defer cleanup()

	token := getAdminToken(t, router)

	// Create a Zone
	zoneBody, _ := json.Marshal(map[string]string{"name": "Greenhouse A"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/zones", bytes.NewReader(zoneBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var zoneResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &zoneResp)
	var z struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(zoneResp.Data, &z)

	// Create a Controller Type
	typeBody, _ := json.Marshal(map[string]string{"name": "ESP32 Sensor Hub"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/controller-types", bytes.NewReader(typeBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var typeResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &typeResp)
	var ct controller.ControllerType
	_ = json.Unmarshal(typeResp.Data, &ct)

	// Check Next Code
	req = httptest.NewRequest(http.MethodGet, "/api/v1/controllers/next-code", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var nextCodeResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &nextCodeResp)
	var nextCodeData map[string]string
	_ = json.Unmarshal(nextCodeResp.Data, &nextCodeData)
	if nextCodeData["code"] != "CTL-001" {
		t.Fatalf("expected next code CTL-001, got: %s", nextCodeData["code"])
	}

	// Create Controller with Type and Zone
	ctrlBody, _ := json.Marshal(map[string]any{
		"name":    "Sensor Controller 1",
		"type_id": ct.ID,
		"zone_id": z.ID,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/controllers", bytes.NewReader(ctrlBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("create controller failed: %d, body: %s", rec.Code, rec.Body.String())
	}
	var ctrlResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &ctrlResp)
	var createdCtrl controller.Controller
	_ = json.Unmarshal(ctrlResp.Data, &createdCtrl)

	if createdCtrl.Code != "CTL-001" {
		t.Fatalf("expected auto code CTL-001, got: %s", createdCtrl.Code)
	}
	if createdCtrl.Type == nil || createdCtrl.Type.Name != "ESP32 Sensor Hub" {
		t.Fatalf("expected nested type 'ESP32 Sensor Hub', got: %+v", createdCtrl.Type)
	}
	if createdCtrl.Zone == nil || createdCtrl.Zone.Name != "Greenhouse A" {
		t.Fatalf("expected nested zone 'Greenhouse A', got: %+v", createdCtrl.Zone)
	}

	// List Controllers and verify nested relations
	req = httptest.NewRequest(http.MethodGet, "/api/v1/controllers", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var listResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &listResp)
	var list []*controller.Controller
	_ = json.Unmarshal(listResp.Data, &list)
	if len(list) != 1 || list[0].Type == nil || list[0].Zone == nil {
		t.Fatalf("unexpected list controllers: %+v", list)
	}

	// Update Controller
	newDesc := "Updated Description"
	updateBody, _ := json.Marshal(map[string]any{
		"description": newDesc,
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/controllers/"+createdCtrl.ID, bytes.NewReader(updateBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update controller failed: %d", rec.Code)
	}
}

func TestControllerPairing_FullHandshake(t *testing.T) {
	router, cleanup := setupTestApp(t)
	defer cleanup()

	token := getAdminToken(t, router)

	// Step 1: ESP32 initiates public pairing request
	pairReqBody, _ := json.Marshal(map[string]string{
		"device_id":        "ESP32_AA_BB_CC",
		"mac_address":      "24:6F:28:AA:BB:CC",
		"firmware_version": "v1.0.0",
		"hardware_rev":     "ESP32-S3-WROOM-1",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/public/controller-pairings", bytes.NewReader(pairReqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("public pairing request failed: %d, body: %s", rec.Code, rec.Body.String())
	}
	var pairResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &pairResp)
	var pairData struct {
		PairingRequestID string `json:"pairing_request_id"`
		PollingTicket    string `json:"polling_ticket"`
		Ticket           string `json:"ticket"`
	}
	_ = json.Unmarshal(pairResp.Data, &pairData)
	reqID := pairData.PairingRequestID
	ticket := pairData.PollingTicket

	if reqID == "" || ticket == "" || pairData.Ticket == "" {
		t.Fatalf("missing pairing_request_id, polling_ticket or ticket: %+v", pairData)
	}

	// Step 2: ESP32 calls /wait endpoint with short timeout
	req = httptest.NewRequest(http.MethodPost, "/api/v1/public/controller-pairings/"+reqID+"/wait?timeout_ms=50", nil)
	req.Header.Set("X-Pairing-Ticket", ticket)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("wait failed: %d", rec.Code)
	}
	var waitResp1 apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &waitResp1)
	var waitData1 map[string]any
	_ = json.Unmarshal(waitResp1.Data, &waitData1)
	if waitData1["status"] != "pending" {
		t.Fatalf("expected pending status, got: %+v", waitData1)
	}

	// Step 3: Admin lists pending pairing requests
	req = httptest.NewRequest(http.MethodGet, "/api/v1/controllers/pairings", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list pending pairings failed: %d", rec.Code)
	}
	var listPairResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &listPairResp)
	var pendingList []*controller.PairingRequestItem
	_ = json.Unmarshal(listPairResp.Data, &pendingList)
	if len(pendingList) != 1 || pendingList[0].DeviceID != "ESP32_AA_BB_CC" {
		t.Fatalf("expected 1 pending pairing with device ESP32_AA_BB_CC, got: %+v", pendingList)
	}

	// Step 4: Admin approves pairing request
	approveBody, _ := json.Marshal(map[string]any{
		"mode": "create",
		"name": "Irrigation Controller",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/controllers/pairings/"+reqID+"/approve", bytes.NewReader(approveBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve pairing failed: %d, body: %s", rec.Code, rec.Body.String())
	}
	var approveResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &approveResp)
	var approvedCtrl controller.Controller
	_ = json.Unmarshal(approveResp.Data, &approvedCtrl)
	if approvedCtrl.ID == "" || approvedCtrl.Code != "CTL-001" {
		t.Fatalf("unexpected approved controller: %+v", approvedCtrl)
	}

	// Step 5: ESP32 calls /wait again, should immediately get approved status & csr_nonce
	req = httptest.NewRequest(http.MethodPost, "/api/v1/public/controller-pairings/"+reqID+"/wait?timeout_ms=50", nil)
	req.Header.Set("X-Pairing-Ticket", ticket)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("wait after approve failed: %d", rec.Code)
	}
	var waitResp2 apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &waitResp2)
	var waitData2 struct {
		Status    string `json:"status"`
		CSRNonce  string `json:"csr_nonce"`
		CACertPEM string `json:"ca_cert_pem"`
	}
	_ = json.Unmarshal(waitResp2.Data, &waitData2)
	if waitData2.Status != "approved_waiting_csr" || waitData2.CSRNonce == "" || waitData2.CACertPEM == "" {
		t.Fatalf("unexpected wait data after approve: %+v", waitData2)
	}

	// Step 6: ESP32 creates ECDSA P-256 key and CSR
	clientKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate ecdsa key: %v", err)
	}
	csrTemplate := &x509.CertificateRequest{
		Subject: pkix.Name{CommonName: "ESP32_AA_BB_CC"},
	}
	csrDER, err := x509.CreateCertificateRequest(rand.Reader, csrTemplate, clientKey)
	if err != nil {
		t.Fatalf("create csr: %v", err)
	}
	csrPEM := string(pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE REQUEST",
		Bytes: csrDER,
	}))

	// Step 7: ESP32 calls /issue
	issueBody, _ := json.Marshal(map[string]string{
		"csr_nonce":   waitData2.CSRNonce,
		"csr_pem":     csrPEM,
		"mac_address": "24:6F:28:AA:BB:CC",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/public/controller-pairings/"+reqID+"/issue", bytes.NewReader(issueBody))
	req.Header.Set("X-Pairing-Ticket", ticket)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("issue failed: %d, body: %s", rec.Code, rec.Body.String())
	}
	var issueResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &issueResp)
	var issueData struct {
		ControllerID   string `json:"controller_id"`
		ControllerCode string `json:"controller_code"`
		ClientCertPEM  string `json:"client_cert_pem"`
		CACertPEM      string `json:"ca_cert_pem"`
		NotAfter       string `json:"not_after"`
	}
	_ = json.Unmarshal(issueResp.Data, &issueData)
	if issueData.ControllerID != approvedCtrl.ID || issueData.ClientCertPEM == "" {
		t.Fatalf("unexpected issue data: %+v", issueData)
	}

	// Step 8: ESP32 calls /activate
	req = httptest.NewRequest(http.MethodPost, "/api/v1/public/controller-pairings/"+reqID+"/activate", nil)
	req.Header.Set("X-Pairing-Ticket", ticket)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("activate failed: %d", rec.Code)
	}

	// Step 9: Verify controller is online and has active connection
	req = httptest.NewRequest(http.MethodGet, "/api/v1/controllers/"+approvedCtrl.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get controller failed: %d", rec.Code)
	}
	var getCtrlResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &getCtrlResp)
	var activeCtrl controller.Controller
	_ = json.Unmarshal(getCtrlResp.Data, &activeCtrl)

	if !activeCtrl.IsOnline {
		t.Fatalf("expected controller to be online after issue")
	}
	if activeCtrl.Connection == nil || activeCtrl.Connection.Protocol != "mqtt" || activeCtrl.Connection.DeviceID != "ESP32_AA_BB_CC" {
		t.Fatalf("expected active connection with protocol mqtt, got: %+v", activeCtrl.Connection)
	}

	// Step 10: Disconnect controller
	discBody, _ := json.Marshal(map[string]bool{"delete_controller": false})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/controllers/"+approvedCtrl.ID+"/disconnect", bytes.NewReader(discBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("disconnect failed: %d", rec.Code)
	}

	// Verify controller is offline and connection is gone
	req = httptest.NewRequest(http.MethodGet, "/api/v1/controllers/"+approvedCtrl.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &getCtrlResp)
	var disconnectedCtrl controller.Controller
	_ = json.Unmarshal(getCtrlResp.Data, &disconnectedCtrl)
	if disconnectedCtrl.IsOnline {
		t.Fatalf("expected controller to be offline after disconnect")
	}
	if disconnectedCtrl.Connection != nil {
		t.Fatalf("expected active connection to be removed after disconnect")
	}
}

// Suppress unused import in user package if any
var _ = user.User{}

func TestControllerOrder(t *testing.T) {
	router, cleanup := setupTestApp(t)
	defer cleanup()

	token := getAdminToken(t, router)

	create := func(name, code string) string {
		body, _ := json.Marshal(map[string]string{"name": name, "code": code})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/controllers", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s failed: %d %s", code, rec.Code, rec.Body.String())
		}
		var resp apiResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		var c controller.Controller
		_ = json.Unmarshal(resp.Data, &c)
		return c.ID
	}

	id1 := create("Ctrl 1", "CTL-101")
	id2 := create("Ctrl 2", "CTL-102")

	putBody, _ := json.Marshal(map[string][]string{"controller_ids": {id2, id1}})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/controllers/order", bytes.NewReader(putBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update controller order failed: %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/controllers/order", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list controller order failed: %d %s", rec.Code, rec.Body.String())
	}
	var orderResp apiResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &orderResp)
	var ordered []controller.ControllerOrderItem
	_ = json.Unmarshal(orderResp.Data, &ordered)
	if len(ordered) != 2 || ordered[0].ID != id2 || ordered[1].ID != id1 {
		t.Fatalf("unexpected controller order: %+v", ordered)
	}
}
