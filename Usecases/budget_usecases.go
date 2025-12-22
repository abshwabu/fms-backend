package usecases

import (
	domain "fms/Domain"
	repositories "fms/Repositories"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BudgetUsecase interface {
	CreateBudget(b *domain.Budget) error
	GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error)
	GetAllBudgets() ([]domain.Budget, error)
}

type budgetUsecase struct {
	budgetRepository repositories.BudgetRepository
}

func NewBudgetUsecase(budgetRepository repositories.BudgetRepository) BudgetUsecase {
	return &budgetUsecase{budgetRepository: budgetRepository}
}

func (u *budgetUsecase) CreateBudget(b *domain.Budget) error {
	return u.budgetRepository.CreateBudget(b)
}

func (u *budgetUsecase) GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error) {
	return u.budgetRepository.GetBudgetByID(id)
}

func (u *budgetUsecase) GetAllBudgets() ([]domain.Budget, error) {
	return u.budgetRepository.GetAllBudgets()
}
