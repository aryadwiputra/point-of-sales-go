package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/platform"
	"app/handlers/pos"
	"app/handlers/products"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/setup"
	"app/handlers/stockopnames"
	"app/handlers/transactions"
	"app/handlers/transfers"
	"app/handlers/welcome"
	"app/tenants"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Get("/register", registrations.Create).Name("register")
	route.Post("/register", registrations.Store).Name("register.store")

	guests := route.Middleware(auth.RedirectIfAuthenticated{})
	guests.Get("/login", sessions.Create).Name("login")
	guests.Post("/login", sessions.Store).Name("login.store")
	route.Post("/logout", sessions.Destroy).Name("logout")

	setupGroup := route.Middleware(auth.Authenticate{}, web.MiddlewareFunc(tenants.Resolve)).
		Prefix("/setup")
	setupGroup.Get("/", setup.Show).Name("setup")
	setupGroup.Post("/", setup.Store).Name("setup.store")

	app := route.Middleware(auth.Authenticate{}, web.MiddlewareFunc(tenants.Resolve))
	app.Get("/dashboard", dashboard.Show).Name("dashboard")

	app.Get("/pos", pos.Show).Name("pos")
	app.Post("/pos/cart", pos.AddToCart).Name("pos.cart")
	app.Patch("/pos/cart", pos.UpdateCart).Name("pos.cart.update")
	app.Post("/pos/checkout", pos.Checkout).Name("pos.checkout")

	app.Get("/transactions", transactions.Index).Name("transactions.index")
	app.Get("/transactions/{transaction}", transactions.Show).Name("transactions.show")

	app.Get("/products", products.Index).Name("products.index")
	app.Post("/products", products.Store).Name("products.store")

	app.Get("/stock-opnames", stockopnames.Index).Name("stockopnames.index")
	app.Get("/stock-opnames/{opname}", stockopnames.Show).Name("stockopnames.show")
	app.Post("/stock-opnames", stockopnames.Store).Name("stockopnames.store")
	app.Post("/stock-opnames/items", stockopnames.AddItem).Name("stockopnames.items")
	app.Patch("/stock-opnames/items/{item}", stockopnames.SetStock).Name("stockopnames.items.set")
	app.Post("/stock-opnames/{opname}/finalize", stockopnames.Finalize).Name("stockopnames.finalize")

	app.Get("/stock-transfers", transfers.Index).Name("transfers.index")
	app.Get("/stock-transfers/{transfer}", transfers.Show).Name("transfers.show")
	app.Post("/stock-transfers", transfers.Store).Name("transfers.store")
	app.Post("/stock-transfers/{transfer}/send", transfers.Send).Name("transfers.send")
	app.Post("/stock-transfers/{transfer}/receive", transfers.Receive).Name("transfers.receive")
	app.Post("/stock-transfers/{transfer}/cancel", transfers.Cancel).Name("transfers.cancel")

	platformGroup := route.Middleware(auth.Authenticate{}).Prefix("/platform")
	platformGroup.Get("/", platform.Tenants).Name("platform.tenants")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
