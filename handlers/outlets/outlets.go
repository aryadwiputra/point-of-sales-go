package outlets

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/tenants"
)

type StoreOutlet struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	Address        *string `json:"address"`
	Phone          *string `json:"phone"`
	Email          *string `json:"email"`
	IsSalesEnabled *bool   `json:"is_sales_enabled"`
	WarehouseCode  string  `json:"warehouse_code"`
	WarehouseName  string  `json:"warehouse_name"`
}

func (f *StoreOutlet) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.Regex(`^[A-Za-z0-9_-]+$`)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Address, rule.Max(500)),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Email, rule.Max(255), rule.Email),
		rule.Field(&f.WarehouseCode, rule.Required, rule.Max(20), rule.Regex(`^[A-Za-z0-9_-]+$`)),
		rule.Field(&f.WarehouseName, rule.Required, rule.Max(100)),
	)
}

type UpdateOutlet struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	Address        *string `json:"address"`
	Phone          *string `json:"phone"`
	Email          *string `json:"email"`
	IsActive       *bool   `json:"is_active"`
	IsSalesEnabled *bool   `json:"is_sales_enabled"`
}

func (f *UpdateOutlet) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(20), rule.Regex(`^[A-Za-z0-9_-]+$`)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Address, rule.Max(500)),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Email, rule.Max(255), rule.Email),
	)
}

// Index lists the tenant's outlets.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	outlets, err := model.Query[models.Outlet]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Outlets/Index", inertia.Props{"outlets": outlets})
}

// Store creates an outlet with its primary warehouse and links every tenant
// product into the new warehouse at zero stock, attaching the acting user to
// the outlet as its default — the port of CreateOutletAction.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreOutlet]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOutlets()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	user := models.CurrentUser(r)

	code := strings.ToUpper(form.Code)
	warehouseCode := strings.ToUpper(form.WarehouseCode)
	isSales := form.IsSalesEnabled == nil || *form.IsSalesEnabled

	taken, err := codeTaken(r.Context(), tenant.ID, code, 0)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Fail(fmt.Errorf("kode outlet %s sudah dipakai", code))
	}

	taken, err = warehouseCodeTaken(r.Context(), tenant.ID, warehouseCode)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Fail(fmt.Errorf("kode gudang %s sudah dipakai", warehouseCode))
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		outlet := models.Outlet{
			TenantID:       tenant.ID,
			Code:           code,
			Name:           form.Name,
			IsActive:       true,
			IsSalesEnabled: isSales,
			Address:        form.Address,
			Phone:          form.Phone,
			Email:          form.Email,
		}
		if err := model.Create(ctx, &outlet); err != nil {
			return err
		}

		warehouseType := "warehouse"
		if outlet.IsSalesEnabled {
			warehouseType = "branch"
		}
		warehouse := models.Warehouse{
			TenantID:  tenant.ID,
			OutletID:  outlet.ID,
			Code:      warehouseCode,
			Name:      form.WarehouseName,
			Type:      warehouseType,
			Address:   outlet.Address,
			Phone:     outlet.Phone,
			IsActive:  true,
			SortOrder: 0,
		}
		if err := model.Create(ctx, &warehouse); err != nil {
			return err
		}

		if err := linkProducts(ctx, tenant.ID, warehouse.ID); err != nil {
			return err
		}

		return model.AttachWith(ctx, user, "outlets", map[int64]db.Values{
			outlet.ID: {"is_default": true},
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Outlet berhasil dibuat.")
}

// Update changes an outlet's identity and flags. PUSAT always ends up without
// sales, and deactivating the outlet or its sales needs every shift closed.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateOutlet]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageOutlets()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	outlet, err := model.Query[models.Outlet]().WhereEq("tenant_id", tenant.ID).FromRoute(r, "outlet")
	if err != nil {
		return web.Fail(err)
	}

	code := strings.ToUpper(form.Code)
	isActive := form.IsActive == nil || *form.IsActive
	isSales := form.IsSalesEnabled == nil || *form.IsSalesEnabled
	if code == "PUSAT" {
		isSales = false
	}

	taken, err := codeTaken(r.Context(), tenant.ID, code, outlet.ID)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Fail(fmt.Errorf("kode outlet %s sudah dipakai", code))
	}

	warehouseIDs := warehouseIDsOf(r, outlet.ID)
	if (!isActive || !isSales) && hasOpenShift(r.Context(), warehouseIDs) {
		return web.Back().With("error", "Tutup semua shift aktif sebelum menonaktifkan outlet atau penjualan.")
	}

	outlet.Code = code
	outlet.Name = form.Name
	outlet.IsActive = isActive
	outlet.IsSalesEnabled = isSales
	outlet.Address = form.Address
	outlet.Phone = form.Phone
	outlet.Email = form.Email
	if err := model.Save(r, &outlet); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Outlet berhasil diperbarui.")
}

