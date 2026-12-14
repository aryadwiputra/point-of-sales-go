package models

import (
	"time"
)

// OutletMembership is one row of user_outlets: a user's membership of an
// outlet, with the is_default flag.
type OutletMembership struct {
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserOutlet is one of a user's outlets, with its row of user_outlets.
type UserOutlet struct {
	Outlet
	Join OutletMembership `json:"join" model:"join"`
}
