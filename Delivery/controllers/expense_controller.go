package controllers

import (
	"encoding/json"
	Domain "fms/Domain"
	"io"
	"net/http"
	"os"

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

func (c *ExpenseController) Verify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	expenseID := vars["id"]

	userID := r.Context().Value("user_id").(string)
	role := r.Context().Value("role").(string)

	if role != "Finance" && role != "Admin" {
		http.Error(w, "Forbidden: Only Finance can verify expenses", http.StatusForbidden)
		return
	}

	var input struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	err := c.ExpenseUseCase.VerifyExpense(expenseID, userID, input.Action)
	if err != nil {
		if err.Error() == "insufficient budget funds" {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Expense verification processed successfully"})
}

func (c *ExpenseController) GetReport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	report, err := c.ExpenseUseCase.GetTotalSpending()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(report)
}

func (c *ExpenseController) UploadReceipt(w http.ResponseWriter, r *http.Request) {
	// Expect multipart/form-data with file field `receipt`
	r.ParseMultipartForm(10 << 20) // 10MB max

	vars := mux.Vars(r)
	expenseID := vars["id"]

	file, header, err := r.FormFile("receipt")
	if err != nil {
		http.Error(w, "receipt file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Ensure uploads directory exists
	uploadDir := "./uploads"
	_ = ensureDir(uploadDir)

	// Save file
	filename := expenseID + "_" + header.Filename
	dst := uploadDir + "/" + filename

	out, err := createFile(dst)
	if err != nil {
		http.Error(w, "failed to create file", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		http.Error(w, "failed to save file", http.StatusInternalServerError)
		return
	}

	// Attach receipt URL/path to expense via usecase
	if err := c.ExpenseUseCase.AddReceipt(expenseID, dst); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "Receipt uploaded", "receipt_url": dst})
}

func ensureDir(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return os.MkdirAll(dir, 0755)
	}
	return nil
}

func createFile(path string) (*os.File, error) {
	return os.Create(path)
}
