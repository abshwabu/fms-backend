package controllers

import (
	"encoding/json"
	domain "fms/Domain"
	usecases "fms/Usecases"
	"net/http"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BudgetController struct {
	budgetUsecase usecases.BudgetUsecase
}

func NewBudgetController(budgetUsecase usecases.BudgetUsecase) *BudgetController {
	return &BudgetController{budgetUsecase: budgetUsecase}
}

func (c *BudgetController) CreateBudget(w http.ResponseWriter, r *http.Request) {
	var b domain.Budget
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if err := c.budgetUsecase.CreateBudget(&b); err != nil {
		http.Error(w, "Failed to create budget", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(b)
}

func (c *BudgetController) ListBudgets(w http.ResponseWriter, r *http.Request) {
	budgets, err := c.budgetUsecase.GetAllBudgets()
	if err != nil {
		http.Error(w, "Failed to fetch budgets", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(budgets)
}

func (c *BudgetController) GetBudget(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	oid, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	b, err := c.budgetUsecase.GetBudgetByID(oid)
	if err != nil {
		http.Error(w, "Budget not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(b)
}
