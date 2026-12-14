package shifts

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/tenants"
)

// Index is the cashier's shifts: the open one first, then the recent closed.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(403)
	}

	shifts, err := model.Query[models.CashierShift]().
		WhereEq("user_id", user.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Shifts/Index", inertia.Props{"shifts": shifts})
}

// Open starts a new shift for the cashier (one open shift per cashier).
func Open(r *web.Request) *web.Response {
	form, err := r.Validate[OpenForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewDashboard()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	open, err := openShiftForUser(r, user.ID)
	if err != nil && open == nil {
		return web.Fail(err)
	}
	if open != nil {
		// A shift is already open: nothing to open.
		return web.Back()
	}

	tenant, _ := tenants.Tenant(r)

	warehouseID := form.WarehouseID
	if warehouseID == nil {
		warehouse, err := model.Query[models.Warehouse]().
			WhereEq("tenant_id", tenant.ID).
			First(r)
		if err == nil && warehouse.ID != 0 {
			warehouseID = &warehouse.ID
		}
	}

	now := date.Now(r)

	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      user.ID,
		WarehouseID: warehouseID,
		OpenedBy:    &user.ID,
		OpenedAt:    &now,
		OpeningCash: form.OpeningCash,
		Status:      "open",
	}
	if err := model.Create(r, &shift); err != nil {
		return web.Fail(err)
	}

	if _, err := actions.RecordCashMovement(r, shift.ID, user.ID, "in", form.OpeningCash, nil); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Close closes the cashier's open shift with the counted cash.
func Close(r *web.Request) *web.Response {
	form, err := r.Validate[CloseForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewDashboard()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	open, err := openShiftForUser(r, user.ID)
	if err != nil || open == nil {
		return web.Fail(fmt.Errorf("shift kasir belum dibuka"))
	}

	if _, err := actions.CloseShift(r, actions.CloseShiftInput{
		ShiftID:    open.ID,
		ActorID:    user.ID,
		ActualCash: form.ActualCash,
		CloseNotes: form.CloseNotes,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Movement adds a cash in/out inside the open shift.
func Movement(r *web.Request) *web.Response {
	form, err := r.Validate[MovementForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewDashboard()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	open, err := openShiftForUser(r, user.ID)
	if err != nil || open == nil {
		return web.Fail(fmt.Errorf("shift kasir belum dibuka"))
	}

	if _, err := actions.RecordCashMovement(r, open.ID, user.ID, form.Kind, form.Amount, form.Note); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type OpenForm struct {
	OpeningCash int64  `json:"opening_cash"`
	WarehouseID *int64 `json:"warehouse_id"`
}

type CloseForm struct {
	ActualCash int64   `json:"actual_cash"`
	CloseNotes *string `json:"close_notes"`
}

type MovementForm struct {
	Kind   string  `json:"kind"`
	Amount int64   `json:"amount"`
	Note   *string `json:"note"`
}

// openShiftForUser returns the cashier's open shift, or nil when there is
// none (First reports a missing row as an error).
func openShiftForUser(r *web.Request, cashierID int64) (*models.CashierShift, error) {
	shift, err := model.Query[models.CashierShift]().
		WhereEq("user_id", cashierID).
		WhereEq("status", "open").
		OrderByDesc("opened_at").
		First(r)
	if err != nil {
		return nil, nil
	}
	if shift.ID == 0 {
		return nil, nil
	}

	return &shift, nil
}
