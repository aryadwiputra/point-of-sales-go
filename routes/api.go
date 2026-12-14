package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/webhooks"
	"app/models"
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
