package services

import (
	"bytes"
	"database/sql"
	"path/filepath"
	"strconv"
	"testing"

	"farizamart/models"

	"github.com/xuri/excelize/v2"
	_ "modernc.org/sqlite"
)

func setupFinanceTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "finance_test.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	schema := `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL DEFAULT '',
		role TEXT NOT NULL DEFAULT 'admin',
		display_name TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		category TEXT DEFAULT '',
		sell_price REAL NOT NULL DEFAULT 0,
		stock INTEGER NOT NULL DEFAULT 0,
		unit TEXT DEFAULT 'pcs',
		is_active INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE transactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		transaction_code TEXT NOT NULL UNIQUE,
		employee_id INTEGER NOT NULL,
		total_amount REAL NOT NULL DEFAULT 0,
		payment_method TEXT DEFAULT '',
		note TEXT DEFAULT '',
		is_void INTEGER NOT NULL DEFAULT 0,
		void_reason TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE transaction_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		transaction_id INTEGER NOT NULL,
		product_id INTEGER NOT NULL,
		product_name TEXT NOT NULL,
		qty INTEGER NOT NULL,
		unit_price REAL NOT NULL,
		subtotal REAL NOT NULL
	);
	CREATE TABLE stock_withdrawals (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		product_id INTEGER NOT NULL,
		product_name TEXT NOT NULL,
		qty INTEGER NOT NULL,
		reason TEXT DEFAULT '',
		withdrawn_by INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE operational_expenses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		category TEXT NOT NULL,
		description TEXT NOT NULL,
		amount REAL NOT NULL DEFAULT 0,
		expense_date TEXT NOT NULL,
		recorded_by INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	return db
}

func TestFinanceServiceAdminOnlyAndCalculations(t *testing.T) {
	db := setupFinanceTestDB(t)
	defer db.Close()

	auth := NewAuthService(db)
	finSvc := NewFinanceService(db, auth)

	// Employee should be rejected
	auth.currentUser = &models.UserSession{ID: 2, Username: "kasir", Role: "employee"}
	if _, err := finSvc.GetFinancialAnalysis("2026-12-01", "2026-12-03"); err == nil {
		t.Fatalf("expected error for non-admin user")
	}

	// Switch to admin
	auth.currentUser = &models.UserSession{ID: 1, Username: "admin", Role: "admin"}

	// Seed products, transactions, items, withdrawals, expenses
	if _, err := db.Exec(`
		INSERT INTO users (id, username, role, display_name) VALUES (1, 'admin', 'admin', 'Owner');
		INSERT INTO products (id, name, category, sell_price, stock) VALUES
			(1, 'Indomie Goreng', 'Makanan', 3500, 50),
			(2, 'Teh Pucuk', 'Minuman', 4000, 30);
		INSERT INTO transactions (id, transaction_code, employee_id, total_amount, payment_method, is_void, created_at) VALUES
			(1, 'TRX-01', 1, 15000, 'Tunai', 0, '2026-12-01 10:00:00'),
			(2, 'TRX-02', 1, 20000, 'QRIS', 0, '2026-12-02 11:00:00'),
			(3, 'TRX-03', 1, 99000, 'Tunai', 1, '2026-12-02 12:00:00');
		INSERT INTO transaction_items (transaction_id, product_id, product_name, qty, unit_price, subtotal) VALUES
			(1, 1, 'Indomie Goreng', 2, 3500, 7000),
			(1, 2, 'Teh Pucuk', 2, 4000, 8000),
			(2, 2, 'Teh Pucuk', 5, 4000, 20000),
			(3, 1, 'Indomie Goreng', 10, 3500, 35000);
		INSERT INTO stock_withdrawals (product_id, product_name, qty, reason, withdrawn_by, created_at) VALUES
			(1, 'Indomie Goreng', 2, 'Konsumsi', 1, '2026-12-02 15:00:00');
		INSERT INTO operational_expenses (category, description, amount, expense_date, recorded_by) VALUES
			('restock', 'Kulakan', 10000, '2026-12-01', 1),
			('operational', 'Listrik', 5000, '2026-12-02', 1);
	`); err != nil {
		t.Fatalf("seed data: %v", err)
	}

	res, err := finSvc.GetFinancialAnalysis("2026-12-01", "2026-12-03")
	if err != nil {
		t.Fatalf("get financial analysis: %v", err)
	}

	if res.TotalRevenue != 35000 || res.TotalTransactions != 2 || res.TotalItemsSold != 9 {
		t.Fatalf("unexpected revenue metrics: %+v", res)
	}
	if res.TotalRestockExpense != 10000 || res.TotalOperationalExpense != 5000 || res.TotalExpenses != 15000 {
		t.Fatalf("unexpected expense metrics: %+v", res)
	}
	if res.NetCashFlow != 20000 {
		t.Fatalf("expected net cash flow 20000, got %v", res.NetCashFlow)
	}
	if res.WithdrawalQty != 2 || res.WithdrawalValue != 7000 {
		t.Fatalf("unexpected withdrawal metrics: qty=%d val=%v", res.WithdrawalQty, res.WithdrawalValue)
	}
	if len(res.DailyTrend) != 3 {
		t.Fatalf("expected 3 days in daily trend, got %d", len(res.DailyTrend))
	}
	if len(res.PaymentBreakdown) != 2 || len(res.CategoryBreakdown) != 2 {
		t.Fatalf("unexpected breakdown lengths: payment=%d category=%d", len(res.PaymentBreakdown), len(res.CategoryBreakdown))
	}
}

