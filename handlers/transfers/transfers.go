package transfers

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenants"
)

// Index is the tenant's stock transfers.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	transfers, err := model.Query[models.StockTransfer]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	warehouses, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StockTransfers/Index", inertia.Props{
		"transfers":  transfers,
		"warehouses": warehouses,
	})
}

// Show is one transfer with its items and warehouse codes.
func Show(r *web.Request) *web.Response {
	transfer, err := model.FromRoute[models.StockTransfer](r, "transfer")
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.StockTransferItem]().
		WhereEq("stock_transfer_id", transfer.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StockTransfers/Show", inertia.Props{
		"transfer": transfer,
		"items":    items,
	})
}

// Store creates a draft transfer between two warehouses.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTransfer]()
	if err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	user := models.CurrentUser(r)

	if err := actions.TransferStock(r, actions.TransferInput{
		TenantID:               tenant.ID,
		SourceWarehouseID:      form.SourceWarehouseID,
		DestinationWarehouseID: form.DestinationWarehouseID,
		Notes:                  form.Note,
		CreatedBy:              &user.ID,
		Items:                  toItems(form.Items),
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type StoreTransfer struct {
	SourceWarehouseID      int64          `json:"source_warehouse_id"`
	DestinationWarehouseID int64          `json:"destination_warehouse_id"`
	Note                   *string        `json:"note"`
	Items                  []TransferItem `json:"items"`
}

type TransferItem struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}

func toItems(in []TransferItem) []actions.TransferItem {
	out := make([]actions.TransferItem, len(in))
	for i, item := range in {
		out[i] = actions.TransferItem{ProductID: item.ProductID, Qty: item.Qty}
	}

	return out
}

// Send moves a draft transfer to in_transit.
func Send(r *web.Request) *web.Response {
	transfer, err := model.FromRoute[models.StockTransfer](r, "transfer")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if err := actions.SendTransfer(r, transfer.ID, user.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Receive completes an in_transit transfer.
func Receive(r *web.Request) *web.Response {
	transfer, err := model.FromRoute[models.StockTransfer](r, "transfer")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if err := actions.ReceiveTransfer(r, transfer.ID, user.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Cancel cancels a draft or in_transit transfer.
func Cancel(r *web.Request) *web.Response {
	transfer, err := model.FromRoute[models.StockTransfer](r, "transfer")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if err := actions.CancelTransfer(r, transfer.ID, user.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
