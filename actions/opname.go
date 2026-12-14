package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// CreateOpname starts a draft opname session at one warehouse.
func CreateOpname(ctx context.Context, tenantID, warehouseID, userID int64, notes *string) (*models.StockOpname, error) {
	opname := models.StockOpname{
		TenantID:    tenantID,
		Code:        "SOP-" + str.Random(6),
		WarehouseID: &warehouseID,
		Status:      "draft",
		Notes:       notes,
		CreatedBy:   new(userID),
	}
	if err := model.Create(ctx, &opname); err != nil {
		return nil, err
	}

	return &opname, nil
}

// AddOpnameItem counts one product into an opname session, snapshotting the
// system stock from the warehouse pivot.
func AddOpnameItem(ctx context.Context, opnameID, productID int64, warehouseID int64) error {
	stock, err := Stock(ctx, productID, warehouseID)
	if err != nil {
		return err
	}

	item := models.StockOpnameItem{
		TenantID:      tenantOfOpname(ctx, opnameID),
		StockOpnameID: opnameID,
		ProductID:     productID,
		SystemStock:   stock,
	}

	return model.Create(ctx, &item)
}

// SetPhysicalStock records the counted quantity and its difference.
func SetPhysicalStock(ctx context.Context, itemID int64, physical int, reason *string) error {
	item, err := model.Find[models.StockOpnameItem](ctx, itemID)
	if err != nil {
		return err
	}

	item.PhysicalStock = &physical
	item.Difference = new(physical - item.SystemStock)
	item.AdjustmentReason = reason

	return model.Save(ctx, &item)
}

// FinalizeOpname applies every counted item's adjustment to the warehouse
// stock and marks the session finalized.
func FinalizeOpname(ctx context.Context, opnameID, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		opname, err := model.Find[models.StockOpname](ctx, opnameID)
		if err != nil {
			return err
		}
		if opname.Status != "draft" {
			return fmt.Errorf("stock opname sudah difinalisasi")
		}

		items, err := model.Query[models.StockOpnameItem]().
			WhereEq("stock_opname_id", opname.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		for _, item := range items {
			if item.PhysicalStock == nil {
				continue
			}

			_, err := AdjustStock(ctx, item.ProductID, *opname.WarehouseID, *item.PhysicalStock, "stock_opname", new(opname.ID), new(userID))
			if err != nil {
				return err
			}
		}

		now := date.Now(ctx)
		opname.Status = "finalized"
		opname.FinalizedBy = new(userID)
		opname.FinalizedAt = &now

		return model.Save(ctx, &opname)
	})
}

func tenantOfOpname(ctx context.Context, opnameID int64) int64 {
	opname, err := model.Find[models.StockOpname](ctx, opnameID)
	if err != nil {
		return 0
	}

	return opname.TenantID
}
