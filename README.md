# 💰 FinTrack — Personal Finance Tracker

A full-stack personal finance tracker built with Go and a premium single-file frontend.

## Features
- ✅ REST API for income & expense tracking
- ✅ Budget goals per category with progress tracking
- ✅ Spending analytics with 6-month trends
- ✅ CSV bank statement importer
- ✅ Real-time budget alerts (warning at 80%, exceeded at 100%)
- ✅ Rate limiting & request logging
- ✅ Premium dark UI with charts and animations

## Prerequisites
- Go 1.21+

## Setup

```bash
cd finance-tracker
go mod tidy
go run main.go
```

Open http://localhost:8080

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/transactions | List transactions |
| POST | /api/transactions | Create transaction |
| DELETE | /api/transactions/{id} | Delete transaction |
| POST | /api/transactions/import | Import CSV |
| GET | /api/budgets | List budgets |
| POST | /api/budgets | Create budget |
| DELETE | /api/budgets/{id} | Delete budget |
| GET | /api/analytics/dashboard | Dashboard stats |

## CSV Import Format
```
date,type,amount,category,description
2024-01-15,expense,49.99,Food,Grocery shopping
2024-01-16,income,3000.00,Salary,Monthly salary
```
