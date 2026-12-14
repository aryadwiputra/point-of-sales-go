package dine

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

// Index is the tenant's dine orders.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	orders, err := model.Query[models.DineOrder]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dine/Orders", inertia.Props{"orders": orders})
}

// Show is one dine order with its items.
func Show(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.DineOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.DineOrderItem]().
		WhereEq("dine_order_id", order.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dine/Show", inertia.Props{
		"order": order,
		"items": items,
	})
}

// Store submits a customer order from the QR menu (public route).
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SubmitForm]()
	if err != nil {
		return web.Fail(err)
	}

	table, err := model.FromRoute[models.DiningTable](r, "table")
	if err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	user := models.CurrentUser(r)
	cashierID := int64(0)
	if user != nil {
		cashierID = user.ID
	}

	order, err := actions.SubmitDineOrder(r, actions.DineOrderInput{
		TenantID:    tenant.ID,
		DineTableID: table.ID,
		CashierID:   cashierID,
		Notes:       form.Note,
		Items:       toItems(form.Items),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dine.show", "order", order.ID)
}

type SubmitForm struct {
	Note  *string      `json:"note"`
	Items []SubmitItem `json:"items"`
}

type SubmitItem struct {
	ProductID int64   `json:"product_id"`
	Qty       int     `json:"qty"`
	Note      *string `json:"note"`
}

func toItems(in []SubmitItem) []actions.DineOrderItemInput {
	out := make([]actions.DineOrderItemInput, len(in))
	for i, item := range in {
		out[i] = actions.DineOrderItemInput{
			ProductID: item.ProductID,
			Qty:       item.Qty,
			Note:      item.Note,
		}
	}

	return out
}

// Accept moves a submitted order to accepted: stock leaves.
func Accept(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.DineOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ProcessDineOrders()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if err := actions.AcceptDineOrder(r, order.ID, user.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Reject moves a submitted order to rejected.
func Reject(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.DineOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ProcessDineOrders()); err != nil {
		return web.Fail(err)
	}

	if err := actions.RejectDineOrder(r, order.ID, nil); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Settle turns an accepted dine order into a transaction.
func Settle(r *web.Request) *web.Response {
	form, err := r.Validate[SettleForm]()
	if err != nil {
		return web.Fail(err)
	}

	order, err := model.FromRoute[models.DineOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ProcessDineOrders()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	transaction, err := actions.SettleDineOrder(r, actions.SettleDineOrderInput{
		OrderID:       order.ID,
		CashierID:     user.ID,
		PaymentMethod: form.PaymentMethod,
		Tendered:      form.Tendered,
		Note:          form.Note,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("transactions.show", "transaction", transaction.ID)
}

type SettleForm struct {
	PaymentMethod string  `json:"payment_method"`
	Tendered      int64   `json:"tendered"`
	Note          *string `json:"note"`
}

// SettleBill settles one dine bill: every accepted order on the bill becomes
// one transaction.
func SettleBill(r *web.Request) *web.Response {
	form, err := r.Validate[SettleBillForm]()
	if err != nil {
		return web.Fail(err)
	}

	bill, err := model.FromRoute[models.DineBill](r, "bill")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ProcessDineOrders()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	transaction, err := actions.SettleDineBill(r, actions.SettleDineBillInput{
		BillID:         bill.ID,
		CashierID:      user.ID,
		CustomerID:     form.CustomerID,
		PaymentMethod:  form.PaymentMethod,
		Tendered:       form.Tendered,
		ManualDiscount: form.ManualDiscount,
		Note:           form.Note,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("transactions.show", "transaction", transaction.ID)
}

type SettleBillForm struct {
	CustomerID     *int64  `json:"customer_id"`
	PaymentMethod  string  `json:"payment_method"`
	Tendered       int64   `json:"tendered"`
	ManualDiscount int64   `json:"manual_discount"`
	Note           *string `json:"note"`
}

// CloseDineSession closes an open dine session.
func CloseSession(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.DineSession](r, "session")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ProcessDineOrders()); err != nil {
		return web.Fail(err)
	}

	if err := actions.CloseDineSession(r, session.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
