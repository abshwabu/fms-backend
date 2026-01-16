package usecases

import (
	domain "fms/Domain"
	repositories "fms/Repositories"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BudgetServiceBridge struct {
	budgetRepo repositories.BudgetRepository
}

func NewBudgetServiceBridge(repo repositories.BudgetRepository) domain.BudgetService {
	return &BudgetServiceBridge{
		budgetRepo: repo,
	}
}

func (s *BudgetServiceBridge) CheckAvailability(budgetID primitive.ObjectID, amount float64) (bool, error) {
	budget, err := s.budgetRepo.GetBudgetByID(budgetID)
	if err != nil {
		return false, err
	}

	if budget.Amount >= amount {
		return true, nil
	}
	return false, nil
}

func (s *BudgetServiceBridge) DeductFunds(budgetID primitive.ObjectID, amount float64) error {
	budget, _ := s.budgetRepo.GetBudgetByID(budgetID)

	budget.SpentAmount += amount
	budget.RemainingBalance -= amount
	budget.UpdatedAt = time.Now()

	return s.budgetRepo.UpdateBudget(budget)
}
