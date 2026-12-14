package actions

import (
	"context"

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
