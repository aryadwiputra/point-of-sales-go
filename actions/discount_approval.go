package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// NeedsDiscountApproval reports whether a transaction's manual discount
// crosses the tenant's thresholds: an absolute floor
// (discount_approval_threshold) or a percentage of the grand total
// (discount_approval_percent_threshold). Either threshold set to zero disables
// that check.
func NeedsDiscountApproval(ctx context.Context, transaction *models.Transaction) bool {
	if transaction.ManualDiscount <= 0 {
		return false
	}

	threshold := int64(GetSettingInt(ctx, transaction.TenantID, "discount_approval_threshold", 0))
	if threshold > 0 && transaction.ManualDiscount >= threshold {
		return true
	}

	percentThreshold := GetSettingInt(ctx, transaction.TenantID, "discount_approval_percent_threshold", 0)
	if percentThreshold > 0 && transaction.GrandTotal > 0 {
		percent := float64(transaction.ManualDiscount) / float64(transaction.GrandTotal) * 100
		if percent >= float64(percentThreshold) {
			return true
		}
	}

	return false
}

// ApproveDiscount resolves a pending approval. Approved stamps the
// transaction and records the response; Denied records the supervisor's note
// and clears the pending status so the cashier can re-checkout. Both write
// an audit entry.
func ApproveDiscount(ctx context.Context, transactionID, responderID int64, approved bool, notes string) (*models.Transaction, error) {
	transaction, err := model.Find[models.Transaction](ctx, transactionID)
	if err != nil {
		return nil, err
	}
	if transaction.DiscountApprovalStatus != "pending" {
		return &transaction, nil
	}

	now := date.Now(ctx)
	status := "approved"
	description := "Diskon ditolak"
	if approved {
		description = "Diskon disetujui"
	} else {
		status = "denied"
	}

	transaction.DiscountApprovalStatus = status
	if approved {
		transaction.DiscountApprovedBy = &responderID
		transaction.DiscountApprovedAt = &now
	}
	if err := model.Save(ctx, &transaction); err != nil {
		return nil, err
	}

	logs, err := model.Query[models.DiscountApprovalLog]().
		WhereEq("transaction_id", transactionID).
		WhereEq("status", "pending").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for i := range logs {
		logs[i].Status = status
		logs[i].RespondedBy = &responderID
		logs[i].RespondedAt = &now
		if notes != "" {
			logs[i].Notes = &notes
		}
		if err := model.Save(ctx, &logs[i]); err != nil {
			return nil, err
		}
	}

	if err := Audit(ctx, transaction.TenantID, &responderID, "discount_approval."+status, "transactions",
		new("Transaction"), &transaction.ID, description, nil,
		map[string]any{"manual_discount": transaction.ManualDiscount, "status": status}); err != nil {
		return nil, err
	}

	return &transaction, nil
}
