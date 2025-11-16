package main

import (
    "time"

    "go.mongodb.org/mongo-driver/bson/primitive"
)

type Permission struct {
    ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    Name        string             `bson:"name" json:"name"`
    Description string             `bson:"description,omitempty" json:"description,omitempty"`
}

type Role struct {
    ID          primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
    Name        string               `bson:"name" json:"name"`
    Permissions []primitive.ObjectID `bson:"permissions" json:"permissions"`
}

type User struct {
    ID       primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
    Email    string               `bson:"email" json:"email"`
    Password string               `bson:"password,omitempty" json:"-"`
    Name     string               `bson:"name,omitempty" json:"name,omitempty"`
    Roles    []primitive.ObjectID `bson:"roles" json:"roles"`
    Created  time.Time            `bson:"created_at,omitempty" json:"created_at,omitempty"`
}

type PatientRecord struct {
    ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    PatientName string             `bson:"patientName" json:"patientName"`
    Data        string             `bson:"data" json:"data"`
    Owner       primitive.ObjectID `bson:"owner" json:"owner"`
}

type Relationship struct {
    ID      primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    Subject primitive.ObjectID `bson:"subject" json:"subject"`
    Object  primitive.ObjectID `bson:"object" json:"object"`
    Type    string             `bson:"type" json:"type"`
    Meta    map[string]any     `bson:"meta,omitempty" json:"meta,omitempty"`
}
