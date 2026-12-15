package categories

import (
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

// CategoryForm is the category create/edit form.
type CategoryForm struct {
	Name      string `json:"name"`
	SortOrder *int   `json:"sort_order"`
	IsActive  *bool  `json:"is_active"`
}

func (f *CategoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

// Index is the tenant's category list ordered by sort order and name.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	categories, err := model.Query[models.Category]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("sort_order").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Index", inertia.Props{"categories": categories})
}

// Store creates a category for the tenant.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCategories()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	category := models.Category{
		TenantID: tenant.ID,
		Name:     form.Name,
		IsActive: form.IsActive == nil || *form.IsActive,
	}
	if form.SortOrder != nil {
		category.SortOrder = *form.SortOrder
	}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Kategori berhasil ditambahkan.")
}

// Update renames a category or changes its ordering and active flag.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCategories()); err != nil {
		return web.Fail(err)
	}

	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	if category.TenantID != tenant.ID {
		return web.Abort(404)
	}

	category.Name = form.Name
	if form.SortOrder != nil {
		category.SortOrder = *form.SortOrder
	}
	if form.IsActive != nil {
		category.IsActive = *form.IsActive
	}
	if err := model.Save(r, &category); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Kategori berhasil diperbarui.")
}

// Destroy deletes a category. The category_id foreign keys are no-action, so
// referencing rows are detached first: products, pricing rules, and kitchen
// station categories keep their rows with a NULL category.
func Destroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCategories()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	if category.TenantID != tenant.ID {
		return web.Abort(404)
	}

	if _, err := model.Query[models.Product]().
		WhereEq("category_id", category.ID).
		Update(r, db.Values{"category_id": nil}); err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.PricingRule]().
		WhereEq("category_id", category.ID).
		Update(r, db.Values{"category_id": nil}); err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.KitchenStationCategory]().
		WhereEq("category_id", category.ID).
		Update(r, db.Values{"category_id": nil}); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Kategori berhasil dihapus.")
}
