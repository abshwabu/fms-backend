package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ExpenseStatus string

const (
	ExpensePending  ExpenseStatus = "pending"
	ExpenseVerified ExpenseStatus = "verified"
	ExpenseRejected ExpenseStatus = "rejected"
)

type Expense struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	BudgetID   primitive.ObjectID `bson:"budget_id" json:"budget_id"`
	UserID     primitive.ObjectID `bson:"user_id" json:"user_id"`
	Department string             `bson:"department" json:"department"`

	Amount      float64 `bson:"amount" json:"amount"`
	Category    string  `bson:"category" json:"category"`
	Description string  `bson:"description" json:"description"`
	ReceiptURL  string  `bson:"receipt_url,omitempty" json:"receipt_url,omitempty"`

	Status ExpenseStatus `bson:"status" json:"status"`

	VerifiedBy *primitive.ObjectID `bson:"verified_by,omitempty" json:"verified_by,omitempty"`
	VerifiedAt *time.Time          `bson:"verified_at,omitempty" json:"verified_at,omitempty"`

	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

type ExpenseUseCase interface {
	CreateExpense(userID string, expense *Expense) error
	GetExpenses(userID string, role string) ([]*Expense, error)
	GetExpenseByID(id string) (*Expense, error)
	VerifyExpense(expenseID string, verifierID string, action string) error
	// AddReceipt attaches a receipt URL/path to an expense
	AddReceipt(expenseID string, receiptPath string) error
	GetTotalSpending() ([]primitive.M, error)
}

type BudgetService interface {
	CheckAvailability(budgetID primitive.ObjectID, amount float64) (bool, error)
	DeductFunds(budgetID primitive.ObjectID, amount float64) error
}

type ExpenseRepository interface {
	Create(expense *Expense) error
	FindAll(filter interface{}) ([]*Expense, error)
	FindByID(id primitive.ObjectID) (*Expense, error)
	Update(expense *Expense) error
	GetTotalSpendingByCategory() ([]primitive.M, error)
}
