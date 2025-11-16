package main

import (
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestHashPassword(t *testing.T) {
	password := "testpassword123"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hash == "" {
		t.Error("HashPassword returned empty string")
	}
	if hash == password {
		t.Error("HashPassword should not return plain password")
	}
}

func TestComparePassword(t *testing.T) {
	password := "testpassword123"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	err = ComparePassword(hash, password)
	if err != nil {
		t.Errorf("ComparePassword should succeed for correct password: %v", err)
	}

	err = ComparePassword(hash, "wrongpassword")
	if err == nil {
		t.Error("ComparePassword should fail for incorrect password")
	}
}

func TestCreateToken(t *testing.T) {
	userID := primitive.NewObjectID()
	token, err := CreateToken(userID)
	if err != nil {
		t.Fatalf("CreateToken failed: %v", err)
	}
	if token == "" {
		t.Error("CreateToken returned empty string")
	}
}

func TestGetUserByID(t *testing.T) {
	os.Setenv("MONGO_DB", "rebac_rbac_example_test")
	ConnectDB()
	seedData := Seed()
	users := seedData["users"].(map[string]string)
	doctorID := users["doctor"]

	oid, err := primitive.ObjectIDFromHex(doctorID)
	if err != nil {
		t.Fatalf("Failed to parse ObjectID: %v", err)
	}

	user, err := GetUserByID(oid)
	if err != nil {
		t.Fatalf("GetUserByID failed: %v", err)
	}
	if user == nil {
		t.Fatal("GetUserByID returned nil user")
	}
	//nolint:staticcheck // t.Fatal above exits, so user is guaranteed non-nil
	if user.Email != "doc@example.com" {
		t.Errorf("Expected email 'doc@example.com', got '%s'", user.Email)
	}
}
