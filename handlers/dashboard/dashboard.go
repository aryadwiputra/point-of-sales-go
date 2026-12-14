package dashboard

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/tenants"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tenant, _ := tenants.Tenant(r)

	memberships, err := tenants.ForUser(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"tenant":      tenant,
		"user":        user,
		"memberships": memberships,
	})
}

// SwitchTenant acts as the chosen tenant from the dashboard switcher.
func SwitchTenant(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(403)
	}

	tenantID, err := strconv.ParseInt(r.PathValue("tenant"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}

	tenant, err := model.Find[models.Tenant](r, tenantID)
	if err != nil {
		return web.Fail(err)
	}

	if err := tenants.SwitchFor(r, user, tenant); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
