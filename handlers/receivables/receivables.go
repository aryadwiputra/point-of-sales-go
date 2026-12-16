package receivables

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

type PayReceivable struct {
	ReceivableID int64   `json:"receivable_id"`
	Amount       int64   `json:"amount"`
	Method       *string `json:"method"`
	Note         *string `json:"note"`
}

func (f *PayReceivable) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
	)
}

// Index is the tenant's receivable list.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	receivables, err := model.Query[models.Receivable]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Receivables/Index", inertia.Props{"receivables": receivables})
}

// Show is one receivable with its payments.
func Show(r *web.Request) *web.Response {
	receivable, err := model.FromRoute[models.Receivable](r, "receivable")
	if err != nil {
		return web.Fail(err)
	}

	payments, err := model.Query[models.ReceivablePayment]().
		WhereEq("receivable_id", receivable.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Receivables/Show", inertia.Props{
		"receivable": receivable,
		"payments":   payments,
	})
}

// Pay records a payment against a receivable. Payments above the tenant's
// approval threshold stay pending.
func Pay(r *web.Request) *web.Response {
	form, err := r.Validate[PayReceivable]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.PayReceivables()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	user := models.CurrentUser(r)

	threshold := int64(actions.GetSettingInt(r, tenant.ID, "receivable_payment_approval_threshold", 0))

	_, err = actions.PayReceivable(r, form.ReceivableID, user.ID, form.Amount, form.Method, form.Note, threshold)
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Approve approves a pending payment.
func Approve(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.ReceivablePayment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if err := actions.ApproveReceivablePayment(r, payment.ID, user.ID, nil); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Deny denies a pending payment.
func Deny(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.ReceivablePayment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DenyReceivablePayment(r, payment.ID, nil); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Aging summarizes the tenant's receivables per aging bucket, plus the
// collection rate and the top debtors (the Go port of the aging endpoint).
func Aging(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	summary, err := actions.ReceivablesAging(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	rate, err := actions.ReceivableCollectionRate(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	debtors, err := actions.TopDebtors(r, tenant.ID, 10)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data": map[string]any{
			"aging_summary":   summary,
			"collection_rate": rate,
			"top_debtors":     debtors,
		},
	})
}
