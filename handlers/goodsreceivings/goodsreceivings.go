package goodsreceivings

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/tenants"
)

// Index is the tenant's goods receivings.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	receivings, err := model.Query[models.GoodsReceiving]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("GoodsReceivings/Index", inertia.Props{"receivings": receivings})
}

// Show is one goods receiving with its items.
func Show(r *web.Request) *web.Response {
	receiving, err := model.FromRoute[models.GoodsReceiving](r, "receiving")
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.GoodsReceivingItem]().
		WhereEq("goods_receiving_id", receiving.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("GoodsReceivings/Show", inertia.Props{
		"receiving": receiving,
		"items":     items,
	})
}

// Store records a delivery against a purchase order.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ReceiveForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ReceiveGoods()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	receiving, err := actions.ReceiveGoods(r, actions.ReceiveInput{
		PurchaseOrderID: form.PurchaseOrderID,
		Notes:           form.Note,
		ReceivedBy:      &user.ID,
		Items:           toItems(form.Items),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("goodsreceivings.show", "receiving", receiving.ID)
}

type ReceiveForm struct {
	PurchaseOrderID int64         `json:"purchase_order_id"`
	Note            *string       `json:"note"`
	Items           []ReceiveItem `json:"items"`
}

type ReceiveItem struct {
	PurchaseOrderItemID int64   `json:"purchase_order_item_id"`
	QtyReceived         int     `json:"qty_received"`
	BatchNumber         string  `json:"batch_number"`
	ExpiredAt           *string `json:"expired_at"`
	Note                *string `json:"note"`
}

func toItems(in []ReceiveItem) []actions.ReceiveItemInput {
	out := make([]actions.ReceiveItemInput, len(in))
	for i, item := range in {
		var expiredAt *time.Time
		if item.ExpiredAt != nil && *item.ExpiredAt != "" {
			if parsed, err := time.Parse("2006-01-02", *item.ExpiredAt); err == nil {
				expiredAt = &parsed
			}
		}

		out[i] = actions.ReceiveItemInput{
			PurchaseOrderItemID: item.PurchaseOrderItemID,
			QtyReceived:         item.QtyReceived,
			BatchNumber:         item.BatchNumber,
			ExpiredAt:           expiredAt,
			Notes:               item.Note,
		}
	}

	return out
}
