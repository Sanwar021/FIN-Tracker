package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"finance-tracker/database"
)

type AnalyticsHandler struct {
	DB *database.DB
}

func (h *AnalyticsHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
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

	stats, err := h.DB.GetDashboardStats(UserID(r), month, year)
	if err != nil {
		jsonError(w, "Failed to fetch dashboard data", http.StatusInternalServerError)
		return
	}
	jsonSuccess(w, stats, http.StatusOK)
}

// Helpers shared across handlers
func jsonSuccess(w http.ResponseWriter, data interface{}, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    data,
	})
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   msg,
	})
}
