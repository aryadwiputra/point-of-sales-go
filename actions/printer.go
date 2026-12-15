package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// ReceiptText renders a transaction as thermal-receipt text for a paper
// width: 32 columns (58mm) or 48 (80mm). Port of Dikasir's
// ThermalPrintService::generateReceiptText.
func ReceiptText(ctx context.Context, transaction *models.Transaction, paperSize string) (string, error) {
	width := 48
	if paperSize == "58mm" {
		width = 32
	}

	storeName := GetSetting(ctx, transaction.TenantID, "store_name", "Dikasir")
	storeAddress := GetSetting(ctx, transaction.TenantID, "store_address", "")
	storePhone := GetSetting(ctx, transaction.TenantID, "store_phone", "")

	var lines []string

	lines = append(lines, "")
	lines = append(lines, center(strings.ToUpper(storeName), width))
	if storeAddress != "" {
		lines = append(lines, center(storeAddress, width))
	}
	if storePhone != "" {
		lines = append(lines, center("Telp: "+storePhone, width))
	}
	lines = append(lines, separator(width))
	lines = append(lines, left("No: "+transaction.Invoice, width))
	lines = append(lines, left("Tgl: "+transaction.CreatedAt.Format("02/01/2006 15:04"), width))

	if transaction.Cashier != nil {
		lines = append(lines, left("Kasir: "+transaction.Cashier.Name, width))
	}
	if transaction.Customer != nil {
		lines = append(lines, left("Pelanggan: "+transaction.Customer.Name, width))
	}
	lines = append(lines, left("Tipe: "+transaction.OrderType, width))
	lines = append(lines, separator(width))

	for _, detail := range transaction.Details {
		product, err := model.Find[models.Product](ctx, detail.ProductID)
		if err != nil {
			continue
		}

		lines = append(lines, left(product.Name, width))

		modifiers, err := model.Query[models.TransactionDetailModifier]().
			WhereEq("detail_id", detail.ID).
			Get(ctx)
		if err == nil {
			for _, modifier := range modifiers {
				delta := modifier.PriceDelta
				suffix := ""
				if delta != 0 {
					sign := "+"
					if delta < 0 {
						sign = "-"
						delta = -delta
					}
					suffix = fmt.Sprintf(" (%s%d)", sign, delta)
				}
				lines = append(lines, left("  + "+modifier.Name+suffix, width))
			}
		}

		if detail.Note != nil && *detail.Note != "" {
			lines = append(lines, left("  Catatan: "+*detail.Note, width))
		}

		lineTotal := fmt.Sprintf("%dx @ %s", detail.Qty, formatRupiah(int64(detail.Price)))
		lines = append(lines, leftRight(lineTotal, formatRupiah(int64(detail.Qty)*detail.Price), width))
	}

	lines = append(lines, separator(width))
	lines = append(lines, leftRight("Subtotal", formatRupiah(transaction.GrandTotal+transaction.Discount-transaction.TaxTotal), width))
	if transaction.Discount > 0 {
		lines = append(lines, leftRight("Diskon", "-"+formatRupiah(transaction.Discount), width))
	}
	if transaction.TaxTotal > 0 {
		lines = append(lines, leftRight("PPN", formatRupiah(transaction.TaxTotal), width))
	}
	lines = append(lines, separator(width))
	lines = append(lines, leftRight("TOTAL", formatRupiah(transaction.GrandTotal), width))

	for _, tender := range transaction.Tenders {
		label := tenderLabel(tender.Method)
		lines = append(lines, leftRight(label, formatRupiah(tender.Amount), width))
		if tender.Method == "cash" && tender.Change > 0 {
			lines = append(lines, leftRight("Kembali", formatRupiah(tender.Change), width))
		}
	}

	lines = append(lines, separator(width))
	if transaction.Note != nil && *transaction.Note != "" {
		for _, noteLine := range wrapNote(*transaction.Note, width) {
			lines = append(lines, left("Cat: "+noteLine, width))
		}
	}

	lines = append(lines, center("Terima kasih", width))
	lines = append(lines, center("Barang yang sudah dibeli", width))
	lines = append(lines, center("tidak dapat ditukar/dikembalikan", width))
	lines = append(lines, "")
	lines = append(lines, "")

	return strings.Join(lines, "\n"), nil
}

