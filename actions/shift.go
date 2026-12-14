package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// shiftSummary is the cash picture of a shift: sales/refunds split into cash
// and non-cash, counts, the expected drawer total, and the difference against
// the counted cash.
type shiftSummary struct {
	CashSalesTotal     int64
	NonCashSalesTotal  int64
	CashRefundTotal    int64
	NonCashRefundTotal int64
	TransactionsCount  int
	SalesReturnsCount  int
	ExpectedCash       int64
	CashDifference     int64
}

// ShiftSummary computes the summary of one shift.
func ShiftSummary(ctx context.Context, shiftID int64) (shiftSummary, error) {
	var summary shiftSummary

	transactions, err := model.Query[models.Transaction]().
		WhereEq("cashier_shift_id", shiftID).
		Get(ctx)
	if err != nil {
		return summary, err
	}

	for _, transaction := range transactions {
		summary.TransactionsCount++

		if transaction.PaymentMethod == "cash" && transaction.PaymentStatus == "paid" {
			summary.CashSalesTotal += transaction.GrandTotal

			continue
		}

		summary.NonCashSalesTotal += transaction.GrandTotal
	}

	returns, err := model.Query[models.SalesReturn]().
		WhereEq("cashier_shift_id", shiftID).
		WhereEq("status", "completed").
		Get(ctx)
	if err != nil {
		return summary, err
	}

	for _, return_ := range returns {
		summary.SalesReturnsCount++

		if return_.ReturnType == "refund_cash" {
			summary.CashRefundTotal += return_.RefundAmount

			continue
		}

		summary.NonCashRefundTotal += return_.CreditedAmount
	}

	shift, err := model.Find[models.CashierShift](ctx, shiftID)
	if err != nil {
		return summary, err
	}

	movements, err := model.Query[models.ShiftCashMovement]().
		WhereEq("cashier_shift_id", shiftID).
		Get(ctx)
	if err != nil {
		return summary, err
	}

	// The opening cash is recorded as its own "in" movement; the drawer total
	// counts the movements without double-counting the opening.
	cashIn := int64(0)
	cashOut := int64(0)
	openingRecorded := false
	for _, movement := range movements {
		if movement.Type == "in" {
			if movement.Amount == shift.OpeningCash && !openingRecorded {
				openingRecorded = true

				continue
			}

			cashIn += movement.Amount

			continue
		}

		cashOut += movement.Amount
	}

	summary.ExpectedCash = shift.OpeningCash + summary.CashSalesTotal + cashIn - summary.CashRefundTotal - cashOut

	return summary, nil
}

// CloseShiftInput is the input of CloseShift.
type CloseShiftInput struct {
	ShiftID    int64
	ActorID    int64
	ActualCash int64
	CloseNotes *string
	ForceClose bool
}

// CloseShift closes an open shift: the counted cash is recorded, the expected
// total and the difference are computed, and the shift is marked closed (or
// force-closed).
func CloseShift(ctx context.Context, in CloseShiftInput) (*models.CashierShift, error) {
	var closed *models.CashierShift

	err := db.Transaction(ctx, func(ctx context.Context) error {
		shift, err := model.Find[models.CashierShift](ctx, in.ShiftID)
		if err != nil {
			return err
		}
		if shift.Status != "open" {
			return fmt.Errorf("shift yang sudah ditutup tidak dapat diubah")
		}

		summary, err := ShiftSummary(ctx, shift.ID)
		if err != nil {
			return err
		}

		now := date.Now(ctx)

		shift.Status = "closed"
		if in.ForceClose {
			shift.Status = "force_closed"
		}

		shift.ActualCash = in.ActualCash
		shift.ExpectedCash = summary.ExpectedCash
		shift.CashSalesTotal = summary.CashSalesTotal
		shift.NonCashSalesTotal = summary.NonCashSalesTotal
		shift.CashRefundTotal = summary.CashRefundTotal
		shift.NonCashRefundTotal = summary.NonCashRefundTotal
		shift.TransactionsCount = summary.TransactionsCount
		shift.SalesReturnsCount = summary.SalesReturnsCount
		shift.CashDifference = in.ActualCash - summary.ExpectedCash
		shift.ClosedAt = &now
		shift.ClosedBy = &in.ActorID
		shift.CloseNotes = in.CloseNotes

		if err := model.Save(ctx, &shift); err != nil {
			return err
		}

		closed = &shift

		return nil
	})
	if err != nil {
		return nil, err
	}

	return closed, nil
}

// RecordCashMovement adds a cash in/out inside a shift.
func RecordCashMovement(ctx context.Context, shiftID, userID int64, kind string, amount int64, note *string) (*models.ShiftCashMovement, error) {
	if kind != "in" && kind != "out" {
		return nil, fmt.Errorf("jenis arus kas tidak valid")
	}

	shift, err := model.Find[models.CashierShift](ctx, shiftID)
	if err != nil {
		return nil, err
	}

	movement := models.ShiftCashMovement{
		TenantID:       shift.TenantID,
		CashierShiftID: shiftID,
		Type:           kind,
		Amount:         amount,
		Note:           note,
		UserID:         userID,
	}
	if err := model.Create(ctx, &movement); err != nil {
		return nil, err
	}

	return &movement, nil
}
