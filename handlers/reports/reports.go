package reports

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/tenants"
)

// Sales is the tenant's sales report: transactions within the requested
// date range, with a summary, and a CSV export of the same data.
func Sales(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	query := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id")

	if err := applyFilters(r, query); err != nil {
		return web.Fail(err)
	}

	transactions, err := query.With("customer").With("cashier").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summary, err := summarize(r, tenant.ID, transactions)
	if err != nil {
		return web.Fail(err)
	}

	cashiers, err := model.Query[models.User]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/Sales", inertia.Props{
		"transactions": transactions,
		"summary":      summary,
		"filters":      filtersFrom(r),
		"cashiers":     cashiers,
	})
}

// ExportSales streams the sales report as CSV.
func ExportSales(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	query := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id")

	if err := applyFilters(r, query); err != nil {
		return web.Fail(err)
	}

	transactions, err := query.With("customer").With("cashier").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamDownload("laporan-penjualan.csv", func(w io.Writer) error {
		writer := csv.NewWriter(w)

		if err := writer.Write([]string{"invoice", "tanggal", "kasir", "pelanggan", "diskon", "kredit", "total", "metode", "status"}); err != nil {
			return err
		}

		for _, transaction := range transactions {
			customer := ""
			if transaction.Customer != nil {
				customer = transaction.Customer.Name
			}

			cashier := ""
			if transaction.Cashier != nil {
				cashier = transaction.Cashier.Name
			}

			if err := writer.Write([]string{
				transaction.Invoice,
				transaction.CreatedAt.Format("2006-01-02 15:04"),
				cashier,
				customer,
				strconv.FormatInt(transaction.Discount, 10),
				strconv.FormatInt(transaction.CreditUsed, 10),
				strconv.FormatInt(transaction.GrandTotal, 10),
				transaction.PaymentMethod,
				transaction.PaymentStatus,
			}); err != nil {
				return err
			}
		}

		writer.Flush()

		return writer.Error()
	})
}

type Summary struct {
	Transactions int   `json:"transactions"`
	GrossTotal   int64 `json:"gross_total"`
	Discount     int64 `json:"discount"`
	Credit       int64 `json:"credit"`
}

func summarize(r *web.Request, tenantID int64, transactions []models.Transaction) (Summary, error) {
	summary := Summary{Transactions: len(transactions)}

	for _, transaction := range transactions {
		summary.GrossTotal += transaction.GrandTotal
		summary.Discount += transaction.Discount
		summary.Credit += transaction.CreditUsed
	}

	return summary, nil
}

// ProfitRow is the profit trail of one transaction, for the profit report.
type ProfitRow struct {
	Invoice   string `json:"invoice"`
	CreatedAt string `json:"created_at"`
	Cashier   string `json:"cashier"`
	Customer  string `json:"customer"`
	Revenue   int64  `json:"revenue"`
	Profit    int64  `json:"profit"`
	Margin    int64  `json:"margin"`
	ItemsSold int    `json:"items_sold"`
}

// Profits is the tenant's profit report: transactions within the date range
// with the margin each contributed (revenue minus the cost at the time of
// sale), plus a summary of the whole set.
func Profits(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	rows, err := profitRows(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/Profit", inertia.Props{
		"rows":    rows,
		"summary": ProfitSummary(rows),
		"filters": filtersFrom(r),
	})
}

