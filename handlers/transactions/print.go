package transactions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/tenants"
)

// Print renders the receipt page (Dikasir: Dashboard/Transactions/Print).
func Print(r *web.Request) *web.Response {
	transaction, err := transactionByInvoice(r)
	if err != nil {
		return web.Fail(err)
	}

	details, err := model.Query[models.TransactionDetail]().
		WhereEq("transaction_id", transaction.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tenders, err := model.Query[models.TransactionTender]().
		WhereEq("transaction_id", transaction.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, transaction, "Cashier", "Customer", "Details"); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	printerService := services.From(r).Printer

	return inertia.Render("Transactions/Print", inertia.Props{
		"transaction": transaction,
		"details":     details,
		"tenders":     tenders,
		"printer": map[string]any{
			"mode":       printerService.Mode(r, tenant.ID),
			"paper_size": printerService.PaperSize(r, tenant.ID),
			"auto_print": printerService.AutoPrint(r, tenant.ID),
			"configured": printerService.Configured(r, tenant.ID),
		},
	})
}

// PrintNetwork sends the receipt to the tenant's network (TCP/IP) printer.
func PrintNetwork(r *web.Request) *web.Response {
	transaction, err := transactionByInvoice(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, transaction, "Cashier", "Customer", "Details"); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	text, err := actions.ReceiptText(r, transaction, services.From(r).Printer.PaperSize(r, tenant.ID))
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Printer.Send(r, tenant.ID, text); err != nil {
		return web.JSON(map[string]any{"printed": false, "message": err.Error()}).WithStatus(502)
	}

	return web.JSON(map[string]any{"printed": true, "mode": "network"})
}

// PrintShift renders a shift report (X while open, Z at close).
func PrintShift(r *web.Request) *web.Response {
	shift, err := model.FromRoute[models.CashierShift](r, "shift")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &shift, "User"); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	reportType := "X"
	if shift.Status == "closed" {
		reportType = "Z"
	}

	text, err := actions.ShiftReportText(r, &shift, services.From(r).Printer.PaperSize(r, tenant.ID), reportType)
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Printer.Send(r, tenant.ID, text); err != nil {
		return web.JSON(map[string]any{"printed": false, "message": err.Error()}).WithStatus(502)
	}

	return web.JSON(map[string]any{"printed": true, "report_type": reportType})
}

func transactionByInvoice(r *web.Request) (*models.Transaction, error) {
	invoice := r.RouteField("invoice")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("invoice", invoice).
		First(r)
	if err != nil {
		return nil, err
	}

	return &transaction, nil
}
