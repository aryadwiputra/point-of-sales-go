package seeders

import (
	"context"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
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

	if _, err := model.Query[models.User]().WhereEq("email", "platform@example.com").First(ctx); err == nil {
		return nil // already seeded
	}

	platformPassword, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	platformAdmin := models.User{
		Name:     "Platform Admin",
		Email:    "platform@example.com",
		Role:     "platform",
		Password: platformPassword,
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

		if err := seedTenantPosData(ctx, tenant.ID); err != nil {
			return err
		}
	}

	return nil
}

// seedTenantPosData gives a demo tenant the PUSAT outlet, a cashier, products,
// and an open shift so the POS page has something to sell.
func seedTenantPosData(ctx context.Context, tenantID int64) error {
	outlet := models.Outlet{
		TenantID:       tenantID,
		Code:           "PUSAT",
		Name:           "PUSAT",
		IsActive:       true,
		IsSalesEnabled: false,
	}
	if err := model.Create(ctx, &outlet); err != nil {
		return err
	}

	warehouse := models.Warehouse{
		TenantID:  tenantID,
		OutletID:  outlet.ID,
		Code:      "PUSAT",
		Name:      "PUSAT",
		Type:      "main",
		IsActive:  true,
		SortOrder: 0,
	}
	if err := model.Create(ctx, &warehouse); err != nil {
		return err
	}

	cashierPassword, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	cashier := models.User{
		TenantID: &tenantID,
		Name:     "Cashier Demo",
		Email:    "cashier" + strconv.FormatInt(tenantID, 10) + "@example.com",
		Role:     "cashier",
		Password: cashierPassword,
	}
	if err := model.Create(ctx, &cashier); err != nil {
		return err
	}

	if err := model.AttachWith(ctx, &cashier, "outlets", map[int64]db.Values{
		outlet.ID: {"is_default": true},
	}); err != nil {
		return err
	}

	if err := model.Create(ctx, &models.TenantMembership{
		TenantID:  tenantID,
		UserID:    cashier.ID,
		IsDefault: true,
	}); err != nil {
		return err
	}

	for _, p := range []struct {
		name  string
		sku   string
		price int64
	}{
		{"Kopi Susu", "KPS-001", 18000},
		{"Es Teh Manis", "ETM-001", 8000},
		{"Nasi Goreng", "NGR-001", 25000},
		{"Americano", "AMR-001", 15000},
	} {
		product := models.Product{
			TenantID: tenantID,
			Name:     p.name,
			SKU:      &p.sku,
			Price:    p.price,
			IsActive: true,
		}
		if err := model.Create(ctx, &product); err != nil {
			return err
		}
	}

	openedAt := time.Now()
	shift := models.CashierShift{
		TenantID:     tenantID,
		UserID:       cashier.ID,
		WarehouseID:  &warehouse.ID,
		OpenedBy:     &cashier.ID,
		OpenedAt:     &openedAt,
		OpeningCash:  500000,
		ExpectedCash: 500000,
		Status:       "open",
	}
	if err := model.Create(ctx, &shift); err != nil {
		return err
	}

	midtransKey := "SB-Midtrans-demo-server-key"
	setting := models.PaymentSetting{
		TenantID:          tenantID,
		DefaultGateway:    models.GatewayMidtrans,
		MidtransEnabled:   true,
		MidtransServerKey: &midtransKey,
	}
	if err := model.Create(ctx, &setting); err != nil {
		return err
	}

	return nil
}
