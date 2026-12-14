package suppliers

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

type StoreSupplier struct {
	Name    string  `json:"name"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Address *string `json:"address"`
}

func (f *StoreSupplier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

// Index is the tenant's supplier list.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	suppliers, err := model.Query[models.Supplier]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Suppliers/Index", inertia.Props{"suppliers": suppliers})
}

// Store creates a supplier.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSupplier]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageSuppliers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	supplier := models.Supplier{
		TenantID: tenant.ID,
		Name:     form.Name,
		Phone:    form.Phone,
		Email:    form.Email,
		Address:  form.Address,
	}
	if err := model.Create(r, &supplier); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
