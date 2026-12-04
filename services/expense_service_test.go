package services

import (
	"database/sql"
	"path/filepath"
	"testing"

	"farizamart/models"

	_ "modernc.org/sqlite"
)

func setupExpenseTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")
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

	if _, err := db.Exec(`INSERT INTO users (id, username, role, display_name) VALUES (1, 'admin', 'admin', 'Owner')`); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return db
}

func TestExpenseServiceAndReportIntegration(t *testing.T) {
	db := setupExpenseTestDB(t)
	defer db.Close()

	auth := NewAuthService(db)
	auth.currentUser = &models.UserSession{
		ID:          1,
		Username:    "admin",
		Role:        "admin",
		DisplayName: "Owner",
	}

	expSvc := NewExpenseService(db, auth)

	// Record one restock and one operational expense
	if _, err := expSvc.CreateExpense(models.CreateExpenseRequest{
		Category:    "restock",
		Description: "Kulakan Indomie 5 dus",
		Amount:      250000,
		ExpenseDate: "2026-12-02",
	}); err != nil {
		t.Fatalf("create restock expense: %v", err)
	}

	opExp, err := expSvc.CreateExpense(models.CreateExpenseRequest{
		Category:    "operational",
		Description: "Token listrik toko",
		Amount:      50000,
		ExpenseDate: "2026-12-02",
	});
	if err != nil {
		t.Fatalf("create operational expense: %v", err)
	}

	summary, err := expSvc.GetExpenseSummary("2026-12-02", "2026-12-02")
	if err != nil {
		t.Fatalf("get summary: %v", err)
	}
	if summary.TotalRestock != 250000 || summary.TotalOperational != 50000 || summary.TotalAll != 300000 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	// Seed a 500k transaction on 2026-12-02 and verify daily report cashflow
	if _, err := db.Exec(`INSERT INTO transactions (transaction_code, employee_id, total_amount, payment_method, created_at)
		VALUES ('TRX-001', 1, 500000, 'Tunai', '2026-12-02 10:00:00')`); err != nil {
		t.Fatalf("seed transaction: %v", err)
	}

	repSvc := NewReportService(db)
	report, err := repSvc.GetDailyReportData("2026-12-02")
	if err != nil {
		t.Fatalf("get daily report: %v", err)
	}
	if report.TotalRestockExpense != 250000 || report.TotalOperationalExpense != 50000 || report.TotalExpenses != 300000 {
		t.Fatalf("unexpected report expenses: %+v", report)
	}
	if report.NetCashFlow != 200000 {
		t.Fatalf("expected net cash flow 200000, got %v", report.NetCashFlow)
	}

	// Verify PDF generation succeeds with expenses present
	pdfBytes, err := repSvc.GenerateDailyReport("2026-12-02")
	if err != nil || len(pdfBytes) == 0 {
		t.Fatalf("generate daily pdf: err=%v len=%d", err, len(pdfBytes))
	}

	// Delete operational expense and verify summary updates
	if err := expSvc.DeleteExpense(opExp.ID); err != nil {
		t.Fatalf("delete expense: %v", err)
	}
	list, err := expSvc.GetExpenses("2026-12-02", "2026-12-02", "", "")
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 remaining expense, got %d (err=%v)", len(list), err)
	}
}
