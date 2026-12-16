package routes

import (
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apitokens"
	"app/handlers/reports"
	"app/handlers/webhooks"
	"app/models"
	"app/tenants"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// Payment webhooks arrive without a session or token; API routes are not
	// CSRF-protected, so they live here.
	route.Post("/webhooks/midtrans", webhooks.Midtrans)

	// API v1: token-authenticated endpoints for mobile, POS devices, and
	// integrations. The request guard resolves the user from the Bearer
	// token; tenant scoping comes from the user's tenant.
	v1 := route.Prefix("/v1").Middleware(auth.Via(apitokens.User))
	v1.Get("/me", me)
	v1.Get("/products", productList)
	v1.Get("/customers", customerList)

	// Mobile POS endpoints: shift lifecycle and transaction history.
	v1.Get("/shift", apitokens.ShiftStatus)
	v1.Post("/shift/open", apitokens.OpenShift)
	v1.Post("/shift/close", apitokens.CloseShift)
	v1.Get("/transactions", apitokens.TransactionList)
	v1.Get("/transactions/{transaction}", apitokens.TransactionShow)
	v1.Get("/reports/profits", profitReport)

	// Sync serves both browser sessions and token-authenticated devices, so
	// it resolves the user from the session first, then the Bearer token.
	route.Prefix("/v1").
		Post("/pos/transactions/sync", SyncTransactions).
		Middleware(auth.Via(apitokens.SessionOrToken))
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

// me returns the authenticated API user.
func me(r *web.Request) *web.Response {
	user, err := apitokens.User(r)
	if err != nil || user == nil {
		return web.JSON(map[string]any{"authenticated": false})
	}

	return web.JSON(map[string]any{
		"id":     user.ID,
		"name":   user.Name,
		"email":  user.Email,
		"role":   user.Role,
		"tenant": user.TenantID,
	})
}

// profitReport returns the tenant's profit report for API clients: one row
// per transaction with revenue, profit, margin, and items sold, plus the
// aggregate summary.
func profitReport(r *web.Request) *web.Response {
	user, err := apitokens.User(r)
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
		return web.JSON(map[string]any{"data": []reports.ProfitRow{}, "summary": reports.ProfitSummary(nil)})
	}

	rows, err := reports.ProfitRows(r, *tenantID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": rows, "summary": reports.ProfitSummary(rows)})
}

// products lists the tenant's products for API clients.
func productList(r *web.Request) *web.Response {
	user, err := apitokens.User(r)
	if err != nil || user == nil {
		return web.JSON(map[string]any{"data": []models.Product{}})
	}

	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", user.TenantID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": products})
}

// customers lists the tenant's customers for API clients.
func customerList(r *web.Request) *web.Response {
	user, err := apitokens.User(r)
	if err != nil || user == nil {
		return web.JSON(map[string]any{"data": []models.Customer{}})
	}

	customers, err := model.Query[models.Customer]().
		WhereEq("tenant_id", user.TenantID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": customers})
}

type syncPayload struct {
	ClientUUID string `json:"client_uuid"`
	Lines      []struct {
		ProductID int64   `json:"product_id"`
		Qty       int     `json:"qty"`
		Price     int64   `json:"price"`
		Note      *string `json:"note"`
	} `json:"lines"`
	PaymentMethod string  `json:"payment_method"`
	Tendered      int64   `json:"tendered"`
	Note          *string `json:"note"`
	OrderType     string  `json:"order_type"`
	CustomerID    *int64  `json:"customer_id"`
	UseCredit     bool    `json:"use_credit"`
}

// SyncTransactions replays one offline checkout sent by a POS device. It is
// idempotent on client_uuid: a retried sync returns the existing transaction.
// The user may come from the session (the browser flushes with its login) or
// from the Bearer token (a device token).
func SyncTransactions(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		var err error
		user, err = apitokens.User(r)
		if err != nil || user == nil {
			return web.Abort(401)
		}
	}

	form, err := r.Validate[syncPayload]()
	if err != nil {
		return web.Fail(err)
	}

	if form.ClientUUID == "" {
		return web.Fail(fmt.Errorf("client_uuid wajib diisi"))
	}

	// API routes are stateless: no Resolve middleware set the tenant. Fall
	// back to the user's tenant, or their default membership.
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
		TenantID:      *tenantID,
		CashierID:     user.ID,
		ClientUUID:    form.ClientUUID,
		Lines:         lines,
		PaymentMethod: form.PaymentMethod,
		Tendered:      form.Tendered,
		Note:          form.Note,
		OrderType:     form.OrderType,
		CustomerID:    form.CustomerID,
		UseCredit:     form.UseCredit,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": transaction})
}
