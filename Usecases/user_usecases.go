package usecases

import (
	"errors"
	domain "fms/Domain"
	infrastructure "fms/Infrastructure"
	repositories "fms/Repositories"
	"log"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserUsecase interface {
	Register(username, password, role string) (*domain.User, error)
	Login(username, password string) (string, error)
	GetUserByID(id string) (*domain.User, error)
	GetAllUsers() ([]domain.User, error)
}

type userUsecase struct {
	userRepository  repositories.UserRepository
	passwordService infrastructure.PasswordService
	jwtService      infrastructure.JWTService
}

func NewUserUsecase(userRepository repositories.UserRepository, passwordService infrastructure.PasswordService, jwtService infrastructure.JWTService) UserUsecase {
	return &userUsecase{
		userRepository:  userRepository,
		passwordService: passwordService,
		jwtService:      jwtService,
	}
}

func (u *userUsecase) Register(username, password, role string) (*domain.User, error) {
	// Check if user already exists
	existingUser, err := u.userRepository.GetUserByUsername(username)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		log.Printf("Error checking for existing user: %v", err)
		return nil, errors.New("failed to check for existing user")
	}
	if existingUser != nil {
		return nil, errors.New("user with this username already exists")
	}

	hashedPassword, err := u.passwordService.HashPassword(password)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return nil, errors.New("failed to hash password")
	}

	user := &domain.User{
		Username: username,
		Password: hashedPassword,
		Role:     role,
	}

	err = u.userRepository.CreateUser(user)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

func (u *userUsecase) Login(username, password string) (string, error) {
	user, err := u.userRepository.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return "", errors.New("invalid credentials")
		}
		log.Printf("Error getting user by username: %v", err)
		return "", errors.New("failed to retrieve user")
	}

	if !u.passwordService.CheckPasswordHash(password, user.Password) {
		return "", errors.New("invalid credentials")
	}

	token, err := u.jwtService.GenerateToken(user)
	if err != nil {
		log.Printf("Error generating JWT token: %v", err)
		return "", errors.New("failed to generate authentication token")
	}

	return token, nil
}

func (u *userUsecase) GetUserByID(id string) (*domain.User, error) {
	// Convert hex ID to ObjectID and delegate to repository
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	return u.userRepository.GetUserByID(oid)
}

func (u *userUsecase) GetAllUsers() ([]domain.User, error) {
	return u.userRepository.GetAllUsers()
}
