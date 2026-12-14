package audits

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/tenants"
)

// Index is the tenant's audit trail, newest first.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	logs, err := model.Query[models.AuditLog]().
		WhereEq("tenant_id", tenant.ID).
		With("user").
		OrderByDesc("id").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Audits/Index", inertia.Props{"logs": logs})
}
