package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"finance-tracker/database"
	"finance-tracker/handlers"
	"finance-tracker/middleware"
)

func main() {
	fmt.Print(`
  ███████╗██╗███╗   ██╗████████╗██████╗  █████╗  ██████╗██╗  ██╗
  ██╔════╝██║████╗  ██║╚══██╔══╝██╔══██╗██╔══██╗██╔════╝██║ ██╔╝
  █████╗  ██║██╔██╗ ██║   ██║   ██████╔╝███████║██║     █████╔╝
  ██╔══╝  ██║██║╚██╗██║   ██║   ██╔══██╗██╔══██║██║     ██╔═██╗
  ██║     ██║██║ ╚████║   ██║   ██║  ██║██║  ██║╚██████╗██║  ██╗
  ╚═╝     ╚═╝╚═╝  ╚═══╝   ╚═╝   ╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝╚═╝  ╚═╝
  Personal Finance Tracker — http://localhost:8080
`)

	db, err := database.New("finance.db")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Database error: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	txHandler := &handlers.TransactionHandler{DB: db}
	budgetHandler := &handlers.BudgetHandler{DB: db}
	analyticsHandler := &handlers.AnalyticsHandler{DB: db}
	authHandler := handlers.NewAuthHandler(db)

	rl := middleware.NewRateLimiter(60, time.Minute)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/register", authHandler.Register)
	mux.HandleFunc("/api/auth/login", authHandler.Login)
	mux.HandleFunc("/api/auth/logout", authHandler.Logout)
	mux.HandleFunc("/api/auth/me", authHandler.Me)
	mux.HandleFunc("/api/auth/avatar", authHandler.Avatar)

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Frontend
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "static/index.html")
			return
		}
		http.NotFound(w, r)
	})

	// API routes
	mux.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			return
		}
		switch r.Method {
		case http.MethodPost:
			txHandler.Create(w, r)
		case http.MethodGet:
			txHandler.List(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/transactions/import", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			return
		}
		if r.Method == http.MethodPost {
			txHandler.ImportCSV(w, r)
		}
	})

	mux.HandleFunc("/api/transactions/", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			return
		}
		path := r.URL.Path
		if strings.HasSuffix(path, "/import") {
			if r.Method == http.MethodPost {
				txHandler.ImportCSV(w, r)
			}
			return
		}
		if r.Method == http.MethodDelete {
			txHandler.Delete(w, r)
		}
	})

	mux.HandleFunc("/api/budgets", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			return
		}
		switch r.Method {
		case http.MethodPost:
			budgetHandler.Create(w, r)
		case http.MethodGet:
			budgetHandler.List(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/budgets/", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			return
		}
		if r.Method == http.MethodDelete {
			budgetHandler.Delete(w, r)
		}
	})

	mux.HandleFunc("/api/analytics/dashboard", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			return
		}
		analyticsHandler.Dashboard(w, r)
	})

	chain := middleware.Logger(rl.Middleware(authHandler.ProtectAPI(mux)))

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      chain,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Println("  Server running at http://localhost:8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		}
	}()

	<-ctx.Done()
	fmt.Println("\n  Shutting down gracefully...")
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(shutCtx)
}

func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}
