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

// OpenDineSession opens (or reuses) a dine session for a table.
func OpenDineSession(ctx context.Context, in OpenDineSessionInput) (*models.DineSession, error) {
	var session *models.DineSession

	err := db.Transaction(ctx, func(ctx context.Context) error {
		open, err := model.Query[models.DineSession]().
			WhereEq("tenant_id", in.TenantID).
			WhereEq("dine_table_id", in.DineTableID).
			WhereEq("status", "open").
			First(ctx)
		if err == nil {
			session = &open

			return nil
		}

		openedAt := date.Now(ctx)
		session = &models.DineSession{
			TenantID:    in.TenantID,
			DineTableID: in.DineTableID,
			Status:      "open",
			GuestCount:  in.GuestCount,
			OpenedBy:    optionalID(in.OpenedBy),
			OpenedAt:    &openedAt,
		}

		return model.Create(ctx, session)
	})
	if err != nil {
		return nil, err
	}

	return session, nil
}

// OpenDineSessionInput is the input of OpenDineSession.
type OpenDineSessionInput struct {
	TenantID    int64
	DineTableID int64
	GuestCount  int
	OpenedBy    int64
}

// optionalID returns nil for the zero id so public (unauthenticated) flows
// leave the actor columns empty.
func optionalID(id int64) *int64 {
	if id == 0 {
		return nil
	}

	return &id
}

