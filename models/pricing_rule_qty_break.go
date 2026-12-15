package models

import "time"

// PricingRuleQtyBreak is one tiered discount step of a qty-break pricing
// rule: quantities >= MinQty receive the step's discount.
type PricingRuleQtyBreak struct {
	ID            int64     `json:"id"`
	PricingRuleID int64     `json:"pricing_rule_id"`
	MinQty        int       `json:"min_qty" db:",default"`
	DiscountType  string    `json:"discount_type"`
	DiscountValue int64     `json:"discount_value" db:",default"`
	SortOrder     int       `json:"sort_order" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	PricingRule *PricingRule `json:"pricing_rule,omitzero" model:"belongs_to"`
}
