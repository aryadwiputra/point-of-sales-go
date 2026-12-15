package warehouses

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/tenants"
)

type warehouseForm struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	OutletID  int64   `json:"outlet_id"`
	Address   *string `json:"address"`
	Phone     *string `json:"phone"`
	IsActive  *bool   `json:"is_active"`
	SortOrder int64   `json:"sort_order"`
}

func (f *warehouseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Type, rule.Required, rule.In("main", "branch", "warehouse")),
		rule.Field(&f.OutletID, rule.Required),
		rule.Field(&f.Address, rule.Max(500)),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

// Index lists the tenant's warehouses ordered by sort_order.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	warehouses, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Warehouses/Index", inertia.Props{"warehouses": warehouses})
}

// Store creates a warehouse under one of the tenant's outlets and links every
// tenant product into it at zero stock.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[warehouseForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOutlets()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	outlet, err := model.Find[models.Outlet](r, form.OutletID)
	if err != nil || outlet.TenantID != tenant.ID {
		return web.Fail(fmt.Errorf("outlet tidak ditemukan"))
	}

	taken, err := codeTaken(r.Context(), tenant.ID, form.Code, 0)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Fail(fmt.Errorf("kode gudang %s sudah dipakai", form.Code))
	}

	isActive := form.IsActive == nil || *form.IsActive
	warehouse := models.Warehouse{
		TenantID:  tenant.ID,
		OutletID:  outlet.ID,
		Code:      form.Code,
		Name:      form.Name,
		Type:      form.Type,
		Address:   form.Address,
		Phone:     form.Phone,
		IsActive:  isActive,
		SortOrder: form.SortOrder,
	}
	if err := model.Create(r, &warehouse); err != nil {
		return web.Fail(err)
	}

	if err := linkProducts(r, tenant.ID, warehouse.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Gudang berhasil ditambahkan.")
}

// Update changes a warehouse. Deactivating it needs every shift closed.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[warehouseForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOutlets()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	warehouse, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "warehouse")
	if err != nil {
		return web.Fail(err)
	}

	taken, err := codeTaken(r.Context(), tenant.ID, form.Code, warehouse.ID)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Fail(fmt.Errorf("kode gudang %s sudah dipakai", form.Code))
	}

	isActive := form.IsActive == nil || *form.IsActive
	if !isActive {
		open, err := openShift(r, warehouse.ID)
		if err != nil {
			return web.Fail(err)
		}
		if open {
			return web.Back().With("error", "Tutup shift aktif sebelum menonaktifkan gudang.")
		}
	}

	outlet, err := model.Find[models.Outlet](r, form.OutletID)
	if err != nil || outlet.TenantID != tenant.ID {
		return web.Fail(fmt.Errorf("outlet tidak ditemukan"))
	}

	warehouse.Code = form.Code
	warehouse.Name = form.Name
	warehouse.Type = form.Type
	warehouse.OutletID = outlet.ID
	warehouse.Address = form.Address
	warehouse.Phone = form.Phone
	warehouse.IsActive = isActive
	warehouse.SortOrder = form.SortOrder
	if err := model.Save(r, &warehouse); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Gudang berhasil diperbarui.")
}

// Destroy removes a warehouse that still has no stock rows: the main
// warehouse and warehouses with product stock or movements stay, to be
// deactivated instead.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageOutlets()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	warehouse, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "warehouse")
	if err != nil {
		return web.Fail(err)
	}

	if warehouse.Type == "main" {
		return web.Back().With("error", "Gudang utama tidak bisa dihapus.")
	}

	rows, err := model.Query[models.ProductWarehouse]().
		WhereEq("warehouse_id", warehouse.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(rows) > 0 {
		return web.Back().With("error", "Gudang masih memiliki stok. Pindahkan stok terlebih dahulu.")
	}

	movements, err := model.Query[models.StockMutation]().
		WhereEq("warehouse_id", warehouse.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if movements {
		return web.Back().With("error", "Gudang yang memiliki histori operasional tidak bisa dihapus. Nonaktifkan gudang sebagai gantinya.")
	}

	if err := model.Delete(r, &warehouse); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Gudang berhasil dihapus.")
}

func codeTaken(ctx context.Context, tenantID int64, code string, excludeID int64) (bool, error) {
	query := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenantID).
		WhereEq("code", code)
	if excludeID != 0 {
		query = query.WhereNe("id", excludeID)
	}

	return query.Exists(ctx)
}

func linkProducts(r *web.Request, tenantID, warehouseID int64) error {
	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenantID).
		Get(r)
	if err != nil {
		return err
	}

	for i := range products {
		row := models.ProductWarehouse{
			TenantID:    tenantID,
			ProductID:   products[i].ID,
			WarehouseID: warehouseID,
			Stock:       0,
		}
		if err := model.Create(r, &row); err != nil {
			return err
		}
	}

	return nil
}

func openShift(r *web.Request, warehouseID int64) (bool, error) {
	return model.Query[models.CashierShift]().
		WhereEq("warehouse_id", warehouseID).
		WhereEq("status", "open").
		Exists(r)
}