// Destroy removes an outlet that has never operated: PUSAT and outlets with
// shifts or transactions stay, to be deactivated instead.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageOutlets()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	outlet, err := model.Query[models.Outlet]().WhereEq("tenant_id", tenant.ID).FromRoute(r, "outlet")
	if err != nil {
		return web.Fail(err)
	}

	if outlet.Code == "PUSAT" {
		return web.Back().With("error", "Outlet PUSAT tidak bisa dihapus. Nonaktifkan outlet sebagai gantinya.")
	}
	if hasOperationalHistory(r.Context(), warehouseIDsOf(r, outlet.ID)) {
		return web.Back().With("error", "Outlet yang sudah digunakan tidak dapat dihapus. Nonaktifkan outlet sebagai gantinya.")
	}

	if err := model.Delete(r, &outlet); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Outlet berhasil dihapus.")
}

func codeTaken(ctx context.Context, tenantID int64, code string, excludeID int64) (bool, error) {
	query := model.Query[models.Outlet]().
		WhereEq("tenant_id", tenantID).
		WhereEq("code", code)
	if excludeID != 0 {
		query = query.WhereNe("id", excludeID)
	}

	return query.Exists(ctx)
}

func warehouseCodeTaken(ctx context.Context, tenantID int64, code string) (bool, error) {
	return model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenantID).
		WhereEq("code", code).
		Exists(ctx)
}

// linkProducts creates a zero-stock product_warehouse row for every tenant
// product in the warehouse, mirroring the PHP pivot sync.
func linkProducts(ctx context.Context, tenantID, warehouseID int64) error {
	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenantID).
		Get(ctx)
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
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}

	return nil
}

func warehouseIDsOf(r *web.Request, outletID int64) []int64 {
	warehouses, err := model.Query[models.Warehouse]().
		WhereEq("outlet_id", outletID).
		Get(r)
	if err != nil {
		return nil
	}

	ids := make([]int64, len(warehouses))
	for i := range warehouses {
		ids[i] = warehouses[i].ID
	}

	return ids
}

func hasOpenShift(ctx context.Context, warehouseIDs []int64) bool {
	if len(warehouseIDs) == 0 {
		return false
	}

	open, err := model.Query[models.CashierShift]().
		WhereIn("warehouse_id", warehouseIDs).
		WhereEq("status", "open").
		Exists(ctx)

	return err == nil && open
}

func hasOperationalHistory(ctx context.Context, warehouseIDs []int64) bool {
	if len(warehouseIDs) == 0 {
		return false
	}

	shifts, err := model.Query[models.CashierShift]().
		WhereIn("warehouse_id", warehouseIDs).
		Exists(ctx)
	if err == nil && shifts {
		return true
	}

	transactions, err := model.Query[models.Transaction]().
		WhereIn("warehouse_id", warehouseIDs).
		Exists(ctx)

	return err == nil && transactions
}
