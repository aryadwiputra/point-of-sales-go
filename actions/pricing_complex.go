package actions

import (
	"context"
	"math"

	"go.laravel.com/model"

	"app/models"
)

// Complex pricing stage (ported from Dikasir's applyComplexStage): bundle and
// buy-X-get-Y rules consume whole cart quantities before the simple rules
// run on what is left. Each stage is greedy: while the highest-priority
// matching rule still has a valid candidate, apply it and repeat.

// complexCandidate is one rule application with its participants.
type complexCandidate struct {
	rule          *models.PricingRule
	discountTotal int64
	participants  []complexParticipant
}

// complexParticipant is one cart line consumed by a complex rule.
type complexParticipant struct {
	cartIndex int
	qty       int
	baseTotal int64
	discount  int64
}

// itemRef is a product line a complex rule needs from the cart.
type itemRef struct {
	productID int64
	qty       int
}

// applyComplexStage applies bundle and buy-X-get-Y rules in priority order:
// bundle first, then buy-X-get-Y. It mutates the states' remaining
// quantities and discounts.
func applyComplexStage(ctx context.Context, rules []models.PricingRule, states []*lineState) error {
	bundle, buyGet := splitComplexRules(rules)

	for _, group := range [][]models.PricingRule{bundle, buyGet} {
		for {
			candidate, err := bestCandidate(ctx, group, states)
			if err != nil {
				return err
			}
			if candidate == nil {
				break
			}

			for i := range candidate.participants {
				participant := &candidate.participants[i]
				states[participant.cartIndex].remaining -= participant.qty
				states[participant.cartIndex].discount += participant.discount
			}
		}
	}

	return nil
}

// splitComplexRules returns the bundle and buy-X-get-Y rules.
func splitComplexRules(rules []models.PricingRule) (bundle, buyGet []models.PricingRule) {
	for i := range rules {
		rule := &rules[i]
		if rule.Kind == "bundle_price" {
			bundle = append(bundle, *rule)
		} else if rule.Kind == "buy_x_get_y" {
			buyGet = append(buyGet, *rule)
		}
	}

	return bundle, buyGet
}

// bestCandidate picks the highest-priority rule with a valid candidate and
// the largest discount among equal priorities.
func bestCandidate(ctx context.Context, rules []models.PricingRule, states []*lineState) (*complexCandidate, error) {
	var best *complexCandidate

	for i := range rules {
		rule := &rules[i]

		var candidate *complexCandidate
		var err error
		if rule.Kind == "bundle_price" {
			candidate, err = buildBundleCandidate(ctx, rule, states)
		} else if rule.Kind == "buy_x_get_y" {
			candidate, err = buildBuyGetCandidate(ctx, rule, states)
		}
		if err != nil {
			return nil, err
		}

		if candidate == nil {
			continue
		}

		if best == nil || candidate.discountTotal > best.discountTotal ||
			(candidate.discountTotal == best.discountTotal && rule.Priority > best.rule.Priority) {
			best = candidate
		}
	}

	return best, nil
}

// buildBundleCandidate matches every bundle item against the remaining cart
// quantities. The bundle price (discount_value) replaces the participants'
// base total; the discount is allocated pro rata, capped per participant.
func buildBundleCandidate(ctx context.Context, rule *models.PricingRule, states []*lineState) (*complexCandidate, error) {
	items, err := model.Query[models.PricingRuleBundleItem]().
		WhereEq("pricing_rule_id", rule.ID).
		OrderBy("sort_order").
		Get(ctx)
	if err != nil || len(items) == 0 {
		return nil, err
	}

	refs := make([]itemRef, 0, len(items))
	for _, item := range items {
		refs = append(refs, itemRef{item.ProductID, item.Qty})
	}

	participants, baseTotal, ok := consumeParticipants(refs, states)
	if !ok {
		return nil, nil
	}

	if rule.DiscountValue >= baseTotal {
		return nil, nil
	}

	discountTotal := baseTotal - rule.DiscountValue

	allocateDiscount(participants, discountTotal)

	return &complexCandidate{
		rule:          rule,
		discountTotal: discountTotal,
		participants:  participants,
	}, nil
}

// buildBuyGetCandidate matches the buy items (discount 0) and the get items
// (fully discounted: free).
func buildBuyGetCandidate(ctx context.Context, rule *models.PricingRule, states []*lineState) (*complexCandidate, error) {
	items, err := model.Query[models.PricingRuleBuyGetItem]().
		WhereEq("pricing_rule_id", rule.ID).
		OrderBy("sort_order").
		Get(ctx)
	if err != nil || len(items) == 0 {
		return nil, err
	}

	buyRefs := make([]itemRef, 0)
	getRefs := make([]itemRef, 0)
	for _, item := range items {
		ref := itemRef{item.ProductID, item.Qty}
		if item.Role == "get" {
			getRefs = append(getRefs, ref)
		} else {
			buyRefs = append(buyRefs, ref)
		}
	}

	if len(buyRefs) == 0 || len(getRefs) == 0 {
		return nil, nil
	}

	buyParticipants, _, ok := consumeParticipants(buyRefs, states)
	if !ok {
		return nil, nil
	}

	participants := buyParticipants

	for _, get := range getRefs {
		getParticipants, _, ok := consumeParticipants([]itemRef{get}, states)
		if !ok {
			return nil, nil
		}

		for i := range getParticipants {
			getParticipants[i].discount = getParticipants[i].baseTotal
		}

		participants = append(participants, getParticipants...)
	}

	discountTotal := int64(0)
	for i := range participants {
		discountTotal += participants[i].discount
	}

	if discountTotal <= 0 {
		return nil, nil
	}

	return &complexCandidate{
		rule:          rule,
		discountTotal: discountTotal,
		participants:  participants,
	}, nil
}

// consumeParticipants matches each item's product against the remaining
// cart quantities, consuming up to the required quantity. It fails when any
// item cannot be fully matched.
func consumeParticipants(refs []itemRef, states []*lineState) ([]complexParticipant, int64, bool) {
	participants := make([]complexParticipant, 0)
	baseTotal := int64(0)

	for _, ref := range refs {
		required := max(1, ref.qty)

		for i := range states {
			if required <= 0 {
				break
			}

			if states[i].input.ProductID != ref.productID || states[i].remaining <= 0 {
				continue
			}

			take := min(states[i].remaining, required)
			participantBase := states[i].unitPrice * int64(take)

			participants = append(participants, complexParticipant{
				cartIndex: i,
				qty:       take,
				baseTotal: participantBase,
			})
			baseTotal += participantBase
			required -= take
		}

		if required > 0 {
			return nil, 0, false
		}
	}

	return participants, baseTotal, true
}

// allocateDiscount splits the discount pro rata over participants' base
// totals, capped at each participant's base; the last participant takes the
// remainder.
func allocateDiscount(participants []complexParticipant, discountTotal int64) {
	baseTotal := int64(0)
	for i := range participants {
		baseTotal += participants[i].baseTotal
	}

	if baseTotal <= 0 {
		return
	}

	var running int64

	for i := range participants {
		share := int64(math.Floor(float64(discountTotal) * (float64(participants[i].baseTotal) / float64(baseTotal))))
		if i == len(participants)-1 {
			share = discountTotal - running
		}

		share = max(0, min(participants[i].baseTotal, share))
		participants[i].discount = share
		running += share
	}
}
