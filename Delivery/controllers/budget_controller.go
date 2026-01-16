package controllers

import (
	"encoding/json"
	domain "fms/Domain"
	usecases "fms/Usecases"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BudgetController struct {
	budgetUsecase usecases.BudgetUsecase
}

func NewBudgetController(u usecases.BudgetUsecase) *BudgetController {
	return &BudgetController{budgetUsecase: u}
}

func (c *BudgetController) CreateBudget(w http.ResponseWriter, r *http.Request) {
	var b domain.Budget
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if err := c.budgetUsecase.CreateBudget(&b); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(b)
}

func (c *BudgetController) ApproveBudget(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	budgetID := vars["id"]

	approverID := r.Context().Value("user_id").(string)
	role := r.Context().Value("role").(string)

	err := c.budgetUsecase.ApproveBudget(budgetID, approverID, role)
	if err != nil {
		http.Error(w, "Approval failed: "+err.Error(), http.StatusForbidden)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Budget approved successfully"})
}

func (c *BudgetController) ListBudgets(w http.ResponseWriter, r *http.Request) {
	budgets, _ := c.budgetUsecase.GetAllBudgets()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(budgets)
}

func (c *BudgetController) GetBudget(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	oid, _ := primitive.ObjectIDFromHex(vars["id"])
	b, err := c.budgetUsecase.GetBudgetByID(oid)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(b)
}

func (c *BudgetController) GetBudgetSummary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	oid, _ := primitive.ObjectIDFromHex(vars["id"])
	b, err := c.budgetUsecase.GetBudgetByID(oid)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	// Prepare summary with friendly formatting. For zero (unset) times, return empty string.
	periodStart := ""
	periodEnd := ""
	if !b.PeriodStart.IsZero() {
		periodStart = b.PeriodStart.Format(time.RFC3339)
	}
	if !b.PeriodEnd.IsZero() {
		periodEnd = b.PeriodEnd.Format(time.RFC3339)
	}

	summary := map[string]interface{}{
		"id":                b.ID.Hex(),
		"department":        b.Department,
		"title":             b.Title,
		"amount":            b.Amount,
		"spent_amount":      b.SpentAmount,
		"remaining_balance": b.RemainingBalance,
		"status":            b.Status,
		"period_start":      periodStart,
		"period_end":        periodEnd,
	}

	w.Header().Set("Content-Type", "application/json")
	// Disable HTML escaping so characters like '&' are returned as-is instead of \u0026
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(summary)
}
