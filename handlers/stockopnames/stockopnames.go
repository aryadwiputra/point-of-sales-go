package stockopnames

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenants"
)

// Index is the tenant's stock opname sessions.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	opnames, err := model.Query[models.StockOpname]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StockOpnames/Index", inertia.Props{"opnames": opnames})
}

// Show is one opname session with its counted items.
func Show(r *web.Request) *web.Response {
	opname, err := model.FromRoute[models.StockOpname](r, "opname")
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.StockOpnameItem]().
		WhereEq("stock_opname_id", opname.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", opname.TenantID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StockOpnames/Show", inertia.Props{
		"opname":   opname,
		"items":    items,
		"products": products,
	})
}

// Store creates a draft opname session for a warehouse.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		WarehouseID int64 `json:"warehouse_id"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	user := models.CurrentUser(r)

	opname, err := actions.CreateOpname(r, tenant.ID, form.WarehouseID, user.ID, nil)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("stockopnames.show", "opname", opname.ID)
}

// AddItem counts one product into a draft session.
func AddItem(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		OpnameID  int64 `json:"opname_id"`
		ProductID int64 `json:"product_id"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	opname, err := model.Find[models.StockOpname](r, form.OpnameID)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.AddOpnameItem(r, opname.ID, form.ProductID, *opname.WarehouseID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// SetStock records the counted quantity of an item.
func SetStock(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		ItemID        int64  `json:"item_id"`
		PhysicalStock int    `json:"physical_stock"`
		Reason        string `json:"reason"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	var reason *string
	if form.Reason != "" {
		reason = &form.Reason
	}

	if err := actions.SetPhysicalStock(r, form.ItemID, form.PhysicalStock, reason); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Finalize applies the counted adjustments and closes the session.
func Finalize(r *web.Request) *web.Response {
	opname, err := model.FromRoute[models.StockOpname](r, "opname")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if err := actions.FinalizeOpname(r, opname.ID, user.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
