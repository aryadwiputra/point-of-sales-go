package actions

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// EarnLoyaltyPoints awards points for a transaction and records the trail.
// Points = transaction subtotal / earn rate, floored. Returns the new balance.
func EarnLoyaltyPoints(ctx context.Context, customerID, transactionID int64, amount int64, rate int) (int, error) {
	customer, err := model.Find[models.Customer](ctx, customerID)
	if err != nil {
		return 0, err
	}

	if rate <= 0 {
		rate = 10000
	}

	points := int(amount / int64(rate))

	customer.LoyaltyPoints += points
	customer.LoyaltyTotalSpent += amount
	customer.LoyaltyTransactionCount++

	if err := model.Save(ctx, &customer); err != nil {
		return 0, err
	}

	history := models.LoyaltyPointHistory{
		TenantID:      customer.TenantID,
		CustomerID:    customerID,
		TransactionID: &transactionID,
		Type:          "earn",
		PointsDelta:   points,
		BalanceAfter:  customer.LoyaltyPoints,
		AmountDelta:   amount,
		Reference:     new("transaksi POS"),
	}
	if err := model.Create(ctx, &history); err != nil {
		return 0, err
	}

	return customer.LoyaltyPoints, nil
}

// RedeemLoyaltyPoints spends points for a discount and records the trail.
// Returns the discount amount (points × point value).
func RedeemLoyaltyPoints(ctx context.Context, customerID int64, points int, pointValue int, transactionID int64) (int64, error) {
	customer, err := model.Find[models.Customer](ctx, customerID)
	if err != nil {
		return 0, err
	}

	if points > customer.LoyaltyPoints {
		points = customer.LoyaltyPoints
	}

	if pointValue <= 0 {
		pointValue = 100
	}

	customer.LoyaltyPoints -= points

	if err := model.Save(ctx, &customer); err != nil {
		return 0, err
	}

	history := models.LoyaltyPointHistory{
		TenantID:      customer.TenantID,
		CustomerID:    customerID,
		TransactionID: &transactionID,
		Type:          "redeem",
		PointsDelta:   -points,
		BalanceAfter:  customer.LoyaltyPoints,
		AmountDelta:   -int64(points) * int64(pointValue),
		Reference:     new("redeem poin"),
	}
	if err := model.Create(ctx, &history); err != nil {
		return 0, err
	}

	return int64(points) * int64(pointValue), nil
}

// IssueVoucher creates a voucher for a customer.
func IssueVoucher(ctx context.Context, customerID int64, code, name, discountType string, value, minimum int64, expiresAt interface{}) (*models.CustomerVoucher, error) {
	voucher := models.CustomerVoucher{
		TenantID:      tenantOfCustomer(ctx, customerID),
		CustomerID:    customerID,
		Code:          code,
		Name:          name,
		DiscountType:  discountType,
		DiscountValue: value,
		MinimumOrder:  minimum,
		IsActive:      true,
	}

	if err := model.Create(ctx, &voucher); err != nil {
		return nil, err
	}

	return &voucher, nil
}

// UpgradeMember turns a customer into a loyalty member: issues a member
// code and stamps membership. Idempotent.
func UpgradeMember(ctx context.Context, customerID int64) (*models.Customer, error) {
	customer, err := model.Find[models.Customer](ctx, customerID)
	if err != nil {
		return nil, err
	}

	customer.IsLoyaltyMember = true
	if customer.MemberCode == nil {
		code := memberCode(ctx, customerID)
		customer.MemberCode = &code
	}

	if customer.LoyaltyMemberSince == nil {
		now := date.Now(ctx)
		customer.LoyaltyMemberSince = &now
	}

	if err := model.Save(ctx, &customer); err != nil {
		return nil, err
	}

	return &customer, nil
}

func tenantOfCustomer(ctx context.Context, customerID int64) int64 {
	customer, err := model.Find[models.Customer](ctx, customerID)
	if err != nil {
		return 0
	}

	return customer.TenantID
}

func memberCode(ctx context.Context, customerID int64) string {
	return "M" + pad(int64(customerID), 6)
}

func pad(n int64, width int) string {
	s := strconv.FormatInt(n, 10)
	for len(s) < width {
		s = "0" + s
	}

	return s
}
