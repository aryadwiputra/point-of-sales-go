package salesreturns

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

// Index is the tenant's sales returns.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	returns, err := model.Query[models.SalesReturn]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("SalesReturns/Index", inertia.Props{"returns": returns})
}

// Show is one sales return with its items.
func Show(r *web.Request) *web.Response {
	return_, err := model.FromRoute[models.SalesReturn](r, "return")
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.SalesReturnItem]().
		WhereEq("sales_return_id", return_.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("SalesReturns/Show", inertia.Props{
		"return": return_,
		"items":  items,
	})
}

// Store drafts a sales return against a transaction.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	user := models.CurrentUser(r)

	lines := make([]actions.ReturnLine, 0, len(form.Items))
	for _, item := range form.Items {
		lines = append(lines, actions.ReturnLine{
			TransactionDetailID: item.TransactionDetailID,
			QtyReturn:           item.QtyReturn,
			ReturnReason:        item.ReturnReason,
			Restock:             item.Restock,
		})
	}

	doc, err := actions.CreateSalesReturn(r, actions.CreateReturnInput{
		TenantID:       tenant.ID,
		TransactionID:  form.TransactionID,
		WarehouseID:    form.WarehouseID,
		CustomerID:     form.CustomerID,
		CashierID:      &user.ID,
		CashierShiftID: form.CashierShiftID,
		ReturnType:     form.ReturnType,
		Notes:          form.Note,
		Lines:          lines,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("salesreturns.show", "return", doc.ID)
}

type StoreForm struct {
	TransactionID  int64      `json:"transaction_id"`
	WarehouseID    *int64     `json:"warehouse_id"`
	CustomerID     *int64     `json:"customer_id"`
	CashierShiftID *int64     `json:"cashier_shift_id"`
	ReturnType     string     `json:"return_type"`
	Note           *string    `json:"note"`
	Items          []ItemForm `json:"items"`
}

type ItemForm struct {
	TransactionDetailID int64  `json:"transaction_detail_id"`
	QtyReturn           int    `json:"qty_return"`
	ReturnReason        string `json:"return_reason"`
	Restock             bool   `json:"restock"`
}

// Complete finishes a draft return.
func Complete(r *web.Request) *web.Response {
	return_, err := model.FromRoute[models.SalesReturn](r, "return")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if _, err := actions.CompleteSalesReturn(r, actions.CompleteReturnInput{
		TenantID:      return_.TenantID,
		SalesReturnID: return_.ID,
		ActorID:       user.ID,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
