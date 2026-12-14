package products

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/tenants"
)

type StoreProduct struct {
	Name       string  `json:"name"`
	SKU        *string `json:"sku"`
	Barcode    *string `json:"barcode"`
	Price      int64   `json:"price"`
	Cost       int64   `json:"cost"`
	CategoryID int64   `json:"category_id"`
}

func (f *StoreProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Price, rule.Min(0)),
	)
}

// Index is the tenant's product catalog with per-warehouse stock.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	warehouses, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Index", inertia.Props{
		"products":   products,
		"warehouses": warehouses,
		"categories": categories,
	})
}

// Store creates a product with its initial stock in the tenant's PUSAT
// warehouse, recording the initial stock mutation.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreProduct]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageProducts()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	user := models.CurrentUser(r)

	warehouse, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("type", "main").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	var categoryID *int64
	if form.CategoryID > 0 {
		id := form.CategoryID
		categoryID = &id
	}

	product := models.Product{
		TenantID:   tenant.ID,
		Name:       form.Name,
		SKU:        form.SKU,
		Barcode:    form.Barcode,
		Price:      form.Price,
		Cost:       form.Cost,
		CategoryID: categoryID,
		IsActive:   true,
	}
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}

	if form.Price > 0 {
		// Initial stock lands in the PUSAT warehouse as an "in" mutation.
		if _, err := actions.AddInitialStock(r, product.ID, warehouse.ID, int(form.Price), user.ID); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
