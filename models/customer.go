package models

import "time"

// Customer is a buyer of the tenant: loyalty member, source of receivables,
// and target of the CRM modules.
type Customer struct {
	ID                      int64      `json:"id"`
	TenantID                int64      `json:"tenant_id"`
	Name                    string     `json:"name"`
	NoTelp                  *string    `json:"no_telp"`
	Address                 *string    `json:"address"`
	IsLoyaltyMember         bool       `json:"is_loyalty_member" db:",default"`
	MemberCode              *string    `json:"member_code"`
	LoyaltyTier             *string    `json:"loyalty_tier"`
	LoyaltyPoints           int        `json:"loyalty_points" db:",default"`
	LoyaltyTotalSpent       int64      `json:"loyalty_total_spent" db:",default"`
	LoyaltyTransactionCount int        `json:"loyalty_transaction_count" db:",default"`
	LoyaltyMemberSince      *time.Time `json:"loyalty_member_since"`
	LastPurchaseAt          *time.Time `json:"last_purchase_at"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`

	Receivables  []Receivable          `json:"receivables,omitzero" model:"has_many"`
	Vouchers     []CustomerVoucher     `json:"vouchers,omitzero" model:"has_many"`
	PointHistory []LoyaltyPointHistory `json:"point_history,omitzero" model:"has_many"`
}
