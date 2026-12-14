package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// PayReceivable records a payment against a receivable, recomputing the paid
// balance and status from approved payments only. An over-threshold payment
// stays pending; approve applies it.
func PayReceivable(ctx context.Context, receivableID, userID int64, amount int64, method *string, note *string, threshold int64) (*models.ReceivablePayment, error) {
	var payment *models.ReceivablePayment

	err := db.Transaction(ctx, func(ctx context.Context) error {
		receivable, err := model.Find[models.Receivable](ctx, receivableID)
		if err != nil {
			return err
		}

		if amount > receivable.Remaining() {
			return fmt.Errorf("nominal melebihi sisa piutang")
		}

		pending := threshold > 0 && amount > threshold

		payment = &models.ReceivablePayment{
			TenantID:       receivable.TenantID,
			ReceivableID:   receivable.ID,
			PaidAt:         new(date.Now(ctx)),
			Amount:         amount,
			Method:         method,
			UserID:         &userID,
			Note:           note,
			ApprovalStatus: "approved",
		}
		if pending {
			payment.ApprovalStatus = "pending"
		}
		if err := model.Create(ctx, payment); err != nil {
			return err
		}

		if err := Audit(ctx, receivable.TenantID, &userID, "payment", "receivables",
			new("Receivable"), &receivable.ID, "Pembayaran piutang dicatat", nil,
			map[string]any{"amount": amount, "approval_status": payment.ApprovalStatus}); err != nil {
			return err
		}

		if pending {
			return nil
		}

		return applyReceivablePayments(ctx, &receivable)
	})
	if err != nil {
		return nil, err
	}

	return payment, nil
}

// ApproveReceivablePayment approves a pending payment and applies it.
func ApproveReceivablePayment(ctx context.Context, paymentID, userID int64, note *string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		payment, err := model.Find[models.ReceivablePayment](ctx, paymentID)
		if err != nil {
			return err
		}
		if payment.ApprovalStatus != "pending" {
			return fmt.Errorf("pembayaran sudah diproses")
		}

		payment.ApprovalStatus = "approved"
		payment.ApprovedBy = &userID
		payment.ApprovedAt = new(date.Now(ctx))
		payment.ApprovalNote = note
		if err := model.Save(ctx, &payment); err != nil {
			return err
		}

		receivable, err := model.Find[models.Receivable](ctx, payment.ReceivableID)
		if err != nil {
			return err
		}

		return applyReceivablePayments(ctx, &receivable)
	})
}

// DenyReceivablePayment denies a pending payment; the balance stays.
func DenyReceivablePayment(ctx context.Context, paymentID int64, note *string) error {
	payment, err := model.Find[models.ReceivablePayment](ctx, paymentID)
	if err != nil {
		return err
	}
	if payment.ApprovalStatus != "pending" {
		return fmt.Errorf("pembayaran sudah diproses")
	}

	payment.ApprovalStatus = "denied"
	payment.ApprovalNote = note

	return model.Save(ctx, &payment)
}

// applyReceivablePayments recomputes the receivable's paid balance from
// approved payments and syncs its status.
func applyReceivablePayments(ctx context.Context, receivable *models.Receivable) error {
	payments, err := model.Query[models.ReceivablePayment]().
		WhereEq("receivable_id", receivable.ID).
		WhereEq("approval_status", "approved").
		Get(ctx)
	if err != nil {
		return err
	}

	var paid int64
	for _, payment := range payments {
		paid += payment.Amount
	}

	receivable.Paid = paid

	remaining := receivable.Total - paid
	switch {
	case remaining <= 0:
		receivable.Status = "paid"
	case paid > 0:
		receivable.Status = "partial"
	default:
		receivable.Status = "unpaid"
	}

	if receivable.Status != "paid" && receivable.DueDate != nil && date.Now(ctx).After(*receivable.DueDate) {
		receivable.Status = "overdue"
	}

	return model.Save(ctx, receivable)
}
