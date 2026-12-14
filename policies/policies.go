package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// IsAdmin reports whether a user runs their tenant. Tenant admins pass every
// tenant ability; the platform admin is a separate concern (platform.go).
func IsAdmin(user *models.User) bool {
	return user.Role == "admin"
}

// orAdmin wraps an ability so a tenant admin always passes it.
func orAdmin(ability auth.Ability[models.User]) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if IsAdmin(user) {
			return nil
		}

		return ability(ctx, user)
	}
}

// ViewDashboard is the tenant app's home.
func ViewDashboard() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.TenantID != nil)
	}
}

// ManageUsers creates and edits users within the tenant.
func ManageUsers() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ManageOutlets creates and edits outlets within the tenant.
func ManageOutlets() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ManageProducts creates and edits products within the tenant.
func ManageProducts() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ViewPlatformAdmin is the platform dashboard: tenant lists, plans, and
// subscriptions across every tenant.
func ViewPlatformAdmin() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role == "platform")
	}
}
