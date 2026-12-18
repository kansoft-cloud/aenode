package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestZoneFlow(t *testing.T) {
	router, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Login admin
	loginBody := `{"username":"admin","password":"admin123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(loginBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}
	var loginResp struct {
		Success bool `json:"success"`
		Data    struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &loginResp)
	token := loginResp.Data.Token
	if token == "" {
		t.Fatalf("empty token returned")
	}

	authHeader := "Bearer " + token

	// 2. Zone Types: List initial (should be empty, total = 0)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/zone-types", nil)
	req.Header.Set("Authorization", authHeader)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list zone-types failed: %d", rec.Code)
	}
	var listTypesResp struct {
		Success bool `json:"success"`
		Data    []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
		Meta struct {
			Total int `json:"total"`
		} `json:"meta"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &listTypesResp)
	if listTypesResp.Meta.Total != 0 || len(listTypesResp.Data) != 0 {
		t.Fatalf("expected 0 zone types, got %d", listTypesResp.Meta.Total)
	}

	// 3. Zone Types: Create "Floor"
	createTypeBody := `{"name":"Tầng","description":"Các tầng trong tòa nhà"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/zone-types", bytes.NewBufferString(createTypeBody))
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create zone-type failed: %d %s", rec.Code, rec.Body.String())
	}
	var createTypeResp struct {
		Success bool `json:"success"`
		Data    struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &createTypeResp)
	floorTypeID := createTypeResp.Data.ID
	if floorTypeID == "" || createTypeResp.Data.Name != "Tầng" {
		t.Fatalf("invalid created zone type: %+v", createTypeResp)
	}

	// 4. Zone Types: Update via PATCH
	updateTypeBody := `{"name":"Tầng lầu"}`
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/zone-types/"+floorTypeID, bytes.NewBufferString(updateTypeBody))
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch zone-type failed: %d %s", rec.Code, rec.Body.String())
	}

	// 5. Zone Types: Update via PUT
	updateTypeBody = `{"name":"Tầng lầu","description":"Tầng nhà"}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/zone-types/"+floorTypeID, bytes.NewBufferString(updateTypeBody))
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("put zone-type failed: %d %s", rec.Code, rec.Body.String())
	}

	// 6. Create Zone Root (Parent zone: Floor 1)
	createZone1Body := `{"name":"Tầng 1","type_id":"` + floorTypeID + `"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/zones", bytes.NewBufferString(createZone1Body))
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create zone 1 failed: %d %s", rec.Code, rec.Body.String())
	}
	var zone1Resp struct {
		Data struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Type *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"type"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &zone1Resp)
	zone1ID := zone1Resp.Data.ID
	if zone1Resp.Data.Type == nil || zone1Resp.Data.Type.Name != "Tầng lầu" {
		t.Fatalf("nested type not populated: %+v", zone1Resp.Data.Type)
	}

	// 7. Create Zone Child (Room 101) with parent_id = zone1ID
	createZone2Body := `{"name":"Phòng 101","parent_id":"` + zone1ID + `"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/zones", bytes.NewBufferString(createZone2Body))
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create zone 2 failed: %d %s", rec.Code, rec.Body.String())
	}
	var zone2Resp struct {
		Data struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Parent *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"parent"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &zone2Resp)
	zone2ID := zone2Resp.Data.ID
	if zone2Resp.Data.Parent == nil || zone2Resp.Data.Parent.Name != "Tầng 1" {
		t.Fatalf("nested parent not populated: %+v", zone2Resp.Data.Parent)
	}

	// 10. Available parents for zone1 (should exclude zone1 and zone2)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/zones/options/parents?id="+zone1ID, nil)
	req.Header.Set("Authorization", authHeader)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("available-parents failed: %d %s", rec.Code, rec.Body.String())
	}
	var availParentsResp struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &availParentsResp)
	if len(availParentsResp.Data) != 0 {
		t.Fatalf("expected 0 available parents for root zone with descendants, got %d", len(availParentsResp.Data))
	}

	// 11. Cycle Detection: Update zone1 parent to zone2 (child) -> must fail with 400 cycle_detected
	cycleBody := `{"parent_id":"` + zone2ID + `"}`
	req = httptest.NewRequest(http.MethodPut, "/api/v1/zones/"+zone1ID, bytes.NewBufferString(cycleBody))
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for cycle detection, got %d", rec.Code)
	}
	var errResp struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &errResp)
	if errResp.Error.Code != "cycle_detected" {
		t.Fatalf("expected code cycle_detected, got %s", errResp.Error.Code)
	}

	// 12. Delete Zone Type: should set zone1.type_id to null
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/zone-types/"+floorTypeID, nil)
	req.Header.Set("Authorization", authHeader)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete zone-type failed: %d %s", rec.Code, rec.Body.String())
	}

	// Check zone1 detail -> type should be null
	req = httptest.NewRequest(http.MethodGet, "/api/v1/zones/"+zone1ID, nil)
	req.Header.Set("Authorization", authHeader)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var zone1AfterDeleteResp struct {
		Data struct {
			ID   string `json:"id"`
			Type *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"type"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &zone1AfterDeleteResp)
	if zone1AfterDeleteResp.Data.Type != nil {
		t.Fatalf("expected zone1.type to be null after type deleted, got %+v", zone1AfterDeleteResp.Data.Type)
	}

	// 13. Delete Parent Zone1: should set zone2.parent_id to null (ON DELETE SET NULL)
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/zones/"+zone1ID, nil)
	req.Header.Set("Authorization", authHeader)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete zone1 failed: %d %s", rec.Code, rec.Body.String())
	}

	// Check zone2 detail -> parent should be null
	req = httptest.NewRequest(http.MethodGet, "/api/v1/zones/"+zone2ID, nil)
	req.Header.Set("Authorization", authHeader)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var zone2AfterDeleteResp struct {
		Data struct {
			ID     string `json:"id"`
			Parent *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"parent"`
		} `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &zone2AfterDeleteResp)
	if zone2AfterDeleteResp.Data.Parent != nil {
		t.Fatalf("expected zone2.parent to be null after parent deleted, got %+v", zone2AfterDeleteResp.Data.Parent)
	}
}
