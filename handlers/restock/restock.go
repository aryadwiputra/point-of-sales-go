package restock

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/tenants"
)

// Suggest lists the restock suggestions of every active warehouse: low-stock
// products with the quantity that refills them to max stock.
func Suggest(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	warehouses, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	suggestions := map[string]any{}

	for _, warehouse := range warehouses {
		suggested, err := actions.LowStockProducts(r, warehouse.ID)
		if err != nil {
			return web.Fail(err)
		}

		suggestions[warehouse.Name] = suggested
	}

	return web.JSON(map[string]any{"data": suggestions})
}

type GenerateRestock struct {
	WarehouseID int64 `json:"warehouse_id"`
}

func (f *GenerateRestock) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.WarehouseID, rule.Required),
	)
}

// Generate creates a draft purchase order from one warehouse's restock
// suggestion.
func Generate(r *web.Request) *web.Response {
	form, err := r.Validate[GenerateRestock]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePurchaseOrders()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	user := models.CurrentUser(r)

	warehouse, err := model.Find[models.Warehouse](r, form.WarehouseID)
	if err != nil {
		return web.Fail(err)
	}
	if warehouse.TenantID != tenant.ID {
		return web.Abort(403)
	}

	suggested, err := actions.LowStockProducts(r, warehouse.ID)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]actions.RestockInput, 0, len(suggested))
	for _, product := range suggested {
		items = append(items, actions.RestockInput{
			ProductID:  product.Product.ID,
			QtyOrdered: product.QtyOrdered,
			UnitPrice:  product.Product.Cost,
		})
	}

	if len(items) == 0 {
		return web.Back().With("error", "Tidak ada produk yang perlu direstock.")
	}

	order, err := actions.GenerateRestockOrder(r, actions.RestockOrderInput{
		TenantID:    tenant.ID,
		WarehouseID: &warehouse.ID,
		CreatedBy:   &user.ID,
		Items:       items,
	})
	if err != nil {
		return web.Fail(err)
	}

	audit(r, tenant.ID, "restock.generated", fmt.Sprintf("Draft PO restock #%d dibuat dari saran restock.", order.ID), nil, order, order.ID)

	return web.Back().With("success", "Draft PO restock berhasil dibuat.")
}

func audit(r *web.Request, tenantID int64, event, description string, before, after any, id int64) {
	user := models.CurrentUser(r)

	var actorID *int64

	if user != nil {
		actorID = &user.ID
	}

	restockType := "Restock"
	_ = actions.Audit(r, tenantID, actorID, event, "restocks", &restockType, &id, description, before, after)
}
