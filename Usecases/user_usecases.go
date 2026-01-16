package usecases

import (
	"errors"
	domain "fms/Domain"
	infrastructure "fms/Infrastructure"
	"log"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserUsecase interface {
	Register(username, email, password, role, department string) (*domain.User, error)
	Login(email, password string) (string, error)
	GetUserByID(id string) (*domain.User, error)
	GetAllUsers() ([]domain.User, error)
}

type userUsecase struct {
	userRepository  domain.UserRepository
	passwordService infrastructure.PasswordService
	jwtService      infrastructure.JWTService
}

func NewUserUsecase(userRepo domain.UserRepository, pwdService infrastructure.PasswordService, jwtService infrastructure.JWTService) UserUsecase {
	return &userUsecase{
		userRepository:  userRepo,
		passwordService: pwdService,
		jwtService:      jwtService,
	}
}

func (u *userUsecase) Register(username, email, password, role, department string) (*domain.User, error) {
	existingUser, err := u.userRepository.GetUserByEmail(email)
	if err == nil && existingUser != nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := u.passwordService.HashPassword(password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &domain.User{
		Name:       username,
		Email:      email,
		Password:   hashedPassword,
		Role:       domain.UserRole(role),
		Department: department,
	}

	err = u.userRepository.CreateUser(user)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

func (u *userUsecase) Login(email, password string) (string, error) {
	user, err := u.userRepository.GetUserByEmail(email)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return "", errors.New("invalid credentials")
		}
		return "", err
	}
	if !u.passwordService.CheckPasswordHash(password, user.Password) {
		return "", errors.New("invalid credentials")
	}
	return u.jwtService.GenerateToken(user)
}

func (u *userUsecase) GetUserByID(id string) (*domain.User, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	return u.userRepository.GetUserByID(oid)
}

func (u *userUsecase) GetAllUsers() ([]domain.User, error) {
	return u.userRepository.GetAllUsers()
}
