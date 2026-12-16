package actions

import (
	"context"
	"fmt"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// RestockInput is one suggested purchase line from the restock suggestion.
type RestockInput struct {
	ProductID  int64
	QtyOrdered int
	UnitPrice  int64
}

// SuggestedRestock is a low-stock product with its suggested order quantity.
type SuggestedRestock struct {
	Product    models.Product
	Stock      int
	QtyOrdered int
}

// LowStockProducts returns the tracked products of one warehouse whose stock
// is at or below min_stock, with the suggested order quantity to refill them
// to max_stock. min_stock 0 means the product is not tracked for restock.
func LowStockProducts(ctx context.Context, warehouseID int64) ([]SuggestedRestock, error) {
	pivots, err := model.Query[models.ProductWarehouse]().
		WhereEq("warehouse_id", warehouseID).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	suggested := make([]SuggestedRestock, 0, len(pivots))

	for _, pivot := range pivots {
		product, err := model.Find[models.Product](ctx, pivot.ProductID)
		if err != nil {
			return nil, err
		}

		if product.MinStock <= 0 || product.MaxStock <= 0 || pivot.Stock > product.MinStock {
			continue
		}

		qty := product.MaxStock - pivot.Stock
		if qty <= 0 {
			continue
		}

		suggested = append(suggested, SuggestedRestock{
			Product:    product,
			Stock:      pivot.Stock,
			QtyOrdered: qty,
		})
	}

	return suggested, nil
}

// GenerateRestockOrder creates a draft purchase order from the restock
// suggestion.
func GenerateRestockOrder(ctx context.Context, in RestockOrderInput) (*models.PurchaseOrder, error) {
	items := make([]PurchaseOrderItemInput, 0, len(in.Items))
	for _, item := range in.Items {
		items = append(items, PurchaseOrderItemInput{
			ProductID:  item.ProductID,
			QtyOrdered: item.QtyOrdered,
			UnitPrice:  item.UnitPrice,
		})
	}

	notes := "Otomatis dari saran restock"

	order, err := CreatePurchaseOrder(ctx, PurchaseOrderInput{
		TenantID:    in.TenantID,
		SupplierID:  in.SupplierID,
		WarehouseID: in.WarehouseID,
		Notes:       &notes,
		CreatedBy:   in.CreatedBy,
		Items:       items,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal membuat draft PO restock: %w", err)
	}

	return order, nil
}

// RestockOrderInput is the input of GenerateRestockOrder.
type RestockOrderInput struct {
	TenantID    int64
	SupplierID  *int64
	WarehouseID *int64
	CreatedBy   *int64
	Items       []RestockInput
}

// AgingRow is one bucket of the aging summary.
type AgingRow struct {
	Bucket    string `json:"bucket"`
	Count     int    `json:"count"`
	Total     int64  `json:"total"`
	Paid      int64  `json:"paid"`
	Remaining int64  `json:"remaining"`
}

var agingBuckets = []string{"current", "0-30", "31-60", "61-90", "90+"}

// ReceivablesAging summarizes the tenant's open receivables per aging bucket:
// current (not yet due) then 30/60/90+ days overdue.
func ReceivablesAging(ctx context.Context, tenantID int64) ([]AgingRow, error) {
	receivables, err := model.Query[models.Receivable]().
		WhereEq("tenant_id", tenantID).
		WhereIn("status", []string{"unpaid", "partial", "overdue"}).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]AgingRow, len(agingBuckets))
	for i, bucket := range agingBuckets {
		rows[i] = AgingRow{Bucket: bucket}
	}

	for _, receivable := range receivables {
		bucket := agingBucket(daysSince(ctx, receivable.DueDate))

		for i := range rows {
			if rows[i].Bucket == bucket {
				rows[i].Count++
				rows[i].Total += receivable.Total
				rows[i].Paid += receivable.Paid
				rows[i].Remaining += receivable.Remaining()

				break
			}
		}
	}

	return rows, nil
}