// ExportProfits streams the profit report as CSV.
func ExportProfits(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	rows, err := profitRows(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamDownload("laporan-laba.csv", func(w io.Writer) error {
		writer := csv.NewWriter(w)

		if err := writer.Write([]string{"invoice", "tanggal", "kasir", "pelanggan", "pendapatan", "laba", "margin", "item_terjual"}); err != nil {
			return err
		}

		for _, row := range rows {
			if err := writer.Write([]string{
				row.Invoice,
				row.CreatedAt,
				row.Cashier,
				row.Customer,
				strconv.FormatInt(row.Revenue, 10),
				strconv.FormatInt(row.Profit, 10),
				strconv.FormatInt(row.Margin, 10),
				strconv.Itoa(row.ItemsSold),
			}); err != nil {
				return err
			}
		}

		writer.Flush()

		return writer.Error()
	})
}

// ProfitRows assembles one report row per transaction in the filtered range:
// revenue and profit sums come from the profits trail, items from details.
// It is exported so the API v1 profit endpoint can reuse it.
func ProfitRows(r *web.Request, tenantID int64) ([]ProfitRow, error) {
	return profitRows(r, tenantID)
}

// ProfitSummary is the aggregate of the profit report: order count, total
// profit, total revenue, average profit, and margin percent.
func ProfitSummary(rows []ProfitRow) map[string]any {
	var profitTotal, revenueTotal int64
	for _, row := range rows {
		profitTotal += row.Profit
		revenueTotal += row.Revenue
	}

	return map[string]any{
		"orders_count":   len(rows),
		"profit_total":   profitTotal,
		"revenue_total":  revenueTotal,
		"average_profit": average(profitTotal, len(rows)),
		"margin":         percent(profitTotal, revenueTotal),
	}
}

// profitRows assembles one report row per transaction in the filtered range:
// revenue and profit sums come from the profits trail, items from details.
func profitRows(r *web.Request, tenantID int64) ([]ProfitRow, error) {
	query := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenantID).
		OrderByDesc("id")

	if err := applyFilters(r, query); err != nil {
		return nil, err
	}

	transactions, err := query.With("customer").With("cashier").Get(r)
	if err != nil {
		return nil, err
	}

	profitSums, err := profitSumsByTransaction(r, transactions)
	if err != nil {
		return nil, err
	}

	rows := make([]ProfitRow, 0, len(transactions))
	for _, transaction := range transactions {
		sum := profitSums[transaction.ID]

		row := ProfitRow{
			Invoice:   transaction.Invoice,
			CreatedAt: transaction.CreatedAt.Format("2006-01-02 15:04"),
			Revenue:   transaction.GrandTotal,
			Profit:    sum.Profit,
			ItemsSold: sum.ItemsSold,
		}
		if transaction.Cashier != nil {
			row.Cashier = transaction.Cashier.Name
		}
		if transaction.Customer != nil {
			row.Customer = transaction.Customer.Name
		}
		if row.Revenue > 0 {
			row.Margin = row.Profit * 100 / row.Revenue
		}

		rows = append(rows, row)
	}

	return rows, nil
}

type profitSum struct {
	Profit    int64
	ItemsSold int
}

// profitSumsByTransaction sums the profits trail and sold items per
// transaction in one pass over the profits table.
func profitSumsByTransaction(r *web.Request, transactions []models.Transaction) (map[int64]profitSum, error) {
	ids := make([]int64, 0, len(transactions))
	for _, transaction := range transactions {
		ids = append(ids, transaction.ID)
	}

	sums := make(map[int64]profitSum, len(transactions))
	if len(ids) == 0 {
		return sums, nil
	}

	profits, err := model.Query[models.Profit]().
		WhereIn("transaction_id", ids).
		Get(r)
	if err != nil {
		return nil, err
	}
	for _, profit := range profits {
		sum := sums[profit.TransactionID]
		sum.Profit += profit.Total
		sums[profit.TransactionID] = sum
	}

	details, err := model.Query[models.TransactionDetail]().
		WhereIn("transaction_id", ids).
		Get(r)
	if err != nil {
		return nil, err
	}
	for _, detail := range details {
		sum := sums[detail.TransactionID]
		sum.ItemsSold += detail.Qty
		sums[detail.TransactionID] = sum
	}

	return sums, nil
}

func average(total int64, count int) int64 {
	if count == 0 {
		return 0
	}

	return total / int64(count)
}

func percent(part, whole int64) int64 {
	if whole == 0 {
		return 0
	}

	return part * 100 / whole
}

// ReportFilters is the query-string shape of the sales report filters.
type ReportFilters struct {
	From       string `json:"from"`
	To         string `json:"to"`
	CashierID  string `json:"cashier_id"`
	CustomerID string `json:"customer_id"`
}

func applyFilters(r *web.Request, query *model.Builder[models.Transaction]) error {
	filters, err := r.Query[ReportFilters]()
	if err != nil {
		return err
	}

	if filters.From != "" {
		query.WhereGe("created_at", filters.From)
	}
	if filters.To != "" {
		query.WhereLe("created_at", filters.To)
	}
	if filters.CashierID != "" {
		id, err := strconv.ParseInt(filters.CashierID, 10, 64)
		if err != nil {
			return fmt.Errorf("cashier_id tidak valid")
		}

		query.WhereEq("cashier_id", id)
	}
	if filters.CustomerID != "" {
		id, err := strconv.ParseInt(filters.CustomerID, 10, 64)
		if err != nil {
			return fmt.Errorf("customer_id tidak valid")
		}

		query.WhereEq("customer_id", id)
	}

	return nil
}

func filtersFrom(r *web.Request) map[string]string {
	filters, _ := r.Query[ReportFilters]()

	return map[string]string{
		"from":        filters.From,
		"to":          filters.To,
		"cashier_id":  filters.CashierID,
		"customer_id": filters.CustomerID,
	}
}
