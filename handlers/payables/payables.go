package payables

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

type PayPayable struct {
	PayableID int64   `json:"payable_id"`
	Amount    int64   `json:"amount"`
	Method    *string `json:"method"`
	Note      *string `json:"note"`
}

func (f *PayPayable) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
	)
}

// Index is the tenant's payable list.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	payables, err := model.Query[models.Payable]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Payables/Index", inertia.Props{"payables": payables})
}

// Show is one payable with its payments.
func Show(r *web.Request) *web.Response {
	payable, err := model.FromRoute[models.Payable](r, "payable")
	if err != nil {
		return web.Fail(err)
	}

	payments, err := model.Query[models.PayablePayment]().
		WhereEq("payable_id", payable.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Payables/Show", inertia.Props{
		"payable":  payable,
		"payments": payments,
	})
}

// Pay records a payment against a payable.
func Pay(r *web.Request) *web.Response {
	form, err := r.Validate[PayPayable]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.PayPayables()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	_, err = actions.PayPayable(r, form.PayableID, user.ID, form.Amount, form.Method, form.Note)
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
