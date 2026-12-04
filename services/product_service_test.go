package services

import (
	"database/sql"
	"strings"
	"testing"

	"farizamart/models"

	_ "modernc.org/sqlite"
)

func setupProductTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	db.SetMaxOpenConns(1)

	schema := `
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
	);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	return db
}

func TestExportAndImportProductsCSV(t *testing.T) {
	db := setupProductTestDB(t)
	defer db.Close()

	svc := NewProductService(db)

	_, err := svc.CreateProduct(models.Product{
		Name:      "Indomie Goreng",
		Category:  "Makanan",
		SellPrice: 3500,
		Stock:     50,
		Unit:      "pcs",
	})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}

	csvText, err := svc.ExportProductsCSV("", "", "")
	if err != nil {
		t.Fatalf("export csv: %v", err)
	}
	if !strings.HasPrefix(csvText, "\ufeffNama Produk;Kategori;Harga Jual;Stok;Satuan;Status\r\n") {
		t.Fatalf("unexpected csv header: %q", csvText)
	}
	if !strings.Contains(csvText, "Indomie Goreng;Makanan;3500;50;pcs;Aktif") {
		t.Fatalf("exported row missing: %q", csvText)
	}

	// Import with updateExisting = false: existing skipped, new created, invalid skipped with error
	importPayload := strings.Join([]string{
		"Nama Produk;Kategori;Harga Jual;Stok;Satuan;Status",
		"indomie goreng;Makanan;4000;99;pcs;Aktif",
		"Teh Pucuk;Minuman;4000;24;botol;Aktif",
		"Barang Rusak;Lainnya;0;10;pcs;Aktif",
	}, "\n")

	res, err := svc.ImportProductsCSV(importPayload, false)
	if err != nil {
		t.Fatalf("import skip mode: %v", err)
	}
	if res.Created != 1 || res.Updated != 0 || res.Skipped != 2 || len(res.Errors) != 1 {
		t.Fatalf("unexpected import result (skip mode): %+v", res)
	}

	// Verify Indomie Goreng was NOT overwritten
	prods, err := svc.GetProducts("Indomie Goreng", "", "")
	if err != nil || len(prods) != 1 || prods[0].SellPrice != 3500 {
		t.Fatalf("expected Indomie Goreng price 3500, got %+v (err=%v)", prods, err)
	}

	// Import with updateExisting = true and comma delimiter
	updatePayload := strings.Join([]string{
		"Nama Produk,Kategori,Harga Jual,Stok,Satuan,Status",
		"Indomie Goreng,Makanan,4000,80,bungkus,Nonaktif",
		"Kopi Hitam,Minuman,5000,15,gelas,Aktif",
	}, "\n")

	res2, err := svc.ImportProductsCSV(updatePayload, true)
	if err != nil {
		t.Fatalf("import update mode: %v", err)
	}
	if res2.Created != 1 || res2.Updated != 1 || res2.Skipped != 0 || len(res2.Errors) != 0 {
		t.Fatalf("unexpected import result (update mode): %+v", res2)
	}

	updated, err := svc.GetProducts("Indomie Goreng", "", "")
	if err != nil || len(updated) != 1 {
		t.Fatalf("get updated product: %v", err)
	}
	if updated[0].SellPrice != 4000 || updated[0].Stock != 80 || updated[0].Unit != "bungkus" || updated[0].IsActive {
		t.Fatalf("product was not updated as expected: %+v", updated[0])
	}
}
