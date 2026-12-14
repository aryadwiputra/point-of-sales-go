package purchaseorders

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

// Index is the tenant's purchase orders.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	orders, err := model.Query[models.PurchaseOrder]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PurchaseOrders/Index", inertia.Props{"orders": orders})
}

// Show is one purchase order with its items.
func Show(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.PurchaseOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.PurchaseOrderItem]().
		WhereEq("purchase_order_id", order.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PurchaseOrders/Show", inertia.Props{
		"order": order,
		"items": items,
	})
}

// Place sends a draft order to the supplier.
func Place(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.PurchaseOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePurchaseOrders()); err != nil {
		return web.Fail(err)
	}

	if err := actions.PlacePurchaseOrder(r, order.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Cancel cancels a draft or ordered order.
func Cancel(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.PurchaseOrder](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePurchaseOrders()); err != nil {
		return web.Fail(err)
	}

	if err := actions.CancelPurchaseOrder(r, order.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
