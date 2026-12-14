package models

import "time"

// PricingRuleBundleItem is one product line of a bundle rule: the rule's
// discount_value is the bundle's total price, valid while all listed
// products (the given quantities) are in the cart.
type PricingRuleBundleItem struct {
	ID            int64     `json:"id"`
	PricingRuleID int64     `json:"pricing_rule_id"`
	ProductID     int64     `json:"product_id"`
	Qty           int       `json:"qty" db:",default"`
	SortOrder     int       `json:"sort_order" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	PricingRule *PricingRule `json:"pricing_rule,omitzero" model:"belongs_to"`
	Product     *Product     `json:"product,omitzero" model:"belongs_to"`
}
