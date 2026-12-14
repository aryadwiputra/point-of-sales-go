package credits

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/tenants"

	"go.laravel.com/auth"
)

// Index is the tenant's issued store credits.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	credits, err := model.Query[models.CustomerCredit]().
		WhereEq("tenant_id", tenant.ID).
		With("customer").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Credits/Index", inertia.Props{"credits": credits})
}

// Issue adds store credit to a customer.
func Issue(r *web.Request) *web.Response {
	form, err := r.Validate[IssueForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	user := models.CurrentUser(r)

	if _, err := actions.IssueCredit(r, tenant.ID, form.CustomerID, form.Amount, form.Note, &user.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type IssueForm struct {
	CustomerID int64   `json:"customer_id"`
	Amount     int64   `json:"amount"`
	Note       *string `json:"note"`
}
