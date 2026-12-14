package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// IssueCredit adds store credit to a customer.
func IssueCredit(ctx context.Context, tenantID, customerID int64, amount int64, notes *string, actorID *int64) (*models.CustomerCredit, error) {
	credit := models.CustomerCredit{
		TenantID:   tenantID,
		CustomerID: customerID,
		Amount:     amount,
		Balance:    amount,
		Notes:      notes,
	}
	if err := model.Create(ctx, &credit); err != nil {
		return nil, err
	}

	if err := Audit(ctx, tenantID, actorID, "credit", "credits",
		new("CustomerCredit"), &credit.ID, "Kredit pelanggan diterbitkan", nil,
		map[string]any{"amount": amount}); err != nil {
		return nil, err
	}

	return &credit, nil
}

// RedeemCredit draws store credit down against a purchase, oldest credit
// first. It returns the amount redeemed (capped at the total balance).
func RedeemCredit(ctx context.Context, customerID int64, amount int64) (int64, error) {
	credits, err := model.Query[models.CustomerCredit]().
		WhereEq("customer_id", customerID).
		Where("balance", ">", 0).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return 0, err
	}

	redeemed := int64(0)

	for _, credit := range credits {
		if redeemed >= amount {
			break
		}

		draw := min(amount-redeemed, credit.Balance)
		credit.Balance -= draw
		if err := model.Save(ctx, &credit); err != nil {
			return 0, err
		}

		redeemed += draw
	}

	return redeemed, nil
}
