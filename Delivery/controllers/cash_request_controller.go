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

func (c *CashRequestController) GetAll(w http.ResponseWriter, r *http.Request) {
	reqs, _ := c.usecase.GetAllRequests()
	json.NewEncoder(w).Encode(reqs)
}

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
