package services

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"farizamart/models"
)

// ExpenseService handles operational and restock expense records.
// Bound to Wails — methods are callable from the frontend.
type ExpenseService struct {
	db   *sql.DB
	auth *AuthService
}

// NewExpenseService creates a new ExpenseService instance.
func NewExpenseService(db *sql.DB, auth *AuthService) *ExpenseService {
	return &ExpenseService{db: db, auth: auth}
}

// CreateExpense records a new restock or operational expense.
func (s *ExpenseService) CreateExpense(req models.CreateExpenseRequest) (*models.OperationalExpense, error) {
	currentUser, err := s.auth.GetCurrentUser()
	if err != nil || currentUser == nil {
		return nil, errors.New("pengguna belum login")
	}

	cat := strings.ToLower(strings.TrimSpace(req.Category))
	if cat != "restock" && cat != "operational" {
		return nil, errors.New("kategori pengeluaran harus 'restock' atau 'operational'")
	}

	desc := strings.TrimSpace(req.Description)
	if desc == "" {
		return nil, errors.New("keterangan pengeluaran wajib diisi")
	}
	if req.Amount <= 0 {
		return nil, errors.New("nominal pengeluaran harus lebih dari 0")
	}

	expenseDate := strings.TrimSpace(req.ExpenseDate)
	if expenseDate == "" {
		expenseDate = time.Now().Format("2006-01-02")
	} else if _, err := time.Parse("2006-01-02", expenseDate); err != nil {
		return nil, errors.New("format tanggal harus YYYY-MM-DD")
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.db.Exec(
		`INSERT INTO operational_expenses (category, description, amount, expense_date, recorded_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		cat, desc, req.Amount, expenseDate, currentUser.ID, now,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal mencatat pengeluaran: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	recordedByName := currentUser.DisplayName
	if recordedByName == "" {
		recordedByName = currentUser.Username
	}

	return &models.OperationalExpense{
		ID:             id,
		Category:       cat,
		Description:    desc,
		Amount:         req.Amount,
		ExpenseDate:    expenseDate,
		RecordedBy:     currentUser.ID,
		RecordedByName: recordedByName,
		CreatedAt:      now,
	}, nil
}

func buildExpenseFilter(startDate, endDate, category, search string) (string, []interface{}) {
	where := " WHERE 1=1"
	var args []interface{}

	if startDate != "" {
		where += " AND e.expense_date >= ?"
		args = append(args, startDate)
	}
	if endDate != "" {
		where += " AND e.expense_date <= ?"
		args = append(args, endDate)
	}
	if category != "" {
		where += " AND e.category = ?"
		args = append(args, strings.ToLower(strings.TrimSpace(category)))
	}
	if search != "" {
		where += " AND e.description LIKE ?"
		args = append(args, "%"+strings.TrimSpace(search)+"%")
	}

	return where, args
}

// GetExpenses returns operational/restock expenses matching the given filters.
func (s *ExpenseService) GetExpenses(startDate, endDate, category, search string) ([]models.OperationalExpense, error) {
	where, args := buildExpenseFilter(startDate, endDate, category, search)
	query := `SELECT e.id, e.category, e.description, e.amount, e.expense_date, e.recorded_by,
		COALESCE(NULLIF(u.display_name, ''), u.username, 'Staf') AS recorded_by_name,
		e.created_at
		FROM operational_expenses e
		LEFT JOIN users u ON e.recorded_by = u.id` + where + `
		ORDER BY e.expense_date DESC, e.id DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []models.OperationalExpense
	for rows.Next() {
		var e models.OperationalExpense
		if err := rows.Scan(&e.ID, &e.Category, &e.Description, &e.Amount,
			&e.ExpenseDate, &e.RecordedBy, &e.RecordedByName, &e.CreatedAt); err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	return expenses, rows.Err()
}

// GetExpenseSummary returns aggregated totals by category for the given date range.
func (s *ExpenseService) GetExpenseSummary(startDate, endDate string) (models.ExpenseSummary, error) {
	var summary models.ExpenseSummary
	where, args := buildExpenseFilter(startDate, endDate, "", "")
	query := `SELECT
		COALESCE(SUM(CASE WHEN e.category = 'restock' THEN e.amount ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN e.category = 'operational' THEN e.amount ELSE 0 END), 0),
		COALESCE(SUM(e.amount), 0)
		FROM operational_expenses e` + where

	err := s.db.QueryRow(query, args...).Scan(
		&summary.TotalRestock,
		&summary.TotalOperational,
		&summary.TotalAll,
	)
	return summary, err
}

// DeleteExpense deletes an expense record by ID (admin only).
func (s *ExpenseService) DeleteExpense(id int64) error {
	if s.auth != nil {
		user, err := s.auth.GetCurrentUser()
		if err != nil || user == nil {
			return errors.New("pengguna belum login")
		}
		if user.Role != "admin" {
			return errors.New("hanya admin yang dapat menghapus catatan pengeluaran")
		}
	}

	res, err := s.db.Exec("DELETE FROM operational_expenses WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("gagal menghapus pengeluaran: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("catatan pengeluaran dengan ID %d tidak ditemukan", id)
	}
	return nil
}
