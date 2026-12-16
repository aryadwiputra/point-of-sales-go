package actions

import (
	"context"
	"fmt"
	"math"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/services"
)

// Checkout turns a cashier's active cart into a transaction with details,
// tenders, and a receipt, inside one database transaction. It is the write
// use case of the POS: the handler only builds the request and renders the
// result.
//
// Cash payment requires tendered cash to cover the total; the rest becomes
// change. Non-cash (bank transfer / pay later) leaves payment_status pending
// or unpaid. Split payment is accepted as a list of tenders whose amounts
// must sum to the total.
type Checkout struct {
	CashierID      int64
	WarehouseID    *int64
	PaymentMethod  string // "cash", "bank_transfer", or a gateway method ("midtrans", "qris", "xendit")
	Tendered       int64  // cash received, for cash payments
	Note           *string
	OrderType      string
	ClientUUID     *string
	CustomerID     *int64 // loyalty member the checkout belongs to, for pricing scope
	UseCredit      bool   // draw the customer's store credit against the total
	ManualDiscount int64  // cashier-applied discount on top of promo rules, in rupiah
}

type Result struct {
	Transaction *models.Transaction
	Change      int64
}

func Run(ctx context.Context, in Checkout) (*Result, error) {
	var result *Result

	g := services.From(ctx).Gateway

	err := db.Transaction(ctx, func(ctx context.Context) error {
		shift, err := openShiftFor(ctx, in.CashierID)
		if err != nil {
			return err
		}

		// Offline sync replays a transaction whose client_uuid was already
		// applied: return the existing one instead of checking out again.
		if in.ClientUUID != nil {
			existing, err := model.Query[models.Transaction]().
				WhereEq("tenant_id", shift.TenantID).
				WhereEq("client_uuid", *in.ClientUUID).
				First(ctx)
			if err == nil && existing.ID != 0 {
				result = &Result{Transaction: &existing}

				return nil
			}
		}

		carts, err := model.Query[models.Cart]().
			WhereEq("cashier_id", in.CashierID).
			WhereNull("hold_id").
			Get(ctx)
		if err != nil {
			return err
		}
		if len(carts) == 0 {
			return fmt.Errorf("keranjang kosong")
		}

		var total int64
		for _, cart := range carts {
			total += int64(cart.Qty) * cart.Price
		}

		// Apply the pricing engine: promo rules may discount lines, and the
		// discounted total is what the customer pays.
		pricing := []PricingInput{}
		for _, cart := range carts {
			pricing = append(pricing, PricingInput{
				CartID:    cart.ID,
				ProductID: cart.ProductID,
				Qty:       cart.Qty,
				Price:     cart.Price,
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

		pricingResult, err := ApplyPricing(ctx, shift.TenantID, pricing, pricingCustomer)
		if err != nil {
			return err
		}

		total = pricingResult.SubtotalAfter

		// A cashier-applied discount comes off the priced total on top of
		// promo rules; it cannot exceed the total.
		if in.ManualDiscount > 0 {
			if in.ManualDiscount > total {
				total = 0
			} else {
				total -= in.ManualDiscount
			}
		}

		// PPN: exclusive lines add tax on top, inclusive lines carve it out.
		// Tax applies to the discounted line totals, like Dikasir.
		taxLines := make([]TaxLine, 0, len(pricingResult.Lines))
		for _, line := range pricingResult.Lines {
			taxLines = append(taxLines, TaxLine{LineTotal: line.LineTotal, TaxType: line.TaxType, TaxRate: line.TaxRate})
		}

		tax := CalculateTax(ctx, shift.TenantID, taxLines, DefaultTaxRate(ctx, shift.TenantID))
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

		transaction := models.Transaction{
			TenantID:       shift.TenantID,
			CashierID:      in.CashierID,
			CashierShiftID: &shift.ID,
			WarehouseID:    in.WarehouseID,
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
			ClientUUID:     in.ClientUUID,
			CustomerID:     in.CustomerID,
		}
		if err := model.Create(ctx, &transaction); err != nil {
			return err
		}

		// A manual discount crossing the tenant's threshold parks the
		// checkout as pending supervisor approval.
		if NeedsDiscountApproval(ctx, &transaction) {
			transaction.DiscountApprovalStatus = "pending"
			transaction.PaymentStatus = "pending_approval"
			if err := model.Save(ctx, &transaction); err != nil {
				return err
			}

			approval := models.DiscountApprovalLog{
				TenantID:          shift.TenantID,
				TransactionID:     transaction.ID,
				CashierID:         in.CashierID,
				RequestedDiscount: in.ManualDiscount,
				Status:            "pending",
			}
			if err := model.Create(ctx, &approval); err != nil {
				return err
			}
		}

		for _, cart := range carts {
			product, err := model.Find[models.Product](ctx, cart.ProductID)
			if err != nil {
				return err
			}

			detail := models.TransactionDetail{
				TenantID:         shift.TenantID,
				TransactionID:    transaction.ID,
				ProductID:        cart.ProductID,
				Qty:              cart.Qty,
				Price:            cart.Price,
				Cost:             product.Cost,
				Note:             cart.Note,
				UnitID:           cart.UnitID,
				ConversionFactor: cart.ConversionFactor,
			}
			if err := model.Create(ctx, &detail); err != nil {
				return err
			}

			// FEFO: when the sale has a warehouse, the pivot stock drops by
			// the base quantity (multi-unit converts) and the batch draw
			// (oldest-expiring first) is recorded as the trail.
			if in.WarehouseID != nil {
				baseQty := int(math.Round(float64(cart.Qty) * cart.ConversionFactor))
				_, draws, err := DecrementStockByBatch(ctx, cart.ProductID, *in.WarehouseID, baseQty, "transaction", &transaction.ID, &in.CashierID)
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
							TenantID:            shift.TenantID,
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

			if err := snapshotLineModifiers(ctx, shift.TenantID, detail.ID, cart.ID); err != nil {
				return err
			}

			// The profit trail: one row per sold line, the margin between
			// its net sell price and its cost at the time of sale.
			lineTotal := pricingLineTotal(pricingResult, cart.ID)
			lineCost, err := LineCostOf(ctx, cart.ProductID, cart.ID, cart.Qty, cart.ConversionFactor, lineTotal, in.ManualDiscount, pricingResult.SubtotalAfter)
			if err != nil {
				return err
			}
			if _, err := RecordProfit(ctx, shift.TenantID, transaction.ID, lineCost); err != nil {
				return err
			}
		}

		paidAt := time.Now()
		tender := models.TransactionTender{
			TenantID:      shift.TenantID,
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

		if isGateway(paymentMethod) {
			setting := models.PaymentSetting{TenantID: shift.TenantID}
			if found, err := model.Query[models.PaymentSetting]().
				WhereEq("tenant_id", shift.TenantID).
				First(ctx); err == nil && found.ID != 0 {
				setting = found
			}

			charge, err := g.Charge(ctx, &setting, paymentMethod, &transaction, &tender, total)
			if err != nil {
				return err
			}

			tender.PaymentReference = &charge.OrderID
			tender.OrderReference = &charge.OrderID
			tender.PaymentURL = &charge.PaymentURL
			if charge.QRString != "" {
				tender.QRString = &charge.QRString
			}
			if err := model.Save(ctx, &tender); err != nil {
				return err
			}

			transaction.PaymentReference = &charge.OrderID
			if err := model.Save(ctx, &transaction); err != nil {
				return err
			}
		}

		for _, cart := range carts {
			if err := deleteCartModifiers(ctx, cart.ID); err != nil {
				return err
			}
			if err := model.Delete(ctx, &cart); err != nil {
				return err
			}
		}

		result = &Result{Transaction: &transaction, Change: change}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func openShiftFor(ctx context.Context, cashierID int64) (*models.CashierShift, error) {
	shift, err := model.Query[models.CashierShift]().
		WhereEq("user_id", cashierID).
		WhereEq("status", "open").
		OrderByDesc("opened_at").
		First(ctx)
	if err != nil {
		return nil, fmt.Errorf("shift kasir belum dibuka")
	}

	return &shift, nil
}

func tenderedCash(method string, tendered, total int64) int64 {
	if method == "cash" {
		return tendered
	}
	return 0
}

func orderType(in string) string {
	switch in {
	case "takeaway", "delivery":
		return in
	default:
		return "in_store"
	}
}

func isGateway(method string) bool {
	switch method {
	case models.GatewayMidtrans, models.GatewayXendit, "qris":
		return true
	}

	return false
}
