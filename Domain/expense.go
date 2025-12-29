package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Expense struct {
	ID          primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	BudgetID    primitive.ObjectID  `bson:"budget_id" json:"budget_id"`
	UserID      primitive.ObjectID  `bson:"user_id" json:"user_id"`
	Amount      float64             `bson:"amount" json:"amount"`
	Category    string              `bson:"category" json:"category"`
	Description string              `bson:"description" json:"description"`
	Status      string              `bson:"status" json:"status"`
	Receipts    []string            `bson:"receipts" json:"receipts"`
	CreatedAt   time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time           `bson:"updated_at" json:"updated_at"`
	VerifiedBy  *primitive.ObjectID `bson:"verified_by,omitempty" json:"verified_by,omitempty"`
	VerifiedAt  *time.Time          `bson:"verified_at,omitempty" json:"verified_at,omitempty"`
}

type ExpenseRepository interface {
	Create(expense *Expense) error
	FindAll(filter interface{}) ([]*Expense, error)
	FindByID(id primitive.ObjectID) (*Expense, error)
	Update(expense *Expense) error
}

type ExpenseUseCase interface {
	CreateExpense(userID string, expense *Expense) error
	GetExpenses(userID string, role string) ([]*Expense, error)
	GetExpenseByID(id string) (*Expense, error)
}

type BudgetService interface {
	CheckAvailability(budgetID primitive.ObjectID, amount float64) (bool, error)
	DeductFunds(budgetID primitive.ObjectID, amount float64) error
}