// ShiftReportText renders a shift report (X while open, Z at close) for a
// thermal printer. Port of Dikasir's generateShiftReportText.
func ShiftReportText(ctx context.Context, shift *models.CashierShift, paperSize, reportType string) (string, error) {
	width := 48
	if paperSize == "58mm" {
		width = 32
	}

	storeName := GetSetting(ctx, shift.TenantID, "store_name", "Dikasir")
	storeAddress := GetSetting(ctx, shift.TenantID, "store_address", "")

	var lines []string

	lines = append(lines, "")
	lines = append(lines, center(strings.ToUpper(storeName), width))
	if storeAddress != "" {
		lines = append(lines, center(storeAddress, width))
	}
	lines = append(lines, separator(width))
	lines = append(lines, center(fmt.Sprintf("LAPORAN %s — SHIFT #%d", reportType, shift.ID), width))
	lines = append(lines, separator(width))

	if shift.User != nil {
		lines = append(lines, left("Kasir: "+shift.User.Name, width))
	}
	lines = append(lines, left("Buka: "+formatShiftTime(shift.OpenedAt), width))
	if shift.ClosedAt != nil {
		lines = append(lines, left("Tutup: "+formatShiftTime(shift.ClosedAt), width))
	}

	lines = append(lines, separator(width))
	lines = append(lines, leftRight("Penjualan Tunai", formatRupiah(shift.CashSalesTotal), width))
	lines = append(lines, leftRight("Penjualan Non Tunai", formatRupiah(shift.NonCashSalesTotal), width))
	lines = append(lines, leftRight("Retur Tunai", "-"+formatRupiah(shift.CashRefundTotal), width))
	lines = append(lines, leftRight("Retur Non Tunai", "-"+formatRupiah(shift.NonCashRefundTotal), width))

	movements, err := model.Query[models.ShiftCashMovement]().
		WhereEq("cashier_shift_id", shift.ID).
		Get(ctx)
	if err == nil {
		for _, movement := range movements {
			label := "Kas Keluar"
			if movement.Type == "in" {
				label = "Kas Masuk"
			}
			lines = append(lines, leftRight(label, formatRupiah(movement.Amount), width))
		}
	}

	lines = append(lines, separator(width))
	lines = append(lines, leftRight("Total Transaksi", fmt.Sprintf("%d", shift.TransactionsCount), width))
	lines = append(lines, leftRight("Total Retur", fmt.Sprintf("%d", shift.SalesReturnsCount), width))
	lines = append(lines, separator(width))
	lines = append(lines, leftRight("MODAL AWAL", formatRupiah(shift.OpeningCash), width))
	lines = append(lines, leftRight("EXPECTED CASH", formatRupiah(shift.ExpectedCash), width))

	if shift.Status == "closed" {
		lines = append(lines, leftRight("KAS FISIK", formatRupiah(shift.ActualCash), width))
		diffLabel := "SELISIH"
		if shift.CashDifference == 0 {
			diffLabel = "SELISIH (BALANCE)"
		}
		lines = append(lines, leftRight(diffLabel, formatRupiah(shift.CashDifference), width))
	}

	lines = append(lines, separator(width))
	if shift.CloseNotes != nil && *shift.CloseNotes != "" {
		lines = append(lines, left("Catatan: "+*shift.CloseNotes, width))
	}

	if reportType == "X" {
		lines = append(lines, center("Laporan sementara — shift masih berjalan", width))
	} else {
		lines = append(lines, center("Laporan akhir penutupan shift", width))
	}
	lines = append(lines, center("Dicetak "+formatNow(width), width))
	lines = append(lines, "")
	lines = append(lines, "")

	return strings.Join(lines, "\n"), nil
}

func tenderLabel(method string) string {
	switch method {
	case "cash":
		return "Tunai"
	case "bank_transfer":
		return "Transfer Bank"
	case "midtrans":
		return "Midtrans"
	case "xendit":
		return "Xendit"
	case "qris":
		return "QRIS"
	}

	return strings.Title(strings.ReplaceAll(method, "_", " "))
}

func formatRupiah(value int64) string {
	if value < 0 {
		return "-" + formatRupiah(-value)
	}

	digits := fmt.Sprintf("%d", value)
	if len(digits) <= 3 {
		return digits
	}

	var parts []string
	for len(digits) > 3 {
		parts = append([]string{digits[len(digits)-3:]}, parts...)
		digits = digits[:len(digits)-3]
	}

	parts = append([]string{digits}, parts...)

	return strings.Join(parts, ".")
}

func formatShiftTime(t *time.Time) string {
	if t == nil {
		return "-"
	}

	return t.Format("02/01/2006 15:04")
}

func formatNow(width int) string {
	return time.Now().Format("02/01/2006 15:04")
}

func wrapNote(note string, width int) []string {
	var wrapped []string

	for _, line := range strings.Split(note, "\n") {
		for len(line) > width {
			wrapped = append(wrapped, line[:width])
			line = line[width:]
		}
		if line != "" {
			wrapped = append(wrapped, line)
		}
	}

	return wrapped
}

func center(text string, width int) string {
	if len(text) >= width {
		return text[:width]
	}

	pad := (width - len(text)) / 2
	return strings.Repeat(" ", pad) + text
}

func left(text string, width int) string {
	if len(text) > width {
		return text[:width]
	}

	return text
}

func leftRight(label, value string, width int) string {
	label = truncate(label, width-15)
	value = truncate(value, 14)

	dots := width - len(label) - len(value)
	if dots < 1 {
		return label + " " + value
	}

	return label + strings.Repeat(" ", dots) + value
}

func truncate(text string, max int) string {
	if len(text) > max {
		return text[:max]
	}

	return text
}

func separator(width int) string {
	return strings.Repeat("-", width)
}
