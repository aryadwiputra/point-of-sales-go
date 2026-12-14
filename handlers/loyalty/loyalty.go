package loyalty

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenants"
)

// Show renders the tenant's loyalty settings: earn/redeem configuration
// (tenant settings with defaults) and tier thresholds.
func Show(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	tiers, err := model.Query[models.LoyaltyTier]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"settings": map[string]any{
			"enable_earn":        actions.GetSettingBool(r, tenant.ID, "loyalty_enable_earn", true),
			"enable_redeem":      actions.GetSettingBool(r, tenant.ID, "loyalty_enable_redeem", true),
			"earn_rate_amount":   actions.GetSettingInt(r, tenant.ID, "loyalty_earn_rate_amount", 10000),
			"redeem_point_value": actions.GetSettingInt(r, tenant.ID, "loyalty_redeem_point_value", 100),
		},
		"tiers": tiers,
	}

	return inertia.Render("Loyalty/Index", props)
}
