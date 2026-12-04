package models

import "time"

// ==================== Entity Models ====================

// User represents a user account (admin or employee)
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"` // never expose to frontend
	Role         string    `json:"role"`         // "admin" or "employee"
	DisplayName  string    `json:"display_name"` // human-readable name shown in UI
	CreatedAt    time.Time `json:"created_at"`
}

// UserSession represents the logged-in user's session data sent to the frontend
type UserSession struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	Role        string `json:"role"`
	DisplayName string `json:"display_name"`
}

// Product represents a product in the store inventory
type Product struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Category  string  `json:"category"`
	SellPrice float64 `json:"sell_price"`
	Stock     int     `json:"stock"`
	Unit      string  `json:"unit"`
	IsActive  bool    `json:"is_active"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// Transaction represents a sales transaction
type Transaction struct {
	ID              int64             `json:"id"`
	TransactionCode string           `json:"transaction_code"`
	EmployeeID      int64            `json:"employee_id"`
	EmployeeName    string           `json:"employee_name"`
	TotalAmount     float64          `json:"total_amount"`
	PaymentMethod   string           `json:"payment_method"`
	Note            string           `json:"note"`
	IsVoid          bool             `json:"is_void"`
	VoidReason      string           `json:"void_reason"`
	CreatedAt       time.Time        `json:"created_at"`
	Items           []TransactionItem `json:"items,omitempty"`
}

// TransactionItem represents a line item within a transaction
type TransactionItem struct {
	ID            int64   `json:"id"`
	TransactionID int64   `json:"transaction_id"`
	ProductID     int64   `json:"product_id"`
	ProductName   string  `json:"product_name"`
	Qty           int     `json:"qty"`
	UnitPrice     float64 `json:"unit_price"`
	Subtotal      float64 `json:"subtotal"`
}

// StockWithdrawal represents a stock withdrawal record (owner takes product from store)
type StockWithdrawal struct {
	ID              int64  `json:"id"`
	ProductID       int64  `json:"product_id"`
	ProductName     string `json:"product_name"`
	Qty             int    `json:"qty"`
	Reason          string `json:"reason"`
	WithdrawnBy     int64  `json:"withdrawn_by"`
	WithdrawnByName string `json:"withdrawn_by_name"`
	CreatedAt       string `json:"created_at"`
}

// OperationalExpense represents a store operational or restock expense record.
// Category is either "restock" (kulakan/restok barang) or "operational" (operasional rutin).
type OperationalExpense struct {
	ID             int64   `json:"id"`
	Category       string  `json:"category"`
	Description    string  `json:"description"`
	Amount         float64 `json:"amount"`
	ExpenseDate    string  `json:"expense_date"`
	RecordedBy     int64   `json:"recorded_by"`
	RecordedByName string  `json:"recorded_by_name"`
	CreatedAt      string  `json:"created_at"`
}

// ==================== Request/Response DTOs ====================

// CartItem is used when creating a new transaction
type CartItem struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}

// CreateTransactionRequest is the input for creating a new transaction.
// EmployeeID is no longer provided by the caller — it is taken from the logged-in session.
type CreateTransactionRequest struct {
	PaymentMethod string     `json:"payment_method"`
	Note          string     `json:"note"`
	Items         []CartItem `json:"items"`
}

// CreateStaffRequest is the input for creating a new employee account
type CreateStaffRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// UpdateStaffRequest is the input for updating an employee account
type UpdateStaffRequest struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"display_name"`
}

// CreateWithdrawalRequest is the input for creating a stock withdrawal
type CreateWithdrawalRequest struct {
	ProductID int64  `json:"product_id"`
	Qty       int    `json:"qty"`
	Reason    string `json:"reason"`
}

// CreateExpenseRequest is the input for recording an operational/restock expense
type CreateExpenseRequest struct {
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	ExpenseDate string  `json:"expense_date"`
}

// ExpenseSummary holds aggregated expense totals for a filtered period
type ExpenseSummary struct {
	TotalRestock     float64 `json:"total_restock"`
	TotalOperational float64 `json:"total_operational"`
	TotalAll         float64 `json:"total_all"`
}

// ImportTransactionsResult summarizes a CSV transaction import.
type ImportTransactionsResult struct {
	Imported int      `json:"imported"`
	Skipped  int      `json:"skipped"`
	Errors   []string `json:"errors"`
}

// ImportProductsResult summarizes a CSV product/menu import.
type ImportProductsResult struct {
	Created int      `json:"created"`
	Updated int      `json:"updated"`
	Skipped int      `json:"skipped"`
	Errors  []string `json:"errors"`
}

// ==================== Dashboard DTOs ====================

