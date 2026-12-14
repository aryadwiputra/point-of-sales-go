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
