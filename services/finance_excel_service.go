package services

import (
	"fmt"
	"sort"
	"time"

	"github.com/xuri/excelize/v2"
)

// GenerateMonthlyExcelReport builds a two-sheet Excel workbook for the given
// date range (YYYY-MM-DD):
//
//	Sheet 1 "Ringkasan Finansial" — aggregated financial summary + breakdowns.
//	Sheet 2 "Riwayat & Saldo"      — transaction & expense ledger with monthly
//	                                 cash and QRIS balances.
//
// It returns the workbook as bytes; the frontend turns those bytes into a file
// download. Restricted to admin users only (enforced via GetFinancialAnalysis).
func (s *FinanceService) GenerateMonthlyExcelReport(startDate, endDate string) ([]byte, error) {
	// Reuse GetFinancialAnalysis for validation, admin check, and the summary.
	summary, err := s.GetFinancialAnalysis(startDate, endDate)
	if err != nil {
		return nil, err
	}

	// ---- Gather the full ledger (transactions + expenses) ----
	type ledgerRow struct {
		at             time.Time
		kind           string
		ref            string
		desc           string
		actor          string
		cashIn         float64
		qrisIn         float64
		transferIn     float64
		operationalOut float64
		restockOut     float64
	}

	var rows []ledgerRow

	// Transactions (include void ones for completeness; void rows carry no cash).
	txRows, err := s.db.Query(`
		SELECT t.transaction_code, t.created_at, t.total_amount, t.payment_method, t.is_void,
			COALESCE(NULLIF(u.display_name, ''), u.username, 'Karyawan') AS employee_name
		FROM transactions t
		LEFT JOIN users u ON t.employee_id = u.id
		WHERE SUBSTR(t.created_at, 1, 10) >= ? AND SUBSTR(t.created_at, 1, 10) <= ?
	`, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil transaksi: %w", err)
	}
	for txRows.Next() {
		var code, createdAt, payMethod, empName string
		var amount float64
		var isVoid int
		if err := txRows.Scan(&code, &createdAt, &amount, &payMethod, &isVoid, &empName); err != nil {
			txRows.Close()
			return nil, err
		}
		r := ledgerRow{
			at:    parseDBTime(createdAt),
			kind:  "Penjualan",
			ref:   code,
			desc:  payMethod,
			actor: empName,
		}
		if r.desc == "" {
			r.desc = "Tunai"
		}
		if isVoid == 0 {
			switch payMethod {
			case "QRIS":
				r.qrisIn = amount
			case "Transfer":
				r.transferIn = amount
			default:
				r.cashIn = amount
			}
		} else {
			r.desc += " (Dibatalkan/Void)"
		}
		rows = append(rows, r)
	}
	if err := txRows.Err(); err != nil {
		txRows.Close()
		return nil, err
	}
	txRows.Close()

	// Operational & restock expenses.
	expRows, err := s.db.Query(`
		SELECT e.category, e.description, e.amount, e.expense_date,
			COALESCE(NULLIF(u.display_name, ''), u.username, 'Staf') AS recorded_by_name
		FROM operational_expenses e
		LEFT JOIN users u ON e.recorded_by = u.id
		WHERE e.expense_date >= ? AND e.expense_date <= ?
	`, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil pengeluaran: %w", err)
	}
	for expRows.Next() {
		var category, desc, expDate, actor string
		var amount float64
		if err := expRows.Scan(&category, &desc, &amount, &expDate, &actor); err != nil {
			expRows.Close()
			return nil, err
		}
		at := parseDBTime(expDate)
		kind := "Operasional"
		if category == "restock" {
			kind = "Restok"
		}
		row := ledgerRow{
			at:    at,
			kind:  kind,
			ref:   expDate,
			desc:  desc,
			actor: actor,
		}
		if category == "restock" {
			row.restockOut = amount
		} else {
			row.operationalOut = amount
		}
		rows = append(rows, row)
	}
	if err := expRows.Err(); err != nil {
		expRows.Close()
		return nil, err
	}
	expRows.Close()

	// Chronological order so the running balance reads naturally.
	rangeStart, _ := time.Parse("2006-01-02", summary.StartDate)
	rangeEnd, _ := time.Parse("2006-01-02", summary.EndDate)
	for monthStart := time.Date(rangeStart.Year(), rangeStart.Month()+1, 1, 0, 0, 0, 0, rangeStart.Location()); !monthStart.After(rangeEnd); monthStart = monthStart.AddDate(0, 1, 0) {
		rows = append(rows, ledgerRow{
			at:   monthStart,
			kind: "Saldo Bulanan",
			desc: "Saldo cash dan QRIS direset ke 0",
		})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].at.Equal(rows[j].at) {
			return rows[i].kind == "Saldo Bulanan" && rows[j].kind != "Saldo Bulanan"
		}
		return rows[i].at.Before(rows[j].at)
	})

	// ---- Build the workbook ----
	f := excelize.NewFile()
	defer f.Close()

	thinBorder := []excelize.Border{
		{Type: "left", Color: "E2E8F0", Style: 1},
		{Type: "right", Color: "E2E8F0", Style: 1},
		{Type: "top", Color: "E2E8F0", Style: 1},
		{Type: "bottom", Color: "E2E8F0", Style: 1},
	}

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 16, Color: "1E293B"},
	})
	subtitleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10, Color: "64748B"},
	})
	sectionStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12, Color: "2563EB"},
	})
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"2563EB"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    thinBorder,
	})
	labelStyle, _ := f.NewStyle(&excelize.Style{
		Font:   &excelize.Font{Bold: true, Color: "1E293B"},
		Fill:   excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		Border: thinBorder,
	})
	textStyle, _ := f.NewStyle(&excelize.Style{
		Border: thinBorder,
	})
	intStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt: 3, // #,##0
		Border: thinBorder,
	})
	currencyStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt: 3, // #,##0
		Border: thinBorder,
	})
	currencyBoldStyle, _ := f.NewStyle(&excelize.Style{
		Font:   &excelize.Font{Bold: true, Color: "1E293B"},
		NumFmt: 3,
		Fill:   excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		Border: thinBorder,
	})
	pctFormat := `0.0"%"`
	pctStyle, _ := f.NewStyle(&excelize.Style{
		CustomNumFmt: &pctFormat,
		Border:       thinBorder,
	})

	// ===================== Sheet 1: Ringkasan Finansial =====================
	sheet1 := "Ringkasan Finansial"
	f.SetActiveSheet(0)
	f.SetSheetName("Sheet1", sheet1)

	generatedAt := time.Now().Format("02/01/2006 15:04:05")
	f.MergeCell(sheet1, "A1", "D1")
	f.SetCellValue(sheet1, "A1", "FARIZA MART — Laporan Keuangan")
	f.SetCellStyle(sheet1, "A1", "D1", titleStyle)

	f.MergeCell(sheet1, "A2", "D2")
	f.SetCellValue(sheet1, "A2", fmt.Sprintf("Periode: %s s/d %s", startDate, endDate))
	f.SetCellStyle(sheet1, "A2", "D2", subtitleStyle)

	f.MergeCell(sheet1, "A3", "D3")
	f.SetCellValue(sheet1, "A3", "Dibuat: "+generatedAt)
	f.SetCellStyle(sheet1, "A3", "D3", subtitleStyle)

	// Summary block
	f.SetCellValue(sheet1, "A5", "Ringkasan Finansial")
	f.SetCellStyle(sheet1, "A5", "A5", sectionStyle)

	summaryRows := []struct {
		label string
		value interface{}
		kind  string // "currency", "int", "pct"
	}{
		{"Total Omzet", summary.TotalRevenue, "currency"},
		{"Jumlah Transaksi", summary.TotalTransactions, "int"},
		{"Rata-rata Transaksi", summary.AverageTransaction, "currency"},
		{"Total Item Terjual", summary.TotalItemsSold, "int"},
		{"Total Biaya Restok / Kulakan", summary.TotalRestockExpense, "currency"},
		{"Total Biaya Operasional", summary.TotalOperationalExpense, "currency"},
		{"Total Pengeluaran", summary.TotalExpenses, "currency"},
		{"Arus Cash Bersih", summary.NetCashFlow, "currency"},
		{"Saldo Cash Bulanan (setelah operasional & restok)", summary.CashBalance, "currency"},
		{"Saldo QRIS Bulanan", summary.QRISBalance, "currency"},
		{"Saldo Kumulatif Cash + QRIS Bulanan", summary.TotalBalance, "currency"},
		{"Rasio Arus Cash Bersih", summary.NetMarginPct, "pct"},
		{"Pengambilan Stok (Qty)", summary.WithdrawalQty, "int"},
		{"Nilai Pengambilan Stok", summary.WithdrawalValue, "currency"},
	}
	r := 6
	for _, sr := range summaryRows {
		f.SetCellValue(sheet1, fmt.Sprintf("A%d", r), sr.label)
		f.SetCellStyle(sheet1, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), labelStyle)
		f.SetCellValue(sheet1, fmt.Sprintf("B%d", r), sr.value)
		style := currencyStyle
		switch sr.kind {
		case "int":
			style = intStyle
		case "pct":
			style = pctStyle
		}
		f.SetCellStyle(sheet1, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), style)
		r++
	}

	// Payment method breakdown
	r++
	f.SetCellValue(sheet1, fmt.Sprintf("A%d", r), "Komposisi Metode Pembayaran")
	f.SetCellStyle(sheet1, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), sectionStyle)
	r++
	for col, h := range []string{"Metode", "Jumlah Transaksi", "Total Omzet", "Persentase"} {
		cell := fmt.Sprintf("%s%d", string(rune('A'+col)), r)
		f.SetCellValue(sheet1, cell, h)
		f.SetCellStyle(sheet1, cell, cell, headerStyle)
	}
	r++
	for _, pb := range summary.PaymentBreakdown {
		f.SetCellValue(sheet1, fmt.Sprintf("A%d", r), pb.Method)
		f.SetCellStyle(sheet1, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), textStyle)
		f.SetCellValue(sheet1, fmt.Sprintf("B%d", r), pb.Count)
		f.SetCellStyle(sheet1, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), intStyle)
		f.SetCellValue(sheet1, fmt.Sprintf("C%d", r), pb.TotalAmount)
		f.SetCellStyle(sheet1, fmt.Sprintf("C%d", r), fmt.Sprintf("C%d", r), currencyStyle)
		f.SetCellValue(sheet1, fmt.Sprintf("D%d", r), pb.Percentage)
		f.SetCellStyle(sheet1, fmt.Sprintf("D%d", r), fmt.Sprintf("D%d", r), pctStyle)
		r++
	}
	if len(summary.PaymentBreakdown) == 0 {
		f.MergeCell(sheet1, fmt.Sprintf("A%d", r), fmt.Sprintf("D%d", r))
		f.SetCellValue(sheet1, fmt.Sprintf("A%d", r), "Belum ada transaksi pada periode ini.")
		f.SetCellStyle(sheet1, fmt.Sprintf("A%d", r), fmt.Sprintf("D%d", r), textStyle)
		r++
	}

	// Category sales breakdown
	r++
	f.SetCellValue(sheet1, fmt.Sprintf("A%d", r), "Penjualan per Kategori Produk")
	f.SetCellStyle(sheet1, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), sectionStyle)
	r++
	for col, h := range []string{"Kategori", "Qty Terjual", "Omzet", "Persentase"} {
		cell := fmt.Sprintf("%s%d", string(rune('A'+col)), r)
		f.SetCellValue(sheet1, cell, h)
		f.SetCellStyle(sheet1, cell, cell, headerStyle)
	}
	r++
	for _, cb := range summary.CategoryBreakdown {
		f.SetCellValue(sheet1, fmt.Sprintf("A%d", r), cb.Category)
		f.SetCellStyle(sheet1, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), textStyle)
		f.SetCellValue(sheet1, fmt.Sprintf("B%d", r), cb.TotalQty)
		f.SetCellStyle(sheet1, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), intStyle)
		f.SetCellValue(sheet1, fmt.Sprintf("C%d", r), cb.TotalAmount)
		f.SetCellStyle(sheet1, fmt.Sprintf("C%d", r), fmt.Sprintf("C%d", r), currencyStyle)
		f.SetCellValue(sheet1, fmt.Sprintf("D%d", r), cb.Percentage)
		f.SetCellStyle(sheet1, fmt.Sprintf("D%d", r), fmt.Sprintf("D%d", r), pctStyle)
		r++
	}
	if len(summary.CategoryBreakdown) == 0 {
		f.MergeCell(sheet1, fmt.Sprintf("A%d", r), fmt.Sprintf("D%d", r))
		f.SetCellValue(sheet1, fmt.Sprintf("A%d", r), "Belum ada penjualan item pada periode ini.")
		f.SetCellStyle(sheet1, fmt.Sprintf("A%d", r), fmt.Sprintf("D%d", r), textStyle)
		r++
	}

	f.SetColWidth(sheet1, "A", "A", 30)
	f.SetColWidth(sheet1, "B", "B", 18)
	f.SetColWidth(sheet1, "C", "C", 18)
	f.SetColWidth(sheet1, "D", "D", 14)

	// ===================== Sheet 2: Riwayat & Saldo =====================
	sheet2 := "Riwayat & Saldo"
	idx2, _ := f.NewSheet(sheet2)

	f.MergeCell(sheet2, "A1", "O1")
	f.SetCellValue(sheet2, "A1", "Riwayat Transaksi & Biaya Operasional")
	f.SetCellStyle(sheet2, "A1", "O1", titleStyle)

	f.MergeCell(sheet2, "A2", "O2")
	f.SetCellValue(sheet2, "A2", fmt.Sprintf("Periode: %s s/d %s  •  Saldo cash dan QRIS direset pada awal setiap bulan; biaya operasional mengurangi cash", startDate, endDate))
	f.SetCellStyle(sheet2, "A2", "O2", subtitleStyle)

	headers := []string{"No", "Tanggal", "Waktu", "Tipe", "Kode / Referensi", "Keterangan", "Pelaku", "Cash Masuk", "QRIS Masuk", "Transfer Masuk", "Biaya Operasional (Cash)", "Saldo Cash", "Saldo QRIS", "Biaya Restok", "Saldo Kumulatif"}
	for col, h := range headers {
		cell := fmt.Sprintf("%s4", string(rune('A'+col)))
		f.SetCellValue(sheet2, cell, h)
		f.SetCellStyle(sheet2, cell, cell, headerStyle)
	}

	var cashBalance, qrisBalance float64
	var totalCashIn, totalQRISIn, totalTransferIn, totalOperationalOut, totalRestockOut float64
	var balanceYear, balanceMonth int
	row := 5
	for i, lr := range rows {
		if lr.at.Year() != balanceYear || lr.at.Month() != time.Month(balanceMonth) {
			cashBalance = 0
			qrisBalance = 0
			balanceYear = lr.at.Year()
			balanceMonth = int(lr.at.Month())
		}
		cashBalance += lr.cashIn - lr.operationalOut - lr.restockOut
		qrisBalance += lr.qrisIn
		totalCashIn += lr.cashIn
		totalQRISIn += lr.qrisIn
		totalTransferIn += lr.transferIn
		totalOperationalOut += lr.operationalOut
		totalRestockOut += lr.restockOut

		f.SetCellValue(sheet2, fmt.Sprintf("A%d", row), i+1)
		f.SetCellStyle(sheet2, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), intStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("B%d", row), lr.at.Format("02/01/2006"))
		f.SetCellStyle(sheet2, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), textStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("C%d", row), lr.at.Format("15:04:05"))
		f.SetCellStyle(sheet2, fmt.Sprintf("C%d", row), fmt.Sprintf("C%d", row), textStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("D%d", row), lr.kind)
		f.SetCellStyle(sheet2, fmt.Sprintf("D%d", row), fmt.Sprintf("D%d", row), textStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("E%d", row), lr.ref)
		f.SetCellStyle(sheet2, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), textStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("F%d", row), lr.desc)
		f.SetCellStyle(sheet2, fmt.Sprintf("F%d", row), fmt.Sprintf("F%d", row), textStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("G%d", row), lr.actor)
		f.SetCellStyle(sheet2, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), textStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("H%d", row), lr.cashIn)
		f.SetCellStyle(sheet2, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), currencyStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("I%d", row), lr.qrisIn)
		f.SetCellStyle(sheet2, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), currencyStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("J%d", row), lr.transferIn)
		f.SetCellStyle(sheet2, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), currencyStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("K%d", row), lr.operationalOut)
		f.SetCellStyle(sheet2, fmt.Sprintf("K%d", row), fmt.Sprintf("K%d", row), currencyStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("L%d", row), cashBalance)
		f.SetCellStyle(sheet2, fmt.Sprintf("L%d", row), fmt.Sprintf("L%d", row), currencyBoldStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("M%d", row), qrisBalance)
		f.SetCellStyle(sheet2, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", row), currencyBoldStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("N%d", row), lr.restockOut)
		f.SetCellStyle(sheet2, fmt.Sprintf("N%d", row), fmt.Sprintf("N%d", row), currencyStyle)
		f.SetCellValue(sheet2, fmt.Sprintf("O%d", row), cashBalance+qrisBalance)
		f.SetCellStyle(sheet2, fmt.Sprintf("O%d", row), fmt.Sprintf("O%d", row), currencyBoldStyle)
		row++
	}

	if len(rows) == 0 {
		f.MergeCell(sheet2, fmt.Sprintf("A%d", row), fmt.Sprintf("O%d", row))
		f.SetCellValue(sheet2, fmt.Sprintf("A%d", row), "Tidak ada aktivitas keuangan pada periode ini.")
		f.SetCellStyle(sheet2, fmt.Sprintf("A%d", row), fmt.Sprintf("O%d", row), textStyle)
		row++
	}

	// Grand total row
	f.MergeCell(sheet2, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row))
	f.SetCellValue(sheet2, fmt.Sprintf("A%d", row), "TOTAL KESELURUHAN")
	f.SetCellStyle(sheet2, fmt.Sprintf("A%d", row), fmt.Sprintf("G%d", row), labelStyle)
	f.SetCellValue(sheet2, fmt.Sprintf("H%d", row), totalCashIn)
	f.SetCellStyle(sheet2, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), currencyBoldStyle)
	f.SetCellValue(sheet2, fmt.Sprintf("I%d", row), totalQRISIn)
	f.SetCellStyle(sheet2, fmt.Sprintf("I%d", row), fmt.Sprintf("I%d", row), currencyBoldStyle)
	f.SetCellValue(sheet2, fmt.Sprintf("J%d", row), totalTransferIn)
	f.SetCellStyle(sheet2, fmt.Sprintf("J%d", row), fmt.Sprintf("J%d", row), currencyBoldStyle)
	f.SetCellValue(sheet2, fmt.Sprintf("K%d", row), totalOperationalOut)
	f.SetCellStyle(sheet2, fmt.Sprintf("K%d", row), fmt.Sprintf("K%d", row), currencyBoldStyle)
	f.SetCellValue(sheet2, fmt.Sprintf("L%d", row), cashBalance)
	f.SetCellStyle(sheet2, fmt.Sprintf("L%d", row), fmt.Sprintf("L%d", row), currencyBoldStyle)
	f.SetCellValue(sheet2, fmt.Sprintf("M%d", row), qrisBalance)
	f.SetCellStyle(sheet2, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", row), currencyBoldStyle)
	f.SetCellValue(sheet2, fmt.Sprintf("N%d", row), totalRestockOut)
	f.SetCellStyle(sheet2, fmt.Sprintf("N%d", row), fmt.Sprintf("N%d", row), currencyBoldStyle)
	f.SetCellValue(sheet2, fmt.Sprintf("O%d", row), cashBalance+qrisBalance)
	f.SetCellStyle(sheet2, fmt.Sprintf("O%d", row), fmt.Sprintf("O%d", row), currencyBoldStyle)

	f.SetColWidth(sheet2, "A", "A", 6)
	f.SetColWidth(sheet2, "B", "C", 12)
	f.SetColWidth(sheet2, "D", "D", 12)
	f.SetColWidth(sheet2, "E", "E", 20)
	f.SetColWidth(sheet2, "F", "F", 34)
	f.SetColWidth(sheet2, "G", "G", 18)
	f.SetColWidth(sheet2, "H", "J", 16)
	f.SetColWidth(sheet2, "K", "N", 20)
	f.SetColWidth(sheet2, "O", "O", 18)

	f.SetActiveSheet(idx2)

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("gagal menghasilkan file Excel: %w", err)
	}
	return buf.Bytes(), nil
}
