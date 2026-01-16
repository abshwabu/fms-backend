package usecases

import (
	domain "fms/Domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockCashRequestRepository
type MockCashRequestRepository struct {
	mock.Mock
}

func (m *MockCashRequestRepository) Create(req *domain.CashRequest) error {
	args := m.Called(req)
	return args.Error(0)
}
func (m *MockCashRequestRepository) FindByID(id primitive.ObjectID) (*domain.CashRequest, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.CashRequest), args.Error(1)
}
func (m *MockCashRequestRepository) FindAll() ([]domain.CashRequest, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.CashRequest), args.Error(1)
}
func (m *MockCashRequestRepository) UpdateStatus(id primitive.ObjectID, status domain.CashRequestStatus) error {
	args := m.Called(id, status)
	return args.Error(0)
}
func (m *MockCashRequestRepository) UpdateDisbursed(id primitive.ObjectID, disbursedBy primitive.ObjectID) error {
	args := m.Called(id, disbursedBy)
	return args.Error(0)
}

// MockBudgetRepository
type MockBudgetRepository struct {
	mock.Mock
}

func (m *MockBudgetRepository) CreateBudget(b *domain.Budget) error { return nil }
func (m *MockBudgetRepository) GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Budget), args.Error(1)
}
func (m *MockBudgetRepository) GetAllBudgets() ([]domain.Budget, error) { return nil, nil }
func (m *MockBudgetRepository) UpdateBudget(b *domain.Budget) error {
	args := m.Called(b)
	return args.Error(0)
}
func (m *MockBudgetRepository) GetBudgetsByDepartment(dept string) ([]domain.Budget, error) {
	return nil, nil
}
func (m *MockBudgetRepository) UpdateStatus(id primitive.ObjectID, status domain.BudgetStatus, approvedBy primitive.ObjectID) error {
	return nil
}

func TestDisburseRequest_Success(t *testing.T) {
	mockRepo := new(MockCashRequestRepository)
	mockBudgetRepo := new(MockBudgetRepository)
	usecase := NewCashRequestUsecase(mockRepo, mockBudgetRepo)

	reqID := primitive.NewObjectID()
	budgetID := primitive.NewObjectID()
	disburserID := primitive.NewObjectID()

	req := &domain.CashRequest{
		ID:       reqID,
		BudgetID: budgetID,
		Amount:   100.0,
		Status:   domain.CashApproved,
	}

	budget := &domain.Budget{
		ID:               budgetID,
		Amount:           1000.0,
		SpentAmount:      0.0,
		RemainingBalance: 1000.0,
	}

	mockRepo.On("FindByID", reqID).Return(req, nil)
	mockBudgetRepo.On("GetBudgetByID", budgetID).Return(budget, nil)
	
	mockBudgetRepo.On("UpdateBudget", mock.MatchedBy(func(b *domain.Budget) bool {
		return b.SpentAmount == 100.0 && b.RemainingBalance == 900.0
	})).Return(nil)

	mockRepo.On("UpdateDisbursed", reqID, disburserID).Return(nil)

	err := usecase.DisburseRequest(reqID.Hex(), "Finance", disburserID.Hex())

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
	mockBudgetRepo.AssertExpectations(t)
}

func TestDisburseRequest_InsufficientFunds(t *testing.T) {
	mockRepo := new(MockCashRequestRepository)
	mockBudgetRepo := new(MockBudgetRepository)
	usecase := NewCashRequestUsecase(mockRepo, mockBudgetRepo)

	reqID := primitive.NewObjectID()
	budgetID := primitive.NewObjectID()
	disburserID := primitive.NewObjectID()

	req := &domain.CashRequest{
		ID:       reqID,
		BudgetID: budgetID,
		Amount:   1000.0,
		Status:   domain.CashApproved,
	}

	budget := &domain.Budget{
		ID:               budgetID,
		Amount:           500.0,
		SpentAmount:      0.0,
		RemainingBalance: 500.0,
	}

	mockRepo.On("FindByID", reqID).Return(req, nil)
	mockBudgetRepo.On("GetBudgetByID", budgetID).Return(budget, nil)

	err := usecase.DisburseRequest(reqID.Hex(), "Finance", disburserID.Hex())

	assert.Error(t, err)
	assert.Equal(t, "insufficient budget funds", err.Error())
	mockBudgetRepo.AssertNotCalled(t, "UpdateBudget")
	mockRepo.AssertNotCalled(t, "UpdateDisbursed")
}
