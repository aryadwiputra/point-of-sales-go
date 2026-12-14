package models

import "time"

// PricingRule is one promotion engine rule: a discount, qty-break, bundle,
// or buy-get-X-get-Y scoped to products, categories, or customer segments.
type PricingRule struct {
	ID                        int64      `json:"id"`
	TenantID                  int64      `json:"tenant_id"`
	OutletID                  *int64     `json:"outlet_id"`
	Name                      string     `json:"name"`
	Kind                      string     `json:"kind"`
	IsActive                  bool       `json:"is_active" db:",default"`
	Priority                  int        `json:"priority" db:",default"`
	TargetType                string     `json:"target_type"`
	ProductID                 *int64     `json:"product_id"`
	CategoryID                *int64     `json:"category_id"`
	CustomerScope             string     `json:"customer_scope"`
	EligibleLoyaltyTiers      []string   `json:"eligible_loyalty_tiers"`
	DiscountType              string     `json:"discount_type"`
	DiscountValue             int64      `json:"discount_value" db:",default"`
	StartsAt                  *time.Time `json:"starts_at"`
	EndsAt                    *time.Time `json:"ends_at"`
	PreviewQuantityMultiplier int        `json:"preview_quantity_multiplier" db:",default"`
	Notes                     *string    `json:"notes"`
	CreatedBy                 *int64     `json:"created_by"`
	CreatedAt                 time.Time  `json:"created_at"`
	UpdatedAt                 time.Time  `json:"updated_at"`
}
