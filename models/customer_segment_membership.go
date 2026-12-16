package models

import "time"

// CustomerSegmentMembership links one customer to one segment: manual when
// a user assigned it, auto when the segmentation rule matched.
type CustomerSegmentMembership struct {
	ID                int64      `json:"id"`
	CustomerID        int64      `json:"customer_id"`
	CustomerSegmentID int64      `json:"customer_segment_id"`
	Source            string     `json:"source"` // manual | auto
	MatchedAt         *time.Time `json:"matched_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	Customer *Customer        `json:"customer,omitzero" model:"belongs_to"`
	Segment  *CustomerSegment `json:"segment,omitzero" model:"belongs_to"`
}
