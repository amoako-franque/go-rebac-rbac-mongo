package main

import (
    "context"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

var jwtSecret []byte

func init() {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        secret = "secret"
    }
    jwtSecret = []byte(secret)
}

func HashPassword(pw string) (string, error) {
    bs, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
    return string(bs), err
}

func ComparePassword(hash, pw string) error {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw))
}

func CreateToken(userID primitive.ObjectID) (string, error) {
    claims := jwt.MapClaims{
        "userId": userID.Hex(),
        "exp":    time.Now().Add(7 * 24 * time.Hour).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
}

func GetUserByID(id primitive.ObjectID) (*User, error) {
    var u User
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    err := Collection("users").FindOne(ctx, bson.M{"_id": id}).Decode(&u)
    if err != nil {
        return nil, err
    }
    return &u, nil
}
