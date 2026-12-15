package dineareas

import (
	"go.laravel.com/str"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/tenants"
)

// TableForm is the dine table create/edit form.
type TableForm struct {
	DineAreaID *int64  `json:"dine_area_id"`
	Name       string  `json:"name"`
	Capacity   *int    `json:"capacity"`
	PosX       *int    `json:"pos_x"`
	PosY       *int    `json:"pos_y"`
	Shape      *string `json:"shape"`
	SortOrder  *int    `json:"sort_order"`
	IsActive   bool    `json:"is_active"`
}

func (f *TableForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Capacity, rule.Min(1)),
		rule.Field(&f.PosX, rule.Min(0), rule.Max(24)),
		rule.Field(&f.PosY, rule.Min(0), rule.Max(14)),
		rule.Field(&f.Shape, rule.In("circle", "square")),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

// IndexTables is the tenant's dine tables with their areas.
func IndexTables(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	tables, err := model.Query[models.DiningTable]().
		WhereEq("tenant_id", tenant.ID).
		With("area").
		OrderBy("dine_area_id").
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	areas, err := model.Query[models.DineArea]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("DineIn/Tables/Index", inertia.Props{
		"tables": tables,
		"areas":  areas,
	})
}

// StoreTable creates a dine table with its QR token. The area, when given,
// must belong to the tenant.
func StoreTable(r *web.Request) *web.Response {
	form, err := r.Validate[TableForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageDineAreas()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	areaID, err := formAreaID(r, tenant.ID, form.DineAreaID)
	if err != nil {
		return web.Fail(err)
	}

	table := models.DiningTable{
		TenantID:   tenant.ID,
		DineAreaID: areaID,
		Name:       form.Name,
		Token:      str.Random(16),
		Capacity:   2,
		Shape:      "square",
		IsActive:   form.IsActive,
	}
	if form.Capacity != nil {
		table.Capacity = *form.Capacity
	}
	if form.PosX != nil {
		table.PosX = *form.PosX
	}
	if form.PosY != nil {
		table.PosY = *form.PosY
	}
	if form.Shape != nil {
		table.Shape = *form.Shape
	}
	if form.SortOrder != nil {
		table.SortOrder = *form.SortOrder
	}
	if err := model.Create(r, &table); err != nil {
		return web.Fail(err)
	}

	auditTable(r, tenant.ID, "dine_table.created", "Meja berhasil ditambahkan.", nil, &table)

	return web.Back().With("success", "Meja berhasil ditambahkan.")
}

// UpdateTable edits a dine table. Its token stays as generated on store.
func UpdateTable(r *web.Request) *web.Response {
	form, err := r.Validate[TableForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageDineAreas()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	table, err := model.Query[models.DiningTable]().WhereEq("tenant_id", tenant.ID).FromRoute(r, "table")
	if err != nil {
		return web.Fail(err)
	}

	areaID, err := formAreaID(r, tenant.ID, form.DineAreaID)
	if err != nil {
		return web.Fail(err)
	}

	before := table

	table.DineAreaID = areaID
	table.Name = form.Name
	table.IsActive = form.IsActive
	if form.Capacity != nil {
		table.Capacity = *form.Capacity
	}
	if form.PosX != nil {
		table.PosX = *form.PosX
	}
	if form.PosY != nil {
		table.PosY = *form.PosY
	}
	if form.Shape != nil {
		table.Shape = *form.Shape
	}
	if form.SortOrder != nil {
		table.SortOrder = *form.SortOrder
	}
	if err := model.Save(r, &table); err != nil {
		return web.Fail(err)
	}

	auditTable(r, tenant.ID, "dine_table.updated", "Meja berhasil diperbarui.", &before, &table)

	return web.Back().With("success", "Meja berhasil diperbarui.")
}

// DestroyTable deletes a table unless dine sessions already used it.
func DestroyTable(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageDineAreas()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	table, err := model.Query[models.DiningTable]().WhereEq("tenant_id", tenant.ID).FromRoute(r, "table")
	if err != nil {
		return web.Fail(err)
	}

	sessions, err := model.Query[models.DineSession]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("dine_table_id", table.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if sessions > 0 {
		return web.Back().With("error", "Meja memiliki riwayat sesi dan tidak dapat dihapus.")
	}

	if err := model.Delete(r, &table); err != nil {
		return web.Fail(err)
	}

	auditTable(r, tenant.ID, "dine_table.deleted", "Meja berhasil dihapus.", &table, nil)

	return web.Back().With("success", "Meja berhasil dihapus.")
}

// formAreaID resolves the form's area against the tenant's areas: nil clears
// the table's area, an id outside the tenant 404s.
func formAreaID(r *web.Request, tenantID int64, areaID *int64) (*int64, error) {
	if areaID == nil {
		return nil, nil
	}

	area, err := model.Query[models.DineArea]().
		WhereEq("tenant_id", tenantID).
		WhereEq("id", *areaID).
		First(r)
	if err != nil {
		return nil, err
	}

	return &area.ID, nil
}

func auditTable(r *web.Request, tenantID int64, event, description string, before, after any) {
	user := models.CurrentUser(r)

	var actorID *int64

	if user != nil {
		actorID = &user.ID
	}

	tableType := "dine_tables"
	_ = actions.Audit(r, tenantID, actorID, event, "dine", &tableType, nil, description, before, after)
}
