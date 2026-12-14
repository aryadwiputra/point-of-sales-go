package discountapprovals

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/tenants"
)

// Index is the supervisor's approval queue: transactions waiting for a
// decision on their manual discount, newest first.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	transactions, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("discount_approval_status", "pending").
		With("cashier", "customer").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("DiscountApprovals/Index", inertia.Props{"transactions": transactions})
}

// Approve accepts the discount: the transaction is stamped and the pending
// log recorded.
func Approve(r *web.Request) *web.Response {
	transaction, err := model.FromRoute[models.Transaction](r, "transaction")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ApproveDiscount()); err != nil {
		return web.Fail(err)
	}

	_, err = actions.ApproveDiscount(r, transaction.ID, models.CurrentUser(r).ID, true, "")
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Deny rejects the discount; the note explains why to the cashier.
func Deny(r *web.Request) *web.Response {
	transaction, err := model.FromRoute[models.Transaction](r, "transaction")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ApproveDiscount()); err != nil {
		return web.Fail(err)
	}

	_, err = actions.ApproveDiscount(r, transaction.ID, models.CurrentUser(r).ID, false, "")
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
