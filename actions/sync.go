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

// SyncLine is one product line replayed from an offline POS device.
type SyncLine struct {
	ProductID int64
	Qty       int
	Price     int64
	Note      *string
}

// SyncCheckout replays one offline checkout: the client sends its cart lines
// and payment, and the server creates the transaction, details, and tender
// without touching the server-side cart. client_uuid makes replay idempotent:
// a second sync of the same uuid returns the existing transaction.
type SyncCheckout struct {
	TenantID       int64
	CashierID      int64
	ClientUUID     string
	Lines          []SyncLine
	PaymentMethod  string
	Tendered       int64
	Note           *string
	OrderType      string
	CustomerID     *int64
	UseCredit      bool
	ManualDiscount int64
}

func RunSync(ctx context.Context, in SyncCheckout) (*models.Transaction, error) {
	var transaction *models.Transaction

	err := db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.Transaction]().
			WhereEq("tenant_id", in.TenantID).
			WhereEq("client_uuid", in.ClientUUID).
			First(ctx)
		if err == nil && existing.ID != 0 {
			transaction = &existing

			return nil
		}

		shift, err := openShiftFor(ctx, in.CashierID)
		if err != nil {
			return err
		}

		// The pricing engine runs offline too: the device queues the final
		// line prices, and the server re-applies promo rules for consistency.
		var total int64
		for _, line := range in.Lines {
			total += int64(line.Qty) * line.Price
		}
		if total == 0 {
			return fmt.Errorf("transaksi kosong")
		}

		pricingInputs := make([]PricingInput, 0, len(in.Lines))
		for i, line := range in.Lines {
			pricingInputs = append(pricingInputs, PricingInput{
				CartID:    int64(i) + 1,
				ProductID: line.ProductID,
				Qty:       line.Qty,
				Price:     line.Price,
			})
		}

		var pricingCustomer *models.Customer
		if in.CustomerID != nil {
			customer, err := model.Find[models.Customer](ctx, *in.CustomerID)
			if err != nil {
				return err
			}

			pricingCustomer = &customer
		}

		pricingResult, err := ApplyPricing(ctx, in.TenantID, pricingInputs, pricingCustomer)
		if err != nil {
			return err
		}

		total = pricingResult.SubtotalAfter

		// A cashier-applied discount comes off the priced total on top of
		// promo rules, like the online checkout.
		if in.ManualDiscount > 0 {
			if in.ManualDiscount > total {
				total = 0
			} else {
				total -= in.ManualDiscount
			}
		}

		// PPN: exclusive lines add tax on top, inclusive lines carve it out.
		taxLines := make([]TaxLine, 0, len(in.Lines))
		for _, line := range in.Lines {
			taxLine := TaxLine{LineTotal: int64(line.Qty) * line.Price}

			if product, err := model.Find[models.Product](ctx, line.ProductID); err == nil {
				taxLine.TaxType = product.TaxType
				taxLine.TaxRate = product.TaxRate
			}

			taxLines = append(taxLines, taxLine)
		}

		tax := CalculateTax(ctx, in.TenantID, taxLines, DefaultTaxRate(ctx, in.TenantID))
		total += tax.ExclusiveTax

		// Store credit pays part of the total when requested.
		creditUsed := int64(0)
		if in.UseCredit && in.CustomerID != nil {
			creditUsed, err = RedeemCredit(ctx, *in.CustomerID, total)
			if err != nil {
				return err
			}

			total -= creditUsed
			if total < 0 {
				total = 0
			}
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
			TenantID:       in.TenantID,
			CashierID:      in.CashierID,
			CashierShiftID: &shift.ID,
			Invoice:        "TRX-" + str.Random(10),
			Cash:           tenderedCash(paymentMethod, in.Tendered, total),
			Change:         change,
			Discount:       pricingResult.DiscountTotal + in.ManualDiscount,
			ManualDiscount: in.ManualDiscount,
			CreditUsed:     creditUsed,
			GrandTotal:     total,
			TaxRate:        &tax.TaxRate,
			TaxTotal:       tax.TaxTotal,
			PaymentMethod:  paymentMethod,
			PaymentStatus:  paymentStatus,
			OrderType:      orderType(in.OrderType),
			Note:           in.Note,
			ClientUUID:     &in.ClientUUID,
			CustomerID:     in.CustomerID,
		}
		if err := model.Create(ctx, transaction); err != nil {
			return err
		}

		// A manual discount crossing the tenant's threshold parks the
		// checkout as pending supervisor approval, like the online checkout.
		if NeedsDiscountApproval(ctx, transaction) {
			transaction.DiscountApprovalStatus = "pending"
			transaction.PaymentStatus = "pending_approval"
			if err := model.Save(ctx, transaction); err != nil {
				return err
			}

			approval := models.DiscountApprovalLog{
				TenantID:          in.TenantID,
				TransactionID:     transaction.ID,
				CashierID:         in.CashierID,
				RequestedDiscount: in.ManualDiscount,
				Status:            "pending",
			}
			if err := model.Create(ctx, &approval); err != nil {
				return err
			}
		}

		for i, line := range in.Lines {
			product, err := model.Find[models.Product](ctx, line.ProductID)
			if err != nil {
				return err
			}

			detail := models.TransactionDetail{
				TenantID:      in.TenantID,
				TransactionID: transaction.ID,
				ProductID:     line.ProductID,
				Qty:           line.Qty,
				Price:         line.Price,
				Cost:          product.Cost,
				Note:          line.Note,
			}
			if err := model.Create(ctx, &detail); err != nil {
				return err
			}

			// The profit trail: offline lines carry no modifiers, so their
			// cost is the product cost alone.
			lineTotal := pricingLineTotal(pricingResult, int64(i)+1)
			lineShare := int64(0)
			if pricingResult.SubtotalAfter > 0 {
				lineShare = lineTotal * in.ManualDiscount / pricingResult.SubtotalAfter
			}
			netSell := lineTotal - lineShare
			if netSell < 0 {
				netSell = 0
			}

			if _, err := RecordProfit(ctx, in.TenantID, transaction.ID, LineCost{
				ProductCost: product.Cost * int64(line.Qty),
				NetSell:     netSell,
			}); err != nil {
				return err
			}

			// FEFO: drop the pivot stock and draw batch stock (oldest-expiring
			// first) from the cashier's shift warehouse.
			if shift.WarehouseID != nil {
				_, draws, err := DecrementStockByBatch(ctx, line.ProductID, *shift.WarehouseID, line.Qty, "transaction", &transaction.ID, &in.CashierID)
				if err != nil {
					return err
				}

				if len(draws) > 0 {
					detail.ProductBatchID = &draws[0].BatchID
					if err := model.Save(ctx, &detail); err != nil {
						return err
					}

					for _, draw := range draws {
						alloc := models.TransactionDetailBatchAllocation{
							TenantID:            in.TenantID,
							TransactionDetailID: detail.ID,
							ProductBatchID:      draw.BatchID,
							Qty:                 draw.Qty,
						}
						if err := model.Create(ctx, &alloc); err != nil {
							return err
						}
					}
				}
			}
		}

		paidAt := date.Now(ctx)
		tender := models.TransactionTender{
			TenantID:      in.TenantID,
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

		return nil
	})
	if err != nil {
		return nil, err
	}

	return transaction, nil
}
