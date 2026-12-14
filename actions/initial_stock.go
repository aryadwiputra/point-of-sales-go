package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// AddInitialStock seeds a product's first stock in a warehouse and records
// the initial "in" mutation, matching Dikasir's recordInitialStock.
func AddInitialStock(ctx context.Context, productID, warehouseID int64, qty int, userID int64) (*models.StockMutation, error) {
	if qty <= 0 {
		return nil, nil
	}

	product, err := model.Find[models.Product](ctx, productID)
	if err != nil {
		return nil, err
	}

	row := models.ProductWarehouse{
		TenantID:    product.TenantID,
		ProductID:   productID,
		WarehouseID: warehouseID,
		Stock:       qty,
	}
	if err := model.Create(ctx, &row); err != nil {
		return nil, err
	}

	mutation := Mutation{
		TenantID:      product.TenantID,
		ProductID:     productID,
		WarehouseID:   &warehouseID,
		ReferenceType: "product_create",
		ReferenceID:   new(productID),
		MutationType:  "in",
		Qty:           qty,
		StockBefore:   0,
		StockAfter:    qty,
		Notes:         new("Initial stock saat produk dibuat."),
		CreatedBy:     new(userID),
	}
	if err := RecordMutation(ctx, mutation); err != nil {
		return nil, err
	}

	created, err := model.Query[models.StockMutation]().
		WhereEq("product_id", productID).
		WhereEq("reference_type", "product_create").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		return nil, err
	}

	return &created, nil
}
