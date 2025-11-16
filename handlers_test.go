package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupTestDB() {
	os.Setenv("MONGO_DB", "rebac_rbac_example_test")
	os.Setenv("MONGO_URI", "mongodb://localhost:27017")
	os.Setenv("JWT_SECRET", "test-secret")
	ConnectDB()
	Seed()
}

func TestRegisterHandler(t *testing.T) {
	setupTestDB()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/auth/register", RegisterHandler)

	// Test successful registration
	t.Run("Successful registration", func(t *testing.T) {
		body := map[string]string{
			"email":    "newuser@example.com",
			"password": "password123",
			"name":     "New User",
		}
		jsonBody, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		if response["message"] != "ok" {
			t.Errorf("Expected message 'ok', got %v", response["message"])
		}
	})

	// Test duplicate email
	t.Run("Duplicate email", func(t *testing.T) {
		body := map[string]string{
			"email":    "doc@example.com", // Already exists from seed
			"password": "password123",
			"name":     "Duplicate",
		}
		jsonBody, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d. Body: %s", w.Code, w.Body.String())
		}
	})

	// Test invalid email
	t.Run("Invalid email", func(t *testing.T) {
		body := map[string]string{
			"email":    "invalid-email",
			"password": "password123",
		}
		jsonBody, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d. Body: %s", w.Code, w.Body.String())
		}
	})
}

func TestLoginHandler(t *testing.T) {
	setupTestDB()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/auth/login", LoginHandler)

	// Test successful login
	t.Run("Successful login", func(t *testing.T) {
		body := map[string]string{
			"email":    "doc@example.com",
			"password": "password",
		}
		jsonBody, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
		}

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		if response["token"] == nil {
			t.Error("Expected token in response")
		}
	})

	// Test invalid credentials
	t.Run("Invalid credentials", func(t *testing.T) {
		body := map[string]string{
			"email":    "doc@example.com",
			"password": "wrongpassword",
		}
		jsonBody, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d. Body: %s", w.Code, w.Body.String())
		}
	})

	// Test non-existent user
	t.Run("Non-existent user", func(t *testing.T) {
		body := map[string]string{
			"email":    "nonexistent@example.com",
			"password": "password",
		}
		jsonBody, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d. Body: %s", w.Code, w.Body.String())
		}
	})
}

func TestGetRecordRBAC(t *testing.T) {
	setupTestDB()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	records := r.Group("/records")
	records.Use(RequireAuth())
	{
		records.GET("/rbac/:id", RBAC("record:read"), GetRecordRBAC)
	}

	seedData := Seed()
	users := seedData["users"].(map[string]string)
	recordsList := seedData["records"].([]string)
	recordID := recordsList[0]

	// Test successful RBAC access (doctor has record:read permission)
	t.Run("Doctor can access record via RBAC", func(t *testing.T) {
		doctorID := users["doctor"]
		token, _ := CreateToken(MustOID(doctorID))

		req := httptest.NewRequest("GET", "/records/rbac/"+recordID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
		}
	})

	// Test nurse can access (has record:read permission)
	t.Run("Nurse can access record via RBAC", func(t *testing.T) {
		nurseID := users["nurse"]
		token, _ := CreateToken(MustOID(nurseID))

		req := httptest.NewRequest("GET", "/records/rbac/"+recordID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
		}
	})

	// Test patient cannot access (no record:read permission)
	t.Run("Patient cannot access record via RBAC", func(t *testing.T) {
		patientID := users["patient"]
		token, _ := CreateToken(MustOID(patientID))

		req := httptest.NewRequest("GET", "/records/rbac/"+recordID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("Expected status 403, got %d. Body: %s", w.Code, w.Body.String())
		}
	})

	// Test invalid record ID
	t.Run("Invalid record ID", func(t *testing.T) {
		doctorID := users["doctor"]
		token, _ := CreateToken(MustOID(doctorID))

		req := httptest.NewRequest("GET", "/records/rbac/invalid-id", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d. Body: %s", w.Code, w.Body.String())
		}
	})
}

func TestGetRecordReBAC(t *testing.T) {
	setupTestDB()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	records := r.Group("/records")
	records.Use(RequireAuth())
	{
		records.GET("/rebac/:id", ReBACResource("assigned_to"), GetRecordReBAC)
	}

	seedData := Seed()
	users := seedData["users"].(map[string]string)
	recordsList := seedData["records"].([]string)
	recordID := recordsList[0]

	// Test doctor can access (has assigned_to relationship)
	t.Run("Doctor can access record via ReBAC", func(t *testing.T) {
		doctorID := users["doctor"]
		token, _ := CreateToken(MustOID(doctorID))

		req := httptest.NewRequest("GET", "/records/rebac/"+recordID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
		}
	})

	// Test nurse cannot access (no assigned_to relationship)
	t.Run("Nurse cannot access record via ReBAC", func(t *testing.T) {
		nurseID := users["nurse"]
		token, _ := CreateToken(MustOID(nurseID))

		req := httptest.NewRequest("GET", "/records/rebac/"+recordID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("Expected status 403, got %d. Body: %s", w.Code, w.Body.String())
		}
	})
}

func TestGetRecordHybrid(t *testing.T) {
	setupTestDB()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	records := r.Group("/records")
	records.Use(RequireAuth())
	{
		records.GET("/hybrid/:id", GetRecordHybrid)
	}

	seedData := Seed()
	users := seedData["users"].(map[string]string)
	recordsList := seedData["records"].([]string)
	recordID := recordsList[0]

	// Test doctor can access (has RBAC permission)
	t.Run("Doctor can access via hybrid (RBAC)", func(t *testing.T) {
		doctorID := users["doctor"]
		token, _ := CreateToken(MustOID(doctorID))

		req := httptest.NewRequest("GET", "/records/hybrid/"+recordID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
		}
	})

	// Test nurse can access (has RBAC permission)
	t.Run("Nurse can access via hybrid (RBAC)", func(t *testing.T) {
		nurseID := users["nurse"]
		token, _ := CreateToken(MustOID(nurseID))

		req := httptest.NewRequest("GET", "/records/hybrid/"+recordID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
		}
	})
}
