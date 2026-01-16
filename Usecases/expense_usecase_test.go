package usecases

import (
	domain "fms/Domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MockExpenseRepo struct {
	mock.Mock
}

func (m *MockExpenseRepo) FindByID(id primitive.ObjectID) (*domain.Expense, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Expense), args.Error(1)
}

func (m *MockExpenseRepo) Update(expense *domain.Expense) error {
	args := m.Called(expense)
	return args.Error(0)
}

func (m *MockExpenseRepo) Create(e *domain.Expense) error                     { return nil }
func (m *MockExpenseRepo) FindAll(f interface{}) ([]*domain.Expense, error)   { return nil, nil }
func (m *MockExpenseRepo) GetTotalSpendingByCategory() ([]primitive.M, error) { return nil, nil }

type MockBudgetService struct {
	mock.Mock
}

func (m *MockBudgetService) CheckAvailability(bid primitive.ObjectID, amt float64) (bool, error) {
	args := m.Called(bid, amt)
	return args.Bool(0), args.Error(1)
}

func (m *MockBudgetService) DeductFunds(bid primitive.ObjectID, amt float64) error {
	args := m.Called(bid, amt)
	return args.Error(0)
}

func TestVerifyExpense_Success(t *testing.T) {
	mockExpenseRepo := new(MockExpenseRepo)
	mockBudgetService := new(MockBudgetService)
	usecase := NewExpenseUseCase(mockExpenseRepo, mockBudgetService)

	expenseID := primitive.NewObjectID()
	budgetID := primitive.NewObjectID()
	verifierID := primitive.NewObjectID().Hex()

	existingExpense := &domain.Expense{
		ID:       expenseID,
		BudgetID: budgetID,
		Amount:   100.0,
		Status:   domain.ExpensePending,
	}

	mockExpenseRepo.On("FindByID", expenseID).Return(existingExpense, nil)

	mockBudgetService.On("CheckAvailability", budgetID, 100.0).Return(true, nil)

	mockBudgetService.On("DeductFunds", budgetID, 100.0).Return(nil)

	mockExpenseRepo.On("Update", mock.MatchedBy(func(e *domain.Expense) bool {
		return e.Status == domain.ExpenseVerified && e.VerifiedBy != nil
	})).Return(nil)

	err := usecase.VerifyExpense(expenseID.Hex(), verifierID, "approve")

	assert.NoError(t, err)
	mockExpenseRepo.AssertExpectations(t)
	mockBudgetService.AssertExpectations(t)
}

func TestVerifyExpense_InsufficientFunds(t *testing.T) {
	mockExpenseRepo := new(MockExpenseRepo)
	mockBudgetService := new(MockBudgetService)
	usecase := NewExpenseUseCase(mockExpenseRepo, mockBudgetService)

	expenseID := primitive.NewObjectID()
	budgetID := primitive.NewObjectID()
	existingExpense := &domain.Expense{ID: expenseID, BudgetID: budgetID, Amount: 5000.0, Status: domain.ExpensePending}

	mockExpenseRepo.On("FindByID", expenseID).Return(existingExpense, nil)

	mockBudgetService.On("CheckAvailability", budgetID, 5000.0).Return(false, nil)

	err := usecase.VerifyExpense(expenseID.Hex(), "verifier", "approve")

	assert.Error(t, err)
	assert.Equal(t, "insufficient budget funds", err.Error())
	mockBudgetService.AssertNotCalled(t, "DeductFunds")
}
