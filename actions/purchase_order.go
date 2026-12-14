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

// CreatePurchaseOrder starts a draft purchase order with its product lines.
func CreatePurchaseOrder(ctx context.Context, in PurchaseOrderInput) (*models.PurchaseOrder, error) {
	var order *models.PurchaseOrder

	err := db.Transaction(ctx, func(ctx context.Context) error {
		order = &models.PurchaseOrder{
			TenantID:       in.TenantID,
			SupplierID:     in.SupplierID,
			WarehouseID:    in.WarehouseID,
			DocumentNumber: "PO-" + str.Random(8),
			Status:         "draft",
			Notes:          in.Notes,
			CreatedBy:      in.CreatedBy,
		}
		if err := model.Create(ctx, order); err != nil {
			return err
		}

		for _, item := range in.Items {
			line := models.PurchaseOrderItem{
				TenantID:        in.TenantID,
				PurchaseOrderID: order.ID,
				ProductID:       item.ProductID,
				QtyOrdered:      item.QtyOrdered,
				QtyReceived:     0,
				UnitPrice:       item.UnitPrice,
			}
			if err := model.Create(ctx, &line); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}

// PurchaseOrderInput is the input of CreatePurchaseOrder.
type PurchaseOrderInput struct {
	TenantID    int64
	SupplierID  *int64
	WarehouseID *int64
	Notes       *string
	CreatedBy   *int64
	Items       []PurchaseOrderItemInput
}

// PurchaseOrderItemInput is one product line to order.
type PurchaseOrderItemInput struct {
	ProductID  int64
	QtyOrdered int
	UnitPrice  int64
}

// PlacePurchaseOrder sends a draft order to the supplier.
func PlacePurchaseOrder(ctx context.Context, orderID int64) error {
	order, err := model.Find[models.PurchaseOrder](ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status != "draft" {
		return fmt.Errorf("hanya PO draft yang bisa dipesankan")
	}

	order.Status = "ordered"
	order.OrderedAt = new(date.Now(ctx))

	return model.Save(ctx, &order)
}

// CancelPurchaseOrder cancels a draft or ordered order.
func CancelPurchaseOrder(ctx context.Context, orderID int64) error {
	order, err := model.Find[models.PurchaseOrder](ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status != "draft" && order.Status != "ordered" {
		return fmt.Errorf("hanya PO draft/ordered yang bisa dibatalkan")
	}

	order.Status = "cancelled"

	return model.Save(ctx, &order)
}
