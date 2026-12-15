package pos

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenants"
)

// Show is the cashier's POS screen: the tenant's products and the cashier's
// open cart.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(403)
	}

	tenant, _ := tenants.Tenant(r)

	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("is_active", true).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	carts, err := model.Query[models.Cart]().
		WhereEq("cashier_id", user.ID).
		WhereNull("hold_id").
		With("modifiers").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Modifier catalog: tenant-wide groups + which products attach which
	// group. The POS screen lets the cashier pick options per product.
	groups, err := model.Query[models.ModifierGroup]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("is_active", true).
		With("modifiers").
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	productGroups, err := model.Query[models.ProductModifierGroup]().
		WhereEq("tenant_id", tenant.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	customers, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Store credit per customer: the POS offers the customer their balance.
	credits, err := model.Query[models.CustomerCredit]().
		WhereEq("tenant_id", tenant.ID).
		Where("balance", ">", 0).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	creditByCustomer := map[int64]int64{}
	for _, credit := range credits {
		creditByCustomer[credit.CustomerID] += credit.Balance
	}

	heldCarts, err := actions.HeldCarts(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	shift, _ := openShift(r, user.ID)

	var gatewayReady bool
	if setting, err := model.Query[models.PaymentSetting]().
		WhereEq("tenant_id", tenant.ID).
		First(r); err == nil && setting.ID != 0 {
		gatewayReady = setting.MidtransReady() || setting.XenditReady()
	}

	return inertia.Render("POS", inertia.Props{
		"products":         products,
		"carts":            carts,
		"heldCarts":        heldCarts,
		"modifierGroups":   groups,
		"productGroups":    productGroups,
		"customers":        customers,
		"creditByCustomer": creditByCustomer,
		"shift":            shift,
		"gatewayReady":     gatewayReady,
	})
}

// AddToCart adds a product line to the cashier's cart.
func AddToCart(r *web.Request) *web.Response {
	form, err := r.Validate[AddToCartForm]()
	if err != nil {
		return web.Fail(err)
	}

	options := make([]actions.ModifierOption, 0, len(form.Modifiers))
	for _, option := range form.Modifiers {
		options = append(options, actions.ModifierOption{
			ModifierID:      option.ModifierID,
			ModifierGroupID: option.ModifierGroupID,
		})
	}

	user := models.CurrentUser(r)

	if form.UnitID > 0 {
		if err := actions.AddWithUnit(r, user.ID, form.ProductID, form.Qty, form.UnitID); err != nil {
			return web.Fail(err)
		}

		return web.Back()
	}

	if err := actions.AddWithOptions(r, user.ID, form.ProductID, form.Qty, options); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type AddToCartForm struct {
	ProductID int64          `json:"product_id"`
	Qty       int            `json:"qty"`
	UnitID    int64          `json:"unit_id"`
	Modifiers []ModifierForm `json:"modifiers"`
}

type ModifierForm struct {
	ModifierID      int64 `json:"modifier_id"`
	ModifierGroupID int64 `json:"modifier_group_id"`
}

// UpdateCart sets a cart line's quantity; zero removes the line.
func UpdateCart(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		CartID int64 `json:"cart_id"`
		Qty    int   `json:"qty"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Update(r, form.CartID, models.CurrentUser(r).ID, form.Qty); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Checkout turns the active cart into a transaction.
func Checkout(r *web.Request) *web.Response {
	form, err := r.Validate[CheckoutForm]()
	if err != nil {
		return web.Fail(err)
	}

	cashierID := models.CurrentUser(r).ID

	shift, _ := openShift(r, cashierID)

	var warehouseID *int64
	if shift != nil {
		warehouseID = shift.WarehouseID
	}

	result, err := actions.Run(r, actions.Checkout{
		CashierID:      cashierID,
		WarehouseID:    warehouseID,
		PaymentMethod:  form.PaymentMethod,
		Tendered:       form.Tendered,
		Note:           form.Note,
		OrderType:      form.OrderType,
		ClientUUID:     form.ClientUUID,
		CustomerID:     form.CustomerID,
		UseCredit:      form.UseCredit,
		ManualDiscount: form.ManualDiscount,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("transactions.show", "transaction", result.Transaction.ID)
}

type CheckoutForm struct {
	PaymentMethod  string  `json:"payment_method"`
	Tendered       int64   `json:"tendered"`
	Note           *string `json:"note"`
	OrderType      string  `json:"order_type"`
	ClientUUID     *string `json:"client_uuid"`
	CustomerID     *int64  `json:"customer_id"`
	UseCredit      bool    `json:"use_credit"`
	ManualDiscount int64   `json:"manual_discount"`
}

func openShift(r *web.Request, cashierID int64) (*models.CashierShift, error) {
	shift, err := model.Query[models.CashierShift]().
		WhereEq("user_id", cashierID).
		WhereEq("status", "open").
		OrderByDesc("opened_at").
		First(r)
	if err != nil {
		return nil, err
	}

	return &shift, nil
}

// Hold parks the cashier's active cart under a hold id.
func Hold(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		Label string `json:"label"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.HoldCart(r, models.CurrentUser(r).ID, form.Label); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Resume activates a held cart.
func Resume(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		HoldID string `json:"hold_id"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ResumeHold(r, models.CurrentUser(r).ID, form.HoldID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
