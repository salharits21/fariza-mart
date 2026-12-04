package services

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"farizamart/models"
)

// ProductService handles CRUD operations for products.
// Bound to Wails — methods are callable from the frontend.
type ProductService struct {
	db *sql.DB
}

// NewProductService creates a new ProductService instance.
func NewProductService(db *sql.DB) *ProductService {
	return &ProductService{db: db}
}

// GetProducts returns a filtered list of products.
// search: filters by product name (partial match).
// category: filters by exact category (empty = all).
// status: "active", "inactive", or "" (all).
func (s *ProductService) GetProducts(search, category, status string) ([]models.Product, error) {
	query := `SELECT id, name, category, sell_price, stock, unit, is_active, created_at, updated_at
		FROM products WHERE 1=1`
	var args []interface{}

	if search != "" {
		query += " AND name LIKE ?"
		args = append(args, "%"+search+"%")
	}
	if category != "" {
		query += " AND category = ?"
		args = append(args, category)
	}
	switch strings.ToLower(status) {
	case "active":
		query += " AND is_active = 1"
	case "inactive":
		query += " AND is_active = 0"
	}

	query += " ORDER BY name ASC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		var createdAt, updatedAt string
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.SellPrice,
			&p.Stock, &p.Unit, &p.IsActive, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		p.CreatedAt = createdAt
		p.UpdatedAt = updatedAt
		products = append(products, p)
	}
	return products, rows.Err()
}

// GetProductByID returns a single product by its ID.
func (s *ProductService) GetProductByID(id int64) (models.Product, error) {
	var p models.Product
	var createdAt, updatedAt string
	err := s.db.QueryRow(
		`SELECT id, name, category, sell_price, stock, unit, is_active, created_at, updated_at
		FROM products WHERE id = ?`, id,
	).Scan(&p.ID, &p.Name, &p.Category, &p.SellPrice,
		&p.Stock, &p.Unit, &p.IsActive, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return p, fmt.Errorf("produk dengan ID %d tidak ditemukan", id)
		}
		return p, err
	}
	p.CreatedAt = createdAt
	p.UpdatedAt = updatedAt
	return p, nil
}

