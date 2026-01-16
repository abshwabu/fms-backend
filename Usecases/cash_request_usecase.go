package usecases

import (
	"errors"
	domain "fms/Domain"
	repositories "fms/Repositories"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CashRequestUsecase interface {
	CreateRequest(userID string, req *domain.CashRequest) error
	ApproveRequest(id string, approverRole string) error
	DisburseRequest(id string, disburserRole string, disburserID string) error
	GetAllRequests() ([]domain.CashRequest, error)
}

type cashRequestUsecase struct {
	repo       repositories.CashRequestRepository
	budgetRepo repositories.BudgetRepository
}

func NewCashRequestUsecase(repo repositories.CashRequestRepository, budgetRepo repositories.BudgetRepository) CashRequestUsecase {
	return &cashRequestUsecase{repo: repo, budgetRepo: budgetRepo}
}

func (u *cashRequestUsecase) CreateRequest(userID string, req *domain.CashRequest) error {
	userOID, _ := primitive.ObjectIDFromHex(userID)
	req.UserID = userOID

	if req.Amount <= 0 {
		return errors.New("amount must be positive")
	}

	req.Status = domain.CashPending

	return u.repo.Create(req)
}

func (u *cashRequestUsecase) ApproveRequest(id string, approverRole string) error {
	if approverRole != "Finance" {
		return errors.New("unauthorized")
	}

	oid, _ := primitive.ObjectIDFromHex(id)
	return u.repo.UpdateStatus(oid, domain.CashApproved)
}

func (u *cashRequestUsecase) DisburseRequest(id string, disburserRole string, disburserID string) error {
	if disburserRole != "Finance" && disburserRole != "Admin" {
		return errors.New("unauthorized")
	}

	oid, _ := primitive.ObjectIDFromHex(id)
	disbursedByOID, _ := primitive.ObjectIDFromHex(disburserID)

	// Optionally check current status is approved before disbursing
	req, err := u.repo.FindByID(oid)
	if err != nil {
		return err
	}
	if req.Status != domain.CashApproved {
		return errors.New("request must be approved before disbursement")
	}

	// Deduct from budget
	budget, err := u.budgetRepo.GetBudgetByID(req.BudgetID)
	if err != nil {
		return err
	}

	if budget.RemainingBalance < req.Amount {
		return errors.New("insufficient budget funds")
	}

	budget.SpentAmount += req.Amount
	budget.RemainingBalance -= req.Amount

	if err := u.budgetRepo.UpdateBudget(budget); err != nil {
		return err
	}

	return u.repo.UpdateDisbursed(oid, disbursedByOID)
}

func (u *cashRequestUsecase) GetAllRequests() ([]domain.CashRequest, error) {
	return u.repo.FindAll()
}
