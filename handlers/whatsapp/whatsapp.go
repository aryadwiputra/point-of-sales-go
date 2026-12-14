package whatsapp

import (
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

// Settings is the tenant's WhatsApp gateway configuration form.
type Settings struct {
	ServiceURL string `json:"service_url"`
	Enabled    bool   `json:"enabled"`
}

func (f *Settings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ServiceURL, rule.Required),
	)
}

// Edit renders the tenant's WhatsApp settings: the service URL, the enabled
// flag, and the live connection status.
func Edit(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	// Status tolerates a missing service URL: the page renders the form even
	// when the gateway has not been configured yet.
	status, _ := services.From(r).Whatsapp.Status(r, tenant.ID)

	props := inertia.Props{
		"settings": map[string]any{
			"service_url": actions.GetSetting(r, tenant.ID, "wa_service_url", ""),
			"enabled":     actions.GetSettingBool(r, tenant.ID, "wa_enabled", false),
		},
		"status": status,
	}

	return inertia.Render("WhatsApp/Settings", props)
}

// Update stores the tenant's WhatsApp configuration.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Settings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePaymentSettings()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	if err := actions.SetSetting(r, tenant.ID, "wa_service_url", form.ServiceURL); err != nil {
		return web.Fail(err)
	}

	enabled := "0"
	if form.Enabled {
		enabled = "1"
	}
	if err := actions.SetSetting(r, tenant.ID, "wa_enabled", enabled); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Connect asks the service to initialise the WhatsApp client (QR scan).
func Connect(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	if err := services.From(r).Whatsapp.Start(r, tenant.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Disconnect drops the service's WhatsApp session.
func Disconnect(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	if err := services.From(r).Whatsapp.Disconnect(r, tenant.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Send delivers a test message to a number.
func Send(r *web.Request) *web.Response {
	form, err := r.Validate[struct {
		Target  string `json:"target"`
		Message string `json:"message"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	if err := services.From(r).Whatsapp.Send(r, tenant.ID, form.Target, form.Message); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
