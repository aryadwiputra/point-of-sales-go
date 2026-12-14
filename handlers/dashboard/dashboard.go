package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/tenants"
)

func Show(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	return inertia.Render("Dashboard", inertia.Props{
		"tenant": tenant,
		"user":   models.CurrentUser(r),
	})
}
