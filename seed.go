package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Seed() map[string]any {
	ConnectDB()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_ = Collection("permissions").Drop(ctx)
	_ = Collection("roles").Drop(ctx)
	_ = Collection("users").Drop(ctx)
	_ = Collection("records").Drop(ctx)
	_ = Collection("relationships").Drop(ctx)

	permRead := Permission{Name: "record:read", Description: "Read patient records"}
	permWrite := Permission{Name: "record:write", Description: "Write patient records"}

	prRes, _ := Collection("permissions").InsertMany(ctx, []interface{}{permRead, permWrite})
	prIDs := prRes.InsertedIDs

	doctorRole := Role{Name: "doctor", Permissions: []primitive.ObjectID{prIDs[0].(primitive.ObjectID), prIDs[1].(primitive.ObjectID)}}
	nurseRole := Role{Name: "nurse", Permissions: []primitive.ObjectID{prIDs[0].(primitive.ObjectID)}}
	adminRole := Role{Name: "admin", Permissions: []primitive.ObjectID{prIDs[0].(primitive.ObjectID), prIDs[1].(primitive.ObjectID)}}

	rRes, _ := Collection("roles").InsertMany(ctx, []interface{}{doctorRole, nurseRole, adminRole})
	rIDs := rRes.InsertedIDs

	hash, _ := HashPassword("password")
	doctor := User{Email: "doc@example.com", Password: hash, Name: "Dr Alice", Roles: []primitive.ObjectID{rIDs[0].(primitive.ObjectID)}, Created: time.Now()}
	nurse := User{Email: "nurse@example.com", Password: hash, Name: "Nora Nurse", Roles: []primitive.ObjectID{rIDs[1].(primitive.ObjectID)}, Created: time.Now()}
	patient := User{Email: "patient@example.com", Password: hash, Name: "Patient Paul", Roles: []primitive.ObjectID{}, Created: time.Now()}
	outsider := User{Email: "outsider@example.com", Password: hash, Name: "Outsider", Roles: []primitive.ObjectID{}, Created: time.Now()}

	uRes, _ := Collection("users").InsertMany(ctx, []interface{}{doctor, nurse, patient, outsider})
	uIDs := uRes.InsertedIDs

	record1 := PatientRecord{PatientName: "Patient Paul", Data: "Record A", Owner: uIDs[2].(primitive.ObjectID)}
	record2 := PatientRecord{PatientName: "Patient Paul", Data: "Record B", Owner: uIDs[2].(primitive.ObjectID)}
	recRes, _ := Collection("records").InsertMany(ctx, []interface{}{record1, record2})
	recIDs := recRes.InsertedIDs

	rel := Relationship{Subject: uIDs[0].(primitive.ObjectID), Object: uIDs[2].(primitive.ObjectID), Type: "assigned_to"}
	_, _ = Collection("relationships").InsertOne(ctx, rel)

	// Fetch roles to get role names
	var roles []Role
	cursor, _ := Collection("roles").Find(ctx, bson.M{})
	_ = cursor.All(ctx, &roles)
	roleMap := make(map[primitive.ObjectID]string)
	for _, r := range roles {
		roleMap[r.ID] = r.Name
	}

	// Log users with their email, role, and password
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("SEEDED USERS - Login Credentials")
	fmt.Println(strings.Repeat("=", 80))

	users := []struct {
		user     User
		roleName string
	}{
		{doctor, "doctor"},
		{nurse, "nurse"},
		{patient, "none"},
		{outsider, "none"},
	}

	for i, u := range users {
		roleNames := []string{}
		for _, roleID := range u.user.Roles {
			if roleName, ok := roleMap[roleID]; ok {
				roleNames = append(roleNames, roleName)
			}
		}
		roleStr := "none"
		if len(roleNames) > 0 {
			roleStr = strings.Join(roleNames, ", ")
		}

		fmt.Printf("\n[User %d]\n", i+1)
		fmt.Printf("  Email:    %s\n", u.user.Email)
		fmt.Printf("  Name:     %s\n", u.user.Name)
		fmt.Printf("  Role:     %s\n", roleStr)
		fmt.Printf("  Password: password\n")
		fmt.Printf("  %s\n", strings.Repeat("-", 76))
	}

	// Log patient records
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("SEEDED PATIENT RECORDS")
	fmt.Println(strings.Repeat("=", 80))

	// Fetch user emails for owner display
	userMap := make(map[primitive.ObjectID]string)
	userMap[uIDs[0].(primitive.ObjectID)] = doctor.Email
	userMap[uIDs[1].(primitive.ObjectID)] = nurse.Email
	userMap[uIDs[2].(primitive.ObjectID)] = patient.Email
	userMap[uIDs[3].(primitive.ObjectID)] = outsider.Email

	records := []PatientRecord{record1, record2}
	for i, rec := range records {
		ownerEmail := "unknown"
		if email, ok := userMap[rec.Owner]; ok {
			ownerEmail = email
		}

		fmt.Printf("\n[Record %d]\n", i+1)
		fmt.Printf("  Record ID:  %s\n", recIDs[i].(primitive.ObjectID).Hex())
		fmt.Printf("  Patient:     %s\n", rec.PatientName)
		fmt.Printf("  Data:        %s\n", rec.Data)
		fmt.Printf("  Owner Email: %s\n", ownerEmail)
		fmt.Printf("  Owner ID:    %s\n", rec.Owner.Hex())
		fmt.Printf("  %s\n", strings.Repeat("-", 76))
	}

	// Log relationships
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("SEEDED RELATIONSHIPS")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("\n[Relationship]\n")
	fmt.Printf("  Type:        %s\n", rel.Type)
	fmt.Printf("  Subject:     %s (Doctor - %s)\n", rel.Subject.Hex(), userMap[rel.Subject])
	fmt.Printf("  Object:      %s (Patient - %s)\n", rel.Object.Hex(), userMap[rel.Object])
	fmt.Printf("  Description: Doctor is assigned to Patient\n")
	fmt.Printf("  %s\n", strings.Repeat("-", 76))

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("Database seeded successfully!")
	fmt.Println(strings.Repeat("=", 80) + "\n")

	out := map[string]any{
		"users": map[string]string{
			"doctor":   uIDs[0].(primitive.ObjectID).Hex(),
			"nurse":    uIDs[1].(primitive.ObjectID).Hex(),
			"patient":  uIDs[2].(primitive.ObjectID).Hex(),
			"outsider": uIDs[3].(primitive.ObjectID).Hex(),
		},
		"records": []string{recIDs[0].(primitive.ObjectID).Hex(), recIDs[1].(primitive.ObjectID).Hex()},
	}
	log.Println(out)
	return out
}
