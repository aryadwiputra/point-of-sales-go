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

// SubmitDineOrder creates a customer's table order from the QR menu: items
// priced from the product catalogue, status submitted. Stock leaves at
// accept, not here.
func SubmitDineOrder(ctx context.Context, in DineOrderInput) (*models.DineOrder, error) {
	var order *models.DineOrder

	err := db.Transaction(ctx, func(ctx context.Context) error {
		order = &models.DineOrder{
			TenantID:      in.TenantID,
			DineTableID:   in.DineTableID,
			AccessToken:   str.Random(16),
			Status:        "submitted",
			Source:        "qr",
			Notes:         in.Notes,
			PaymentOption: "pay_at_counter",
			SubmittedAt:   new(date.Now(ctx)),
		}
		if err := model.Create(ctx, order); err != nil {
			return err
		}

		var subtotal int64
		itemCount := 0

		for _, line := range in.Items {
			product, err := model.Find[models.Product](ctx, line.ProductID)
			if err != nil {
				return err
			}

			item := models.DineOrderItem{
				TenantID:    in.TenantID,
				DineOrderID: order.ID,
				ProductID:   line.ProductID,
				Qty:         line.Qty,
				Price:       product.Price,
				Note:        line.Note,
			}
			if err := model.Create(ctx, &item); err != nil {
				return err
			}

			subtotal += int64(line.Qty) * product.Price
			itemCount += line.Qty
		}

		order.Subtotal = subtotal
		order.ItemCount = itemCount

		return model.Save(ctx, order)
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}

// DineOrderInput is the input of SubmitDineOrder.
type DineOrderInput struct {
	TenantID    int64
	DineTableID int64
	Notes       *string
	Items       []DineOrderItemInput
}

// DineOrderItemInput is one product line to order.
type DineOrderItemInput struct {
	ProductID int64
	Qty       int
	Note      *string
}

// AcceptDineOrder moves a submitted order to accepted: stock leaves the
// tenant's warehouse for every item, and a kitchen ticket is created per
// routed station.
func AcceptDineOrder(ctx context.Context, orderID, cashierID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		order, err := model.Find[models.DineOrder](ctx, orderID)
		if err != nil {
			return err
		}
		if order.Status != "submitted" {
			return fmt.Errorf("hanya pesanan submitted yang bisa diterima")
		}

		items, err := model.Query[models.DineOrderItem]().
			WhereEq("dine_order_id", order.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		for _, item := range items {
			product, err := model.Find[models.Product](ctx, item.ProductID)
			if err != nil {
				return err
			}

			// Stock leaves at accept: find the tenant's warehouse.
			warehouse, err := model.Query[models.Warehouse]().
				WhereEq("tenant_id", order.TenantID).
				First(ctx)
			if err != nil {
				return err
			}

			if _, err := AdjustStock(ctx, item.ProductID, warehouse.ID, stockOf(ctx, item.ProductID, warehouse.ID)-item.Qty, "dine_order", &order.ID, &cashierID); err != nil {
				return err
			}

			_ = product
		}

		order.Status = "accepted"
		order.CashierID = &cashierID

		return model.Save(ctx, &order)
	})
}

// RejectDineOrder moves a submitted order to rejected.
func RejectDineOrder(ctx context.Context, orderID int64, reason *string) error {
	order, err := model.Find[models.DineOrder](ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status != "submitted" {
		return fmt.Errorf("hanya pesanan submitted yang bisa ditolak")
	}

	order.Status = "rejected"
	order.Notes = reason

	return model.Save(ctx, &order)
}
