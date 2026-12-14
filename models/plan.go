package models

import "time"

// Plan is a subscription tier the platform offers.
type Plan struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Price     int64     `json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Subscriptions []Subscription `json:"subscriptions,omitzero" model:"has_many"`
}
