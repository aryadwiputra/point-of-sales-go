package models

import "time"

// Tenant is a business account on the platform. Every business row carries a
// TenantID; the current request's tenant is resolved by the tenants package.
type Tenant struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Users         []User         `json:"users,omitzero" model:"has_many"`
	Outlets       []Outlet       `json:"outlets,omitzero" model:"has_many"`
	Warehouses    []Warehouse    `json:"warehouses,omitzero" model:"has_many"`
	Subscriptions []Subscription `json:"subscriptions,omitzero" model:"has_many"`
}
