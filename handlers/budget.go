package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"finance-tracker/database"
	"finance-tracker/models"
)

type BudgetHandler struct {
	DB *database.DB
}

func (h *BudgetHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateBudgetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.Category == "" {
		jsonError(w, "Category is required", http.StatusBadRequest)
		return
	}
	if req.Limit <= 0 {
		jsonError(w, "Limit must be positive", http.StatusBadRequest)
		return
	}
	now := time.Now()
	if req.Month == 0 {
		req.Month = int(now.Month())
	}
	if req.Year == 0 {
		req.Year = now.Year()
	}

	b, err := h.DB.CreateBudget(UserID(r), req)
	if err != nil {
		jsonError(w, "Failed to create budget: "+err.Error(), http.StatusInternalServerError)
		return
	}
	jsonSuccess(w, b, http.StatusCreated)
}

func (h *BudgetHandler) List(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	month := int(now.Month())
	year := now.Year()
	if m := r.URL.Query().Get("month"); m != "" {
		if v, err := strconv.Atoi(m); err == nil {
			month = v
		}
	}
	if y := r.URL.Query().Get("year"); y != "" {
		if v, err := strconv.Atoi(y); err == nil {
			year = v
		}
	}
	budgets, err := h.DB.GetBudgets(UserID(r), month, year)
	if err != nil {
		jsonError(w, "Failed to fetch budgets", http.StatusInternalServerError)
		return
	}
	if budgets == nil {
		budgets = []models.Budget{}
	}
	jsonSuccess(w, budgets, http.StatusOK)
}

func (h *BudgetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/budgets/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "Invalid budget ID", http.StatusBadRequest)
		return
	}
	if err := h.DB.DeleteBudget(UserID(r), id); err != nil {
		jsonError(w, "Failed to delete budget", http.StatusInternalServerError)
		return
	}
	jsonSuccess(w, map[string]string{"message": "Deleted successfully"}, http.StatusOK)
}
