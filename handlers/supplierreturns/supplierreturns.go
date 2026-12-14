package supplierreturns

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

// Index is the tenant's supplier returns.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	returns, err := model.Query[models.SupplierReturn]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("SupplierReturns/Index", inertia.Props{"returns": returns})
}

// Store returns goods to a supplier.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ReturnForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageSuppliers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	user := models.CurrentUser(r)

	lines := make([]actions.SupplierReturnLine, 0, len(form.Items))
	for _, item := range form.Items {
		lines = append(lines, actions.SupplierReturnLine{
			ProductID: item.ProductID,
			Qty:       item.Qty,
			UnitPrice: item.UnitPrice,
			Notes:     item.Note,
		})
	}

	if _, err := actions.ReturnGoods(r, actions.ReturnInput{
		TenantID:            tenant.ID,
		SupplierID:          form.SupplierID,
		SupplierReturnLines: lines,
		WarehouseID:         form.WarehouseID,
		PayableID:           form.PayableID,
		Notes:               form.Note,
		CreatedBy:           &user.ID,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type ReturnForm struct {
	SupplierID  *int64     `json:"supplier_id"`
	WarehouseID int64      `json:"warehouse_id"`
	PayableID   *int64     `json:"payable_id"`
	Note        *string    `json:"note"`
	Items       []ItemForm `json:"items"`
}

type ItemForm struct {
	ProductID int64   `json:"product_id"`
	Qty       int     `json:"qty"`
	UnitPrice int64   `json:"unit_price"`
	Note      *string `json:"note"`
}
