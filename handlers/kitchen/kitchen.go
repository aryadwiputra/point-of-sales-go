package kitchen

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

// Board is the kitchen display: open tickets with their items.
func Board(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	tickets, err := model.Query[models.KitchenTicket]().
		WhereEq("tenant_id", tenant.ID).
		Where("status", "in", []string{"open", "ready"}).
		OrderBy("placed_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Kitchen/Board", inertia.Props{"tickets": tickets})
}

// UpdateItem moves a ticket item through its status.
func UpdateItem(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		ItemID int64  `json:"item_id"`
		Status string `json:"status"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ProcessKitchen()); err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateItemStatus(r, form.ItemID, form.Status); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// ClearTicket closes a ready ticket.
func ClearTicket(r *web.Request) *web.Response {
	ticket, err := model.FromRoute[models.KitchenTicket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ProcessKitchen()); err != nil {
		return web.Fail(err)
	}

	if err := actions.ClearTicket(r, ticket.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
