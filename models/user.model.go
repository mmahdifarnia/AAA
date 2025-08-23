package models

import (
	"time"

	"gitlab.testiny.ir/mirror-map/backend/minio"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserBS struct {
	ID            primitive.ObjectID `bson:"_id,omitempty"`
	Username      string             `bson:"username"`
	FirstName     string             `bson:"first_name"`
	LastName      string             `bson:"last_name"`
	Email         string             `bson:"email"`
	Password      string             `bson:"password"`
	Avatar        *minio.FileBS      `bson:"avatar,omitempty"`
	Address       *AddressBS         `bson:"address,omitempty"`
	CooldownUntil time.Time          `bson:"cooldown_until,omitempty"`
	BirthDate     time.Time          `bson:"birth_date,omitempty"`
	ContestDate   time.Time          `bson:"contest_date,omitempty"`
	CreatedAt     time.Time          `bson:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at"`
}

type AddressBS struct {
	Country    string `bson:"country"`
	City       string `bson:"city"`
	Street     string `bson:"street"`
	PostalCode string `bson:"postal_code"`
}

type CreateUserInput struct {
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type UpdateUserInput struct {
	ID        primitive.ObjectID `json:"id"`
	Username  string             `json:"username"`
	FirstName string             `json:"first_name"`
	LastName  string             `json:"last_name"`
	Email     string             `json:"email"`
	Password  string             `json:"password"`
	Avatar    *minio.FileBS      `json:"avatar"`
}