// CloseDineSession closes an open dine session.
func CloseDineSession(ctx context.Context, sessionID int64) error {
	session, err := model.Find[models.DineSession](ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Status != "open" {
		return fmt.Errorf("hanya sesi open yang bisa ditutup")
	}

	closedAt := date.Now(ctx)
	session.Status = "closed"
	session.ClosedAt = &closedAt

	return model.Save(ctx, &session)
}

// openBillForSession returns the session's open bill, creating the next
// sequence when the previous one was settled.
func openBillForSession(ctx context.Context, session *models.DineSession, createdBy int64) (*models.DineBill, error) {
	open, err := model.Query[models.DineBill]().
		WhereEq("dine_session_id", session.ID).
		WhereEq("status", "open").
		OrderBy("sequence").
		First(ctx)
	if err == nil {
		return &open, nil
	}

	var maxSeq int
	if seq, err := model.Query[models.DineBill]().
		WhereEq("dine_session_id", session.ID).
		Max[int64](ctx, "sequence"); err == nil {
		maxSeq = int(seq)
	}

	bill := &models.DineBill{
		TenantID:      session.TenantID,
		DineSessionID: session.ID,
		Sequence:      maxSeq + 1,
		Status:        "open",
		CreatedBy:     optionalID(createdBy),
	}
	if err := model.Create(ctx, bill); err != nil {
		return nil, err
	}

	return bill, nil
}

// LinkOrderToBill attaches a submitted order and its items to the table's
// open bill, opening a dine session when the table has none.
func LinkOrderToBill(ctx context.Context, order *models.DineOrder, createdBy int64) error {
	session, err := OpenDineSession(ctx, OpenDineSessionInput{
		TenantID:    order.TenantID,
		DineTableID: order.DineTableID,
		OpenedBy:    createdBy,
	})
	if err != nil {
		return err
	}

	bill, err := openBillForSession(ctx, session, createdBy)
	if err != nil {
		return err
	}

	order.DineSessionID = &session.ID
	order.DineBillID = &bill.ID
	if err := model.Save(ctx, order); err != nil {
		return err
	}

	items, err := model.Query[models.DineOrderItem]().
		WhereEq("dine_order_id", order.ID).
		Get(ctx)
	if err != nil {
		return err
	}

	for i := range items {
		items[i].DineBillID = &bill.ID
		if err := model.Save(ctx, &items[i]); err != nil {
			return err
		}
	}

	return nil
}

// SettleDineBillInput is the input of SettleDineBill.
type SettleDineBillInput struct {
	BillID         int64
	CashierID      int64
	CustomerID     *int64
	PaymentMethod  string // "cash", "bank_transfer", or a gateway method
	Tendered       int64
	ManualDiscount int64
	Note           *string
}

// SettleDineBill settles one bill: every non-voided item of its orders
// becomes transaction details (pricing + tax applied across the bill), one
// tender, one transaction. Orders on the bill are marked settled; the
// session stays open for the next bill.
func SettleDineBill(ctx context.Context, in SettleDineBillInput) (*models.Transaction, error) {
	var transaction *models.Transaction

	err := db.Transaction(ctx, func(ctx context.Context) error {
		bill, err := model.Find[models.DineBill](ctx, in.BillID)
		if err != nil {
			return err
		}
		if bill.TransactionID != nil {
			existing, err := model.Find[models.Transaction](ctx, *bill.TransactionID)
			if err != nil {
				return err
			}

			transaction = &existing

			return nil
		}
		if bill.Status != "open" {
			return fmt.Errorf("hanya bill open yang bisa dibayar")
		}

		session, err := model.Find[models.DineSession](ctx, bill.DineSessionID)
		if err != nil {
			return err
		}

		orders, err := model.Query[models.DineOrder]().
			WhereEq("dine_bill_id", bill.ID).
			WhereEq("status", "accepted").
			Get(ctx)
		if err != nil {
			return err
		}
		if len(orders) == 0 {
			return fmt.Errorf("bill tidak memiliki pesanan accepted")
		}

		items, err := model.Query[models.DineOrderItem]().
			WhereEq("dine_bill_id", bill.ID).
			WhereNull("voided_at").
			Get(ctx)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return fmt.Errorf("bill tidak memiliki item aktif")
		}

		shift, err := openShiftFor(ctx, in.CashierID)
		if err != nil {
			return err
		}

		customerID := bill.CustomerID
		if in.CustomerID != nil {
			customerID = in.CustomerID
		}

		var pricingCustomer *models.Customer
		if customerID != nil {
			customer, err := model.Find[models.Customer](ctx, *customerID)
			if err != nil {
				return err
			}

			pricingCustomer = &customer
		}

		pricingInputs := make([]PricingInput, 0, len(items))
		for i, item := range items {
			pricingInputs = append(pricingInputs, PricingInput{
				CartID:    int64(i) + 1,
				ProductID: item.ProductID,
				Qty:       item.Qty,
				Price:     item.Price,
			})
		}

		pricingResult, err := ApplyPricing(ctx, bill.TenantID, pricingInputs, pricingCustomer)
		if err != nil {
			return err
		}

		total := pricingResult.SubtotalAfter

		taxLines := make([]TaxLine, 0, len(items))
		for _, item := range items {
			taxLine := TaxLine{LineTotal: int64(item.Qty) * item.Price}

			if product, err := model.Find[models.Product](ctx, item.ProductID); err == nil {
				taxLine.TaxType = product.TaxType
				taxLine.TaxRate = product.TaxRate
			}

			taxLines = append(taxLines, taxLine)
		}

		tax := CalculateTax(ctx, bill.TenantID, taxLines, DefaultTaxRate(ctx, bill.TenantID))

		total += tax.ExclusiveTax
		total -= in.ManualDiscount
		if total < 0 {
			total = 0
		}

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
			TenantID:       bill.TenantID,
			CashierID:      in.CashierID,
			CashierShiftID: &shift.ID,
			CustomerID:     customerID,
			Invoice:        "TRX-" + str.Random(10),
			Cash:           tenderedCash(paymentMethod, in.Tendered, total),
			Change:         change,
			Discount:       pricingResult.DiscountTotal + in.ManualDiscount,
			ManualDiscount: in.ManualDiscount,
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

		for i, item := range items {
			detail := models.TransactionDetail{
				TenantID:      bill.TenantID,
				TransactionID: transaction.ID,
				ProductID:     item.ProductID,
				Qty:           item.Qty,
				Price:         item.Price,
				Cost:          item.UnitCost,
				Note:          item.Note,
			}
			if err := model.Create(ctx, &detail); err != nil {
				return err
			}

			// The profit trail: dine items carry the unit cost snapshotted at
			// order time; margin is net sell minus that cost.
			lineTotal := pricingLineTotal(pricingResult, int64(i)+1)
			if _, err := RecordProfit(ctx, bill.TenantID, transaction.ID, LineCost{
				ProductCost: item.UnitCost * int64(item.Qty),
				NetSell:     lineTotal,
			}); err != nil {
				return err
			}
		}

		paidAt := date.Now(ctx)
		tender := models.TransactionTender{
			TenantID:      bill.TenantID,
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

		for i := range orders {
			orders[i].Status = "settled"
			orders[i].TransactionID = &transaction.ID
			orders[i].PaymentMethod = &paymentMethod
			orders[i].PaymentStatus = &paymentStatus
			if err := model.Save(ctx, &orders[i]); err != nil {
				return err
			}
		}

		settledAt := date.Now(ctx)
		bill.Status = "settled"
		bill.Subtotal = pricingResult.BaseSubtotal
		bill.DiscountTotal = pricingResult.DiscountTotal + in.ManualDiscount
		bill.TaxTotal = tax.TaxTotal
		bill.GrandTotal = total
		bill.CustomerID = customerID
		bill.TransactionID = &transaction.ID
		bill.SettledAt = &settledAt
		if err := model.Save(ctx, &bill); err != nil {
			return err
		}

		session.Status = "open"

		return model.Save(ctx, &session)
	})
	if err != nil {
		return nil, err
	}

	return transaction, nil
}
