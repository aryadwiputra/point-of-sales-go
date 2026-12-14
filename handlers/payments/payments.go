package payments

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/tenants"
)

// Settings is the tenant's payment gateway configuration form.
type Settings struct {
	DefaultGateway     string  `json:"default_gateway"`
	MidtransEnabled    bool    `json:"midtrans_enabled"`
	MidtransServerKey  *string `json:"midtrans_server_key"`
	MidtransProduction bool    `json:"midtrans_production"`
	XenditEnabled      bool    `json:"xendit_enabled"`
	XenditSecretKey    *string `json:"xendit_secret_key"`
	XenditProduction   bool    `json:"xendit_production"`
}

func (f *Settings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DefaultGateway, rule.In("midtrans", "xendit")),
	)
}

// Edit renders the tenant's payment settings page.
func Edit(r *web.Request) *web.Response {
	setting, err := settingFor(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Payments/Settings", inertia.Props{"setting": setting})
}

// Update stores the tenant's payment gateway configuration.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Settings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePaymentSettings()); err != nil {
		return web.Fail(err)
	}

	setting, err := settingFor(r)
	if err != nil {
		return web.Fail(err)
	}

	setting.DefaultGateway = form.DefaultGateway
	setting.MidtransEnabled = form.MidtransEnabled
	setting.MidtransServerKey = form.MidtransServerKey
	setting.MidtransProduction = form.MidtransProduction
	setting.XenditEnabled = form.XenditEnabled
	setting.XenditSecretKey = form.XenditSecretKey
	setting.XenditProduction = form.XenditProduction

	if err := model.Save(r, &setting); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// settingFor loads the tenant's payment setting, creating the default row
// when the tenant has none.
func settingFor(r *web.Request) (models.PaymentSetting, error) {
	tenant, _ := tenants.Tenant(r)

	setting, err := model.Query[models.PaymentSetting]().
		WhereEq("tenant_id", tenant.ID).
		First(r)
	if err == nil && setting.ID != 0 {
		return setting, nil
	}

	setting = models.PaymentSetting{
		TenantID:        tenant.ID,
		DefaultGateway:  models.GatewayMidtrans,
		MidtransEnabled: true,
	}
	if err := model.Create(r, &setting); err != nil {
		return models.PaymentSetting{}, err
	}

	return setting, nil
}
