package suppliers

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

type StoreSupplier struct {
	Name    string  `json:"name"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Address *string `json:"address"`
}

func (f *StoreSupplier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

// Index is the tenant's supplier list.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	suppliers, err := model.Query[models.Supplier]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Suppliers/Index", inertia.Props{"suppliers": suppliers})
}

// Store creates a supplier.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSupplier]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageSuppliers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	supplier := models.Supplier{
		TenantID: tenant.ID,
		Name:     form.Name,
		Phone:    form.Phone,
		Email:    form.Email,
		Address:  form.Address,
	}
	if err := model.Create(r, &supplier); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Supplier berhasil ditambahkan.")
}

// UpdateSupplier is the editable field set (SupplierRequest).
type UpdateSupplier struct {
	Name    string  `json:"name"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Address *string `json:"address"`
}

func (f *UpdateSupplier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Email, rule.Max(150), rule.Email),
	)
}

// Update changes a supplier's contact details.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSupplier]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageSuppliers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	supplier, err := model.Query[models.Supplier]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "supplier")
	if err != nil {
		return web.Fail(err)
	}

	before := supplierSnapshot(supplier.Name, supplier.Phone, supplier.Email, supplier.Address)

	supplier.Name = form.Name
	supplier.Phone = form.Phone
	supplier.Email = form.Email
	supplier.Address = form.Address
	if err := model.Save(r, &supplier); err != nil {
		return web.Fail(err)
	}

	after := supplierSnapshot(supplier.Name, supplier.Phone, supplier.Email, supplier.Address)
	audit(r, tenant.ID, "supplier.updated", "Supplier diperbarui.", before, after, supplier.ID)

	return web.Back().With("success", "Supplier berhasil diperbarui.")
}

// Destroy deletes a supplier unless payables or purchase orders reference it.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageSuppliers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	supplier, err := model.Query[models.Supplier]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "supplier")
	if err != nil {
		return web.Fail(err)
	}

	hasPayables, err := model.Query[models.Payable]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("supplier_id", supplier.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	hasOrders, err := model.Query[models.PurchaseOrder]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("supplier_id", supplier.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasPayables || hasOrders {
		return web.Back().With("error", "Supplier memiliki hutang atau pesanan pembelian, tidak dapat dihapus.")
	}

	before := supplierSnapshot(supplier.Name, supplier.Phone, supplier.Email, supplier.Address)
	id := supplier.ID

	if err := model.Delete(r, &supplier); err != nil {
		return web.Fail(err)
	}

	audit(r, tenant.ID, "supplier.deleted", "Supplier dihapus.", before, nil, id)

	return web.Back().With("success", "Supplier berhasil dihapus.")
}

type supplierState struct {
	Name    string  `json:"name"`
	Phone   *string `json:"phone,omitempty"`
	Email   *string `json:"email,omitempty"`
	Address *string `json:"address,omitempty"`
}

func supplierSnapshot(name string, phone, email, address *string) supplierState {
	return supplierState{Name: name, Phone: phone, Email: email, Address: address}
}

func audit(r *web.Request, tenantID int64, event, description string, before, after any, id int64) {
	user := models.CurrentUser(r)

	var actorID *int64

	if user != nil {
		actorID = &user.ID
	}

	supplierType := "Supplier"
	_ = actions.Audit(r, tenantID, actorID, event, "suppliers", &supplierType, &id, description, before, after)
}
