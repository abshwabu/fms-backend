package domain

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID       primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Username string             `json:"username" bson:"username" unique:"true"`
	Password string             `json:"password" bson:"password"` // Storing hashed password
	Role     string             `json:"role" bson:"role"`         // e.g., "Finance", "Staff"
}
