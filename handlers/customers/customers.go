package customers

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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

type StoreCustomer struct {
	Name    string  `json:"name"`
	NoTelp  *string `json:"no_telp"`
	Address *string `json:"address"`
}

func (f *StoreCustomer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

// Index is the tenant's customer list.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	customers, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Index", inertia.Props{"customers": customers})
}

// Store creates a customer.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	customer := models.Customer{
		TenantID: tenant.ID,
		Name:     form.Name,
		NoTelp:   form.NoTelp,
		Address:  form.Address,
	}
	if err := model.Create(r, &customer); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("success", "Pelanggan berhasil ditambahkan.")
}

// UpdateCustomer is the editable field set (the port of
// UpdateCustomerRequest minus the region fields).
type UpdateCustomer struct {
	Name            string  `json:"name"`
	NoTelp          *string `json:"no_telp"`
	Address         *string `json:"address"`
	IsLoyaltyMember bool    `json:"is_loyalty_member"`
	LoyaltyTier     *string `json:"loyalty_tier"`
}

func (f *UpdateCustomer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

// Update changes a customer, issuing a member code and stamping membership
// when the loyalty flag turns on, mirroring resolveLoyaltyPayload.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	customer, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	before := customerSnapshot(customer.Name, customer.NoTelp, customer.Address, customer.IsLoyaltyMember)

	customer.Name = form.Name
	customer.NoTelp = form.NoTelp
	customer.Address = form.Address

	customer.IsLoyaltyMember = form.IsLoyaltyMember
	if form.IsLoyaltyMember {
		if customer.MemberCode == nil {
			code := memberCode(customer.ID)
			customer.MemberCode = &code
		}
		if customer.LoyaltyMemberSince == nil {
			now := date.Now(r)
			customer.LoyaltyMemberSince = &now
		}
		if form.LoyaltyTier != nil {
			customer.LoyaltyTier = form.LoyaltyTier
		}
	}

	if err := model.Save(r, &customer); err != nil {
		return web.Fail(err)
	}

	after := customerSnapshot(customer.Name, customer.NoTelp, customer.Address, customer.IsLoyaltyMember)
	audit(r, tenant.ID, "customer.updated", "Pelanggan diperbarui.", before, after, customer.ID)

	return web.Back().With("success", "Pelanggan berhasil diperbarui.")
}

// Destroy deletes a customer: customers.transaction references keep no
// cascade, so a customer with transactions stays, to be checked by the guard.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	customer, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenant.ID).
		FromRoute(r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	hasTransactions, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("customer_id", customer.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasTransactions {
		return web.Back().With("error", "Pelanggan memiliki transaksi, tidak dapat dihapus.")
	}

	before := customerSnapshot(customer.Name, customer.NoTelp, customer.Address, customer.IsLoyaltyMember)
	id := customer.ID

	if err := model.Delete(r, &customer); err != nil {
		return web.Fail(err)
	}

	audit(r, tenant.ID, "customer.deleted", "Pelanggan dihapus.", before, nil, id)

	return web.Back().With("success", "Pelanggan berhasil dihapus.")
}

func memberCode(customerID int64) string {
	return fmt.Sprintf("M%06d", customerID)
}

type customerState struct {
	Name            string  `json:"name"`
	NoTelp          *string `json:"no_telp,omitempty"`
	Address         *string `json:"address,omitempty"`
	IsLoyaltyMember bool    `json:"is_loyalty_member"`
}

func customerSnapshot(name string, noTelp, address *string, isLoyaltyMember bool) customerState {
	return customerState{Name: name, NoTelp: noTelp, Address: address, IsLoyaltyMember: isLoyaltyMember}
}

func audit(r *web.Request, tenantID int64, event, description string, before, after any, id int64) {
	user := models.CurrentUser(r)

	var actorID *int64

	if user != nil {
		actorID = &user.ID
	}

	customerType := "Customer"
	_ = actions.Audit(r, tenantID, actorID, event, "customers", &customerType, &id, description, before, after)
}
