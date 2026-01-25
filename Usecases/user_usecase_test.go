package usecases

import (
	domain "fms/Domain"
	"testing"

	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MockUserRepo struct {
	mock.Mock
}

func (m *MockUserRepo) CreateUser(u *domain.User) error {
	args := m.Called(u)
	return args.Error(0)
}

func (m *MockUserRepo) GetUserByUsername(name string) (*domain.User, error) {
	args := m.Called(name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepo) GetUserByEmail(e string) (*domain.User, error) {
	args := m.Called(e)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepo) GetUserByID(id primitive.ObjectID) (*domain.User, error) { return nil, nil }
func (m *MockUserRepo) GetAllUsers() ([]domain.User, error)                     { return nil, nil }

type MockPwdService struct {
	mock.Mock
}

func (m *MockPwdService) HashPassword(p string) (string, error) {
	args := m.Called(p)
	return args.String(0), args.Error(1)
}

func (m *MockPwdService) CheckPasswordHash(p, h string) bool {
	args := m.Called(p, h)
	return args.Bool(0)
}

type MockJWT struct {
	mock.Mock
}

func (m *MockJWT) GenerateToken(u *domain.User) (string, error) {
	args := m.Called(u)
	return args.String(0), args.Error(1)
}

func (m *MockJWT) ValidateToken(t string) (*jwt.Token, error) { return nil, nil } // Not used here

func TestRegister_Success(t *testing.T) {
	mockRepo := new(MockUserRepo)
	mockPwd := new(MockPwdService)
	mockJWT := new(MockJWT)
	usecase := NewUserUsecase(mockRepo, mockPwd, mockJWT)

	mockRepo.On("GetUserByEmail", "test@test.com").Return(nil, nil)

	mockPwd.On("HashPassword", "password123").Return("hashed_secret", nil)

	mockRepo.On("CreateUser", mock.MatchedBy(func(u *domain.User) bool {
		return u.Name == "newuser" && u.Email == "test@test.com" && u.Role == "Staff"
	})).Return(nil)

	user, err := usecase.Register("newuser", "test@test.com", "password123", "Staff", "IT")

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "newuser", user.Name)
	mockRepo.AssertExpectations(t)
}

func TestLogin_Success(t *testing.T) {
	mockRepo := new(MockUserRepo)
	mockPwd := new(MockPwdService)
	mockJWT := new(MockJWT)
	usecase := NewUserUsecase(mockRepo, mockPwd, mockJWT)

	existingUser := &domain.User{
		Name:     "existing",
		Email:    "existing@test.com",
		Password: "hashed_password",
	}

	mockRepo.On("GetUserByEmail", "existing@test.com").Return(existingUser, nil)
	mockPwd.On("CheckPasswordHash", "password123", "hashed_password").Return(true)
	mockJWT.On("GenerateToken", existingUser).Return("valid_token_123", nil)

	token, err := usecase.Login("existing@test.com", "password123")

	assert.NoError(t, err)
	assert.Equal(t, "valid_token_123", token)
}
