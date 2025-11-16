package main

import (
    "context"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

func RegisterHandler(c *gin.Context) {
    type req struct {
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required"`
        Name     string `json:"name"`
    }
    var body req
    if err := c.ShouldBindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
        return
    }
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    count, _ := Collection("users").CountDocuments(ctx, bson.M{"email": body.Email})
    if count > 0 {
        c.JSON(http.StatusBadRequest, gin.H{"message": "user exists"})
        return
    }
    hashed, _ := HashPassword(body.Password)
    u := User{
        Email:    body.Email,
        Password: hashed,
        Name:     body.Name,
        Created:  time.Now(),
        Roles:    []primitive.ObjectID{},
    }
    res, _ := Collection("users").InsertOne(ctx, u)
    c.JSON(http.StatusOK, gin.H{"message": "ok", "userId": res.InsertedID})
}

func LoginHandler(c *gin.Context) {
    type req struct {
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required"`
    }
    var body req
    if err := c.ShouldBindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
        return
    }
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    var u User
    if err := Collection("users").FindOne(ctx, bson.M{"email": body.Email}).Decode(&u); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid creds"})
        return
    }
    if err := ComparePassword(u.Password, body.Password); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid creds"})
        return
    }
    token, _ := CreateToken(u.ID)
    c.JSON(http.StatusOK, gin.H{"token": token})
}

func GetRecordRBAC(c *gin.Context) {
    id := c.Param("id")
    recID, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
        return
    }
    var rec PatientRecord
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := Collection("records").FindOne(ctx, bson.M{"_id": recID}).Decode(&rec); err != nil {
        c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
        return
    }
    c.JSON(http.StatusOK, rec)
}

func GetRecordReBAC(c *gin.Context) {
    GetRecordRBAC(c)
}

func GetRecordHybrid(c *gin.Context) {
    user, _ := GetCtxUser(c)
    id := c.Param("id")
    recID, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
        return
    }

    // First, get the record to check ownership
    var rec PatientRecord
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := Collection("records").FindOne(ctx, bson.M{"_id": recID}).Decode(&rec); err != nil {
        c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
        return
    }

    // Check if user owns the record
    if rec.Owner == user.ID {
        GetRecordRBAC(c)
        return
    }

    // Check RBAC permission first
    permAllowed := false
    var roles []Role
    if len(user.Roles) > 0 {
        if cur, err := Collection("roles").Find(ctx, bson.M{"_id": bson.M{"$in": user.Roles}}); err == nil {
            _ = cur.All(ctx, &roles)
        }
    }
    permIDs := []primitive.ObjectID{}
    for _, r := range roles {
        permIDs = append(permIDs, r.Permissions...)
    }
    if len(permIDs) > 0 {
        var perms []Permission
        if cur2, err := Collection("permissions").Find(ctx, bson.M{"_id": bson.M{"$in": permIDs}}); err == nil {
            _ = cur2.All(ctx, &perms)
            for _, p := range perms {
                if p.Name == "record:read" {
                    permAllowed = true
                    break
                }
            }
        }
    }

    // If user has RBAC permission, check if they have relationship with owner
    if permAllowed {
        relCount, _ := Collection("relationships").CountDocuments(ctx, bson.M{
            "subject": user.ID,
            "object":  rec.Owner,
            "type":    "assigned_to",
        })
        if relCount > 0 {
            GetRecordRBAC(c)
            return
        }
        // User has permission but no relationship - deny access
        c.JSON(http.StatusForbidden, gin.H{"message": "forbidden (hybrid: no relationship with resource owner)"})
        return
    }

    // Fall back to ReBAC check
    ReBACResource("assigned_to")(c)
    if c.IsAborted() {
        return
    }
    GetRecordRBAC(c)
}
