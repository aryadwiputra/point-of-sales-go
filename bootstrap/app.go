package bootstrap

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/tenants"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth": inertia.Props{
			"user": models.CurrentUser(r),
		},
		"tenant": inertia.Lazy(func(ctx context.Context) (models.Tenant, error) {
			tenant, _ := tenants.Tenant(ctx)

			return tenant, nil
		}),
		"memberships": inertia.Lazy(func(ctx context.Context) ([]models.TenantMembership, error) {
			user := models.CurrentUser(ctx)
			if user == nil {
				return nil, nil
			}

			return tenants.ForUser(ctx, user)
		}),
		"pending_discount_approvals": inertia.Lazy(func(ctx context.Context) (int, error) {
			user := models.CurrentUser(ctx)
			if user == nil || user.TenantID == nil {
				return 0, nil
			}

			pending, err := model.Query[models.Transaction]().
				WhereEq("tenant_id", *user.TenantID).
				WhereEq("discount_approval_status", "pending").
				Count(ctx)
			if err != nil {
				return 0, err
			}

			return pending, nil
		}),
	}, nil
}
