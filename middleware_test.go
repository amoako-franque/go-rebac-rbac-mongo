package main

import (
    "net/http"
    "net/http/httptest"
    "os"
    "testing"

    "github.com/gin-gonic/gin"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

func setupTestServer() *gin.Engine {
    os.Setenv("MONGO_DB", "rebac_rbac_example_test")
    os.Setenv("MONGO_URI", "mongodb://localhost:27017")
    os.Setenv("JWT_SECRET", "test-secret")
    ConnectDB()
    // seed test DB
    Seed()

    r := gin.Default()
    r.POST("/auth/login", LoginHandler)
    records := r.Group("/records")
    records.Use(RequireAuth())
    {
        records.GET("/rbac/:id", RBAC("record:read"), GetRecordRBAC)
        records.GET("/rebac/:id", ReBACResource("assigned_to"), GetRecordReBAC)
    }
    return r
}

func TestRBACandReBAC(t *testing.T) {
    r := setupTestServer()

    // create a token for first user
    out := Seed()
    users := out["users"].(map[string]string)
    doctorID := users["doctor"]
    token, _ := CreateToken(MustOID(doctorID))

    // request RBAC
    recs := out["records"].([]string)
    recID := recs[0]
    rbacReq := httptest.NewRequest("GET", "/records/rbac/"+recID, nil)
    rbacReq.Header.Set("Authorization", "Bearer "+token)
    rbacW := httptest.NewRecorder()
    r.ServeHTTP(rbacW, rbacReq)
    if rbacW.Code != http.StatusOK {
        t.Fatalf("RBAC route expected 200, got %d, body: %s", rbacW.Code, rbacW.Body.String())
    }

    // request ReBAC
    rebacReq := httptest.NewRequest("GET", "/records/rebac/"+recID, nil)
    rebacReq.Header.Set("Authorization", "Bearer "+token)
    rebacW := httptest.NewRecorder()
    r.ServeHTTP(rebacW, rebacReq)
    if rebacW.Code != http.StatusOK {
        t.Fatalf("ReBAC route expected 200, got %d, body: %s", rebacW.Code, rebacW.Body.String())
    }
}

// helper to create ObjectID
func MustOID(s string) primitive.ObjectID {
    oid, _ := primitive.ObjectIDFromHex(s)
    return oid
}
