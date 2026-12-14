package apitokens

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenants"
)

// shiftStatus is the cashier's current shift with its cash summary.
func ShiftStatus(r *web.Request) *web.Response {
	user, err := User(r)
	if err != nil || user == nil {
		return web.Abort(401)
	}

	shift, err := openShiftFor(r, user.ID)
	if err != nil || shift == nil {
		return web.JSON(map[string]any{"data": map[string]any{"status": "none"}})
	}

	summary, err := actions.ShiftSummary(r, shift.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": map[string]any{
		"id":            shift.ID,
		"status":        shift.Status,
		"opening_cash":  shift.OpeningCash,
		"expected_cash": summary.ExpectedCash,
		"transactions":  summary.TransactionsCount,
		"sales_returns": summary.SalesReturnsCount,
	}})
}

// openShift starts the cashier's shift.
func OpenShift(r *web.Request) *web.Response {
	user, err := User(r)
	if err != nil || user == nil {
		return web.Abort(401)
	}

	form, err := r.Validate[struct {
		OpeningCash int64 `json:"opening_cash"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	existing, err := openShiftFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if existing != nil {
		return web.JSON(map[string]any{"data": existing})
	}

	tenantID, ok := tenants.Tenant(r.Context())
	if !ok {
		tenantID = defaultTenantOf(r, user)
	}

	warehouseID := defaultWarehouseID(r, tenantID.ID)

	now := date.Now(r)

	shift := models.CashierShift{
		TenantID:    tenantID.ID,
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

	return web.JSON(map[string]any{"data": shift})
}

// closeShift closes the cashier's open shift.
func CloseShift(r *web.Request) *web.Response {
	user, err := User(r)
	if err != nil || user == nil {
		return web.Abort(401)
	}

	form, err := r.Validate[struct {
		ActualCash int64 `json:"actual_cash"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	shift, err := openShiftFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if shift == nil {
		return web.Abort(422)
	}

	closed, err := actions.CloseShift(r, actions.CloseShiftInput{
		ShiftID:    shift.ID,
		ActorID:    user.ID,
		ActualCash: form.ActualCash,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": closed})
}

// transactionList lists the tenant's transactions, newest first.
func TransactionList(r *web.Request) *web.Response {
	user, err := User(r)
	if err != nil || user == nil {
		return web.Abort(401)
	}

	tenantID := user.TenantID
	if tenantID == nil {
		membership, err := tenants.ForUser(r.Context(), user)
		if err == nil && len(membership) > 0 {
			tenantID = &membership[0].TenantID
		}
	}
	if tenantID == nil {
		return web.JSON(map[string]any{"data": []models.Transaction{}})
	}

	transactions, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", *tenantID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": transactions})
}

// transactionShow returns one transaction with its details.
func TransactionShow(r *web.Request) *web.Response {
	user, err := User(r)
	if err != nil || user == nil {
		return web.Abort(401)
	}

	transaction, err := model.FromRoute[models.Transaction](r, "transaction")
	if err != nil {
		return web.Fail(err)
	}

	details, err := model.Query[models.TransactionDetail]().
		WhereEq("transaction_id", transaction.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": transaction, "details": details})
}

func openShiftFor(r *web.Request, cashierID int64) (*models.CashierShift, error) {
	shift, err := model.Query[models.CashierShift]().
		WhereEq("user_id", cashierID).
		WhereEq("status", "open").
		OrderByDesc("opened_at").
		First(r)
	if err != nil || shift.ID == 0 {
		return nil, nil
	}

	return &shift, nil
}

func defaultTenantOf(r *web.Request, user *models.User) models.Tenant {
	membership, err := tenants.ForUser(r.Context(), user)
	if err == nil && len(membership) > 0 {
		tenant, err := model.Find[models.Tenant](r, membership[0].TenantID)
		if err == nil {
			return tenant
		}
	}

	return models.Tenant{}
}

func defaultWarehouseID(r *web.Request, tenantID int64) *int64 {
	warehouse, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenantID).
		First(r)
	if err != nil || warehouse.ID == 0 {
		return nil
	}

	return &warehouse.ID
}
