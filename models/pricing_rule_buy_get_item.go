package models

import "time"

// PricingRuleBuyGetItem is one product of a buy-X-get-Y rule. Role "buy"
// items must be in the cart; role "get" items are discounted by their full
// line total.
type PricingRuleBuyGetItem struct {
	ID            int64     `json:"id"`
	PricingRuleID int64     `json:"pricing_rule_id"`
	ProductID     int64     `json:"product_id"`
	Role          string    `json:"role"` // "buy" or "get"
	Qty           int       `json:"qty" db:",default"`
	SortOrder     int       `json:"sort_order" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	PricingRule *PricingRule `json:"pricing_rule,omitzero" model:"belongs_to"`
	Product     *Product     `json:"product,omitzero" model:"belongs_to"`
}
