package vouchers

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

type IssueVoucher struct {
	CustomerID    int64  `json:"customer_id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	DiscountType  string `json:"discount_type"`
	DiscountValue int64  `json:"discount_value"`
	MinimumOrder  int64  `json:"minimum_order"`
}

func (f *IssueVoucher) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerID, rule.Required),
		rule.Field(&f.Code, rule.Required, rule.Max(50)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.DiscountType, rule.Required),
	)
}

// Index lists the tenant's vouchers.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	vouchers, err := model.Query[models.CustomerVoucher]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Vouchers/Index", inertia.Props{"vouchers": vouchers})
}

// Issue creates a voucher for a customer.
func Issue(r *web.Request) *web.Response {
	form, err := r.Validate[IssueVoucher]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	if _, err := issueVoucher(r, &form); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func issueVoucher(r *web.Request, form *IssueVoucher) (models.CustomerVoucher, error) {
	tenant, _ := tenants.Tenant(r)

	voucher := models.CustomerVoucher{
		TenantID:      tenant.ID,
		CustomerID:    form.CustomerID,
		Code:          form.Code,
		Name:          form.Name,
		DiscountType:  form.DiscountType,
		DiscountValue: form.DiscountValue,
		MinimumOrder:  form.MinimumOrder,
		IsActive:      true,
	}

	if err := model.Create(r, &voucher); err != nil {
		return models.CustomerVoucher{}, err
	}

	return voucher, nil
}
