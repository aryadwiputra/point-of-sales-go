package members

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/tenants"
)

type UpgradeMember struct {
	CustomerID int64 `json:"customer_id"`
}

func (f *UpgradeMember) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CustomerID, rule.Required))
}

// Index lists the tenant's loyalty members.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	members, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("is_loyalty_member", true).
		OrderBy("loyalty_points desc").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Members/Index", inertia.Props{"members": members})
}

// Upgrade promotes a customer to member.
func Upgrade(r *web.Request) *web.Response {
	form, err := r.Validate[UpgradeMember]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	if _, err := actions.UpgradeMember(r, form.CustomerID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
