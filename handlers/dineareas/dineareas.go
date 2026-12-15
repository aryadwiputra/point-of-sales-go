package dineareas

import (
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

// AreaForm is the dine area create/edit form.
type AreaForm struct {
	Name      string `json:"name"`
	SortOrder *int   `json:"sort_order"`
	IsActive  bool   `json:"is_active"`
}

func (f *AreaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

// Index is the tenant's dine areas, ordered by sort order.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	areas, err := model.Query[models.DineArea]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("DineIn/Areas/Index", inertia.Props{"areas": areas})
}

// Store creates a dine area.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[AreaForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageDineAreas()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	area := models.DineArea{
		TenantID: tenant.ID,
		Name:     form.Name,
		IsActive: form.IsActive,
	}
	if form.SortOrder != nil {
		area.SortOrder = *form.SortOrder
	}
	if err := model.Create(r, &area); err != nil {
		return web.Fail(err)
	}

	auditArea(r, tenant.ID, "dine_area.created", "Area berhasil ditambahkan.", nil, &area)

	return web.Back().With("success", "Area berhasil ditambahkan.")
}

// Update renames an area or changes its ordering and active flag.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[AreaForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageDineAreas()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	area, err := model.Query[models.DineArea]().WhereEq("tenant_id", tenant.ID).FromRoute(r, "area")
	if err != nil {
		return web.Fail(err)
	}

	before := area

	area.Name = form.Name
	if form.SortOrder != nil {
		area.SortOrder = *form.SortOrder
	}
	area.IsActive = form.IsActive
	if err := model.Save(r, &area); err != nil {
		return web.Fail(err)
	}

	auditArea(r, tenant.ID, "dine_area.updated", "Area berhasil diperbarui.", &before, &area)

	return web.Back().With("success", "Area berhasil diperbarui.")
}

// Destroy deletes an area unless tables still sit in it.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageDineAreas()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	area, err := model.Query[models.DineArea]().WhereEq("tenant_id", tenant.ID).FromRoute(r, "area")
	if err != nil {
		return web.Fail(err)
	}

	tableCount, err := model.Query[models.DiningTable]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("dine_area_id", area.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if tableCount > 0 {
		return web.Back().With("error", "Area memiliki meja. Hapus atau pindahkan meja terlebih dahulu.")
	}

	if err := model.Delete(r, &area); err != nil {
		return web.Fail(err)
	}

	auditArea(r, tenant.ID, "dine_area.deleted", "Area berhasil dihapus.", &area, nil)

	return web.Back().With("success", "Area berhasil dihapus.")
}

func auditArea(r *web.Request, tenantID int64, event, description string, before, after any) {
	user := models.CurrentUser(r)

	var actorID *int64

	if user != nil {
		actorID = &user.ID
	}

	areaType := "dine_areas"
	_ = actions.Audit(r, tenantID, actorID, event, "dine", &areaType, nil, description, before, after)
}
