package routers

import (
	"fms/Delivery/controllers"
	infrastructure "fms/Infrastructure"
	repositories "fms/Repositories"
	usecases "fms/Usecases"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupUserRoutes(r *mux.Router, db *mongo.Database) {
	userRepo := repositories.NewUserRepository(db)

	passwordService := infrastructure.NewPasswordService()
	jwtService := infrastructure.NewJWTService()
	userUsecase := usecases.NewUserUsecase(userRepo, passwordService, jwtService)
	userController := controllers.NewUserController(userUsecase)

	userRoutes := r.PathPrefix("/users").Subrouter()
	// userRoutes.Use(infrastructure.JWTMiddleware)

	userRoutes.HandleFunc("/register", userController.Register).Methods("POST")
	userRoutes.HandleFunc("/login", userController.Login).Methods("POST")

	protected := userRoutes.PathPrefix("").Subrouter()
	protected.Use(infrastructure.JWTMiddleware)

	protected.HandleFunc("", userController.ListUsers).Methods("GET")
	protected.HandleFunc("/profile", userController.UserProfile).Methods("GET")
}

func SetupExpenseRoutes(r *mux.Router, db *mongo.Database) {

	expenseRepo := repositories.NewExpenseRepository(db)
	budgetRepo := repositories.NewBudgetRepository(db)

	budgetBridge := usecases.NewBudgetServiceBridge(budgetRepo)

	expenseUsecase := usecases.NewExpenseUseCase(expenseRepo, budgetBridge)

	expenseController := controllers.NewExpenseController(expenseUsecase)

	expenseRoutes := r.PathPrefix("/expenses").Subrouter()
	expenseRoutes.Use(infrastructure.JWTMiddleware)

	expenseRoutes.HandleFunc("", expenseController.Create).Methods("POST")
	expenseRoutes.HandleFunc("", expenseController.GetAll).Methods("GET")

	expenseRoutes.HandleFunc("/reports/summary", expenseController.GetReport).Methods("GET") // Specific routes first!
	expenseRoutes.HandleFunc("/{id}", expenseController.GetByID).Methods("GET")
	expenseRoutes.HandleFunc("/{id}/receipts", expenseController.UploadReceipt).Methods("POST")
	expenseRoutes.HandleFunc("/{id}/verify", expenseController.Verify).Methods("PATCH")
}

func SetupBudgetRoutes(r *mux.Router, db *mongo.Database) {
	repo := repositories.NewBudgetRepository(db)
	usecase := usecases.NewBudgetUsecase(repo)
	controller := controllers.NewBudgetController(usecase)

	routes := r.PathPrefix("/budgets").Subrouter()
	routes.Use(infrastructure.JWTMiddleware)

	routes.HandleFunc("", controller.ListBudgets).Methods("GET")
	routes.HandleFunc("", controller.CreateBudget).Methods("POST")
	routes.HandleFunc("/{id}", controller.GetBudget).Methods("GET")
	routes.HandleFunc("/{id}/summary", controller.GetBudgetSummary).Methods("GET")
	routes.HandleFunc("/{id}/approve", controller.ApproveBudget).Methods("PATCH")
}

func SetupCashRequestRoutes(r *mux.Router, db *mongo.Database) {
	repo := repositories.NewCashRequestRepository(db)

	budgetRepo := repositories.NewBudgetRepository(db)
	usecase := usecases.NewCashRequestUsecase(repo, budgetRepo)
	controller := controllers.NewCashRequestController(usecase)

	routes := r.PathPrefix("/cash-requests").Subrouter()
	routes.Use(infrastructure.JWTMiddleware)

	routes.HandleFunc("", controller.Create).Methods("POST")
	routes.HandleFunc("", controller.GetAll).Methods("GET")
	routes.HandleFunc("/{id}/approve", controller.Approve).Methods("PATCH")
	routes.HandleFunc("/{id}/disburse", controller.Disburse).Methods("PATCH")
}
