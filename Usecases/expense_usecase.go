package usecases

import (
	"errors"
	Domain "fms/Domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type expenseUseCase struct {
	expenseRepo   Domain.ExpenseRepository
	budgetService Domain.BudgetService
	timeout       time.Duration
}

func NewExpenseUseCase(repo Domain.ExpenseRepository) Domain.ExpenseUseCase {
	return &expenseUseCase{
		expenseRepo: repo,
	}
}

func (u *expenseUseCase) CreateExpense(userID string, expense *Domain.Expense) error {
	userObjectID, _ := primitive.ObjectIDFromHex(userID)
	expense.UserID = userObjectID

	if expense.Amount <= 0 {
		return errors.New("amount must be positive")
	}

	return u.expenseRepo.Create(expense)
}

func (u *expenseUseCase) GetExpenses(userID string, role string) ([]*Domain.Expense, error) {
	if role == "Finance" || role == "Admin" {
		return u.expenseRepo.FindAll(bson.M{})
	}

	userObjectID, _ := primitive.ObjectIDFromHex(userID)
	return u.expenseRepo.FindAll(bson.M{"user_id": userObjectID})
}

func (u *expenseUseCase) GetExpenseByID(id string) (*Domain.Expense, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	return u.expenseRepo.FindByID(oid)
}

func (u *expenseUseCase) VerifyExpense(expenseID string, verifierID string, action string) error {
	id, _ := primitive.ObjectIDFromHex(expenseID)
	expense, err := u.expenseRepo.FindByID(id)
	if err != nil {
		return err
	}

	if expense.Status != "pending" {
		return errors.New("expense is already processed")
	}

	if action == "reject" {
		expense.Status = "rejected"
		return u.expenseRepo.Update(expense)
	}

	// IF APPROVING:
	// 1. Check if budget has money
	hasFunds, err := u.budgetService.CheckAvailability(expense.BudgetID, expense.Amount)
	if !hasFunds {
		return errors.New("insufficient budget funds")
	}

	// 2. Deduct money 
	err = u.budgetService.DeductFunds(expense.BudgetID, expense.Amount)
	if err != nil {
		return errors.New("failed to update budget")
	}

	// 3. Mark expense as verified
	verifierObj, _ := primitive.ObjectIDFromHex(verifierID)
	now := time.Now()
	expense.Status = "verified"
	expense.VerifiedBy = &verifierObj
	expense.VerifiedAt = &now

	return u.expenseRepo.Update(expense)
}
