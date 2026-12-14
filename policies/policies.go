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

// ManagePaymentSettings configures the tenant's payment gateway.
func ManagePaymentSettings() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ManageCustomers creates and edits customers within the tenant.
func ManageCustomers() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ManageSuppliers creates and edits suppliers within the tenant.
func ManageSuppliers() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// PayReceivables records payments against receivables.
func PayReceivables() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// PayPayables records payments against payables.
func PayPayables() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ManagePurchaseOrders places and cancels purchase orders.
func ManagePurchaseOrders() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ReceiveGoods records deliveries against purchase orders.
func ReceiveGoods() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ProcessDineOrders accepts and rejects dine-in orders.
func ProcessDineOrders() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ApproveDiscount is the supervisor decision on a pending checkout discount.
func ApproveDiscount() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ProcessKitchen moves kitchen ticket items and clears tickets.
func ProcessKitchen() auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, _ *models.User) error {
		return auth.Allow(false)
	})
}

// ManageModifiers creates and edits modifier groups and options.
func ManageModifiers() auth.Ability[models.User] {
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
