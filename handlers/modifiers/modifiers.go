package modifiers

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

	maxSelect := form.MaxSelect
	if form.SelectionType == "single" {
		maxSelect = 1
	}

	group := models.ModifierGroup{
		TenantID:      tenant.ID,
		Name:          form.Name,
		SelectionType: form.SelectionType,
		MinSelect:     form.MinSelect,
		MaxSelect:     maxSelect,
		IsActive:      true,
	}
	if err := model.Create(r, &group); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Grup modifier berhasil ditambahkan.")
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

	return web.Back().With("success", "Opsi modifier berhasil ditambahkan.")
}

// UpdateGroup is the editable group set (ModifierGroupRequest). A single
// selection group always keeps max_select at one.
type UpdateGroupForm struct {
	Name          string `json:"name"`
	SelectionType string `json:"selection_type"`
	MinSelect     int    `json:"min_select"`
	MaxSelect     int    `json:"max_select"`
	IsActive      *bool  `json:"is_active"`
	SortOrder     *int   `json:"sort_order"`
}

func (f *UpdateGroupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SelectionType, rule.Required, rule.In("single", "multiple")),
		rule.Field(&f.MinSelect, rule.Min(0)),
		rule.Field(&f.MaxSelect, rule.Min(1)),
	)
}

// Update changes a modifier group's identity and choices.
func UpdateGroup(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateGroupForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageModifiers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	group, err := model.Query[models.ModifierGroup]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "modifierGroup")
	if err != nil {
		return web.Fail(err)
	}

	before := groupSnapshot(group.Name, group.SelectionType, group.MinSelect, group.MaxSelect, group.IsActive)

	maxSelect := form.MaxSelect
	if form.SelectionType == "single" {
		maxSelect = 1
	}

	group.Name = form.Name
	group.SelectionType = form.SelectionType
	group.MinSelect = form.MinSelect
	group.MaxSelect = maxSelect
	if form.IsActive != nil {
		group.IsActive = *form.IsActive
	}
	if form.SortOrder != nil {
		group.SortOrder = *form.SortOrder
	}
	if err := model.Save(r, &group); err != nil {
		return web.Fail(err)
	}

	after := groupSnapshot(group.Name, group.SelectionType, group.MinSelect, group.MaxSelect, group.IsActive)
	audit(r, tenant.ID, "modifier_group.updated", "Grup modifier berhasil diperbarui.", before, after, group.ID)

	return web.Back().With("success", "Grup modifier berhasil diperbarui.")
}

// DestroyGroup deletes a group; its options cascade with it.
func DestroyGroup(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModifiers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	group, err := model.Query[models.ModifierGroup]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "modifierGroup")
	if err != nil {
		return web.Fail(err)
	}

	before := groupSnapshot(group.Name, group.SelectionType, group.MinSelect, group.MaxSelect, group.IsActive)
	id := group.ID

	if err := model.Delete(r, &group); err != nil {
		return web.Fail(err)
	}

	audit(r, tenant.ID, "modifier_group.deleted", "Grup modifier berhasil dihapus.", before, nil, id)

	return web.Back().With("success", "Grup modifier berhasil dihapus.")
}

// UpdateOption is the editable option set (ModifierOptionRequest).
type UpdateOptionForm struct {
	Name       string `json:"name"`
	PriceDelta int64  `json:"price_delta"`
	IsDefault  bool   `json:"is_default"`
	IsActive   *bool  `json:"is_active"`
	SortOrder  *int   `json:"sort_order"`
}

func (f *UpdateOptionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.PriceDelta, rule.Min(-1000000), rule.Max(1000000)),
	)
}

// UpdateOption changes a modifier option's price and flags.
func UpdateOption(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateOptionForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageModifiers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	modifier, err := model.Query[models.Modifier]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "modifier")
	if err != nil {
		return web.Fail(err)
	}

	before := optionSnapshot(modifier.Name, modifier.PriceDelta, modifier.IsDefault, modifier.IsActive)

	modifier.Name = form.Name
	modifier.PriceDelta = form.PriceDelta
	modifier.IsDefault = form.IsDefault
	if form.IsActive != nil {
		modifier.IsActive = *form.IsActive
	}
	if form.SortOrder != nil {
		modifier.SortOrder = *form.SortOrder
	}
	if err := model.Save(r, &modifier); err != nil {
		return web.Fail(err)
	}

	after := optionSnapshot(modifier.Name, modifier.PriceDelta, modifier.IsDefault, modifier.IsActive)
	audit(r, tenant.ID, "modifier.updated", "Opsi modifier berhasil diperbarui.", before, after, modifier.ID)

	return web.Back().With("success", "Opsi modifier berhasil diperbarui.")
}

// DestroyOption deletes a modifier option.
func DestroyOption(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageModifiers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	modifier, err := model.Query[models.Modifier]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "modifier")
	if err != nil {
		return web.Fail(err)
	}

	before := optionSnapshot(modifier.Name, modifier.PriceDelta, modifier.IsDefault, modifier.IsActive)
	id := modifier.ID

	if err := model.Delete(r, &modifier); err != nil {
		return web.Fail(err)
	}

	audit(r, tenant.ID, "modifier.deleted", "Opsi modifier berhasil dihapus.", before, nil, id)

	return web.Back().With("success", "Opsi modifier berhasil dihapus.")
}

type groupState struct {
	Name          string `json:"name"`
	SelectionType string `json:"selection_type"`
	MinSelect     int    `json:"min_select"`
	MaxSelect     int    `json:"max_select"`
	IsActive      bool   `json:"is_active"`
}

func groupSnapshot(name, selectionType string, minSelect, maxSelect int, isActive bool) groupState {
	return groupState{Name: name, SelectionType: selectionType, MinSelect: minSelect, MaxSelect: maxSelect, IsActive: isActive}
}

type optionState struct {
	Name       string `json:"name"`
	PriceDelta int64  `json:"price_delta"`
	IsDefault  bool   `json:"is_default"`
	IsActive   bool   `json:"is_active"`
}

func optionSnapshot(name string, priceDelta int64, isDefault, isActive bool) optionState {
	return optionState{Name: name, PriceDelta: priceDelta, IsDefault: isDefault, IsActive: isActive}
}

func audit(r *web.Request, tenantID int64, event, description string, before, after any, id int64) {
	user := models.CurrentUser(r)

	var actorID *int64

	if user != nil {
		actorID = &user.ID
	}

	module := "modifiers"
	_ = actions.Audit(r, tenantID, actorID, event, module, nil, &id, description, before, after)
}
