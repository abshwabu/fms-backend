package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BudgetStatus string

const (
	BudgetPending  BudgetStatus = "pending"
	BudgetApproved BudgetStatus = "approved"
	BudgetRejected BudgetStatus = "rejected"
)

type Budget struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Department       string             `bson:"department" json:"department"`
	Title            string             `bson:"title" json:"title"`
	Amount           float64            `bson:"amount" json:"amount"`
	SpentAmount      float64            `bson:"spent_amount" json:"spent_amount"`
	RemainingBalance float64            `bson:"remaining_balance" json:"remaining_balance"`
	Status           BudgetStatus       `bson:"status" json:"status"`

	PeriodStart time.Time `bson:"period_start" json:"period_start"`
	PeriodEnd   time.Time `bson:"period_end" json:"period_end"`

	CreatedBy  primitive.ObjectID  `bson:"created_by" json:"created_by"`
	ApprovedBy *primitive.ObjectID `bson:"approved_by,omitempty" json:"approved_by,omitempty"`

	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

type BudgetRepository interface {
	CreateBudget(b *Budget) error
	GetBudgetByID(id primitive.ObjectID) (*Budget, error)
	GetAllBudgets() ([]Budget, error)
	UpdateBudget(b *Budget) error
	GetBudgetsByDepartment(dept string) ([]Budget, error)
	UpdateStatus(id primitive.ObjectID, status BudgetStatus, approvedBy primitive.ObjectID) error
}
