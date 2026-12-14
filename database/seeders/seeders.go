package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "platform", Run: platform, WithoutEvents: true},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})

	return err
}

// platform creates the platform admin account and two demo tenants so the
// platform dashboard has data to list.
func platform(ctx context.Context) error {
	plan := models.Plan{Name: "Free", Slug: "free", Price: 0}
	if err := model.Create(ctx, &plan); err != nil {
		return err
	}

	platformAdmin := models.User{
		Name:     "Platform Admin",
		Email:    "platform@example.com",
		Role:     "platform",
		Password: "password",
	}
	if err := model.Create(ctx, &platformAdmin); err != nil {
		return err
	}

	for _, name := range []string{"Acme Coffee", "Beta Retail"} {
		tenant := models.Tenant{Name: name}
		if err := model.Create(ctx, &tenant); err != nil {
			return err
		}

		subscription := models.Subscription{
			TenantID: tenant.ID,
			PlanID:   plan.ID,
			Status:   models.SubscriptionActive,
		}
		if err := model.Create(ctx, &subscription); err != nil {
			return err
		}
	}

	return nil
}
