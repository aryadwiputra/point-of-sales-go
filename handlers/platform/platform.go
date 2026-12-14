package platform

import (
	"go.laravel.com/auth"

	"app/actions"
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

// AddMember puts an existing or new user into a tenant as a member.
func AddMember(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewPlatformAdmin()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AddMemberForm]()
	if err != nil {
		return web.Fail(err)
	}

	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	role := form.Role
	if role == "" {
		role = "member"
	}

	user := models.CurrentUser(r)

	if _, err := actions.AddMember(r, tenant.ID, form.Email, role, &user.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type AddMemberForm struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}
