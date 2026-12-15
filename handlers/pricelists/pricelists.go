package pricelists

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/tenants"
)

var scopes = []string{"all", "walk_in", "registered", "member", "segment"}

type StorePriceList struct {
	Name          string  `json:"name"`
	Slug          string  `json:"slug"`
	CustomerScope string  `json:"customer_scope"`
	Priority      int     `json:"priority"`
	Notes         *string `json:"notes"`
}

func (f *StorePriceList) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Slug, rule.Required, rule.Max(100)),
		rule.Field(&f.CustomerScope, rule.Required, rule.In(scopes...)),
		rule.Field(&f.Priority, rule.Min(0)),
		rule.Field(&f.Notes, rule.Max(500)),
	)
}

type UpdatePriceList struct {
	Name          string  `json:"name"`
	Slug          string  `json:"slug"`
	CustomerScope string  `json:"customer_scope"`
	Priority      int     `json:"priority"`
	Notes         *string `json:"notes"`
}

func (f *UpdatePriceList) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Slug, rule.Required, rule.Max(100)),
		rule.Field(&f.CustomerScope, rule.Required, rule.In(scopes...)),
		rule.Field(&f.Priority, rule.Min(0)),
		rule.Field(&f.Notes, rule.Max(500)),
	)
}

type UpdatePriceListItem struct {
	ProductID int64 `json:"product_id"`
	Price     int64 `json:"price"`
}

func (f *UpdatePriceListItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required),
		rule.Field(&f.Price, rule.Required, rule.Min(0)),
	)
}

// Index is the tenant's price lists ordered by priority, each with its item
// prices and product names.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	lists, err := model.Query[models.PriceList]().
		With("items").
		With("items.product").
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("priority").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PriceLists/Index", inertia.Props{"priceLists": lists})
}

// Show is one price list with its items.
func Show(r *web.Request) *web.Response {
	list, err := scopedList(r)
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.PriceListItem]().
		With("product").
		WhereEq("price_list_id", list.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PriceLists/Show", inertia.Props{
		"priceList": list,
		"items":     items,
	})
}

// Store creates a price list; slug must be unique among the tenant's lists.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePriceList]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePriceLists()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	taken, err := slugTaken(r.Context(), tenant.ID, form.Slug, 0)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Fail(fmt.Errorf("slug %s sudah dipakai", form.Slug))
	}

	list := models.PriceList{
		TenantID:      tenant.ID,
		Name:          form.Name,
		Slug:          form.Slug,
		CustomerScope: form.CustomerScope,
		Priority:      form.Priority,
		Notes:         form.Notes,
		IsActive:      true,
	}
	if err := model.Create(r, &list); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Price list berhasil dibuat.")
}

// Update changes a price list's identity fields.
func Update(r *web.Request) *web.Response {
	list, err := scopedList(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePriceList]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePriceLists()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	taken, err := slugTaken(r.Context(), tenant.ID, form.Slug, list.ID)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Fail(fmt.Errorf("slug %s sudah dipakai", form.Slug))
	}

	list.Name = form.Name
	list.Slug = form.Slug
	list.CustomerScope = form.CustomerScope
	list.Priority = form.Priority
	list.Notes = form.Notes
	if err := model.Save(r, &list); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Price list diperbarui.")
}

// Destroy deletes the list; its items go with it.
func Destroy(r *web.Request) *web.Response {
	list, err := scopedList(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePriceLists()); err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.PriceListItem]().
		WhereEq("price_list_id", list.ID).
		Delete(r); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &list); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Price list dihapus.")
}

// UpdateItem sets a product's price inside the list, creating the item when
// the product is missing (PHP updateOrCreate).
func UpdateItem(r *web.Request) *web.Response {
	list, err := scopedList(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePriceListItem]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePriceLists()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	product, err := model.Find[models.Product](r, form.ProductID)
	if err != nil {
		return web.Fail(err)
	}
	if product.TenantID != tenant.ID {
		return web.Fail(fmt.Errorf("produk %s bukan milik tenant ini", product.Name))
	}

	item, err := model.Query[models.PriceListItem]().
		WhereEq("price_list_id", list.ID).
		WhereEq("product_id", product.ID).
		First(r)
	if db.IsNotFound(err) {
		item = models.PriceListItem{
			TenantID:    tenant.ID,
			PriceListID: list.ID,
			ProductID:   product.ID,
			Price:       form.Price,
		}
		if err := model.Create(r, &item); err != nil {
			return web.Fail(err)
		}
	} else if err != nil {
		return web.Fail(err)
	} else {
		item.Price = form.Price
		if err := model.Save(r, &item); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back().With("success", "Harga produk diperbarui.")
}

// DestroyItem removes a product's item price from the list.
func DestroyItem(r *web.Request) *web.Response {
	list, err := scopedList(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePriceLists()); err != nil {
		return web.Fail(err)
	}

	productID, err := strconv.ParseInt(r.PathValue("product_id"), 10, 64)
	if err != nil {
		return web.Fail(err)
	}

	item, err := model.Query[models.PriceListItem]().
		WhereEq("price_list_id", list.ID).
		WhereEq("product_id", productID).
		First(r)
	if db.IsNotFound(err) {
		return web.Back().With("success", "Item dihapus dari price list.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Item dihapus dari price list.")
}

// scopedList resolves the route's price list within the tenant.
func scopedList(r *web.Request) (models.PriceList, error) {
	tenant, _ := tenants.Tenant(r)

	return model.Query[models.PriceList]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "price_list")
}

// slugTaken reports whether another tenant list already uses the slug;
// excludeID keeps the current list's own slug valid on update.
func slugTaken(ctx context.Context, tenantID int64, slug string, excludeID int64) (bool, error) {
	query := model.Query[models.PriceList]().
		WhereEq("tenant_id", tenantID).
		WhereEq("slug", slug)
	if excludeID > 0 {
		query = query.WhereNe("id", excludeID)
	}

	return query.Exists(ctx)
}
