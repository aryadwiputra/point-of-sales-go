package products

import (
	"fmt"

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
	MinStock   int     `json:"min_stock"`
	MaxStock   int     `json:"max_stock"`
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
		MinStock:   form.MinStock,
		MaxStock:   form.MaxStock,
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

	after := productPayload(product.Name, product.SKU, product.Barcode, product.Price, product.Cost, product.CategoryID)
	audit(r, tenant.ID, "product.created", "Produk ditambahkan.", nil, after, product.ID)

	return web.Back()
}

// UpdateProduct is the editable field set of a product (the port of
// UpdateProductRequest minus image, composite, units, and modifier sync).
// Tax fields default the way the PHP request does: exclusive at 11%.
type UpdateProduct struct {
	Name       string   `json:"name"`
	SKU        *string  `json:"sku"`
	Barcode    *string  `json:"barcode"`
	Price      int64    `json:"price"`
	Cost       int64    `json:"cost"`
	CategoryID int64    `json:"category_id"`
	MinStock   int      `json:"min_stock"`
	MaxStock   int      `json:"max_stock"`
	TaxType    *string  `json:"tax_type"`
	TaxRate    *float64 `json:"tax_rate"`
	IsActive   bool     `json:"is_active"`
}

func (f *UpdateProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Price, rule.Min(0)),
		rule.Field(&f.TaxType, rule.In("exclusive", "inclusive")),
		rule.Field(&f.TaxRate, rule.Min(0), rule.Max(100)),
	)
}

// Update changes a product's fields and audits the change with before/after
// payloads, mirroring ProductController@update.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProduct]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageProducts()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	product, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	before := productPayload(product.Name, product.SKU, product.Barcode, product.Price, product.Cost, product.CategoryID)

	var categoryID *int64
	if form.CategoryID > 0 {
		id := form.CategoryID
		categoryID = &id
	}

	if err := checkUnique(r, tenant.ID, product.ID, form.SKU, form.Barcode); err != nil {
		return web.Fail(err)
	}

	taxType := "exclusive"
	if form.TaxType != nil {
		taxType = *form.TaxType
	}
	taxRate := 11.0
	if form.TaxRate != nil {
		taxRate = *form.TaxRate
	}

	product.Name = form.Name
	product.SKU = form.SKU
	product.Barcode = form.Barcode
	product.Price = form.Price
	product.Cost = form.Cost
	product.CategoryID = categoryID
	product.MinStock = form.MinStock
	product.MaxStock = form.MaxStock
	product.TaxType = taxType
	product.TaxRate = taxRate
	product.IsActive = form.IsActive
	if err := model.Save(r, &product); err != nil {
		return web.Fail(err)
	}

	after := productPayload(product.Name, product.SKU, product.Barcode, product.Price, product.Cost, product.CategoryID)
	audit(r, tenant.ID, "product.updated", "Data produk diperbarui.", before, after, product.ID)

	if before.Price != after.Price || before.Cost != after.Cost {
		audit(r, tenant.ID, "product.price_updated", "Harga produk diperbarui.",
			map[string]int64{"price": before.Price, "cost": before.Cost},
			map[string]int64{"price": after.Price, "cost": after.Cost},
			product.ID)
	}

	return web.Back().With("success", "Produk berhasil diperbarui.")
}

// Destroy deletes a product; transaction_details.product_id cascades.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageProducts()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	product, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	before := productPayload(product.Name, product.SKU, product.Barcode, product.Price, product.Cost, product.CategoryID)
	id := product.ID

	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	audit(r, tenant.ID, "product.deleted", "Produk dihapus.", before, nil, id)

	return web.Back().With("success", "Produk berhasil dihapus.")
}

// checkUnique rejects a sku or barcode another tenant product already uses.
func checkUnique(r *web.Request, tenantID, excludeID int64, sku, barcode *string) error {
	if sku != nil {
		taken, err := model.Query[models.Product]().
			WhereEq("tenant_id", tenantID).
			WhereNe("id", excludeID).
			WhereEq("sku", *sku).
			Exists(r)
		if err != nil {
			return err
		}
		if taken {
			return fmt.Errorf("sku %s sudah dipakai produk lain", *sku)
		}
	}

	if barcode != nil {
		taken, err := model.Query[models.Product]().
			WhereEq("tenant_id", tenantID).
			WhereNe("id", excludeID).
			WhereEq("barcode", *barcode).
			Exists(r)
		if err != nil {
			return err
		}
		if taken {
			return fmt.Errorf("barcode %s sudah dipakai produk lain", *barcode)
		}
	}

	return nil
}

type productSnapshot struct {
	Name       string  `json:"name"`
	SKU        *string `json:"sku,omitempty"`
	Barcode    *string `json:"barcode,omitempty"`
	Price      int64   `json:"price"`
	Cost       int64   `json:"cost"`
	CategoryID *int64  `json:"category_id,omitempty"`
}

func productPayload(name string, sku, barcode *string, price, cost int64, categoryID *int64) productSnapshot {
	return productSnapshot{Name: name, SKU: sku, Barcode: barcode, Price: price, Cost: cost, CategoryID: categoryID}
}

func audit(r *web.Request, tenantID int64, event, description string, before, after any, id int64) {
	user := models.CurrentUser(r)

	var actorID *int64

	if user != nil {
		actorID = &user.ID
	}

	productType := "Product"
	_ = actions.Audit(r, tenantID, actorID, event, "products", &productType, &id, description, before, after)
}
