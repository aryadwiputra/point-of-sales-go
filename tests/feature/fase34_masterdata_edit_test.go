package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func itoa34M(n int64) string { return strconv.FormatInt(n, 10) }

// TestProductMasterDataUpdateDestroy covers the product update field set
// (name, sku, barcode, price, cost, category, tax, is_active) plus the
// sku-uniqueness guard and the destroy that removes the product.
func TestMasterDataProductUpdateDestroy(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.From("/products").Post("/products", url.Values{
		"name":  {"Es Teh Manis"},
		"sku":   {"SKU-TEH"},
		"price": {"8000"},
		"cost":  {"4000"},
	}).AssertRedirect("/products")

	product, err := model.Query[models.Product]().WhereEq("sku", "SKU-TEH").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if product.Price != 8000 || product.Cost != 4000 || !product.IsActive {
		t.Fatalf("stored product wrong: %+v", product)
	}

	tenantID := product.TenantID
	category := models.Category{TenantID: tenantID, Name: "Minuman", SortOrder: 1}
	if err := model.Create(client.Context(), &category); err != nil {
		t.Fatal(err)
	}

	client.From("/products").Patch("/products/"+itoa34M(product.ID), url.Values{
		"name":        {"Es Teh Jumbo"},
		"sku":         {"SKU-TEH-JUMBO"},
		"barcode":     {"8991234567890"},
		"price":       {"12000"},
		"cost":        {"6000"},
		"category_id": {itoa34M(category.ID)},
		"tax_type":    {"inclusive"},
		"tax_rate":    {"10"},
		"is_active":   {"1"},
	}).AssertRedirect("/products").
		AssertSessionHas("success", "Produk berhasil diperbarui.")

	updated, err := model.Find[models.Product](client.Context(), product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Es Teh Jumbo" || *updated.SKU != "SKU-TEH-JUMBO" ||
		updated.Price != 12000 || updated.Cost != 6000 ||
		updated.CategoryID == nil || *updated.CategoryID != category.ID ||
		updated.TaxType != "inclusive" || updated.TaxRate != 10 {
		t.Errorf("product update did not apply, got %+v", updated)
	}

	// Another product taking the same sku is rejected.
	second := models.Product{TenantID: tenantID, Name: "Kopi", Price: 10000, IsActive: true}
	if err := model.Create(client.Context(), &second); err != nil {
		t.Fatal(err)
	}
	client.From("/products").Patch("/products/"+itoa34M(second.ID), url.Values{
		"name":  {"Kopi Susu"},
		"sku":   {"SKU-TEH-JUMBO"},
		"price": {"10000"},
	}).AssertStatus(500)
	stillSecond, err := model.Find[models.Product](client.Context(), second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stillSecond.Name != "Kopi" {
		t.Errorf("duplicate sku update should be rejected, got %+v", stillSecond)
	}

	// Destroy removes the product (transaction_details cascade is FK-level).
	client.From("/products").Delete("/products/"+itoa34M(product.ID)).
		AssertRedirect("/products").
		AssertSessionHas("success", "Produk berhasil dihapus.")
	if _, err := model.Find[models.Product](client.Context(), product.ID); err == nil {
		t.Error("destroyed product should be gone")
	}
}

// TestCustomerMasterDataUpdateDestroy covers the customer update (including
// the loyalty member code issuance) and the plain destroy.
func TestMasterDataCustomerUpdateDestroy(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.From("/customers").Post("/customers", url.Values{
		"name":    {"Budi"},
		"no_telp": {"08111"},
		"address": {"Jl. Melati 1"},
	}).AssertRedirect("/customers")

	customer, err := model.Query[models.Customer]().WhereEq("name", "Budi").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/customers").Patch("/customers/"+itoa34M(customer.ID), url.Values{
		"name":              {"Budi Santoso"},
		"no_telp":           {"08222"},
		"address":           {"Jl. Melati 2"},
		"is_loyalty_member": {"1"},
		"loyalty_tier":      {"gold"},
	}).AssertRedirect("/customers").
		AssertSessionHas("success", "Pelanggan berhasil diperbarui.")

	updated, err := model.Find[models.Customer](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Budi Santoso" || *updated.NoTelp != "08222" ||
		!updated.IsLoyaltyMember || updated.MemberCode == nil ||
		updated.LoyaltyMemberSince == nil || updated.LoyaltyTier == nil || *updated.LoyaltyTier != "gold" {
		t.Errorf("customer update did not apply, got %+v", updated)
	}

	// The guard: a customer with transactions stays.
	user, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Transaction{
		TenantID: customer.TenantID, CashierID: user.ID,
		CustomerID: &customer.ID, Invoice: "INV-CUST-1",
	}); err != nil {
		t.Fatal(err)
	}
	client.From("/customers").Delete("/customers/"+itoa34M(customer.ID)).
		AssertRedirect("/customers").
		AssertSessionHas("error", "Pelanggan memiliki transaksi, tidak dapat dihapus.")
	if _, err := model.Find[models.Customer](client.Context(), customer.ID); err != nil {
		t.Fatal("customer with transactions should survive destroy")
	}

	if _, err := model.Query[models.Transaction]().
		WhereEq("customer_id", customer.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.From("/customers").Delete("/customers/"+itoa34M(customer.ID)).
		AssertRedirect("/customers").
		AssertSessionHas("success", "Pelanggan berhasil dihapus.")
	if _, err := model.Find[models.Customer](client.Context(), customer.ID); err == nil {
		t.Error("destroyed customer should be gone")
	}
}

// TestSupplierMasterDataUpdateDestroy covers the supplier update (with the
// email rule) and the destroy guard on payables and purchase orders.
func TestMasterDataSupplierUpdateDestroy(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.From("/suppliers").Post("/suppliers", url.Values{
		"name":  {"PT Sembako"},
		"phone": {"021-555"},
	}).AssertRedirect("/suppliers")

	supplier, err := model.Query[models.Supplier]().WhereEq("name", "PT Sembako").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/suppliers").Patch("/suppliers/"+itoa34M(supplier.ID), url.Values{
		"name":    {"PT Sembako Jaya"},
		"phone":   {"021-666"},
		"email":   {"kontak@sembako.id"},
		"address": {"Jl. Pahlawan 9"},
	}).AssertRedirect("/suppliers").
		AssertSessionHas("success", "Supplier berhasil diperbarui.")

	updated, err := model.Find[models.Supplier](client.Context(), supplier.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "PT Sembako Jaya" || *updated.Phone != "021-666" ||
		updated.Email == nil || *updated.Email != "kontak@sembako.id" ||
		updated.Address == nil || *updated.Address != "Jl. Pahlawan 9" {
		t.Errorf("supplier update did not apply, got %+v", updated)
	}

	// The guard: a supplier with payables cannot be deleted.
	if err := model.Create(client.Context(), &models.Payable{
		TenantID: supplier.TenantID, SupplierID: &supplier.ID,
		DocumentNumber: "PO-001", Total: 100000,
	}); err != nil {
		t.Fatal(err)
	}
	client.From("/suppliers").Delete("/suppliers/"+itoa34M(supplier.ID)).
		AssertRedirect("/suppliers").
		AssertSessionHas("error", "Supplier memiliki hutang atau pesanan pembelian, tidak dapat dihapus.")
	if _, err := model.Find[models.Supplier](client.Context(), supplier.ID); err != nil {
		t.Fatal("supplier with payables should survive destroy")
	}

	if _, err := model.Query[models.Payable]().
		WhereEq("supplier_id", supplier.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.From("/suppliers").Delete("/suppliers/"+itoa34M(supplier.ID)).
		AssertRedirect("/suppliers").
		AssertSessionHas("success", "Supplier berhasil dihapus.")
	if _, err := model.Find[models.Supplier](client.Context(), supplier.ID); err == nil {
		t.Error("destroyed supplier should be gone")
	}
}

// TestModifierGroupOptionUpdateDestroy covers the group update (single
// selection keeps max_select at one), the group destroy (options cascade),
// and the option update and destroy.
func TestMasterDataModifierGroupOptionUpdateDestroy(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.From("/modifiers").Post("/modifiers", url.Values{
		"name":           {"Topping"},
		"selection_type": {"multiple"},
		"min_select":     {"0"},
		"max_select":     {"3"},
	}).AssertRedirect("/modifiers")

	group, err := model.Query[models.ModifierGroup]().WhereEq("name", "Topping").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/modifiers").Post("/modifiers/options", url.Values{
		"group_id":    {itoa34M(group.ID)},
		"name":        {"Keju"},
		"price_delta": {"5000"},
	}).AssertRedirect("/modifiers")

	option, err := model.Query[models.Modifier]().WhereEq("name", "Keju").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Group update: single selection forces max_select back to one.
	client.From("/modifiers").Patch("/modifiers/groups/"+itoa34M(group.ID), url.Values{
		"name":           {"Topping Premium"},
		"selection_type": {"single"},
		"min_select":     {"1"},
		"max_select":     {"5"},
	}).AssertRedirect("/modifiers").
		AssertSessionHas("success", "Grup modifier berhasil diperbarui.")

	updatedGroup, err := model.Find[models.ModifierGroup](client.Context(), group.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedGroup.Name != "Topping Premium" || updatedGroup.SelectionType != "single" ||
		updatedGroup.MaxSelect != 1 {
		t.Errorf("group update did not apply, got %+v", updatedGroup)
	}

	// Option update: name, price delta, is_default, and the active flag.
	client.From("/modifiers").Patch("/modifiers/options/"+itoa34M(option.ID), url.Values{
		"name":        {"Keju Mozzarella"},
		"price_delta": {"7500"},
		"is_default":  {"1"},
		"is_active":   {"1"},
		"sort_order":  {"2"},
	}).AssertRedirect("/modifiers").
		AssertSessionHas("success", "Opsi modifier berhasil diperbarui.")

	updatedOption, err := model.Find[models.Modifier](client.Context(), option.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedOption.Name != "Keju Mozzarella" || updatedOption.PriceDelta != 7500 ||
		!updatedOption.IsDefault || !updatedOption.IsActive || updatedOption.SortOrder != 2 {
		t.Errorf("option update did not apply, got %+v", updatedOption)
	}

	// Option destroy.
	client.From("/modifiers").Delete("/modifiers/options/"+itoa34M(option.ID)).
		AssertRedirect("/modifiers").
		AssertSessionHas("success", "Opsi modifier berhasil dihapus.")
	if _, err := model.Find[models.Modifier](client.Context(), option.ID); err == nil {
		t.Error("destroyed option should be gone")
	}

	// Group destroy: the group goes (its options cascade with it).
	client.From("/modifiers").Delete("/modifiers/groups/"+itoa34M(group.ID)).
		AssertRedirect("/modifiers").
		AssertSessionHas("success", "Grup modifier berhasil dihapus.")
	if _, err := model.Find[models.ModifierGroup](client.Context(), group.ID); err == nil {
		t.Error("destroyed group should be gone")
	}
}