// DashboardData holds all data for the dashboard view
type DashboardData struct {
	TodayRevenue      float64        `json:"today_revenue"`
	TodayTransactions int            `json:"today_transactions"`
	TodayItemsSold    int            `json:"today_items_sold"`
	MonthlyRevenue    float64        `json:"monthly_revenue"`
	MonthlyData       []DailySales   `json:"monthly_data"`
	TopProducts       []TopProduct   `json:"top_products"`
}

// DailySales represents sales data for a single day (used in charts)
type DailySales struct {
	Date    string  `json:"date"`
	Revenue float64 `json:"revenue"`
	Count   int     `json:"count"`
}

// TopProduct represents a top-selling product
type TopProduct struct {
	ProductID   int64   `json:"product_id"`
	ProductName string  `json:"product_name"`
	TotalQty    int     `json:"total_qty"`
	TotalAmount float64 `json:"total_amount"`
}

// ==================== Report DTOs ====================

// DailyReportData holds all data needed to generate the daily PDF report
type DailyReportData struct {
	ReportDate              string                 `json:"report_date"`
	PrintedAt               string                 `json:"printed_at"`
	TotalRevenue            float64                `json:"total_revenue"`
	TotalTransactions       int                    `json:"total_transactions"`
	TotalItemsSold          int                    `json:"total_items_sold"`
	TotalRestockExpense     float64                `json:"total_restock_expense"`
	TotalOperationalExpense float64                `json:"total_operational_expense"`
	TotalExpenses           float64                `json:"total_expenses"`
	NetCashFlow             float64                `json:"net_cash_flow"`
	Expenses                []OperationalExpense   `json:"expenses"`
	StockReport             []StockReportItem      `json:"stock_report"`
	ByEmployee              []EmployeeTransactions `json:"by_employee"`
}

// StockReportItem represents a product's stock status in the daily report
type StockReportItem struct {
	ProductName string `json:"product_name"`
	Unit        string `json:"unit"`
	SoldToday   int    `json:"sold_today"`
	CurrentStock int   `json:"current_stock"`
}

// EmployeeTransactions groups transactions by employee for the report
type EmployeeTransactions struct {
	EmployeeName    string        `json:"employee_name"`
	Transactions    []Transaction `json:"transactions"`
	SubtotalAmount  float64       `json:"subtotal_amount"`
	TransactionCount int          `json:"transaction_count"`
	ItemsSold       int           `json:"items_sold"`
}

// ==================== Financial Analysis DTOs ====================

// DailyCashFlow represents daily revenue vs expenses for trend charts
type DailyCashFlow struct {
	Date               string  `json:"date"`
	Revenue            float64 `json:"revenue"`
	RestockExpense     float64 `json:"restock_expense"`
	OperationalExpense float64 `json:"operational_expense"`
	TotalExpense       float64 `json:"total_expense"`
	NetCashFlow        float64 `json:"net_cash_flow"`
}

// PaymentBreakdown aggregates revenue and transaction count by payment method
type PaymentBreakdown struct {
	Method      string  `json:"method"`
	Count       int     `json:"count"`
	TotalAmount float64 `json:"total_amount"`
	Percentage  float64 `json:"percentage"`
}

// CategorySalesBreakdown aggregates sales by product category
type CategorySalesBreakdown struct {
	Category    string  `json:"category"`
	TotalQty    int     `json:"total_qty"`
	TotalAmount float64 `json:"total_amount"`
	Percentage  float64 `json:"percentage"`
}

// FinancialAnalysisData holds comprehensive financial metrics for admin analysis
type FinancialAnalysisData struct {
	StartDate               string                   `json:"start_date"`
	EndDate                 string                   `json:"end_date"`
	TotalRevenue            float64                  `json:"total_revenue"`
	TotalTransactions       int                      `json:"total_transactions"`
	AverageTransaction      float64                  `json:"average_transaction"`
	TotalItemsSold          int                      `json:"total_items_sold"`
	TotalRestockExpense     float64                  `json:"total_restock_expense"`
	TotalOperationalExpense float64                  `json:"total_operational_expense"`
	TotalExpenses           float64                  `json:"total_expenses"`
	NetCashFlow             float64                  `json:"net_cash_flow"`
	NetMarginPct            float64                  `json:"net_margin_pct"`
	CashBalance             float64                  `json:"cash_balance"`
	QRISBalance             float64                  `json:"qris_balance"`
	TotalBalance            float64                  `json:"total_balance"`
	WithdrawalQty           int                      `json:"withdrawal_qty"`
	WithdrawalValue         float64                  `json:"withdrawal_value"`
	DailyTrend              []DailyCashFlow          `json:"daily_trend"`
	PaymentBreakdown        []PaymentBreakdown       `json:"payment_breakdown"`
	CategoryBreakdown       []CategorySalesBreakdown `json:"category_breakdown"`
}
