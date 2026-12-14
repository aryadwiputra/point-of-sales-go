package registrations

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Tenant   string `json:"tenant_name"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Tenant, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

// Store creates a tenant with its first admin, the PUSAT outlet, and the main
// warehouse, then logs the admin in.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	var user models.User
	err = db.Transaction(r, func(ctx context.Context) error {
		tenant := models.Tenant{Name: form.Tenant}
		if err := model.Create(ctx, &tenant); err != nil {
			return err
		}

		user = models.User{
			TenantID: &tenant.ID,
			Name:     form.Name,
			Email:    form.Email,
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
			TenantID:  tenant.ID,
			OutletID:  outlet.ID,
			Code:      "PUSAT",
			Name:      outlet.Name,
			Type:      "main",
			IsActive:  true,
			SortOrder: 0,
		}
		if err := model.Create(ctx, &warehouse); err != nil {
			return err
		}

		if err := model.Create(ctx, &models.TenantMembership{
			TenantID:  tenant.ID,
			UserID:    user.ID,
			IsDefault: true,
		}); err != nil {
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