// PayablesAging summarizes the tenant's open payables per aging bucket.
func PayablesAging(ctx context.Context, tenantID int64) ([]AgingRow, error) {
	payables, err := model.Query[models.Payable]().
		WhereEq("tenant_id", tenantID).
		WhereIn("status", []string{"unpaid", "partial"}).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]AgingRow, len(agingBuckets))
	for i, bucket := range agingBuckets {
		rows[i] = AgingRow{Bucket: bucket}
	}

	for _, payable := range payables {
		bucket := agingBucket(daysSince(ctx, payable.DueDate))

		for i := range rows {
			if rows[i].Bucket == bucket {
				rows[i].Count++
				rows[i].Total += payable.Total
				rows[i].Paid += payable.Paid
				rows[i].Remaining += payable.Remaining()

				break
			}
		}
	}

	return rows, nil
}

// agingBucket maps days overdue to its bucket; <= 0 (not yet due or no due
// date) is current.
func agingBucket(daysOverdue int) string {
	switch {
	case daysOverdue <= 0:
		return "current"
	case daysOverdue <= 30:
		return "0-30"
	case daysOverdue <= 60:
		return "31-60"
	case daysOverdue <= 90:
		return "61-90"
	default:
		return "90+"
	}
}

// CollectionRate is the tenant's receivable collection performance.
type CollectionRate struct {
	TotalReceivables int64   `json:"total_receivables"`
	TotalPaid        int64   `json:"total_paid"`
	Remaining        int64   `json:"remaining"`
	CollectionRate   float64 `json:"collection_rate"`
	PaidCount        int     `json:"paid_count"`
	TotalCount       int     `json:"total_count"`
}

// ReceivableCollectionRate summarizes how much of the tenant's receivables
// has been collected.
func ReceivableCollectionRate(ctx context.Context, tenantID int64) (CollectionRate, error) {
	receivables, err := model.Query[models.Receivable]().
		WhereEq("tenant_id", tenantID).
		Get(ctx)
	if err != nil {
		return CollectionRate{}, err
	}

	rate := CollectionRate{}

	for _, receivable := range receivables {
		rate.TotalReceivables += receivable.Total
		rate.TotalPaid += receivable.Paid
		rate.TotalCount++

		if receivable.Status == "paid" {
			rate.PaidCount++
		}
	}

	rate.Remaining = rate.TotalReceivables - rate.TotalPaid
	if rate.TotalReceivables > 0 {
		rate.CollectionRate = float64(rate.TotalPaid) / float64(rate.TotalReceivables) * 100
	}

	return rate, nil
}

// DebtorRow is one customer with an outstanding receivable balance.
type DebtorRow struct {
	CustomerID int64  `json:"customer_id"`
	Name       string `json:"name"`
	Total      int64  `json:"total"`
	Paid       int64  `json:"paid"`
	Remaining  int64  `json:"remaining"`
}

// TopDebtors lists the customers with the largest remaining receivable
// balances, largest first.
func TopDebtors(ctx context.Context, tenantID int64, limit int) ([]DebtorRow, error) {
	receivables, err := model.Query[models.Receivable]().
		WhereEq("tenant_id", tenantID).
		Where("status", "!=", "paid").
		With("customer").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	balances := map[int64]*DebtorRow{}
	order := make([]int64, 0)

	for _, receivable := range receivables {
		if receivable.CustomerID == nil || receivable.Customer == nil {
			continue
		}

		row, exists := balances[*receivable.CustomerID]
		if !exists {
			row = &DebtorRow{CustomerID: *receivable.CustomerID, Name: receivable.Customer.Name}
			balances[*receivable.CustomerID] = row
			order = append(order, *receivable.CustomerID)
		}

		row.Total += receivable.Total
		row.Paid += receivable.Paid
		row.Remaining += receivable.Remaining()
	}

	debtors := make([]DebtorRow, 0, len(order))

	for _, id := range order {
		if balances[id].Remaining > 0 {
			debtors = append(debtors, *balances[id])
		}
	}

	sort.Slice(debtors, func(i, j int) bool {
		return debtors[i].Remaining > debtors[j].Remaining
	})

	if limit > 0 && len(debtors) > limit {
		debtors = debtors[:limit]
	}

	return debtors, nil
}

// daysSince is the whole days from a due date to now; negative when still in
// the future.
func daysSince(ctx context.Context, dueDate *time.Time) int {
	if dueDate == nil {
		return 0
	}

	return int(date.Now(ctx).Sub(*dueDate).Hours() / 24)
}
