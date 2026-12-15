package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func itoa34P(n int64) string { return strconv.FormatInt(n, 10) }

func findPricingRule(t *testing.T, client *laraveltest.Client, name string) models.PricingRule {
	t.Helper()

	rule, err := model.Query[models.PricingRule]().WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatalf("pricing rule %q: %v", name, err)
	}

	return rule
}

// createRuleProduct creates a product through the products handler.
func createRuleProduct(t *testing.T, client *laraveltest.Client, name, price string) models.Product {
	t.Helper()

	client.Post("/products", url.Values{"name": {name}, "price": {price}})
	product, err := model.Query[models.Product]().WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatalf("product %q: %v", name, err)
	}

	return product
}

// TestPricingRuleCRUD covers the store/update/destroy cycle: a standard
// discount rule with audit, the target-mismatch normalization, a qty-break
// rule whose tiers are re-synced on update, and a delete that cascades its
// children.
func TestPricingRuleCRUD(t *testing.T) {
	client := tests.New(t)
	register(client)
	client = client.From("/pricing-rules")

	product := createRuleProduct(t, client, "Kopi Spesial Promo", "15000")

	// Store a standard discount rule scoped to the product.
	client.Post("/pricing-rules", url.Values{
		"name":           {"Diskon Kopi"},
		"kind":           {"standard_discount"},
		"is_active":      {"1"},
		"priority":       {"10"},
		"target_type":    {"product"},
		"product_id":     {itoa34P(product.ID)},
		"customer_scope": {"all"},
		"discount_type":  {"percentage"},
		"discount_value": {"10"},
	}).AssertRedirect("/pricing-rules").
		AssertSessionHas("success", "Rule promo berhasil dibuat.")

	rule := findPricingRule(t, client, "Diskon Kopi")
	if rule.Kind != "standard_discount" || rule.Priority != 10 || rule.TargetType != "product" {
		t.Errorf("stored rule %+v has wrong kind/priority/target", rule)
	}
	if rule.ProductID == nil || *rule.ProductID != product.ID {
		t.Errorf("stored rule product_id should point at the product, got %+v", rule.ProductID)
	}
	if rule.DiscountType != "percentage" || rule.DiscountValue != 10 {
		t.Errorf("stored discount %+v/%d should be percentage/10", rule.DiscountType, rule.DiscountValue)
	}
	if rule.OutletID != nil || rule.CreatedBy == nil || *rule.CreatedBy == 0 {
		t.Errorf("stored rule outlet_id should be nil and created_by set, got %+v", rule)
	}

	audit, err := model.Query[models.AuditLog]().
		WhereEq("tenant_id", rule.TenantID).
		WhereEq("event", "pricing_rule.created").
		First(client.Context())
	if err != nil {
		t.Fatalf("create audit missing: %v", err)
	}
	if audit.Description != "Rule promo/harga dibuat." || audit.AuditableID == nil || *audit.AuditableID != rule.ID {
		t.Errorf("create audit %+v should describe the rule", audit)
	}

	// Index renders the rule list; the Inertia page itself comes with the
	// frontend phase.
	client.Get("/pricing-rules").AssertOK()

	// Update with target_type all normalizes product_id away (PHP normalize).
	client.Patch("/pricing-rules/"+itoa34P(rule.ID), url.Values{
		"name":           {"Diskon Semua"},
		"kind":           {"standard_discount"},
		"is_active":      {"1"},
		"priority":       {"15"},
		"target_type":    {"all"},
		"product_id":     {itoa34P(product.ID)},
		"customer_scope": {"all"},
		"discount_type":  {"percentage"},
		"discount_value": {"5"},
	}).AssertRedirect("/pricing-rules").
		AssertSessionHas("success", "Rule promo berhasil diperbarui.")

	updated, err := model.Find[models.PricingRule](client.Context(), rule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Diskon Semua" || updated.Priority != 15 {
		t.Errorf("update did not apply, got %+v", updated)
	}
	if updated.ProductID != nil {
		t.Errorf("target all should null out product_id, got %d", *updated.ProductID)
	}
	if updated.CategoryID != nil {
		t.Errorf("target all should null out category_id, got %d", *updated.CategoryID)
	}

	if _, err := model.Query[models.AuditLog]().
		WhereEq("event", "pricing_rule.updated").
		First(client.Context()); err != nil {
		t.Fatalf("update audit missing: %v", err)
	}

	// Store a qty-break rule with tiers out of order; they must be stored
	// sorted by min_qty.
	client.Post("/pricing-rules", url.Values{
		"name":                          {"Grosir Kopi"},
		"kind":                          {"qty_break"},
		"is_active":                     {"1"},
		"priority":                      {"20"},
		"target_type":                   {"all"},
		"customer_scope":                {"all"},
		"discount_type":                 {"fixed_price"},
		"discount_value":                {"0"},
		"qty_breaks[1][min_qty]":        {"6"},
		"qty_breaks[1][discount_type]":  {"fixed_price"},
		"qty_breaks[1][discount_value]": {"10000"},
		"qty_breaks[0][min_qty]":        {"3"},
		"qty_breaks[0][discount_type]":  {"fixed_price"},
		"qty_breaks[0][discount_value]": {"12000"},
	}).AssertRedirect("/pricing-rules")

	breakRule := findPricingRule(t, client, "Grosir Kopi")
	breaks, err := model.Query[models.PricingRuleQtyBreak]().
		WhereEq("pricing_rule_id", breakRule.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(breaks) != 2 {
		t.Fatalf("expected 2 qty breaks, got %d", len(breaks))
	}
	if breaks[0].MinQty != 3 || breaks[1].MinQty != 6 {
		t.Errorf("qty breaks should be sorted by min_qty, got %+v", breaks)
	}

	// Update re-syncs the relations: the old tier disappears and the new one
	// takes its place.
	client.Patch("/pricing-rules/"+itoa34P(breakRule.ID), url.Values{
		"name":                          {"Grosir Kopi 2"},
		"kind":                          {"qty_break"},
		"is_active":                     {"1"},
		"priority":                      {"25"},
		"target_type":                   {"all"},
		"customer_scope":                {"all"},
		"discount_type":                 {"fixed_price"},
		"discount_value":                {"0"},
		"qty_breaks[0][min_qty]":        {"10"},
		"qty_breaks[0][discount_type]":  {"fixed_price"},
		"qty_breaks[0][discount_value]": {"9000"},
	}).AssertRedirect("/pricing-rules")

	newBreaks, err := model.Query[models.PricingRuleQtyBreak]().
		WhereEq("pricing_rule_id", breakRule.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(newBreaks) != 1 || newBreaks[0].MinQty != 10 || newBreaks[0].DiscountValue != 9000 {
		t.Errorf("update should replace qty breaks, got %+v", newBreaks)
	}

	// Show renders one rule with its children.
	client.Get("/pricing-rules/" + itoa34P(breakRule.ID)).AssertOK()

	// Preview runs the pricing engine on a sample cart of the tenant's
	// products at the rule's qty-break tier quantity.
	client.Post("/pricing-rules/"+itoa34P(breakRule.ID)+"/preview", url.Values{
		"name":                          {"Grosir Kopi"},
		"kind":                          {"qty_break"},
		"is_active":                     {"1"},
		"priority":                      {"25"},
		"target_type":                   {"all"},
		"customer_scope":                {"all"},
		"discount_type":                 {"fixed_price"},
		"discount_value":                {"0"},
		"preview_quantity_multiplier":   {"10"},
		"qty_breaks[0][min_qty]":        {"10"},
		"qty_breaks[0][discount_type]":  {"fixed_price"},
		"qty_breaks[0][discount_value]": {"9000"},
	}).AssertStatus(200)

	// Destroy removes the rule; its children go with it on cascade.
	client.Delete("/pricing-rules/"+itoa34P(breakRule.ID)).
		AssertRedirect("/pricing-rules").
		AssertSessionHas("success", "Rule promo berhasil dihapus.")

	if _, err := model.Find[models.PricingRule](client.Context(), breakRule.ID); err == nil {
		t.Error("pricing rule should be deleted")
	}
	for i := range newBreaks {
		if _, err := model.Find[models.PricingRuleQtyBreak](client.Context(), newBreaks[i].ID); err == nil {
			t.Error("qty break should be deleted with the rule")
		}
	}

	if _, err := model.Query[models.AuditLog]().
		WhereEq("event", "pricing_rule.deleted").
		First(client.Context()); err != nil {
		t.Fatalf("delete audit missing: %v", err)
	}
}

// TestPricingRuleValidation covers the cross-field checks: a bundle with one
// item, a percentage above 100, a product target without a product, and the
// member-only loyalty tier normalization.
func TestPricingRuleValidation(t *testing.T) {
	client := tests.New(t)
	register(client)
	client = client.From("/pricing-rules")

	product := createRuleProduct(t, client, "Teh Manis Promo", "8000")

	base := func() url.Values {
		return url.Values{
			"name":           {"Promo Validasi"},
			"kind":           {"standard_discount"},
			"is_active":      {"1"},
			"priority":       {"1"},
			"target_type":    {"product"},
			"product_id":     {itoa34P(product.ID)},
			"customer_scope": {"all"},
			"discount_type":  {"percentage"},
			"discount_value": {"10"},
		}
	}

	// An inactive create keeps is_active false despite the column default.
	client.Post("/pricing-rules", url.Values{
		"name":           {"Promo Nonaktif"},
		"kind":           {"standard_discount"},
		"is_active":      {"0"},
		"priority":       {"2"},
		"target_type":    {"all"},
		"customer_scope": {"all"},
		"discount_type":  {"percentage"},
		"discount_value": {"5"},
	}).AssertRedirect("/pricing-rules")

	inactive := findPricingRule(t, client, "Promo Nonaktif")
	if inactive.IsActive {
		t.Error("is_active should be false when the form sends 0")
	}

	// A bundle with a single item is rejected.
	bundle := base()
	bundle.Set("kind", "bundle_price")
	bundle.Set("bundle_items[0][product_id]", itoa34P(product.ID))
	bundle.Set("bundle_items[0][qty]", "1")
	client.Post("/pricing-rules", bundle).
		AssertRedirect("/pricing-rules").AssertInvalid("bundle_items")

	// A percentage above 100 is rejected.
	over := base()
	over.Set("discount_value", "150")
	client.Post("/pricing-rules", over).
		AssertRedirect("/pricing-rules").AssertInvalid("discount_value")

	// A product target without a product is rejected.
	noProduct := base()
	noProduct.Del("product_id")
	client.Post("/pricing-rules", noProduct).
		AssertRedirect("/pricing-rules").AssertInvalid("product_id")

	// Member scope keeps deduplicated tiers; other scopes drop them.
	client.Post("/pricing-rules", url.Values{
		"name":                     {"Promo Member"},
		"kind":                     {"standard_discount"},
		"is_active":                {"1"},
		"priority":                 {"3"},
		"target_type":              {"all"},
		"customer_scope":           {"member"},
		"eligible_loyalty_tiers[]": {"gold", "gold", "silver"},
		"discount_type":            {"percentage"},
		"discount_value":           {"20"},
	}).AssertRedirect("/pricing-rules")

	memberRule := findPricingRule(t, client, "Promo Member")
	if len(memberRule.EligibleLoyaltyTiers) != 2 {
		t.Errorf("member tiers should be deduplicated, got %+v", memberRule.EligibleLoyaltyTiers)
	}

	client.Patch("/pricing-rules/"+itoa34P(memberRule.ID), url.Values{
		"name":                     {"Promo Member 2"},
		"kind":                     {"standard_discount"},
		"is_active":                {"1"},
		"priority":                 {"3"},
		"target_type":              {"all"},
		"customer_scope":           {"all"},
		"eligible_loyalty_tiers[]": {"gold"},
		"discount_type":            {"percentage"},
		"discount_value":           {"20"},
	}).AssertRedirect("/pricing-rules")

	demoted, err := model.Find[models.PricingRule](client.Context(), memberRule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(demoted.EligibleLoyaltyTiers) != 0 {
		t.Errorf("non-member scope should drop loyalty tiers, got %+v", demoted.EligibleLoyaltyTiers)
	}
}
