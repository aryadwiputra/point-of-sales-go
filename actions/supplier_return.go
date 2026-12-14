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

// SupplierReturnLine is one product line returned.
type SupplierReturnLine struct {
	ProductID int64
	Qty       int
	UnitPrice int64
	Notes     *string
}

// ReturnGoods returns goods to the supplier: creates the return document,
// decrements stock in the given warehouse (with a mutation trail), and offsets
// the payable total when one is linked.
func ReturnGoods(ctx context.Context, in ReturnInput) (*models.SupplierReturn, error) {
	if len(in.SupplierReturnLines) == 0 {
		return nil, fmt.Errorf("retur kosong")
	}

	var doc *models.SupplierReturn

	err := db.Transaction(ctx, func(ctx context.Context) error {
		doc = &models.SupplierReturn{
			TenantID:       in.TenantID,
			SupplierID:     in.SupplierID,
			WarehouseID:    &in.WarehouseID,
			DocumentNumber: "SR-" + str.Random(8),
			Status:         "returned",
			ReturnedAt:     new(date.Now(ctx)),
			Notes:          in.Notes,
			CreatedBy:      in.CreatedBy,
		}
		if err := model.Create(ctx, doc); err != nil {
			return err
		}

		var total int64

		for _, line := range in.SupplierReturnLines {
			if line.Qty <= 0 {
				continue
			}

			item := models.SupplierReturnItem{
				TenantID:         in.TenantID,
				SupplierReturnID: doc.ID,
				ProductID:        line.ProductID,
				Qty:              line.Qty,
				UnitPrice:        line.UnitPrice,
				Subtotal:         int64(line.Qty) * line.UnitPrice,
				Notes:            line.Notes,
			}
			if err := model.Create(ctx, &item); err != nil {
				return err
			}

			total += item.Subtotal

			// Stock leaves the warehouse.
			current, err := Stock(ctx, line.ProductID, in.WarehouseID)
			if err != nil {
				return err
			}

			if _, err := AdjustStock(ctx, line.ProductID, in.WarehouseID, current-line.Qty, "supplier_return", &doc.ID, in.CreatedBy); err != nil {
				return err
			}
		}

		if err := Audit(ctx, in.TenantID, in.CreatedBy, "return", "supplier_returns",
			new("SupplierReturn"), &doc.ID, "Retur supplier dicatat", nil,
			map[string]any{"document": doc.DocumentNumber, "lines": len(in.SupplierReturnLines)}); err != nil {
			return err
		}

		// Offset the payable: the returned goods reduce what is owed.
		if in.PayableID != nil {
			payable, err := model.Find[models.Payable](ctx, *in.PayableID)
			if err != nil {
				return err
			}

			payable.Total -= total
			if payable.Total < 0 {
				payable.Total = 0
			}
			if err := model.Save(ctx, &payable); err != nil {
				return err
			}

			doc.PayableID = &payable.ID
		}

		return model.Save(ctx, doc)
	})
	if err != nil {
		return nil, err
	}

	return doc, nil
}

// ReturnInput is the input of ReturnGoods.
type ReturnInput struct {
	TenantID            int64
	SupplierID          *int64
	SupplierReturnLines []SupplierReturnLine
	WarehouseID         int64
	PayableID           *int64
	Notes               *string
	CreatedBy           *int64
}
