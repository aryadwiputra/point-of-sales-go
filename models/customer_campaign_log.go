package models

import "time"

// CustomerCampaignLog is one customer's entry in a campaign: the message
// payload and the WhatsApp send status.
type CustomerCampaignLog struct {
	ID                 int64      `json:"id"`
	CustomerCampaignID int64      `json:"customer_campaign_id"`
	CustomerID         *int64     `json:"customer_id"`
	TransactionID      *int64     `json:"transaction_id"`
	ReceivableID       *int64     `json:"receivable_id"`
	Channel            string     `json:"channel"`
	Status             string     `json:"status"`
	Payload            *string    `json:"payload"`
	SentAt             *time.Time `json:"sent_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	Campaign *CustomerCampaign `json:"campaign,omitzero" model:"belongs_to"`
	Customer *Customer         `json:"customer,omitzero" model:"belongs_to"`
}
