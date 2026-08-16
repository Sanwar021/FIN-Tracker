package models

import "time"

type Transaction struct {
	ID          int64     `json:"id"`
	Type        string    `json:"type"` // "income" or "expense"
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
}

type Budget struct {
	ID        int64     `json:"id"`
	Category  string    `json:"category"`
	Limit     float64   `json:"limit"`
	Month     int       `json:"month"`
	Year      int       `json:"year"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateTransactionRequest struct {
	Type        string  `json:"type"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

type CreateBudgetRequest struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
	Month    int     `json:"month"`
	Year     int     `json:"year"`
}

type CategorySummary struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
	Count    int     `json:"count"`
	Budget   float64 `json:"budget"`
	Percent  float64 `json:"percent"`
}

type MonthlySummary struct {
	Month        string  `json:"month"`
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	Net          float64 `json:"net"`
}

type DashboardStats struct {
	TotalBalance       float64           `json:"total_balance"`
	MonthlyIncome      float64           `json:"monthly_income"`
	MonthlyExpense     float64           `json:"monthly_expense"`
	MonthlySavings     float64           `json:"monthly_savings"`
	CategoryBreakdown  []CategorySummary `json:"category_breakdown"`
	MonthlyTrend       []MonthlySummary  `json:"monthly_trend"`
	RecentTransactions []Transaction     `json:"recent_transactions"`
	BudgetAlerts       []BudgetAlert     `json:"budget_alerts"`
}

type BudgetAlert struct {
	Category string  `json:"category"`
	Spent    float64 `json:"spent"`
	Limit    float64 `json:"limit"`
	Percent  float64 `json:"percent"`
	Status   string  `json:"status"` // "ok", "warning", "exceeded"
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
