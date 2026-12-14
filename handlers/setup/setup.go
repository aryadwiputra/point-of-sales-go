package setup

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreSetup struct {
	UserName   string `json:"user_name"`
	UserEmail  string `json:"user_email"`
	TenantName string `json:"tenant_name"`
	Password   string `json:"password"`
}

func (f *StoreSetup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserName, rule.Required, rule.Max(255)),
		rule.Field(&f.UserEmail, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.TenantName, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Setup/Wizard", inertia.Props{})
}

// Store runs the first-install wizard: it creates the platform admin tenant
// with its PUSAT outlet and main warehouse when the user has none yet.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSetup]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	var user models.User
	err = db.Transaction(r, func(ctx context.Context) error {
		tenant := models.Tenant{Name: form.TenantName}
		if err := model.Create(ctx, &tenant); err != nil {
			return err
		}

		user = models.User{
			TenantID: &tenant.ID,
			Name:     form.UserName,
			Email:    form.UserEmail,
			Role:     "admin",
			Password: hashed,
		}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		outlet := models.Outlet{
			TenantID:       tenant.ID,
			Code:           "PUSAT",
			Name:           tenant.Name,
			IsActive:       true,
			IsSalesEnabled: false,
		}
		if err := model.Create(ctx, &outlet); err != nil {
			return err
		}

		warehouse := models.Warehouse{
			TenantID: tenant.ID,
			OutletID: outlet.ID,
			Code:     "PUSAT",
			Name:     outlet.Name,
			Type:     "main",
			IsActive: true,
		}
		if err := model.Create(ctx, &warehouse); err != nil {
			return err
		}

		return model.AttachWith(ctx, &user, "outlets", map[int64]db.Values{
			outlet.ID: {"is_default": true},
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
