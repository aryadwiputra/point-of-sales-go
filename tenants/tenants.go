package tenants

import (
	"context"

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

// Resolve puts the logged-in user's tenant into the request context so every
// query and handler downstream can read it with Tenant.
func Resolve(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.TenantID == nil {
		return next(r)
	}

	tenant, err := model.Find[models.Tenant](r, *user.TenantID)
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(context.WithValue(r.Context(), contextKey{}, tenant)))
}
