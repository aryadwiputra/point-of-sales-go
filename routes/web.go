package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/audits"
	"app/handlers/credits"
	"app/handlers/customers"
	"app/handlers/dashboard"
	"app/handlers/dine"
	"app/handlers/discountapprovals"
	"app/handlers/goodsreceivings"
	"app/handlers/kitchen"
	"app/handlers/loyalty"
	"app/handlers/members"
	"app/handlers/modifiers"
	"app/handlers/payables"
	"app/handlers/payments"
	"app/handlers/platform"
	"app/handlers/pos"
	"app/handlers/printer"
	"app/handlers/products"
	"app/handlers/purchaseorders"
	"app/handlers/receivables"
	"app/handlers/registrations"
	"app/handlers/reports"
	"app/handlers/salesreturns"
	"app/handlers/sessions"
	"app/handlers/setup"
	"app/handlers/shifts"
	"app/handlers/stockopnames"
	"app/handlers/supplierreturns"
	"app/handlers/suppliers"
	"app/handlers/transactions"
	"app/handlers/transfers"
	"app/handlers/vouchers"
	"app/handlers/welcome"
	"app/handlers/whatsapp"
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
	app.Get("/confirm-password", sessions.ConfirmPassword).Name("confirm-password")
	app.Post("/confirm-password", sessions.ConfirmPassword).Name("confirm-password.store")

	// Privileged routes need a recent password confirmation.
	stepUp := app.Middleware(web.MiddlewareFunc(sessions.StepUp))

	app.Get("/dashboard", dashboard.Show).Name("dashboard")
	app.Get("/switch-tenant/{tenant}", dashboard.SwitchTenant).Name("tenant.switch")

	app.Get("/pos", pos.Show).Name("pos")
	app.Post("/pos/cart", pos.AddToCart).Name("pos.cart")
	app.Patch("/pos/cart", pos.UpdateCart).Name("pos.cart.update")
	app.Post("/pos/checkout", pos.Checkout).Name("pos.checkout")
	app.Post("/pos/sync", pos.Sync).Name("pos.sync")
	app.Post("/pos/hold", pos.Hold).Name("pos.hold")
	app.Post("/pos/resume", pos.Resume).Name("pos.resume")

	app.Get("/transactions", transactions.Index).Name("transactions.index")
	app.Get("/transactions/{invoice}/print", transactions.Print).Name("transactions.print")
	app.Post("/transactions/{invoice}/print/network", transactions.PrintNetwork).Name("transactions.print.network")
	app.Get("/transactions/{transaction}", transactions.Show).Name("transactions.show")

	app.Get("/discount-approvals", discountapprovals.Index).Name("discount-approvals.index")
	app.Post("/discount-approvals/{transaction}/approve", discountapprovals.Approve).Name("discount-approvals.approve")
	app.Post("/discount-approvals/{transaction}/deny", discountapprovals.Deny).Name("discount-approvals.deny")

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

	app.Get("/customers", customers.Index).Name("customers.index")
	app.Post("/customers", customers.Store).Name("customers.store")

	app.Get("/suppliers", suppliers.Index).Name("suppliers.index")
	app.Post("/suppliers", suppliers.Store).Name("suppliers.store")

	app.Get("/receivables", receivables.Index).Name("receivables.index")
	app.Get("/receivables/{receivable}", receivables.Show).Name("receivables.show")
	app.Post("/receivables/pay", receivables.Pay).Name("receivables.pay")
	app.Post("/receivable-payments/{payment}/approve", receivables.Approve).Name("receivable-payments.approve")
	app.Post("/receivable-payments/{payment}/deny", receivables.Deny).Name("receivable-payments.deny")

	app.Get("/payables", payables.Index).Name("payables.index")
	app.Get("/payables/{payable}", payables.Show).Name("payables.show")
	app.Post("/payables/pay", payables.Pay).Name("payables.pay")

	app.Get("/purchase-orders", purchaseorders.Index).Name("purchase-orders.index")
	app.Get("/purchase-orders/{order}", purchaseorders.Show).Name("purchase-orders.show")
	app.Post("/purchase-orders/{order}/place", purchaseorders.Place).Name("purchase-orders.place")
	app.Post("/purchase-orders/{order}/cancel", purchaseorders.Cancel).Name("purchase-orders.cancel")

	app.Get("/goods-receivings", goodsreceivings.Index).Name("goods-receivings.index")
	app.Get("/goods-receivings/{receiving}", goodsreceivings.Show).Name("goods-receivings.show")
	app.Post("/goods-receivings", goodsreceivings.Store).Name("goods-receivings.store")

	app.Get("/supplier-returns", supplierreturns.Index).Name("supplier-returns.index")
	stepUp.Post("/supplier-returns", supplierreturns.Store).Name("supplier-returns.store")

	app.Get("/reports/sales", reports.Sales).Name("reports.sales")
	app.Get("/reports/sales/export", reports.ExportSales).Name("reports.sales.export")

	app.Get("/audits", audits.Index).Name("audits.index")

	app.Get("/sales-returns", salesreturns.Index).Name("salesreturns.index")
	app.Get("/sales-returns/{return}", salesreturns.Show).Name("salesreturns.show")
	app.Post("/sales-returns", salesreturns.Store).Name("salesreturns.store")
	app.Post("/sales-returns/{return}/complete", salesreturns.Complete).Name("salesreturns.complete")

	app.Get("/shifts", shifts.Index).Name("shifts.index")
	app.Post("/shifts/open", shifts.Open).Name("shifts.open")
	app.Post("/shifts/close", shifts.Close).Name("shifts.close")
	app.Post("/shifts/movement", shifts.Movement).Name("shifts.movement")
	app.Post("/shifts/{shift}/print", transactions.PrintShift).Name("shifts.print")

	app.Get("/credits", credits.Index).Name("credits.index")
	stepUp.Post("/credits", credits.Issue).Name("credits.issue")

	app.Get("/dine", dine.Index).Name("dine.index")
	app.Post("/dine/bills/{bill}/settle", dine.SettleBill).Name("dine.bill.settle")
	app.Post("/dine/sessions/{session}/close", dine.CloseSession).Name("dine.session.close")
	app.Get("/dine/{table}", dine.Show).Name("dine.show")
	app.Post("/dine/{table}/order", dine.Store).Name("dine.order")
	app.Post("/dine/{order}/accept", dine.Accept).Name("dine.accept")
	app.Post("/dine/{order}/reject", dine.Reject).Name("dine.reject")
	app.Post("/dine/{order}/settle", dine.Settle).Name("dine.settle")

	app.Get("/kitchen", kitchen.Board).Name("kitchen.board")
	app.Patch("/kitchen/items", kitchen.UpdateItem).Name("kitchen.item")
	app.Post("/kitchen/{ticket}/clear", kitchen.ClearTicket).Name("kitchen.clear")

	app.Get("/modifiers", modifiers.Index).Name("modifiers.index")
	app.Post("/modifiers", modifiers.Store).Name("modifiers.store")
	app.Post("/modifiers/options", modifiers.StoreModifier).Name("modifiers.options")

	app.Get("/members", members.Index).Name("members.index")
	app.Post("/members/upgrade", members.Upgrade).Name("members.upgrade")

	app.Get("/vouchers", vouchers.Index).Name("vouchers.index")
	app.Post("/vouchers", vouchers.Issue).Name("vouchers.issue")

	app.Get("/loyalty", loyalty.Show).Name("loyalty.show")

	app.Get("/settings/payments", payments.Edit).Name("payments.edit")
	app.Post("/settings/payments", payments.Update).Name("payments.update")

	app.Get("/settings/whatsapp", whatsapp.Edit).Name("whatsapp.edit")
	app.Post("/settings/whatsapp", whatsapp.Update).Name("whatsapp.update")
	app.Post("/settings/whatsapp/connect", whatsapp.Connect).Name("whatsapp.connect")
	app.Post("/settings/whatsapp/disconnect", whatsapp.Disconnect).Name("whatsapp.disconnect")
	app.Post("/settings/whatsapp/send", whatsapp.Send).Name("whatsapp.send")

	app.Get("/settings/printer", printer.Edit).Name("printer.edit")
	app.Post("/settings/printer", printer.Update).Name("printer.update")

	platformGroup := route.Middleware(auth.Authenticate{}, web.MiddlewareFunc(sessions.StepUp)).Prefix("/platform")
	platformGroup.Get("/", platform.Tenants).Name("platform.tenants")
	platformGroup.Post("/{tenant}/members", platform.AddMember).Name("platform.members.add")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
