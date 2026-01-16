package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CashRequestStatus string

const (
	CashPending   CashRequestStatus = "pending"
	CashApproved  CashRequestStatus = "approved"
	CashDisbursed CashRequestStatus = "disbursed"
	CashRejected  CashRequestStatus = "rejected"
)

type CashRequest struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID      primitive.ObjectID `bson:"user_id" json:"user_id"`
	BudgetID    primitive.ObjectID `bson:"budget_id" json:"budget_id"`
	Amount      float64            `bson:"amount" json:"amount"`
	Description string             `bson:"description" json:"description"`
	Status      CashRequestStatus  `bson:"status" json:"status"`

	ApprovedBy  *primitive.ObjectID `bson:"approved_by,omitempty" json:"approved_by,omitempty"`
	DisbursedBy *primitive.ObjectID `bson:"disbursed_by,omitempty" json:"disbursed_by,omitempty"`

	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

type CashRequestRepository interface {
	Create(req *CashRequest) error
	FindByID(id primitive.ObjectID) (*CashRequest, error)
	FindAll() ([]CashRequest, error)
	UpdateStatus(id primitive.ObjectID, status CashRequestStatus) error
	// UpdateDisbursed sets the request as disbursed and records who disbursed it
	UpdateDisbursed(id primitive.ObjectID, disbursedBy primitive.ObjectID) error
}
