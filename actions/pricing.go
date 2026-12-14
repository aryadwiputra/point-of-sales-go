package actions

import (
	"context"
	"math"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// Pricing engine (ported from Dikasir's PricingService): evaluate the
// tenant's active pricing rules against a cart in three passes — complex
// rules (bundle, buy-X-get-Y) consume whole cart quantities first, then the
// simple rules (standard discount, qty break) apply to what is left.

// PricingInput is one cart line for pricing evaluation.
type PricingInput struct {
	CartID    int64
	ProductID int64
	Qty       int
	Price     int64 // unit price incl. modifier deltas; base for discounts
}

// PricedLine is a line with its applied rule and discount.
type PricedLine struct {
	CartID    int64
	ProductID int64
	Qty       int
	BaseTotal int64
	LineTotal int64
	Discount  int64
	RuleID    int64
	RuleName  string
	TaxType   string
	TaxRate   float64
}

// PricingResult is the preview of a cart's pricing.
type PricingResult struct {
	Lines         []PricedLine
	BaseSubtotal  int64
	DiscountTotal int64
	SubtotalAfter int64
}

// lineState is the mutable per-line state of the pricing passes.
type lineState struct {
	input     PricingInput
	product   *models.Product
	unitPrice int64
	remaining int
	discount  int64
}

// ApplyPricing evaluates active rules against the cart and returns per-line
// discounts. It is the engine behind checkout: the caller subtracts
// DiscountTotal from the cart total. A matching price list overrides the
// catalog base price per product; modifier deltas stay on top.
func ApplyPricing(ctx context.Context, tenantID int64, lines []PricingInput, customer *models.Customer) (PricingResult, error) {
	rules, err := model.Query[models.PricingRule]().
		WhereEq("tenant_id", tenantID).
		WhereEq("is_active", true).
		OrderByDesc("priority").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return PricingResult{}, err
	}

	list, err := ResolvePriceList(ctx, tenantID, customer)
	if err != nil {
		return PricingResult{}, err
	}

	overrides, err := PriceOverrides(ctx, list)
	if err != nil {
		return PricingResult{}, err
	}

	now := date.Now(ctx)

	states := make([]*lineState, 0, len(lines))
	for _, line := range lines {
		state := &lineState{input: line, remaining: line.Qty}

		product, err := model.Find[models.Product](ctx, line.ProductID)
		if err == nil {
			state.product = &product

			// Unit price = effective base price + modifier delta. The price
			// list replaces the catalog base; the delta stays on top.
			state.unitPrice = line.Price
			if override, ok := overrides[line.ProductID]; ok {
				state.unitPrice = override + (line.Price - product.Price)
			}
		}

		states = append(states, state)
	}

	// Pass 1: complex rules consume whole quantities.
	complexRules := make([]models.PricingRule, 0)
	for i := range rules {
		if rules[i].Kind == "bundle_price" || rules[i].Kind == "buy_x_get_y" {
			complexRules = append(complexRules, rules[i])
		}
	}

	if err := applyComplexStage(ctx, complexRules, states); err != nil {
		return PricingResult{}, err
	}

	// Pass 2: simple rules on the remaining quantities.
	for i := range states {
		state := states[i]

		if state.remaining <= 0 || state.product == nil {
			continue
		}

		rule := bestSimpleRule(rules, state.product, state.remaining, state.unitPrice, customer, now)
		if rule == nil {
			continue
		}

		discount := lineDiscount(rule, state.unitPrice, state.remaining)
		state.discount += discount
		state.remaining = 0
	}

	result := PricingResult{Lines: make([]PricedLine, 0, len(states))}

	for i := range states {
		state := states[i]
		baseTotal := state.unitPrice * int64(state.input.Qty)
		discount := state.discount
		if discount > baseTotal {
			discount = baseTotal
		}

		line := PricedLine{
			CartID:    state.input.CartID,
			ProductID: state.input.ProductID,
			Qty:       state.input.Qty,
			BaseTotal: baseTotal,
			LineTotal: baseTotal - discount,
			Discount:  discount,
		}
		if state.product != nil {
			line.TaxType = state.product.TaxType
			line.TaxRate = state.product.TaxRate
		}

		result.Lines = append(result.Lines, line)
	}

	for _, item := range result.Lines {
		result.BaseSubtotal += item.BaseTotal
		result.DiscountTotal += item.Discount
	}
	result.SubtotalAfter = result.BaseSubtotal - result.DiscountTotal

	return result, nil
}

// bestSimpleRule returns the simple rule (standard discount, qty break)
// giving the line's biggest discount among those whose scope, target, window,
// and quantity threshold match.
func bestSimpleRule(rules []models.PricingRule, product *models.Product, qty int, unitPrice int64, customer *models.Customer, now time.Time) *models.PricingRule {
	var best *models.PricingRule

	bestDiscount := int64(-1)

	for i := range rules {
		rule := &rules[i]

		if rule.Kind == "bundle_price" || rule.Kind == "buy_x_get_y" {
			continue // handled by the complex pass
		}
		if !matchesScope(rule, customer) || !matchesTarget(rule, product) || !ruleWindowOpen(rule, now) {
			continue
		}
		if rule.Kind == "qty_break" && qty < ruleMinQty(rule) {
			continue
		}

		discount := lineDiscount(rule, unitPrice, qty)
		if discount > bestDiscount {
			bestDiscount = discount
			best = rule
		}
	}

	return best
}

func ruleWindowOpen(rule *models.PricingRule, now time.Time) bool {
	if rule.StartsAt != nil && rule.StartsAt.After(now) {
		return false
	}
	if rule.EndsAt != nil && rule.EndsAt.Before(now) {
		return false
	}

	return true
}

func ruleMinQty(rule *models.PricingRule) int {
	if rule.PreviewQuantityMultiplier > 0 {
		return rule.PreviewQuantityMultiplier
	}

	return 1
}

func lineDiscount(rule *models.PricingRule, unitPrice int64, qty int) int64 {
	lineBaseTotal := unitPrice * int64(qty)
	if lineBaseTotal == 0 {
		return 0
	}

	var discount int64
	switch rule.DiscountType {
	case "percentage":
		discount = int64(math.Round(float64(lineBaseTotal) * (float64(rule.DiscountValue) / 100)))
	case "fixed_amount":
		discount = rule.DiscountValue * int64(qty)
	case "fixed_price":
		discount = lineBaseTotal - rule.DiscountValue*int64(qty)
	default:
		return 0
	}

	return max(int64(0), min(lineBaseTotal, discount))
}

func matchesScope(rule *models.PricingRule, customer *models.Customer) bool {
	switch rule.CustomerScope {
	case "", "all":
		return true
	case "walk_in":
		return customer == nil
	case "registered":
		return customer != nil
	case "member":
		if customer == nil || !customer.IsLoyaltyMember {
			return false
		}
		if len(rule.EligibleLoyaltyTiers) == 0 {
			return true
		}
		if customer.LoyaltyTier == nil {
			return false
		}

		for _, tier := range rule.EligibleLoyaltyTiers {
			if tier == *customer.LoyaltyTier {
				return true
			}
		}

		return false
	default:
		return false
	}
}

func matchesTarget(rule *models.PricingRule, product *models.Product) bool {
	switch rule.TargetType {
	case "", "all":
		return true
	case "product":
		return rule.ProductID != nil && *rule.ProductID == product.ID
	case "category":
		return rule.CategoryID != nil && product.CategoryID != nil && *rule.CategoryID == *product.CategoryID
	default:
		return false
	}
}
