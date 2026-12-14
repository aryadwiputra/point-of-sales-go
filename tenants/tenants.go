package tenants

import (
	"context"
	"encoding/json"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type contextKey struct{}

// Tenant is the business account the current request acts for. Platform admin
// routes skip Resolve and act without one.
func Tenant(ctx context.Context) (models.Tenant, bool) {
	tenant, ok := ctx.Value(contextKey{}).(models.Tenant)

	return tenant, ok
}

// Resolve puts the logged-in user's active tenant into the request context so
// every query and handler downstream can read it with Tenant. The active
// tenant comes from the session ("tenant_id"); otherwise it falls back to the
// user's default membership or users.tenant_id.
func Resolve(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	tenant, err := resolveTenant(r, user)
	if err != nil || tenant == nil {
		return next(r)
	}

	return next(r.WithContext(context.WithValue(r.Context(), contextKey{}, *tenant)))
}

func resolveTenant(r *web.Request, user *models.User) (*models.Tenant, error) {
	if raw := r.Session().Get("tenant_id"); raw != nil {
		id := tenantIDFromSession(raw)
		if id != 0 {
			tenant, err := model.Find[models.Tenant](r, id)
			if err == nil && isMember(r, user.ID, tenant.ID) {
				return &tenant, nil
			}
		}
	}

	membership, err := model.Query[models.TenantMembership]().
		WhereEq("user_id", user.ID).
		WhereEq("is_default", true).
		First(r)
	if err == nil && membership.ID != 0 {
		tenant, err := model.Find[models.Tenant](r, membership.TenantID)
		if err == nil {
			return &tenant, nil
		}
	}

	if user.TenantID != nil {
		tenant, err := model.Find[models.Tenant](r, *user.TenantID)
		if err != nil {
			return nil, err
		}

		return &tenant, nil
	}

	return nil, nil
}

func isMember(r *web.Request, userID, tenantID int64) bool {
	membership, err := model.Query[models.TenantMembership]().
		WhereEq("user_id", userID).
		WhereEq("tenant_id", tenantID).
		First(r)

	return err == nil && membership.ID != 0
}

// tenantIDFromSession decodes a stored tenant id: values round-trip through
// JSON, so numbers come back as float64 (or json.Number) rather than int64.
func tenantIDFromSession(raw any) int64 {
	switch v := raw.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case json.Number:
		id, _ := v.Int64()

		return id
	case string:
		id, _ := strconv.ParseInt(v, 10, 64)

		return id
	}

	return 0
}

// ForUser lists the tenants the user belongs to, default membership first.
// The dashboard switcher and the shared memberships prop render them.
func ForUser(ctx context.Context, user *models.User) ([]models.TenantMembership, error) {
	return model.Query[models.TenantMembership]().
		WhereEq("user_id", user.ID).
		With("tenant").
		OrderByDesc("is_default").
		OrderBy("id").
		Get(ctx)
}

// SwitchFor records the chosen tenant in the session and updates the user's
// default membership so Resolve acts for it on the next request.
func SwitchFor(r *web.Request, user *models.User, tenant models.Tenant) error {
	r.Session().Put("tenant_id", tenant.ID)

	memberships, err := model.Query[models.TenantMembership]().
		WhereEq("user_id", user.ID).
		Get(r)
	if err != nil {
		return err
	}

	for _, membership := range memberships {
		isDefault := membership.TenantID == tenant.ID
		if membership.IsDefault == isDefault {
			continue
		}

		membership.IsDefault = isDefault
		if err := model.Save(r, &membership); err != nil {
			return err
		}
	}

	// A membership row may not exist yet (user predates memberships): create
	// it for the chosen tenant.
	found := false
	for _, membership := range memberships {
		if membership.TenantID == tenant.ID {
			found = true

			break
		}
	}
	if !found {
		if err := model.Create(r, &models.TenantMembership{
			TenantID:  tenant.ID,
			UserID:    user.ID,
			IsDefault: true,
		}); err != nil {
			return err
		}
	}

	if user.TenantID == nil || *user.TenantID != tenant.ID {
		user.TenantID = &tenant.ID
		if err := model.Save(r, user); err != nil {
			return err
		}
	}

	return nil
}
