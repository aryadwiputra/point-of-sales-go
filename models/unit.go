package models

import "time"

// Unit is a selling/buying unit (pcs, box, kg). Products attach units via
// ProductUnit with a conversion factor against their base unit.
type Unit struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Symbol    string    `json:"symbol"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
