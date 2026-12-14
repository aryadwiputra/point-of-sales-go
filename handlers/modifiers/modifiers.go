package modifiers

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/tenants"
)

type StoreGroup struct {
	Name          string `json:"name"`
	SelectionType string `json:"selection_type"`
	MinSelect     int    `json:"min_select"`
	MaxSelect     int    `json:"max_select"`
}

func (f *StoreGroup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SelectionType, rule.Required, rule.In("single", "multiple")),
	)
}

// Index is the tenant's modifier groups with their options.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	groups, err := model.Query[models.ModifierGroup]().
		WhereEq("tenant_id", tenant.ID).
		With("modifiers").
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Modifiers/Index", inertia.Props{"groups": groups})
}

// Store creates a modifier group.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGroup]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageModifiers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	group := models.ModifierGroup{
		TenantID:      tenant.ID,
		Name:          form.Name,
		SelectionType: form.SelectionType,
		MinSelect:     form.MinSelect,
		MaxSelect:     form.MaxSelect,
		IsActive:      true,
	}
	if err := model.Create(r, &group); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type StoreOption struct {
	GroupID   int64  `json:"group_id"`
	Name      string `json:"name"`
	Delta     int64  `json:"price_delta"`
	IsDefault bool   `json:"is_default"`
}

func (f *StoreOption) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

// StoreModifier adds an option to a group.
func StoreModifier(r *web.Request) *web.Response {
	form, err := r.Validate[StoreOption]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageModifiers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	modifier := models.Modifier{
		TenantID:        tenant.ID,
		ModifierGroupID: form.GroupID,
		Name:            form.Name,
		PriceDelta:      form.Delta,
		IsDefault:       form.IsDefault,
		IsActive:        true,
	}
	if err := model.Create(r, &modifier); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
