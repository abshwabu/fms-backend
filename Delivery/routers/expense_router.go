package routers

import (
	"fms/Delivery/controllers"
	infrastructure "fms/Infrastructure"
	repositories "fms/Repositories"
	usecases "fms/Usecases"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupExpenseRoutes(r *mux.Router, db *mongo.Database) {

	expenseRepo := repositories.NewExpenseRepository(db)
	expenseUsecase := usecases.NewExpenseUseCase(expenseRepo)
	expenseController := controllers.NewExpenseController(expenseUsecase)

	expenseRoutes := r.PathPrefix("/expenses").Subrouter()
	expenseRoutes.Use(infrastructure.JWTMiddleware)

	expenseRoutes.HandleFunc("", expenseController.Create).Methods("POST")
	expenseRoutes.HandleFunc("", expenseController.GetAll).Methods("GET")
	expenseRoutes.HandleFunc("/{id}", expenseController.GetByID).Methods("GET")
}