func TestFinanceServiceBalancesResetMonthlyAndDeductOperationalFromCash(t *testing.T) {
	db := setupFinanceTestDB(t)
	defer db.Close()

	auth := NewAuthService(db)
	auth.currentUser = &models.UserSession{ID: 1, Username: "admin", Role: "admin"}
	finSvc := NewFinanceService(db, auth)

	_, err := db.Exec(`
		INSERT INTO transactions (transaction_code, employee_id, total_amount, payment_method, created_at) VALUES
			('NOV-CASH', 1, 100, 'Tunai', '2026-11-30 10:00:00'),
			('NOV-QRIS', 1, 200, 'QRIS', '2026-11-30 11:00:00'),
			('DEC-CASH', 1, 400, 'Tunai', '2026-12-01 10:00:00'),
			('DEC-QRIS', 1, 500, 'QRIS', '2026-12-01 11:00:00'),
			('DEC-CASH-2', 1, 100, 'Tunai', '2026-12-02 10:00:00'),
			('DEC-TRANSFER', 1, 1000, 'Transfer', '2026-12-02 11:00:00');
		INSERT INTO operational_expenses (category, description, amount, expense_date, recorded_by) VALUES
			('operational', 'Biaya November', 80, '2026-11-30', 1),
			('operational', 'Biaya Desember', 550, '2026-12-01', 1),
			('restock', 'Stok Desember', 75, '2026-12-02', 1);
	`)
	if err != nil {
		t.Fatalf("seed balances: %v", err)
	}

	res, err := finSvc.GetFinancialAnalysis("2026-11-01", "2026-12-31")
	if err != nil {
		t.Fatalf("get financial analysis: %v", err)
	}
	if res.CashBalance != -125 {
		t.Fatalf("expected December cash balance -125, got %v", res.CashBalance)
	}
	if res.QRISBalance != 500 {
		t.Fatalf("expected December QRIS balance 500, got %v", res.QRISBalance)
	}
	if res.TotalBalance != 375 {
		t.Fatalf("expected combined December balance 375, got %v", res.TotalBalance)
	}
}

func TestFinanceExcelBalancesResetAtMonthBoundary(t *testing.T) {
	db := setupFinanceTestDB(t)
	defer db.Close()

	_, err := db.Exec(`
		INSERT INTO transactions (transaction_code, employee_id, total_amount, payment_method, created_at) VALUES
			('NOV-CASH', 1, 100, 'Tunai', '2026-11-30 10:00:00'),
			('NOV-QRIS', 1, 250, 'QRIS', '2026-11-30 11:00:00'),
			('DEC-CASH', 1, 100, 'Tunai', '2026-12-01 10:00:00'),
			('DEC-QRIS', 1, 200, 'QRIS', '2026-12-01 11:00:00');
		INSERT INTO operational_expenses (category, description, amount, expense_date, recorded_by) VALUES
			('operational', 'Biaya operasional', 150, '2026-12-01', 1),
			('restock', 'Restok', 30, '2026-12-01', 1);
	`)
	if err != nil {
		t.Fatalf("seed ledger: %v", err)
	}

	finSvc := NewFinanceService(db, nil)
	report, err := finSvc.GenerateMonthlyExcelReport("2026-11-01", "2026-12-31")
	if err != nil {
		t.Fatalf("generate monthly report: %v", err)
	}

	workbook, err := excelize.OpenReader(bytes.NewReader(report))
	if err != nil {
		t.Fatalf("open generated workbook: %v", err)
	}
	defer workbook.Close()

	rows, err := workbook.GetRows("Riwayat & Saldo")
	if err != nil {
		t.Fatalf("read ledger rows: %v", err)
	}
	var foundMonthlyReset bool
	for _, row := range rows {
		if len(row) >= 15 && row[3] == "Saldo Bulanan" {
			foundMonthlyReset = row[11] == "0" && row[12] == "0" && row[14] == "0"
		}
	}
	if !foundMonthlyReset {
		t.Fatal("expected monthly reset row with zero cash and QRIS balances")
	}
	if len(rows) == 0 || len(rows[len(rows)-1]) < 13 {
		t.Fatal("expected totals row with cash and QRIS balances")
	}
	cashBalance, err := strconv.ParseFloat(rows[len(rows)-1][11], 64)
	if err != nil {
		t.Fatalf("parse final cash balance: %v", err)
	}
	qrisBalance, err := strconv.ParseFloat(rows[len(rows)-1][12], 64)
	if err != nil {
		t.Fatalf("parse final QRIS balance: %v", err)
	}
	if cashBalance != -80 || qrisBalance != 200 {
		t.Fatalf("expected final December balances cash=-80 and QRIS=200, got cash=%v QRIS=%v", cashBalance, qrisBalance)
	}
	totalBalance, err := strconv.ParseFloat(rows[len(rows)-1][14], 64)
	if err != nil {
		t.Fatalf("parse final combined balance: %v", err)
	}
	if totalBalance != 120 {
		t.Fatalf("expected final combined balance 120, got %v", totalBalance)
	}
}
