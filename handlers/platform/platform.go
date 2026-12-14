package platform

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Tenants is the platform admin's tenant list, cross-tenant by design.
func Tenants(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewPlatformAdmin()); err != nil {
		return web.Fail(err)
	}

	tenants, err := model.Query[models.Tenant]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Platform/Tenants", inertia.Props{"tenants": tenants})
}
