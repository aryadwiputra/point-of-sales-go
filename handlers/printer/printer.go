package printer

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/policies"
	"app/services"
	"app/tenants"
)

// Settings is the tenant's thermal printer configuration form.
type Settings struct {
	AutoPrint bool    `json:"auto_print"`
	PaperSize string  `json:"paper_size"`
	Mode      string  `json:"mode"`
	Host      *string `json:"host"`
	Port      *int    `json:"port"`
}

func (f *Settings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaperSize, rule.In("80mm", "58mm")),
		rule.Field(&f.Mode, rule.In("usb", "network")),
	)
}

// Edit renders the tenant's printer settings.
func Edit(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	printerService := services.From(r).Printer

	return inertia.Render("Printer/Settings", inertia.Props{
		"settings": map[string]any{
			"auto_print": printerService.AutoPrint(r, tenant.ID),
			"paper_size": printerService.PaperSize(r, tenant.ID),
			"mode":       printerService.Mode(r, tenant.ID),
			"host":       printerService.Host(r, tenant.ID),
			"port":       printerService.Port(r, tenant.ID),
		},
	})
}

// Update stores the tenant's printer configuration.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Settings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePaymentSettings()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	autoPrint := "0"
	if form.AutoPrint {
		autoPrint = "1"
	}

	if err := actions.SetSetting(r, tenant.ID, "printer_auto_print", autoPrint); err != nil {
		return web.Fail(err)
	}
	if err := actions.SetSetting(r, tenant.ID, "printer_paper_size", form.PaperSize); err != nil {
		return web.Fail(err)
	}
	if err := actions.SetSetting(r, tenant.ID, "printer_mode", form.Mode); err != nil {
		return web.Fail(err)
	}

	host := ""
	if form.Host != nil {
		host = *form.Host
	}
	if err := actions.SetSetting(r, tenant.ID, "printer_host", host); err != nil {
		return web.Fail(err)
	}

	port := 9100
	if form.Port != nil {
		port = *form.Port
	}
	if err := actions.SetSetting(r, tenant.ID, "printer_port", strconv.Itoa(port)); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
