package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// ResolvePriceList returns the tenant's applicable price list for a customer
// (nil when none matches). Lists are checked in priority order; the first
// whose customer scope matches the customer wins. Scope semantics follow
// Dikasir's PriceListService: "all"/"walk_in" match anyone, "registered"
// matches any customer, "member" matches loyalty members.
func ResolvePriceList(ctx context.Context, tenantID int64, customer *models.Customer) (*models.PriceList, error) {
	lists, err := model.Query[models.PriceList]().
		WhereEq("tenant_id", tenantID).
		WhereEq("is_active", true).
		OrderByDesc("priority").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for i := range lists {
		list := &lists[i]

		if scopeMatches(list.CustomerScope, customer) {
			return list, nil
		}
	}

	return nil, nil
}

func scopeMatches(scope string, customer *models.Customer) bool {
	switch scope {
	case "", "all":
		return true
	case "walk_in":
		return customer == nil
	case "registered":
		return customer != nil
	case "member":
		return customer != nil && customer.IsLoyaltyMember
	default:
		return false
	}
}

// PriceOverrides returns the product → price map of a price list (empty when
// the list is nil). Checkout applies these over the catalog prices.
func PriceOverrides(ctx context.Context, list *models.PriceList) (map[int64]int64, error) {
	overrides := map[int64]int64{}
	if list == nil {
		return overrides, nil
	}

	items, err := model.Query[models.PriceListItem]().
		WhereEq("price_list_id", list.ID).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		overrides[item.ProductID] = item.Price
	}

	return overrides, nil
}
