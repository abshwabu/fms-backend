package controllers

import (
	"encoding/json"
	domain "fms/Domain"
	usecases "fms/Usecases"
	"net/http"

	"github.com/gorilla/mux"
)

type CashRequestController struct {
	usecase usecases.CashRequestUsecase
}

func NewCashRequestController(u usecases.CashRequestUsecase) *CashRequestController {
	return &CashRequestController{usecase: u}
}

// Create godoc
// @Summary Create a cash request
// @Description Create a new cash request for a budget.
// @Tags cash_requests
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body domain.CashRequest true "Cash Request object"
// @Success 201 {object} domain.CashRequest
// @Failure 400 {string} string "Invalid JSON"
// @Router /cash-requests [post]
func (c *CashRequestController) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.CashRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("user_id").(string)

	if err := c.usecase.CreateRequest(userID, &req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(req)
}

// Approve godoc
// @Summary Approve a cash request
// @Description Approve a cash request (Manager only).
// @Tags cash_requests
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Cash Request ID"
// @Success 200 {object} map[string]string
// @Failure 403 {string} string "Forbidden: Only Manager can approve cash requests"
// @Router /cash-requests/{id}/approve [post]
func (c *CashRequestController) Approve(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	role := r.Context().Value("role").(string)

	if err := c.usecase.ApproveRequest(id, role); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Request approved"})
}

// GetAll godoc
// @Summary List all cash requests
// @Description Get a list of all cash requests.
// @Tags cash_requests
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} domain.CashRequest
// @Router /cash-requests [get]
func (c *CashRequestController) GetAll(w http.ResponseWriter, r *http.Request) {
	reqs, _ := c.usecase.GetAllRequests()
	json.NewEncoder(w).Encode(reqs)
}

// Disburse godoc
// @Summary Disburse a cash request
// @Description Disburse funds for an approved cash request (Finance only).
// @Tags cash_requests
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Cash Request ID"
// @Success 200 {object} map[string]string
// @Failure 403 {string} string "Forbidden: Only Finance can disburse cash requests"
// @Router /cash-requests/{id}/disburse [post]
func (c *CashRequestController) Disburse(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	role := r.Context().Value("role").(string)
	userID := r.Context().Value("user_id").(string)

	if err := c.usecase.DisburseRequest(id, role, userID); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Request disbursed"})
}
