package routers

import (
	"fms/Delivery/controllers"
	infrastructure "fms/Infrastructure"
	repositories "fms/Repositories"
	usecases "fms/Usecases"

	"github.com/gorilla/mux"
)

func SetupUserRoutes(r *mux.Router) {
	// Initialize dependencies
	userRepo := repositories.NewUserRepository(infrastructure.DB)
	passwordService := infrastructure.NewPasswordService()
	jwtService := infrastructure.NewJWTService()
	userUsecase := usecases.NewUserUsecase(userRepo, passwordService, jwtService)
	userController := controllers.NewUserController(userUsecase)

	// User routes
	userRoutes := r.PathPrefix("/users").Subrouter()
	userRoutes.HandleFunc("", userController.ListUsers).Methods("GET")
	userRoutes.HandleFunc("/register", userController.Register).Methods("POST")
	userRoutes.HandleFunc("/login", userController.Login).Methods("POST")

	// Protected route example
	protectedUserRoutes := userRoutes.PathPrefix("/profile").Subrouter()
	protectedUserRoutes.HandleFunc("", userController.UserProfile).Methods("GET") // Assuming UserProfile handler exists in controller
	protectedUserRoutes.Use(infrastructure.JWTMiddleware)
}

// SetupBudgetRoutes registers budget-related routes and wires dependencies.
func SetupBudgetRoutes(r *mux.Router) {
	budgetRepo := repositories.NewBudgetRepository(infrastructure.DB)
	budgetUsecase := usecases.NewBudgetUsecase(budgetRepo)
	budgetController := controllers.NewBudgetController(budgetUsecase)

	budgetRoutes := r.PathPrefix("/budgets").Subrouter()
	budgetRoutes.HandleFunc("", budgetController.ListBudgets).Methods("GET")
	budgetRoutes.HandleFunc("", budgetController.CreateBudget).Methods("POST")
	budgetRoutes.HandleFunc("/{id}", budgetController.GetBudget).Methods("GET")
}
