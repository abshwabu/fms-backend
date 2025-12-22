package domain

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Budget represents a simple budget entity used by the application.
type Budget struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name        string             `json:"name" bson:"name"`
	Amount      float64            `json:"amount" bson:"amount"`
	Description string             `json:"description,omitempty" bson:"description,omitempty"`
}
