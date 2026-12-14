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
		Get(r)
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
		"products":     products,
		"carts":        carts,
		"shift":        shift,
		"gatewayReady": gatewayReady,
	})
}

// AddToCart adds a product line to the cashier's cart.
func AddToCart(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		ProductID int64 `json:"product_id"`
		Qty       int   `json:"qty"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Add(r, models.CurrentUser(r).ID, form.ProductID, form.Qty); err != nil {
		return web.Fail(err)
	}

	return web.Back()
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

	result, err := actions.Run(r, actions.Checkout{
		CashierID:     models.CurrentUser(r).ID,
		PaymentMethod: form.PaymentMethod,
		Tendered:      form.Tendered,
		Note:          form.Note,
		OrderType:     form.OrderType,
		ClientUUID:    form.ClientUUID,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("transactions.show", "transaction", result.Transaction.ID)
}

type CheckoutForm struct {
	PaymentMethod string  `json:"payment_method"`
	Tendered      int64   `json:"tendered"`
	Note          *string `json:"note"`
	OrderType     string  `json:"order_type"`
	ClientUUID    *string `json:"client_uuid"`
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
