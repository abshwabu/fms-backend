package usecases

import (
	domain "fms/Domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MockBudgetRepo struct {
	mock.Mock
}

func (m *MockBudgetRepo) CreateBudget(b *domain.Budget) error {
	args := m.Called(b)
	return args.Error(0)
}

func (m *MockBudgetRepo) GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Budget), args.Error(1)
}

func (m *MockBudgetRepo) GetAllBudgets() ([]domain.Budget, error) {
	args := m.Called()
	return args.Get(0).([]domain.Budget), args.Error(1)
}

func (m *MockBudgetRepo) UpdateBudget(b *domain.Budget) error {
	args := m.Called(b)
	return args.Error(0)
}

func (m *MockBudgetRepo) GetBudgetsByDepartment(dept string) ([]domain.Budget, error) {
	args := m.Called(dept)
	return args.Get(0).([]domain.Budget), args.Error(1)
}

func (m *MockBudgetRepo) UpdateStatus(id primitive.ObjectID, status domain.BudgetStatus, approvedBy primitive.ObjectID) error {
	args := m.Called(id, status, approvedBy)
	return args.Error(0)
}

func TestCreateBudget_Success(t *testing.T) {
	mockRepo := new(MockBudgetRepo)
	usecase := NewBudgetUsecase(mockRepo)

	budget := &domain.Budget{
		Amount:     1000,
		Department: "Engineering",
	}

	mockRepo.On("CreateBudget", budget).Return(nil)

	err := usecase.CreateBudget(budget)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestCreateBudget_InvalidAmount(t *testing.T) {
	mockRepo := new(MockBudgetRepo)
	usecase := NewBudgetUsecase(mockRepo)

	budget := &domain.Budget{
		Amount:     -50,
		Department: "Engineering",
	}

	err := usecase.CreateBudget(budget)

	assert.Error(t, err)
	assert.Equal(t, "budget amount must be positive", err.Error())
}

func TestApproveBudget_Success(t *testing.T) {
	mockRepo := new(MockBudgetRepo)
	usecase := NewBudgetUsecase(mockRepo)

	budgetID := primitive.NewObjectID().Hex()
	approverID := primitive.NewObjectID().Hex()
	
	budgetOID, _ := primitive.ObjectIDFromHex(budgetID)
	approverOID, _ := primitive.ObjectIDFromHex(approverID)

	mockRepo.On("UpdateStatus", budgetOID, domain.BudgetApproved, approverOID).Return(nil)

	err := usecase.ApproveBudget(budgetID, approverID, "Finance")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestApproveBudget_Unauthorized(t *testing.T) {
	mockRepo := new(MockBudgetRepo)
	usecase := NewBudgetUsecase(mockRepo)

	err := usecase.ApproveBudget("some-id", "some-approver", "Staff")

	assert.Error(t, err)
	assert.Equal(t, "only finance can approve budgets", err.Error())
}
