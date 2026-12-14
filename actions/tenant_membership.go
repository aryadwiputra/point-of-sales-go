package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// AddMember puts a user into a tenant: finds the user by email (creating a
// tenant-less account when missing), then attaches the membership. Returns
// the membership; an existing membership is left untouched.
func AddMember(ctx context.Context, tenantID int64, email, role string, actorID *int64) (*models.TenantMembership, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		created := models.User{Name: email, Email: email, Role: role}
		if err := model.Create(ctx, &created); err != nil {
			return nil, err
		}

		user = created
	}

	existing, err := model.Query[models.TenantMembership]().
		WhereEq("tenant_id", tenantID).
		WhereEq("user_id", user.ID).
		First(ctx)
	if err == nil && existing.ID != 0 {
		return &existing, nil
	}

	membership := models.TenantMembership{
		TenantID: tenantID,
		UserID:   user.ID,
	}
	if err := model.Create(ctx, &membership); err != nil {
		return nil, err
	}

	if err := Audit(ctx, tenantID, actorID, "membership", "platform",
		new("TenantMembership"), &membership.ID, "Member ditambahkan ke tenant", nil,
		map[string]any{"user_id": user.ID, "email": user.Email}); err != nil {
		return nil, err
	}

	return &membership, nil
}
