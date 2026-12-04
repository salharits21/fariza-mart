package services

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"farizamart/models"
)

// FinanceService provides admin-only financial analysis across revenue,
// restock & operational expenses, payment methods, categories, and cash flow.
// Bound to Wails — methods are callable from the frontend.
type FinanceService struct {
	db   *sql.DB
	auth *AuthService
}

// NewFinanceService creates a new FinanceService instance.
func NewFinanceService(db *sql.DB, auth *AuthService) *FinanceService {
	return &FinanceService{db: db, auth: auth}
}

// GetFinancialAnalysis computes financial metrics for the given date range (YYYY-MM-DD).
// Restricted to admin users only.
func (s *FinanceService) GetFinancialAnalysis(startDate, endDate string) (models.FinancialAnalysisData, error) {
	var data models.FinancialAnalysisData

	if s.auth != nil {
		user, err := s.auth.GetCurrentUser()
		if err != nil || user == nil {
			return data, errors.New("pengguna belum login")
		}
		if user.Role != "admin" {
			return data, errors.New("hanya admin yang dapat mengakses analisis keuangan")
		}
	}

	now := time.Now()
	if startDate == "" {
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	}
	if endDate == "" {
		endDate = now.Format("2006-01-02")
	}

	startT, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return data, errors.New("format tanggal mulai harus YYYY-MM-DD")
	}
	endT, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return data, errors.New("format tanggal akhir harus YYYY-MM-DD")
	}
	if startT.After(endT) {
		return data, errors.New("tanggal mulai tidak boleh lebih besar dari tanggal akhir")
	}

	data.StartDate = startDate
	data.EndDate = endDate
	balanceStartDate := time.Date(endT.Year(), endT.Month(), 1, 0, 0, 0, 0, endT.Location()).Format("2006-01-02")

	// 1. Revenue & transaction count
	if err := s.db.QueryRow(`
		SELECT COALESCE(SUM(total_amount), 0), COUNT(*)
		FROM transactions
		WHERE SUBSTR(created_at, 1, 10) >= ? AND SUBSTR(created_at, 1, 10) <= ? AND is_void = 0
	`, startDate, endDate).Scan(&data.TotalRevenue, &data.TotalTransactions); err != nil {
		return data, fmt.Errorf("gagal mengambil total omzet: %w", err)
	}
	if data.TotalTransactions > 0 {
		data.AverageTransaction = data.TotalRevenue / float64(data.TotalTransactions)
	}

	// 2. Total items sold
	if err := s.db.QueryRow(`
		SELECT COALESCE(SUM(ti.qty), 0)
		FROM transaction_items ti
		JOIN transactions t ON ti.transaction_id = t.id
		WHERE SUBSTR(t.created_at, 1, 10) >= ? AND SUBSTR(t.created_at, 1, 10) <= ? AND t.is_void = 0
	`, startDate, endDate).Scan(&data.TotalItemsSold); err != nil {
		return data, fmt.Errorf("gagal mengambil total item terjual: %w", err)
	}

	// 3. Expenses summary
	if err := s.db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN category = 'restock' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN category = 'operational' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(amount), 0)
		FROM operational_expenses
		WHERE expense_date >= ? AND expense_date <= ?
	`, startDate, endDate).Scan(&data.TotalRestockExpense, &data.TotalOperationalExpense, &data.TotalExpenses); err != nil {
		return data, fmt.Errorf("gagal mengambil total pengeluaran: %w", err)
	}

	data.NetCashFlow = data.TotalRevenue - data.TotalExpenses
	if data.TotalRevenue > 0 {
		data.NetMarginPct = (data.NetCashFlow / data.TotalRevenue) * 100
	}

	// Account balances are month-to-date; operational expenses are paid from cash.
	if err := s.db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN COALESCE(NULLIF(payment_method, ''), 'Tunai') = 'Tunai' THEN total_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN payment_method = 'QRIS' THEN total_amount ELSE 0 END), 0)
		FROM transactions
		WHERE SUBSTR(created_at, 1, 10) >= ? AND SUBSTR(created_at, 1, 10) <= ? AND is_void = 0
	`, balanceStartDate, endDate).Scan(&data.CashBalance, &data.QRISBalance); err != nil {
		return data, fmt.Errorf("gagal menghitung saldo cash dan QRIS: %w", err)
	}
	var monthlyOperationalExpense float64
	if err := s.db.QueryRow(`
		SELECT COALESCE(SUM(amount), 0)
		FROM operational_expenses
		WHERE category = 'operational' AND expense_date >= ? AND expense_date <= ?
	`, balanceStartDate, endDate).Scan(&monthlyOperationalExpense); err != nil {
		return data, fmt.Errorf("gagal menghitung pengeluaran operasional bulanan: %w", err)
	}
	data.CashBalance -= monthlyOperationalExpense
	data.TotalBalance = data.CashBalance + data.QRISBalance

	// 4. Stock withdrawals (non-sales stock out, valued at sell_price)
	if err := s.db.QueryRow(`
		SELECT COALESCE(SUM(sw.qty), 0), COALESCE(SUM(sw.qty * COALESCE(p.sell_price, 0)), 0)
		FROM stock_withdrawals sw
		LEFT JOIN products p ON sw.product_id = p.id
		WHERE SUBSTR(sw.created_at, 1, 10) >= ? AND SUBSTR(sw.created_at, 1, 10) <= ?
	`, startDate, endDate).Scan(&data.WithdrawalQty, &data.WithdrawalValue); err != nil {
		return data, fmt.Errorf("gagal mengambil data pengambilan stok: %w", err)
	}

	// 5. Daily cashflow trend
	revByDay := make(map[string]float64)
	revRows, err := s.db.Query(`
		SELECT SUBSTR(created_at, 1, 10) AS dt, COALESCE(SUM(total_amount), 0)
		FROM transactions
		WHERE SUBSTR(created_at, 1, 10) >= ? AND SUBSTR(created_at, 1, 10) <= ? AND is_void = 0
		GROUP BY dt
	`, startDate, endDate)
	if err != nil {
		return data, err
	}
	for revRows.Next() {
		var dt string
		var amt float64
		if err := revRows.Scan(&dt, &amt); err != nil {
			revRows.Close()
			return data, err
		}
		revByDay[dt] = amt
	}
	if err := revRows.Err(); err != nil {
		revRows.Close()
		return data, err
	}
	revRows.Close()

	type expPair struct {
		restock     float64
		operational float64
	}
	expByDay := make(map[string]expPair)
	expRows, err := s.db.Query(`
		SELECT expense_date,
			COALESCE(SUM(CASE WHEN category = 'restock' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN category = 'operational' THEN amount ELSE 0 END), 0)
		FROM operational_expenses
		WHERE expense_date >= ? AND expense_date <= ?
		GROUP BY expense_date
	`, startDate, endDate)
	if err != nil {
		return data, err
	}
	for expRows.Next() {
		var dt string
		var p expPair
		if err := expRows.Scan(&dt, &p.restock, &p.operational); err != nil {
			expRows.Close()
			return data, err
		}
		expByDay[dt] = p
	}
	if err := expRows.Err(); err != nil {
		expRows.Close()
		return data, err
	}
	expRows.Close()

	for d := startT; !d.After(endT); d = d.AddDate(0, 0, 1) {
		ds := d.Format("2006-01-02")
		rev := revByDay[ds]
		ep := expByDay[ds]
		totExp := ep.restock + ep.operational
		data.DailyTrend = append(data.DailyTrend, models.DailyCashFlow{
			Date:               ds,
			Revenue:            rev,
			RestockExpense:     ep.restock,
			OperationalExpense: ep.operational,
			TotalExpense:       totExp,
			NetCashFlow:        rev - totExp,
		})
	}

	// 6. Payment method breakdown
	payRows, err := s.db.Query(`
		SELECT COALESCE(NULLIF(payment_method, ''), 'Lainnya') AS method,
			COUNT(*) AS cnt,
			COALESCE(SUM(total_amount), 0) AS amt
		FROM transactions
		WHERE SUBSTR(created_at, 1, 10) >= ? AND SUBSTR(created_at, 1, 10) <= ? AND is_void = 0
		GROUP BY method
		ORDER BY amt DESC
	`, startDate, endDate)
	if err != nil {
		return data, err
	}
	for payRows.Next() {
		var pb models.PaymentBreakdown
		if err := payRows.Scan(&pb.Method, &pb.Count, &pb.TotalAmount); err != nil {
			payRows.Close()
			return data, err
		}
		if data.TotalRevenue > 0 {
			pb.Percentage = (pb.TotalAmount / data.TotalRevenue) * 100
		}
		data.PaymentBreakdown = append(data.PaymentBreakdown, pb)
	}
	if err := payRows.Err(); err != nil {
		payRows.Close()
		return data, err
	}
	payRows.Close()

	// 7. Category sales breakdown
	catRows, err := s.db.Query(`
		SELECT COALESCE(NULLIF(p.category, ''), 'Umum') AS cat,
			COALESCE(SUM(ti.qty), 0) AS qty,
			COALESCE(SUM(ti.subtotal), 0) AS amt
		FROM transaction_items ti
		JOIN transactions t ON ti.transaction_id = t.id
		LEFT JOIN products p ON ti.product_id = p.id
		WHERE SUBSTR(t.created_at, 1, 10) >= ? AND SUBSTR(t.created_at, 1, 10) <= ? AND t.is_void = 0
		GROUP BY cat
		ORDER BY amt DESC
	`, startDate, endDate)
	if err != nil {
		return data, err
	}
	for catRows.Next() {
		var cb models.CategorySalesBreakdown
		if err := catRows.Scan(&cb.Category, &cb.TotalQty, &cb.TotalAmount); err != nil {
			catRows.Close()
			return data, err
		}
		if data.TotalRevenue > 0 {
			cb.Percentage = (cb.TotalAmount / data.TotalRevenue) * 100
		}
		data.CategoryBreakdown = append(data.CategoryBreakdown, cb)
	}
	if err := catRows.Err(); err != nil {
		catRows.Close()
		return data, err
	}
	catRows.Close()

	return data, nil
}
