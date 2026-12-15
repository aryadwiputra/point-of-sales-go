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

	// Pass 2: simple rules on the remaining quantities. Qty-break rules use
	// their tier steps; load every qty-break tier in one query.
	tiers := qtyBreakTiers(ctx, rules)
	for i := range states {
		state := states[i]

		if state.remaining <= 0 || state.product == nil {
			continue
		}

		rule := bestSimpleRule(rules, state.product, state.remaining, state.unitPrice, customer, now)
		if rule == nil {
			continue
		}

		if rule.Kind == "qty_break" {
			state.discount += qtyBreakDiscount(rule, tiers[rule.ID], state.unitPrice, state.remaining)
		} else {
			state.discount += lineDiscount(rule, state.unitPrice, state.remaining)
		}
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

// qtyBreakTiers groups a rule's qty-break steps by rule ID (one query).
func qtyBreakTiers(ctx context.Context, rules []models.PricingRule) map[int64][]models.PricingRuleQtyBreak {
	ruleIDs := make([]int64, 0)
	for i := range rules {
		if rules[i].Kind == "qty_break" {
			ruleIDs = append(ruleIDs, rules[i].ID)
		}
	}

	grouped := make(map[int64][]models.PricingRuleQtyBreak)
	if len(ruleIDs) == 0 {
		return grouped
	}

	tiers, err := model.Query[models.PricingRuleQtyBreak]().
		WhereIn("pricing_rule_id", ruleIDs).
		OrderBy("min_qty").
		Get(ctx)
	if err != nil {
		return grouped
	}

	for _, tier := range tiers {
		grouped[tier.PricingRuleID] = append(grouped[tier.PricingRuleID], tier)
	}

	return grouped
}

// qtyBreakDiscount picks the best matching tier from the rule's qty-break
// steps: the highest min_qty tier the quantity reaches (Dikasir sorts
// min_qty desc, then sort_order, then id). Without tiers the rule's own
// discount applies.
func qtyBreakDiscount(rule *models.PricingRule, tiers []models.PricingRuleQtyBreak, unitPrice int64, qty int) int64 {
	var best *models.PricingRuleQtyBreak

	for i := range tiers {
		tier := &tiers[i]
		if qty < tier.MinQty {
			continue
		}

		if best == nil || tier.MinQty > best.MinQty || (tier.MinQty == best.MinQty && (tier.SortOrder < best.SortOrder || (tier.SortOrder == best.SortOrder && tier.ID < best.ID))) {
			best = tier
		}
	}

	if best == nil {
		return lineDiscount(rule, unitPrice, qty)
	}

	return tierDiscount(best.DiscountType, best.DiscountValue, unitPrice, qty)
}

func lineDiscount(rule *models.PricingRule, unitPrice int64, qty int) int64 {
	return tierDiscount(rule.DiscountType, rule.DiscountValue, unitPrice, qty)
}

// tierDiscount applies a discount tier (rule-level or qty-break step) to a
// line's base total.
func tierDiscount(discountType string, discountValue int64, unitPrice int64, qty int) int64 {
	lineBaseTotal := unitPrice * int64(qty)
	if lineBaseTotal == 0 {
		return 0
	}

	var discount int64
	switch discountType {
	case "percentage":
		discount = int64(math.Round(float64(lineBaseTotal) * (float64(discountValue) / 100)))
	case "fixed_amount":
		discount = discountValue * int64(qty)
	case "fixed_price":
		discount = lineBaseTotal - discountValue*int64(qty)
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
