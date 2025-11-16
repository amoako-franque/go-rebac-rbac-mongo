package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const ctxUserKey = "user"

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "missing token"})
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			if t.Method.Alg() != "HS256" {
				return nil, fmt.Errorf("invalid signing method")
			}
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid token"})
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid token claims"})
			return
		}
		uidHex, _ := claims["userId"].(string)
		uid, err := primitive.ObjectIDFromHex(uidHex)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid user id in token"})
			return
		}
		user, err := GetUserByID(uid)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "user not found"})
			return
		}
		c.Set(ctxUserKey, user)
		c.Next()
	}
}

func GetCtxUser(c *gin.Context) (*User, bool) {
	v, ok := c.Get(ctxUserKey)
	if !ok {
		return nil, false
	}
	u, ok := v.(*User)
	return u, ok
}

func RBAC(permissionName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := GetCtxUser(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "unauthenticated"})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var roles []Role
		if len(user.Roles) == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "forbidden (rbac)"})
			return
		}
		cursor, err := Collection("roles").Find(ctx, bson.M{"_id": bson.M{"$in": user.Roles}})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "rbac error"})
			return
		}
		if err := cursor.All(ctx, &roles); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "rbac error decode"})
			return
		}
		permIDs := make([]primitive.ObjectID, 0)
		for _, r := range roles {
			permIDs = append(permIDs, r.Permissions...)
		}
		if len(permIDs) == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "forbidden (rbac)"})
			return
		}
		var perms []Permission
		cur2, err := Collection("permissions").Find(ctx, bson.M{"_id": bson.M{"$in": permIDs}})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "rbac error 2"})
			return
		}
		if err := cur2.All(ctx, &perms); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "rbac error decode 2"})
			return
		}
		hasPermission := false
		for _, p := range perms {
			if p.Name == permissionName {
				hasPermission = true
				break
			}
		}
		if !hasPermission {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "forbidden (rbac)"})
			return
		}

		if id := c.Param("id"); id != "" {
			recID, err := primitive.ObjectIDFromHex(id)
			if err == nil {
				var rec PatientRecord
				if err := Collection("records").FindOne(ctx, bson.M{"_id": recID}).Decode(&rec); err == nil {
					if rec.Owner == user.ID {
						c.Next()
						return
					}
					relCount, _ := Collection("relationships").CountDocuments(ctx, bson.M{
						"subject": user.ID,
						"object":  rec.Owner,
						"type":    "assigned_to",
					})
					if relCount > 0 {
						c.Next()
						return
					}
					c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "forbidden (rbac: no access to this resource)"})
					return
				}
			}
		}

		c.Next()
	}
}

func ReBACResource(relationType string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := GetCtxUser(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "unauthenticated"})
			return
		}
		id := c.Param("id")
		if id == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "id required"})
			return
		}
		recID, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
			return
		}
		var rec PatientRecord
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := Collection("records").FindOne(ctx, bson.M{"_id": recID}).Decode(&rec); err != nil {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": "record not found"})
			return
		}
		cnt, err := Collection("relationships").CountDocuments(ctx, bson.M{
			"subject": user.ID,
			"object":  rec.Owner,
			"type":    relationType,
		})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "rebac error"})
			return
		}
		if cnt == 0 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "forbidden (rebac)"})
			return
		}
		c.Next()
	}
}
