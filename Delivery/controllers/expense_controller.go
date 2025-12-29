package controllers

import (
	"encoding/json"
	Domain "fms/Domain"
	"net/http"

	"github.com/gorilla/mux"
)

type ExpenseController struct {
	ExpenseUseCase Domain.ExpenseUseCase
}

func NewExpenseController(u Domain.ExpenseUseCase) *ExpenseController {
	return &ExpenseController{
		ExpenseUseCase: u,
	}
}

func (c *ExpenseController) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var expense Domain.Expense
	if err := json.NewDecoder(r.Body).Decode(&expense); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("user_id")
	if userID == nil {
		http.Error(w, "Unauthorized: User ID not found in context", http.StatusUnauthorized)
		return
	}

	err := c.ExpenseUseCase.CreateExpense(userID.(string), &expense)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Expense created successfully"})
}

func (c *ExpenseController) GetAll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Context().Value("user_id")
	role := r.Context().Value("role")

	if userID == nil || role == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	expenses, err := c.ExpenseUseCase.GetExpenses(userID.(string), role.(string))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(expenses)
}

func (c *ExpenseController) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	expenseID := vars["id"]

	expense, err := c.ExpenseUseCase.GetExpenseByID(expenseID)
	if err != nil {
		http.Error(w, "Expense not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(expense)
}
