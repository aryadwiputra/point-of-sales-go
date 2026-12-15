package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

// RecordMutation appends one inventory movement and is the audit trail of
// stock. The caller decides the quantity delta and the before/after snapshot;
// this only writes the row.
func RecordMutation(ctx context.Context, in Mutation) error {
	mutation := models.StockMutation{
		TenantID:      in.TenantID,
		ProductID:     in.ProductID,
		WarehouseID:   in.WarehouseID,
		ReferenceType: in.ReferenceType,
		ReferenceID:   in.ReferenceID,
		MutationType:  in.MutationType,
		Qty:           in.Qty,
		StockBefore:   in.StockBefore,
		StockAfter:    in.StockAfter,
		Notes:         in.Notes,
		CreatedBy:     in.CreatedBy,
	}

	return model.Create(ctx, &mutation)
}

// Mutation is the input of RecordMutation.
type Mutation struct {
	TenantID      int64
	ProductID     int64
	WarehouseID   *int64
	ReferenceType string
	ReferenceID   *int64
	MutationType  string
	Qty           int
	StockBefore   int
	StockAfter    int
	Notes         *string
	CreatedBy     *int64
}

// Stock reads the stock of one product in one warehouse, creating the pivot
// row with zero when absent.
func Stock(ctx context.Context, productID, warehouseID int64) (int, error) {
	row, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", productID).
		WhereEq("warehouse_id", warehouseID).
		First(ctx)
	if err != nil {
		row = models.ProductWarehouse{
			TenantID:    tenantOfProduct(ctx, productID),
			ProductID:   productID,
			WarehouseID: warehouseID,
			Stock:       0,
		}
		if err := model.Create(ctx, &row); err != nil {
			return 0, err
		}
		return 0, nil
	}

	return row.Stock, nil
}

// AdjustStock sets a product's stock in a warehouse to a new value, records
// the mutation, and returns the difference. Used by opname finalization.
func AdjustStock(ctx context.Context, productID, warehouseID int64, physical int, referenceType string, referenceID *int64, userID *int64) (int, error) {
	before, err := Stock(ctx, productID, warehouseID)
	if err != nil {
		return 0, err
	}

	row, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", productID).
		WhereEq("warehouse_id", warehouseID).
		First(ctx)
	if err != nil {
		return 0, err
	}

	row.Stock = physical
	if err := model.Save(ctx, &row); err != nil {
		return 0, err
	}

	mutation := Mutation{
		TenantID:      row.TenantID,
		ProductID:     productID,
		WarehouseID:   &warehouseID,
		ReferenceType: referenceType,
		ReferenceID:   referenceID,
		MutationType:  "adjustment",
		Qty:           physical - before,
		StockBefore:   before,
		StockAfter:    physical,
		CreatedBy:     userID,
	}
	if err := RecordMutation(ctx, mutation); err != nil {
		return 0, err
	}

	return physical - before, nil
}

func tenantOfProduct(ctx context.Context, productID int64) int64 {
	product, err := model.Find[models.Product](ctx, productID)
	if err != nil {
		return 0
	}

	return product.TenantID
}

// DecrementStock lowers a product's pivot stock in a warehouse by qty and
// records the mutation. Dikasir does this on every sale; Go's checkout relied
// on the batch draw alone, so sales against the pivot were silent.
func DecrementStock(ctx context.Context, productID, warehouseID int64, qty int, referenceType string, referenceID *int64, userID *int64) (int, error) {
	if qty <= 0 {
		return 0, nil
	}

	before, err := Stock(ctx, productID, warehouseID)
	if err != nil {
		return 0, err
	}

	if before < qty {
		return 0, fmt.Errorf("stok %d kurang untuk permintaan %d", before, qty)
	}

	row, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", productID).
		WhereEq("warehouse_id", warehouseID).
		First(ctx)
	if err != nil {
		return 0, err
	}

	after := before - qty
	row.Stock = after
	if err := model.Save(ctx, &row); err != nil {
		return 0, err
	}

	if err := RecordMutation(ctx, Mutation{
		TenantID:      row.TenantID,
		ProductID:     productID,
		WarehouseID:   &warehouseID,
		ReferenceType: referenceType,
		ReferenceID:   referenceID,
		MutationType:  "out",
		Qty:           -qty,
		StockBefore:   before,
		StockAfter:    after,
		CreatedBy:     userID,
	}); err != nil {
		return 0, err
	}

	return -qty, nil
}

// DecrementStockByBatch is the sale-path twin of Dikasir's checkout for
// batch-tracked products: the FEFO draw comes oldest-expiring-first and the
// pivot follows the draw so stock totals stay consistent. Products without
// batches leave the pivot untouched, matching the previous behaviour.
func DecrementStockByBatch(ctx context.Context, productID, warehouseID int64, qty int, referenceType string, referenceID *int64, userID *int64) (int, []BatchDraw, error) {
	draws, err := AllocateBatches(ctx, productID, warehouseID, qty)
	if err != nil {
		return 0, nil, err
	}

	if len(draws) == 0 {
		return 0, nil, nil
	}

	if _, err := DecrementStock(ctx, productID, warehouseID, qty, referenceType, referenceID, userID); err != nil {
		return 0, nil, err
	}

	return qty, draws, nil
}
