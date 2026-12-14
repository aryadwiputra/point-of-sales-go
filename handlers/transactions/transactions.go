package transactions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/tenants"
)

// Index is the transaction history of the tenant.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	transactions, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("created_at").
		OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Transactions/Index", inertia.Props{"transactions": transactions})
}

// Show is one transaction with its details and tenders.
func Show(r *web.Request) *web.Response {
	transaction, err := model.FromRoute[models.Transaction](r, "transaction")
	if err != nil {
		return web.Fail(err)
	}

	details, err := model.Query[models.TransactionDetail]().
		WhereEq("transaction_id", transaction.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tenders, err := model.Query[models.TransactionTender]().
		WhereEq("transaction_id", transaction.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Transactions/Show", inertia.Props{
		"transaction": transaction,
		"details":     details,
		"tenders":     tenders,
	})
}
