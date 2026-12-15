package kitchenstations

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

// StationForm is the kitchen station create/edit form.
type StationForm struct {
	Name      string `json:"name"`
	SortOrder *int   `json:"sort_order"`
	IsActive  bool   `json:"is_active"`
}

func (f *StationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

// Index is the tenant's kitchen stations, ordered by sort order.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	stations, err := model.Query[models.KitchenStation]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Kitchen/Stations/Index", inertia.Props{"stations": stations})
}

// Store creates a kitchen station.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StationForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageKitchenStations()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	station := models.KitchenStation{
		TenantID: tenant.ID,
		Name:     form.Name,
		IsActive: form.IsActive,
	}
	if form.SortOrder != nil {
		station.SortOrder = *form.SortOrder
	}
	if err := model.Create(r, &station); err != nil {
		return web.Fail(err)
	}

	auditStation(r, tenant.ID, "kitchen_station.created", "Station dapur dibuat.", nil, &station)

	return web.Back().With("success", "Station dapur dibuat.")
}

// Update renames a station or changes its ordering and active flag.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[StationForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageKitchenStations()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	station, err := model.Query[models.KitchenStation]().WhereEq("tenant_id", tenant.ID).FromRoute(r, "station")
	if err != nil {
		return web.Fail(err)
	}

	before := station

	station.Name = form.Name
	if form.SortOrder != nil {
		station.SortOrder = *form.SortOrder
	}
	station.IsActive = form.IsActive
	if err := model.Save(r, &station); err != nil {
		return web.Fail(err)
	}

	auditStation(r, tenant.ID, "kitchen_station.updated", "Station dapur diperbarui.", &before, &station)

	return web.Back().With("success", "Station dapur diperbarui.")
}

// Destroy deletes a station unless kitchen tickets still reference it.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageKitchenStations()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	station, err := model.Query[models.KitchenStation]().WhereEq("tenant_id", tenant.ID).FromRoute(r, "station")
	if err != nil {
		return web.Fail(err)
	}

	tickets, err := model.Query[models.KitchenTicket]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("kitchen_station_id", station.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if tickets > 0 {
		return web.Back().With("error", "Station memiliki tiket dapur. Nonaktifkan station sebagai gantinya.")
	}

	if err := model.Delete(r, &station); err != nil {
		return web.Fail(err)
	}

	auditStation(r, tenant.ID, "kitchen_station.deleted", "Station dapur dihapus.", &station, nil)

	return web.Back().With("success", "Station dapur dihapus.")
}

func auditStation(r *web.Request, tenantID int64, event, description string, before, after any) {
	user := models.CurrentUser(r)

	var actorID *int64

	if user != nil {
		actorID = &user.ID
	}

	stationType := "kitchen_stations"
	_ = actions.Audit(r, tenantID, actorID, event, "kitchen", &stationType, nil, description, before, after)
}
