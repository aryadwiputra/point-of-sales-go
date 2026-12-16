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
				UnitCost:    product.Cost,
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

		if err := model.Save(ctx, order); err != nil {
			return err
		}

		return LinkOrderToBill(ctx, order, in.CashierID)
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
	CashierID   int64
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

			// FEFO: draw batch stock for the accepted item and record the
			// trail on the dine item.
			draws, err := AllocateBatches(ctx, item.ProductID, warehouse.ID, item.Qty)
			if err != nil {
				return err
			}

			for _, draw := range draws {
				alloc := models.DineOrderItemBatchAllocation{
					TenantID:        order.TenantID,
					DineOrderItemID: item.ID,
					ProductBatchID:  draw.BatchID,
					Qty:             draw.Qty,
				}
				if err := model.Create(ctx, &alloc); err != nil {
					return err
				}
			}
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

// SettleDineOrderInput is the input of SettleDineOrder.
type SettleDineOrderInput struct {
	OrderID       int64
	CashierID     int64
	PaymentMethod string // "cash", "bank_transfer", or a gateway method
	Tendered      int64
	Note          *string
}

// SettleDineOrder turns an accepted dine order into a transaction: details
// from its (non-voided) items, pricing applied, one tender, and the order is
// linked + marked settled. Cash requires tendered cash to cover the total;
// the rest becomes change. Gateway methods leave the payment pending.
func SettleDineOrder(ctx context.Context, in SettleDineOrderInput) (*models.Transaction, error) {
	var transaction *models.Transaction

	err := db.Transaction(ctx, func(ctx context.Context) error {
		order, err := model.Find[models.DineOrder](ctx, in.OrderID)
		if err != nil {
			return err
		}
		if order.Status != "accepted" {
			return fmt.Errorf("hanya pesanan accepted yang bisa diselesaikan")
		}
		if order.TransactionID != nil {
			existing, err := model.Find[models.Transaction](ctx, *order.TransactionID)
			if err != nil {
				return err
			}

			transaction = &existing

			return nil
		}

		shift, err := openShiftFor(ctx, in.CashierID)
		if err != nil {
			return err
		}

		items, err := model.Query[models.DineOrderItem]().
			WhereEq("dine_order_id", order.ID).
			WhereNull("voided_at").
			Get(ctx)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return fmt.Errorf("pesanan tidak memiliki item aktif")
		}

		var total int64
		for _, item := range items {
			total += int64(item.Qty) * item.Price
		}

		// Pricing: promo rules discount the order like any other sale.
		pricingInputs := make([]PricingInput, 0, len(items))
		for i, item := range items {
			pricingInputs = append(pricingInputs, PricingInput{
				CartID:    int64(i) + 1,
				ProductID: item.ProductID,
				Qty:       item.Qty,
				Price:     item.Price,
			})
		}

		var pricingCustomer *models.Customer
		if order.CustomerID != nil {
			customer, err := model.Find[models.Customer](ctx, *order.CustomerID)
			if err != nil {
				return err
			}

			pricingCustomer = &customer
		}

		pricingResult, err := ApplyPricing(ctx, order.TenantID, pricingInputs, pricingCustomer)
		if err != nil {
			return err
		}

		total = pricingResult.SubtotalAfter

		// PPN: exclusive lines add tax on top, inclusive lines carve it out.
		taxLines := make([]TaxLine, 0, len(items))
		for _, item := range items {
			taxLine := TaxLine{LineTotal: int64(item.Qty) * item.Price}

			if product, err := model.Find[models.Product](ctx, item.ProductID); err == nil {
				taxLine.TaxType = product.TaxType
				taxLine.TaxRate = product.TaxRate
			}

			taxLines = append(taxLines, taxLine)
		}

		tax := CalculateTax(ctx, order.TenantID, taxLines, DefaultTaxRate(ctx, order.TenantID))
		total += tax.ExclusiveTax

		paymentMethod := in.PaymentMethod
		if paymentMethod == "" {
			paymentMethod = "cash"
		}
		paymentStatus := "paid"
		if paymentMethod == "bank_transfer" || isGateway(paymentMethod) {
			paymentStatus = "pending"
		}

		var change int64
		if paymentMethod == "cash" {
			if in.Tendered < total {
				return fmt.Errorf("uang tunai kurang dari total belanja")
			}
			change = in.Tendered - total
		}

		transaction = &models.Transaction{
			TenantID:       order.TenantID,
			CashierID:      in.CashierID,
			CashierShiftID: &shift.ID,
			CustomerID:     order.CustomerID,
			Invoice:        "TRX-" + str.Random(10),
			Cash:           tenderedCash(paymentMethod, in.Tendered, total),
			Change:         change,
			Discount:       pricingResult.DiscountTotal,
			GrandTotal:     total,
			TaxRate:        &tax.TaxRate,
			TaxTotal:       tax.TaxTotal,
			PaymentMethod:  paymentMethod,
			PaymentStatus:  paymentStatus,
			OrderType:      "in_store",
			Note:           in.Note,
		}
		if err := model.Create(ctx, transaction); err != nil {
			return err
		}

		for _, item := range items {
			detail := models.TransactionDetail{
				TenantID:      order.TenantID,
				TransactionID: transaction.ID,
				ProductID:     item.ProductID,
				Qty:           item.Qty,
				Price:         item.Price,
				Note:          item.Note,
			}
			if err := model.Create(ctx, &detail); err != nil {
				return err
			}
		}

		paidAt := date.Now(ctx)
		tender := models.TransactionTender{
			TenantID:      order.TenantID,
			TransactionID: transaction.ID,
			Method:        paymentMethod,
			Amount:        total,
			PaymentStatus: paymentStatus,
		}
		if paymentMethod == "cash" {
			cash := in.Tendered
			tender.CashReceived = &cash
			tender.Change = change
			tender.PaidAt = &paidAt
		}
		if err := model.Create(ctx, &tender); err != nil {
			return err
		}

		order.Status = "settled"
		order.TransactionID = &transaction.ID
		order.PaymentMethod = &paymentMethod
		order.PaymentStatus = &paymentStatus

		return model.Save(ctx, &order)
	})
	if err != nil {
		return nil, err
	}

	return transaction, nil
}
