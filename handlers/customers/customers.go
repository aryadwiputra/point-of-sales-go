package customers

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/tenants"
)

type StoreCustomer struct {
	Name    string  `json:"name"`
	NoTelp  *string `json:"no_telp"`
	Address *string `json:"address"`
}

func (f *StoreCustomer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

// Index is the tenant's customer list.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	customers, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Index", inertia.Props{"customers": customers})
}

// Store creates a customer.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	customer := models.Customer{
		TenantID: tenant.ID,
		Name:     form.Name,
		NoTelp:   form.NoTelp,
		Address:  form.Address,
	}
	if err := model.Create(r, &customer); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
