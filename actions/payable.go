package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// PayPayable records a payment against a payable and recomputes its paid
// balance and status.
func PayPayable(ctx context.Context, payableID, userID int64, amount int64, method *string, note *string) (*models.PayablePayment, error) {
	var payment *models.PayablePayment

	err := db.Transaction(ctx, func(ctx context.Context) error {
		payable, err := model.Find[models.Payable](ctx, payableID)
		if err != nil {
			return err
		}

		if amount > payable.Remaining() {
			return fmt.Errorf("nominal melebihi sisa hutang")
		}

		payment = &models.PayablePayment{
			TenantID:  payable.TenantID,
			PayableID: payable.ID,
			PaidAt:    new(date.Now(ctx)),
			Amount:    amount,
			Method:    method,
			UserID:    &userID,
			Note:      note,
		}
		if err := model.Create(ctx, payment); err != nil {
			return err
		}

		if err := Audit(ctx, payable.TenantID, &userID, "payment", "payables",
			new("Payable"), &payable.ID, "Pembayaran hutang dicatat", nil,
			map[string]any{"amount": amount}); err != nil {
			return err
		}

		return applyPayablePayments(ctx, &payable)
	})
	if err != nil {
		return nil, err
	}

	return payment, nil
}

// applyPayablePayments recomputes the payable's paid balance and status.
func applyPayablePayments(ctx context.Context, payable *models.Payable) error {
	payments, err := model.Query[models.PayablePayment]().
		WhereEq("payable_id", payable.ID).
		Get(ctx)
	if err != nil {
		return err
	}

	var paid int64
	for _, payment := range payments {
		paid += payment.Amount
	}

	payable.Paid = paid

	remaining := payable.Total - paid
	switch {
	case remaining <= 0:
		payable.Status = "paid"
	case paid > 0:
		payable.Status = "partial"
	default:
		payable.Status = "unpaid"
	}

	if payable.Status != "paid" && payable.DueDate != nil && date.Now(ctx).After(*payable.DueDate) {
		payable.Status = "overdue"
	}

	return model.Save(ctx, payable)
}
