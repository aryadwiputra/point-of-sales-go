package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// LineCost is the cost basis of one sold line: the product cost times the
// quantity (plus any modifier costs), and the line's net sell price.
type LineCost struct {
	ProductCost  int64 // product.Cost * qty
	ModifierCost int64 // selected option costs * qty
	NetSell      int64 // priced line total after promo + manual discount share
}

// RecordProfit writes one profit row for a sold line: the margin between its
// net sell price and its cost. It is the trail the profit report reads.
func RecordProfit(ctx context.Context, tenantID, transactionID int64, line LineCost) (*models.Profit, error) {
	total := line.NetSell - line.ProductCost - line.ModifierCost

	profit := models.Profit{
		TenantID:      tenantID,
		TransactionID: transactionID,
		Total:         total,
	}
	if err := model.Create(ctx, &profit); err != nil {
		return nil, err
	}

	return &profit, nil
}

// RecordReturnProfit writes the negative margin of a returned line: the
// margin the sale contributed is reversed.
func RecordReturnProfit(ctx context.Context, tenantID, transactionID, unitCost int64, qty int) (*models.Profit, error) {
	profit := models.Profit{
		TenantID:      tenantID,
		TransactionID: transactionID,
		Total:         -unitCost * int64(qty),
	}
	if err := model.Create(ctx, &profit); err != nil {
		return nil, err
	}

	return &profit, nil
}

// pricingLineTotal is the priced total of one cart's line: its base total
// less the discount the pricing engine applied to it.
func pricingLineTotal(pricing PricingResult, cartID int64) int64 {
	for _, line := range pricing.Lines {
		if line.CartID == cartID {
			return line.LineTotal
		}
	}

	return 0
}

// ModifierCostOfCart sums the ingredient cost of a cart's selected options.
func ModifierCostOfCart(ctx context.Context, cartID int64) (int64, error) {
	modifiers, err := model.Query[models.CartModifier]().
		WhereEq("cart_id", cartID).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	var total int64
	for _, modifier := range modifiers {
		total += modifier.Cost
	}

	return total, nil
}

// LineCostOf computes a POS line's cost and net sell price, the inputs the
// profit trail needs. HPP follows the base-unit cost: the product cost times
// the line quantity times the unit conversion factor; the selected options'
// ingredient cost is per selected option times the quantity; the net sell
// price is the priced line total net of its share of a manual discount.
func LineCostOf(ctx context.Context, productID, cartID int64, qty int, factor float64, lineTotal, manualDiscount, subtotalAfterPromo int64) (LineCost, error) {
	product, err := model.Find[models.Product](ctx, productID)
	if err != nil {
		return LineCost{}, err
	}

	modifierCost, err := ModifierCostOfCart(ctx, cartID)
	if err != nil {
		return LineCost{}, err
	}

	lineShare := int64(0)
	if subtotalAfterPromo > 0 {
		lineShare = lineTotal * manualDiscount / subtotalAfterPromo
	}

	netSell := lineTotal - lineShare
	if netSell < 0 {
		netSell = 0
	}

	return LineCost{
		ProductCost:  int64(float64(product.Cost) * float64(qty) * factor),
		ModifierCost: modifierCost * int64(qty),
		NetSell:      netSell,
	}, nil
}
