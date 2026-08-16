package database

import (
	"database/sql"
	"fmt"
	"time"

	"finance-tracker/models"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate: %w", err)
	}
	return db, nil
}

func (db *DB) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL COLLATE NOCASE UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS account_transactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			type TEXT NOT NULL CHECK(type IN ('income','expense')),
			amount REAL NOT NULL CHECK(amount > 0), category TEXT NOT NULL,
			description TEXT, date TEXT NOT NULL, created_at TEXT NOT NULL,
			FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS account_budgets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL, category TEXT NOT NULL, limit_amount REAL NOT NULL,
			month INTEGER NOT NULL, year INTEGER NOT NULL, created_at TEXT NOT NULL,
			UNIQUE(user_id, category, month, year),
			FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS transactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL CHECK(type IN ('income','expense')),
			amount REAL NOT NULL CHECK(amount > 0),
			category TEXT NOT NULL,
			description TEXT,
			date TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS budgets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			category TEXT NOT NULL,
			limit_amount REAL NOT NULL,
			month INTEGER NOT NULL,
			year INTEGER NOT NULL,
			created_at TEXT NOT NULL,
			UNIQUE(category, month, year)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_date ON transactions(date)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_type ON transactions(type)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_category ON transactions(category)`,
	}
	for _, q := range queries {
		if _, err := db.conn.Exec(q); err != nil {
			return err
		}
	}
	// Existing databases may predate profile pictures.
	db.conn.Exec(`ALTER TABLE users ADD COLUMN avatar TEXT NOT NULL DEFAULT ''`)
	return nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

// Transactions

func (db *DB) CreateTransaction(userID int64, req models.CreateTransactionRequest) (*models.Transaction, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		date = time.Now()
	}
	now := time.Now()
	res, err := db.conn.Exec(
		`INSERT INTO account_transactions (user_id, type, amount, category, description, date, created_at) VALUES (?,?,?,?,?,?,?)`,
		userID, req.Type, req.Amount, req.Category, req.Description,
		date.Format("2006-01-02"), now.Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &models.Transaction{
		ID: id, Type: req.Type, Amount: req.Amount,
		Category: req.Category, Description: req.Description,
		Date: date, CreatedAt: now,
	}, nil
}

func (db *DB) GetTransactions(userID int64, limit int, txType, category string) ([]models.Transaction, error) {
	query := `SELECT id, type, amount, category, description, date, created_at FROM account_transactions WHERE user_id=?`
	args := []interface{}{userID}
	if txType != "" {
		query += ` AND type = ?`
		args = append(args, txType)
	}
	if category != "" {
		query += ` AND category = ?`
		args = append(args, category)
	}
	query += ` ORDER BY date DESC, created_at DESC`
	if limit > 0 {
		query += fmt.Sprintf(` LIMIT %d`, limit)
	}
	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTransactions(rows)
}

func (db *DB) GetTransactionByID(userID, id int64) (*models.Transaction, error) {
	row := db.conn.QueryRow(
		`SELECT id, type, amount, category, description, date, created_at FROM account_transactions WHERE user_id=? AND id = ?`, userID, id,
	)
	var t models.Transaction
	var dateStr, createdStr string
	err := row.Scan(&t.ID, &t.Type, &t.Amount, &t.Category, &t.Description, &dateStr, &createdStr)
	if err != nil {
		return nil, err
	}
	t.Date, _ = time.Parse("2006-01-02", dateStr)
	t.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	return &t, nil
}

func (db *DB) DeleteTransaction(userID, id int64) error {
	_, err := db.conn.Exec(`DELETE FROM account_transactions WHERE user_id=? AND id = ?`, userID, id)
	return err
}

func (db *DB) GetMonthlyTransactions(userID int64, month, year int) ([]models.Transaction, error) {
	prefix := fmt.Sprintf("%04d-%02d", year, month)
	rows, err := db.conn.Query(
		`SELECT id, type, amount, category, description, date, created_at FROM account_transactions WHERE user_id=? AND date LIKE ? ORDER BY date DESC`,
		userID, prefix+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTransactions(rows)
}

func scanTransactions(rows *sql.Rows) ([]models.Transaction, error) {
	var txs []models.Transaction
	for rows.Next() {
		var t models.Transaction
		var dateStr, createdStr string
		if err := rows.Scan(&t.ID, &t.Type, &t.Amount, &t.Category, &t.Description, &dateStr, &createdStr); err != nil {
			return nil, err
		}
		t.Date, _ = time.Parse("2006-01-02", dateStr)
		t.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
		txs = append(txs, t)
	}
	return txs, nil
}

// Budgets

func (db *DB) CreateBudget(userID int64, req models.CreateBudgetRequest) (*models.Budget, error) {
	now := time.Now()
	res, err := db.conn.Exec(
		`INSERT OR REPLACE INTO account_budgets (user_id, category, limit_amount, month, year, created_at) VALUES (?,?,?,?,?,?)`,
		userID, req.Category, req.Limit, req.Month, req.Year, now.Format(time.RFC3339),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &models.Budget{ID: id, Category: req.Category, Limit: req.Limit, Month: req.Month, Year: req.Year, CreatedAt: now}, nil
}

func (db *DB) GetBudgets(userID int64, month, year int) ([]models.Budget, error) {
	rows, err := db.conn.Query(
		`SELECT id, category, limit_amount, month, year, created_at FROM account_budgets WHERE user_id=? AND month=? AND year=?`,
		userID, month, year,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var budgets []models.Budget
	for rows.Next() {
		var b models.Budget
		var createdStr string
		if err := rows.Scan(&b.ID, &b.Category, &b.Limit, &b.Month, &b.Year, &createdStr); err != nil {
			return nil, err
		}
		b.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
		budgets = append(budgets, b)
	}
	return budgets, nil
}

func (db *DB) DeleteBudget(userID, id int64) error {
	_, err := db.conn.Exec(`DELETE FROM account_budgets WHERE user_id=? AND id = ?`, userID, id)
	return err
}

// Analytics

func (db *DB) GetDashboardStats(userID int64, month, year int) (*models.DashboardStats, error) {
	stats := &models.DashboardStats{}

	// Total balance (all time)
	row := db.conn.QueryRow(`SELECT COALESCE(SUM(CASE WHEN type='income' THEN amount ELSE -amount END),0) FROM account_transactions WHERE user_id=?`, userID)
	row.Scan(&stats.TotalBalance)

	// Monthly income
	prefix := fmt.Sprintf("%04d-%02d", year, month)
	row = db.conn.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM account_transactions WHERE user_id=? AND type='income' AND date LIKE ?`, userID, prefix+"%")
	row.Scan(&stats.MonthlyIncome)

	// Monthly expense
	row = db.conn.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM account_transactions WHERE user_id=? AND type='expense' AND date LIKE ?`, userID, prefix+"%")
	row.Scan(&stats.MonthlyExpense)

	stats.MonthlySavings = stats.MonthlyIncome - stats.MonthlyExpense

	// Category breakdown for expenses this month
	rows, err := db.conn.Query(`
		SELECT category, SUM(amount) as total, COUNT(*) as cnt
		FROM account_transactions
		WHERE user_id=? AND type='expense' AND date LIKE ?
		GROUP BY category ORDER BY total DESC`, userID, prefix+"%")
	if err == nil {
		defer rows.Close()
		budgets, _ := db.GetBudgets(userID, month, year)
		budgetMap := map[string]float64{}
		for _, b := range budgets {
			budgetMap[b.Category] = b.Limit
		}
		for rows.Next() {
			var cs models.CategorySummary
			rows.Scan(&cs.Category, &cs.Total, &cs.Count)
			cs.Budget = budgetMap[cs.Category]
			if cs.Budget > 0 {
				cs.Percent = (cs.Total / cs.Budget) * 100
			}
			stats.CategoryBreakdown = append(stats.CategoryBreakdown, cs)
		}
	}

	// Monthly trend (last 6 months)
	for i := 5; i >= 0; i-- {
		t := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -i, 0)
		p := fmt.Sprintf("%04d-%02d", t.Year(), t.Month())
		var ms models.MonthlySummary
		ms.Month = t.Format("Jan 2006")
		db.conn.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM account_transactions WHERE user_id=? AND type='income' AND date LIKE ?`, userID, p+"%").Scan(&ms.TotalIncome)
		db.conn.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM account_transactions WHERE user_id=? AND type='expense' AND date LIKE ?`, userID, p+"%").Scan(&ms.TotalExpense)
		ms.Net = ms.TotalIncome - ms.TotalExpense
		stats.MonthlyTrend = append(stats.MonthlyTrend, ms)
	}

	// Recent transactions
	stats.RecentTransactions, _ = db.GetTransactions(userID, 10, "", "")

	// Budget alerts
	budgets, _ := db.GetBudgets(userID, month, year)
	for _, b := range budgets {
		var spent float64
		db.conn.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM account_transactions WHERE user_id=? AND type='expense' AND category=? AND date LIKE ?`, userID, b.Category, prefix+"%").Scan(&spent)
		pct := 0.0
		if b.Limit > 0 {
			pct = (spent / b.Limit) * 100
		}
		status := "ok"
		if pct >= 100 {
			status = "exceeded"
		} else if pct >= 80 {
			status = "warning"
		}
		stats.BudgetAlerts = append(stats.BudgetAlerts, models.BudgetAlert{
			Category: b.Category,
			Spent:    spent,
			Limit:    b.Limit,
			Percent:  pct,
			Status:   status,
		})
	}

	return stats, nil
}

func (db *DB) ImportCSV(userID int64, transactions []models.CreateTransactionRequest) (int, error) {
	count := 0
	for _, t := range transactions {
		if _, err := db.CreateTransaction(userID, t); err == nil {
			count++
		}
	}
	return count, nil
}
