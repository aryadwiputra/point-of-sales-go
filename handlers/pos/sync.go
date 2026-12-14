package pos

import (
	"fmt"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenants"
)

// SyncForm is one offline checkout replayed by the browser flush.
type SyncForm struct {
	ClientUUID     string         `json:"client_uuid"`
	Lines          []SyncLineForm `json:"lines"`
	PaymentMethod  string         `json:"payment_method"`
	Tendered       int64          `json:"tendered"`
	Note           *string        `json:"note"`
	OrderType      string         `json:"order_type"`
	CustomerID     *int64         `json:"customer_id"`
	UseCredit      bool           `json:"use_credit"`
	ManualDiscount int64          `json:"manual_discount"`
}

type SyncLineForm struct {
	ProductID int64   `json:"product_id"`
	Qty       int     `json:"qty"`
	Price     int64   `json:"price"`
	Note      *string `json:"note"`
}

// Sync replays one offline checkout from the browser session. It is the
// same use case as the API sync endpoint, for the device that flushed its
// queue with its login.
func Sync(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}

	form, err := r.Validate[SyncForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.ClientUUID == "" {
		return web.Fail(fmt.Errorf("client_uuid wajib diisi"))
	}

	tenantID := user.TenantID
	if tenantID == nil {
		membership, err := tenants.ForUser(r.Context(), user)
		if err != nil || len(membership) == 0 {
			return web.Abort(403)
		}

		tenantID = &membership[0].TenantID
	}

	lines := make([]actions.SyncLine, 0, len(form.Lines))
	for _, line := range form.Lines {
		lines = append(lines, actions.SyncLine{
			ProductID: line.ProductID,
			Qty:       line.Qty,
			Price:     line.Price,
			Note:      line.Note,
		})
	}

	transaction, err := actions.RunSync(r, actions.SyncCheckout{
		TenantID:       *tenantID,
		CashierID:      user.ID,
		ClientUUID:     form.ClientUUID,
		Lines:          lines,
		PaymentMethod:  form.PaymentMethod,
		Tendered:       form.Tendered,
		Note:           form.Note,
		OrderType:      form.OrderType,
		CustomerID:     form.CustomerID,
		UseCredit:      form.UseCredit,
		ManualDiscount: form.ManualDiscount,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": transaction})
}