// CreateProduct inserts a new product into the database.
func (s *ProductService) CreateProduct(p models.Product) (models.Product, error) {
	if p.Name == "" {
		return p, errors.New("nama produk wajib diisi")
	}
	if p.SellPrice <= 0 {
		return p, errors.New("harga jual harus lebih dari 0")
	}
	if p.Stock < 0 {
		return p, errors.New("stok tidak boleh negatif")
	}
	if p.Unit == "" {
		p.Unit = "pcs"
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	result, err := s.db.Exec(
		`INSERT INTO products (name, category, sell_price, stock, unit, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 1, ?, ?)`,
		p.Name, p.Category, p.SellPrice, p.Stock, p.Unit, now, now,
	)
	if err != nil {
		return p, fmt.Errorf("gagal menambahkan produk: %w", err)
	}

	p.ID, _ = result.LastInsertId()
	p.IsActive = true
	p.CreatedAt = now
	p.UpdatedAt = now
	return p, nil
}

// UpdateProduct updates an existing product.
func (s *ProductService) UpdateProduct(p models.Product) error {
	if p.ID == 0 {
		return errors.New("ID produk tidak valid")
	}
	if p.Name == "" {
		return errors.New("nama produk wajib diisi")
	}
	if p.SellPrice <= 0 {
		return errors.New("harga jual harus lebih dari 0")
	}
	if p.Stock < 0 {
		return errors.New("stok tidak boleh negatif")
	}
	if p.Unit == "" {
		p.Unit = "pcs"
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	result, err := s.db.Exec(
		`UPDATE products SET name=?, category=?, sell_price=?, stock=?, unit=?, is_active=?, updated_at=?
		WHERE id=?`,
		p.Name, p.Category, p.SellPrice, p.Stock, p.Unit, p.IsActive, now, p.ID,
	)
	if err != nil {
		return fmt.Errorf("gagal mengupdate produk: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("produk dengan ID %d tidak ditemukan", p.ID)
	}
	return nil
}

// DeleteProduct performs a soft-delete by setting is_active = false.
func (s *ProductService) DeleteProduct(id int64) error {
	now := time.Now().Format("2006-01-02 15:04:05")
	result, err := s.db.Exec(
		"UPDATE products SET is_active = 0, updated_at = ? WHERE id = ?", now, id,
	)
	if err != nil {
		return fmt.Errorf("gagal menghapus produk: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("produk dengan ID %d tidak ditemukan", id)
	}
	return nil
}

// GetCategories returns a list of unique product categories.
func (s *ProductService) GetCategories() ([]string, error) {
	rows, err := s.db.Query(
		"SELECT DISTINCT category FROM products WHERE category != '' ORDER BY category ASC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var cat string
		if err := rows.Scan(&cat); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, rows.Err()
}

// ExportProductsCSV exports products matching the given filters as ';' separated
// CSV text with a UTF-8 BOM so Microsoft Excel (id-ID locale) opens it cleanly.
func (s *ProductService) ExportProductsCSV(search, category, status string) (string, error) {
	products, err := s.GetProducts(search, category, status)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("\ufeff")
	sb.WriteString("Nama Produk;Kategori;Harga Jual;Stok;Satuan;Status\r\n")

	for _, p := range products {
		statusStr := "Aktif"
		if !p.IsActive {
			statusStr = "Nonaktif"
		}
		unit := p.Unit
		if unit == "" {
			unit = "pcs"
		}
		writeCSVRow(&sb, []string{
			p.Name,
			p.Category,
			strconv.FormatFloat(p.SellPrice, 'f', -1, 64),
			strconv.Itoa(p.Stock),
			unit,
			statusStr,
		})
	}

	return sb.String(), nil
}

// ImportProductsCSV imports products from CSV text.
// Expected columns: Nama Produk;Kategori;Harga Jual;Stok;Satuan;Status
// Both ';' and ',' delimiters are accepted. When updateExisting is true, rows
// matching an existing product name (case-insensitive) update that product;
// otherwise matching rows are skipped.
func (s *ProductService) ImportProductsCSV(csvText string, updateExisting bool) (models.ImportProductsResult, error) {
	var result models.ImportProductsResult

	text := strings.TrimPrefix(csvText, "\ufeff")
	if strings.TrimSpace(text) == "" {
		return result, errors.New("file CSV kosong")
	}

	// Detect delimiter from the header line (default ';', fallback ',')
	firstLine := text
	if idx := strings.IndexAny(text, "\r\n"); idx != -1 {
		firstLine = text[:idx]
	}
	comma := ';'
	if !strings.Contains(firstLine, ";") && strings.Contains(firstLine, ",") {
		comma = ','
	}

	r := csv.NewReader(strings.NewReader(text))
	r.Comma = comma
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	records, err := r.ReadAll()
	if err != nil {
		return result, fmt.Errorf("gagal membaca file CSV: %w", err)
	}
	if len(records) < 1 || len(records[0]) < 3 || !strings.EqualFold(strings.TrimSpace(records[0][0]), "Nama Produk") {
		return result, errors.New("format file tidak dikenali (header kolom pertama harus 'Nama Produk')")
	}

	// Map existing product names (lowercase trimmed) -> id
	existingByName := make(map[string]int64)
	rows, err := s.db.Query(`SELECT id, name FROM products`)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return result, err
		}
		existingByName[strings.ToLower(strings.TrimSpace(name))] = id
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return result, err
	}
	rows.Close()

	tx, err := s.db.Begin()
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	insertStmt, err := tx.Prepare(
		`INSERT INTO products (name, category, sell_price, stock, unit, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return result, err
	}
	defer insertStmt.Close()

	updateStmt, err := tx.Prepare(
		`UPDATE products SET name=?, category=?, sell_price=?, stock=?, unit=?, is_active=?, updated_at=?
		WHERE id=?`)
	if err != nil {
		return result, err
	}
	defer updateStmt.Close()

	now := time.Now().Format("2006-01-02 15:04:05")
	droppedErrors := 0
	addError := func(format string, args ...interface{}) {
		if len(result.Errors) < 20 {
			result.Errors = append(result.Errors, fmt.Sprintf(format, args...))
		} else {
			droppedErrors++
		}
	}

	for i, rec := range records[1:] {
		lineNo := i + 2
		blank := true
		for _, f := range rec {
			if strings.TrimSpace(f) != "" {
				blank = false
				break
			}
		}
		if blank {
			continue
		}

		if len(rec) < 3 {
			addError("Baris %d: jumlah kolom kurang (minimal Nama Produk, Kategori, Harga Jual)", lineNo)
			result.Skipped++
			continue
		}

		name := strings.TrimSpace(rec[0])
		if name == "" {
			addError("Baris %d: nama produk kosong", lineNo)
			result.Skipped++
			continue
		}

		category := strings.TrimSpace(rec[1])

		sellPrice, err := parseImportNumber(rec[2])
		if err != nil || sellPrice <= 0 {
			addError("Baris %d (%s): harga jual tidak valid (%q)", lineNo, name, rec[2])
			result.Skipped++
			continue
		}

		stock := 0
		if len(rec) > 3 && strings.TrimSpace(rec[3]) != "" {
			stockVal, err := parseImportNumber(rec[3])
			if err != nil || stockVal < 0 {
				addError("Baris %d (%s): stok tidak valid (%q)", lineNo, name, rec[3])
				result.Skipped++
				continue
			}
			stock = int(stockVal)
		}

		unit := "pcs"
		if len(rec) > 4 && strings.TrimSpace(rec[4]) != "" {
			unit = strings.TrimSpace(rec[4])
		}

		isActive := true
		if len(rec) > 5 {
			statusRaw := strings.ToLower(strings.TrimSpace(rec[5]))
			switch statusRaw {
			case "", "aktif", "1", "true", "ya":
				isActive = true
			case "nonaktif", "0", "false", "tidak":
				isActive = false
			default:
				addError("Baris %d (%s): status tidak dikenali (%q)", lineNo, name, rec[5])
				result.Skipped++
				continue
			}
		}

		key := strings.ToLower(name)
		if existingID, exists := existingByName[key]; exists {
			if !updateExisting {
				result.Skipped++
				continue
			}
			if _, err := updateStmt.Exec(name, category, sellPrice, stock, unit, isActive, now, existingID); err != nil {
				addError("Baris %d (%s): gagal memperbarui (%v)", lineNo, name, err)
				result.Skipped++
				continue
			}
			result.Updated++
			continue
		}

		res, err := insertStmt.Exec(name, category, sellPrice, stock, unit, isActive, now, now)
		if err != nil {
			addError("Baris %d (%s): gagal menambahkan (%v)", lineNo, name, err)
			result.Skipped++
			continue
		}
		newID, _ := res.LastInsertId()
		existingByName[key] = newID
		result.Created++
	}

	if err := tx.Commit(); err != nil {
		return result, fmt.Errorf("gagal menyimpan hasil impor: %w", err)
	}

	if droppedErrors > 0 {
		result.Errors = append(result.Errors, fmt.Sprintf("...dan %d peringatan lainnya", droppedErrors))
	}

	return result, nil
}
