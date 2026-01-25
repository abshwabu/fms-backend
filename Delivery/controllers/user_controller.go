package controllers

import (
	"encoding/json"
	_ "fms/Domain"
	usecases "fms/Usecases"
	"net/http"
	"strings"
)

type UserController struct {
	userUsecase usecases.UserUsecase
}

func NewUserController(u usecases.UserUsecase) *UserController {
	return &UserController{userUsecase: u}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with name, email, password, and department. Role defaults to Staff.
// @Tags users
// @Accept  json
// @Produce  json
// @Param user body object true "User registration info"
// @Success 201 {object} domain.User
// @Failure 400 {string} string "Invalid request payload"
// @Failure 409 {string} string "Email already exists"
// @Router /users/register [post]
func (c *UserController) Register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name       string `json:"name"`
		Email      string `json:"email"`
		Password   string `json:"password"`
		Role       string `json:"role"`
		Department string `json:"department"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if input.Email == "" || input.Department == "" {
		http.Error(w, "Email and Department are required", http.StatusBadRequest)
		return
	}

	// Force role to be "Staff" for public registration
	user, err := c.userUsecase.Register(input.Name, input.Email, input.Password, "Staff", input.Department)
	if err != nil {
		if strings.Contains(err.Error(), "exists") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

// Login godoc
// @Summary User login
// @Description Log in with email and password to receive a JWT token.
// @Tags users
// @Accept  json
// @Produce  json
// @Param login body object true "Login credentials"
// @Success 200 {object} map[string]string "token"
// @Failure 401 {string} string "Invalid credentials"
// @Router /users/login [post]
func (c *UserController) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	token, err := c.userUsecase.Login(input.Email, input.Password)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

// UserProfile godoc
// @Summary Get user profile
// @Description Get the profile of the currently authenticated user.
// @Tags users
// @Produce  json
// @Security ApiKeyAuth
// @Success 200 {object} domain.User
// @Failure 404 {string} string "User not found"
// @Router /users/profile [get]
func (c *UserController) UserProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)
	user, err := c.userUsecase.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(user)
}

// ListUsers godoc
// @Summary List all users
// @Description Get a list of all registered users (Admin only).
// @Tags users
// @Produce  json
// @Security ApiKeyAuth
// @Success 200 {array} domain.User
// @Failure 403 {string} string "Forbidden: Only Admin can list users"
// @Router /users [get]
func (c *UserController) ListUsers(w http.ResponseWriter, r *http.Request) {
	role := r.Context().Value("role").(string)
	if role != "Admin" {
		http.Error(w, "Forbidden: Only Admin can list users", http.StatusForbidden)
		return
	}

	users, _ := c.userUsecase.GetAllUsers()
	json.NewEncoder(w).Encode(users)
}
