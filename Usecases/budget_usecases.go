package usecases

import (
	"errors"
	domain "fms/Domain"
	repositories "fms/Repositories"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BudgetUsecase interface {
	CreateBudget(b *domain.Budget) error
	GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error)
	GetAllBudgets() ([]domain.Budget, error)
	GetBudgetsByDepartment(dept string) ([]domain.Budget, error)
	ApproveBudget(id string, approverID string, approverRole string) error
}

type budgetUsecase struct {
	budgetRepository repositories.BudgetRepository
}

func NewBudgetUsecase(repo repositories.BudgetRepository) BudgetUsecase {
	return &budgetUsecase{budgetRepository: repo}
}

func (u *budgetUsecase) CreateBudget(b *domain.Budget) error {
	if b.Amount <= 0 {
		return errors.New("budget amount must be positive")
	}
	if b.Department == "" {
		return errors.New("budget must belong to a department")
	}
	return u.budgetRepository.CreateBudget(b)
}

func (u *budgetUsecase) ApproveBudget(id string, approverID string, approverRole string) error {
	if approverRole != "Finance" && approverRole != "Admin" {
		return errors.New("only finance can approve budgets")
	}

	budgetOID, _ := primitive.ObjectIDFromHex(id)
	approverOID, _ := primitive.ObjectIDFromHex(approverID)

	return u.budgetRepository.UpdateStatus(budgetOID, domain.BudgetApproved, approverOID)
}

func (u *budgetUsecase) GetBudgetsByDepartment(dept string) ([]domain.Budget, error) {
	return u.budgetRepository.GetBudgetsByDepartment(dept)
}

func (u *budgetUsecase) GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error) {
	return u.budgetRepository.GetBudgetByID(id)
}

func (u *budgetUsecase) GetAllBudgets() ([]domain.Budget, error) {
	return u.budgetRepository.GetAllBudgets()
}
