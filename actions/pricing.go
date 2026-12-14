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
// tenant's active pricing rules against a cart, applying the best
// standard-discount / qty-break rule per line. Bundle and buy-X-get-Y kinds
// are listed for preview but their complex stage is deferred.
//
// Rules are scoped by target (all/product/category) and customer scope
// (all/walk_in/registered/member + loyalty tiers); the winner per line is the
// highest priority, then the largest discount, then the oldest rule.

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
}

// PricingResult is the preview of a cart's pricing.
type PricingResult struct {
	Lines         []PricedLine
	BaseSubtotal  int64
	DiscountTotal int64
	SubtotalAfter int64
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

	var productCache = map[int64]*models.Product{}
	product := func(id int64) (*models.Product, error) {
		if cached, ok := productCache[id]; ok {
			return cached, nil
		}

		found, err := model.Find[models.Product](ctx, id)
		if err != nil {
			return nil, err
		}

		productCache[id] = &found

		return &found, nil
	}

	result := PricingResult{Lines: make([]PricedLine, 0, len(lines))}
	now := date.Now(ctx)

	for _, line := range lines {
		item := models.Product{}
		if found, err := product(line.ProductID); err == nil {
			item = *found
		}

		// Unit price = effective base price + modifier delta. The price list
		// replaces the catalog base; the delta (line.Price - product price)
		// stays on top.
		unitPrice := line.Price
		if override, ok := overrides[line.ProductID]; ok {
			unitPrice = override + (line.Price - item.Price)
		}

		baseTotal := unitPrice * int64(line.Qty)

		rule := bestRuleFor(ctx, rules, &item, line.Qty, unitPrice, customer, now)

		discount := int64(0)
		if rule != nil {
			discount = lineDiscount(rule, line.Price, line.Qty)
		}

		result.Lines = append(result.Lines, PricedLine{
			CartID:    line.CartID,
			ProductID: line.ProductID,
			Qty:       line.Qty,
			BaseTotal: baseTotal,
			LineTotal: baseTotal - discount,
			Discount:  discount,
			RuleID:    ruleID(rule),
			RuleName:  ruleName(rule),
		})
	}

	for _, item := range result.Lines {
		result.BaseSubtotal += item.BaseTotal
		result.DiscountTotal += item.Discount
	}
	result.SubtotalAfter = result.BaseSubtotal - result.DiscountTotal

	return result, nil
}

// bestRuleFor returns the rule giving the line's biggest discount:
// highest priority, then biggest discount, then lowest id.
func bestRuleFor(ctx context.Context, rules []models.PricingRule, product *models.Product, qty int, unitPrice int64, customer *models.Customer, now time.Time) *models.PricingRule {
	var best *models.PricingRule

	bestDiscount := int64(-1)

	for i := range rules {
		rule := &rules[i]

		if !matchesScope(rule, customer) || !matchesTarget(rule, product) || !ruleWindowOpen(rule, now) {
			continue
		}
		if rule.Kind == "bundle_price" || rule.Kind == "buy_x_get_y" {
			continue // complex stages deferred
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

func ruleID(rule *models.PricingRule) int64 {
	if rule == nil {
		return 0
	}

	return rule.ID
}

func ruleName(rule *models.PricingRule) string {
	if rule == nil {
		return ""
	}

	return rule.Name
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
