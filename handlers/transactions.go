package handlers

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"finance-tracker/database"
	"finance-tracker/models"
)

type TransactionHandler struct {
	DB *database.DB
}

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.Type != "income" && req.Type != "expense" {
		jsonError(w, "Type must be 'income' or 'expense'", http.StatusBadRequest)
		return
	}
	if req.Amount <= 0 {
		jsonError(w, "Amount must be positive", http.StatusBadRequest)
		return
	}
	if req.Category == "" {
		jsonError(w, "Category is required", http.StatusBadRequest)
		return
	}
	if req.Date == "" {
		req.Date = time.Now().Format("2006-01-02")
	}

	tx, err := h.DB.CreateTransaction(UserID(r), req)
	if err != nil {
		jsonError(w, "Failed to create transaction: "+err.Error(), http.StatusInternalServerError)
		return
	}
	jsonSuccess(w, tx, http.StatusCreated)
}

func (h *TransactionHandler) List(w http.ResponseWriter, r *http.Request) {
	txType := r.URL.Query().Get("type")
	category := r.URL.Query().Get("category")
	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}
	txs, err := h.DB.GetTransactions(UserID(r), limit, txType, category)
	if err != nil {
		jsonError(w, "Failed to fetch transactions", http.StatusInternalServerError)
		return
	}
	if txs == nil {
		txs = []models.Transaction{}
	}
	jsonSuccess(w, txs, http.StatusOK)
}

func (h *TransactionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/transactions/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "Invalid transaction ID", http.StatusBadRequest)
		return
	}
	if err := h.DB.DeleteTransaction(UserID(r), id); err != nil {
		jsonError(w, "Failed to delete transaction", http.StatusInternalServerError)
		return
	}
	jsonSuccess(w, map[string]string{"message": "Deleted successfully"}, http.StatusOK)
}

func (h *TransactionHandler) ImportCSV(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(10 << 20)
	file, _, err := r.FormFile("file")
	if err != nil {
		jsonError(w, "No file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		jsonError(w, "Failed to parse CSV", http.StatusBadRequest)
		return
	}

	var transactions []models.CreateTransactionRequest
	for i, record := range records {
		if i == 0 {
			continue // skip header
		}
		if len(record) < 4 {
			continue
		}
		amount, err := strconv.ParseFloat(strings.TrimSpace(record[2]), 64)
		if err != nil {
			continue
		}
		txType := strings.ToLower(strings.TrimSpace(record[1]))
		if txType != "income" && txType != "expense" {
			continue
		}
		transactions = append(transactions, models.CreateTransactionRequest{
			Date:     strings.TrimSpace(record[0]),
			Type:     txType,
			Amount:   amount,
			Category: strings.TrimSpace(record[3]),
			Description: func() string {
				if len(record) > 4 {
					return strings.TrimSpace(record[4])
				}
				return ""
			}(),
		})
	}

	count, _ := h.DB.ImportCSV(UserID(r), transactions)
	jsonSuccess(w, map[string]interface{}{
		"imported": count,
		"total":    len(transactions),
	}, http.StatusOK)
}
