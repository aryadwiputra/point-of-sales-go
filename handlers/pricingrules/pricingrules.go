package pricingrules

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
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

const dateLayout = "2006-01-02"

// Rule kinds, targets, scopes, and discount types mirror the PHP
// PricingRule constants.
const (
	kindStandardDiscount = "standard_discount"
	kindQtyBreak         = "qty_break"
	kindBundlePrice      = "bundle_price"
	kindBuyXGetY         = "buy_x_get_y"

	targetAll      = "all"
	targetProduct  = "product"
	targetCategory = "category"

	scopeAll        = "all"
	scopeWalkIn     = "walk_in"
	scopeRegistered = "registered"
	scopeMember     = "member"

	typePercentage  = "percentage"
	typeFixedAmount = "fixed_amount"
	typeFixedPrice  = "fixed_price"

	roleBuy = "buy"
	roleGet = "get"
)

var tierOptions = []struct {
	Value string
	Label string
}{
	{"regular", "Regular"},
	{"silver", "Silver"},
	{"gold", "Gold"},
	{"platinum", "Platinum"},
}

// QtyBreak is one tiered discount step of a qty-break rule.
type QtyBreak struct {
	MinQty        int    `json:"min_qty"`
	DiscountType  string `json:"discount_type"`
	DiscountValue int64  `json:"discount_value"`
	SortOrder     int    `json:"sort_order"`
}

func (q *QtyBreak) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.MinQty, rule.Required, rule.Min(1)),
		rule.Field(&q.DiscountType, rule.Required, rule.In(typePercentage, typeFixedAmount, typeFixedPrice)),
		rule.Field(&q.DiscountValue, rule.Min(0)),
		rule.Field(&q.SortOrder, rule.Min(0)),
	)
}

// BundleItem is one product line of a bundle rule.
type BundleItem struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
	SortOrder int   `json:"sort_order"`
}

func (b *BundleItem) Rules() validation.Rules {
	return validation.For(b,
		rule.Field(&b.ProductID, rule.Required),
		rule.Field(&b.Qty, rule.Required, rule.Min(1)),
		rule.Field(&b.SortOrder, rule.Min(0)),
	)
}

// BuyGetItem is one product of a buy-x-get-y rule.
type BuyGetItem struct {
	ProductID int64  `json:"product_id"`
	Role      string `json:"role"`
	Qty       int    `json:"qty"`
	SortOrder int    `json:"sort_order"`
}

func (g *BuyGetItem) Rules() validation.Rules {
	return validation.For(g,
		rule.Field(&g.ProductID, rule.Required),
		rule.Field(&g.Role, rule.Required, rule.In(roleBuy, roleGet)),
		rule.Field(&g.Qty, rule.Required, rule.Min(1)),
		rule.Field(&g.SortOrder, rule.Min(0)),
	)
}

// SaveRule is the pricing rule create/edit form. The kind-specific relation
// rows post as nested arrays (qty_breaks[0][min_qty] and so on). IsActive is
// a pointer so a false checkbox survives the model's db:",default" tag.
type SaveRule struct {
	Name                      string       `json:"name"`
	Kind                      string       `json:"kind"`
	IsActive                  *bool        `json:"is_active"`
	Priority                  int          `json:"priority"`
	TargetType                string       `json:"target_type"`
	ProductID                 *int64       `json:"product_id"`
	CategoryID                *int64       `json:"category_id"`
	CustomerScope             string       `json:"customer_scope"`
	EligibleLoyaltyTiers      []string     `json:"eligible_loyalty_tiers"`
	DiscountType              string       `json:"discount_type"`
	DiscountValue             int64        `json:"discount_value"`
	PreviewQuantityMultiplier int          `json:"preview_quantity_multiplier"`
	StartsAt                  *string      `json:"starts_at"`
	EndsAt                    *string      `json:"ends_at"`
	Notes                     *string      `json:"notes"`
	QtyBreaks                 []QtyBreak   `json:"qty_breaks"`
	BundleItems               []BundleItem `json:"bundle_items"`
	BuyGetItems               []BuyGetItem `json:"buy_get_items"`
}

func (f *SaveRule) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Kind, rule.Required, rule.In(kindStandardDiscount, kindQtyBreak, kindBundlePrice, kindBuyXGetY)),
		rule.Field(&f.Priority, rule.Min(0)),
		rule.Field(&f.TargetType, rule.Required, rule.In(targetAll, targetProduct, targetCategory)),
		rule.Field(&f.ProductID, rule.Min(1)),
		rule.Field(&f.CategoryID, rule.Min(1)),
		rule.Field(&f.CustomerScope, rule.Required, rule.In(scopeAll, scopeWalkIn, scopeRegistered, scopeMember)),
		rule.Field(&f.EligibleLoyaltyTiers, rule.Max(10), rule.Each(rule.In(tierValues()...))),
		rule.Field(&f.DiscountType, rule.Required, rule.In(typePercentage, typeFixedAmount, typeFixedPrice)),
		rule.Field(&f.DiscountValue, rule.Min(0)),
		rule.Field(&f.PreviewQuantityMultiplier, rule.Min(0)),
		rule.Field(&f.StartsAt, rule.Min(1), rule.DateFormat(dateLayout, time.RFC3339)),
		rule.Field(&f.EndsAt, rule.Min(1), rule.DateFormat(dateLayout, time.RFC3339)),
		rule.Field(&f.Notes, rule.Max(1000)),
		rule.Field(&f.QtyBreaks, rule.Max(50)),
		rule.Field(&f.BundleItems, rule.Max(50)),
		rule.Field(&f.BuyGetItems, rule.Max(50)),
	)
}

func tierValues() []string {
	out := make([]string, 0, len(tierOptions))
	for _, tier := range tierOptions {
		out = append(out, tier.Value)
	}

	return out
}

// Index is the tenant's pricing rules ordered by priority, with each rule's
// child row counts and the form options (products, categories, tiers).
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	rules, err := model.Query[models.PricingRule]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("priority").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts, err := childCounts(r, rules)
	if err != nil {
		return web.Fail(err)
	}

	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PricingRules/Index", inertia.Props{
		"rules":       rules,
		"counts":      counts,
		"products":    products,
		"categories":  categories,
		"tierOptions": tierOptions,
	})
}

// Create renders the new-rule form with the same options as Index.
func Create(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PricingRules/Create", inertia.Props{
		"products":    products,
		"categories":  categories,
		"tierOptions": tierOptions,
	})
}

// Show is one pricing rule with its qty-break, bundle, and buy-get rows.
func Show(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	rule, err := scopedRule(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	qtyBreaks, bundleItems, buyGetItems, err := children(r, rule.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PricingRules/Show", inertia.Props{
		"rule":        rule,
		"qtyBreaks":   qtyBreaks,
		"bundleItems": bundleItems,
		"buyGetItems": buyGetItems,
	})
}

// Preview runs the pricing engine on a sample cart built from the form's
// participant products and returns the discounted lines.
func Preview(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	form, err := r.Validate[SaveRule]()
	if err != nil {
		return web.Fail(err)
	}

	if invalid := checkRule(r, tenant.ID, &form); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	rule := ruleFromForm(tenant.ID, &form)

	lines, err := previewLines(r, tenant.ID, &rule, &form)
	if err != nil {
		return web.Fail(err)
	}

	result, err := actions.ApplyPricing(r, tenant.ID, lines, nil)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"success":       true,
		"lines":         result.Lines,
		"baseSubtotal":  result.BaseSubtotal,
		"discountTotal": result.DiscountTotal,
		"subtotalAfter": result.SubtotalAfter,
		"rule":          rule,
	})
}

// previewLines builds a sample cart from the form's participants: the
// bundle/buy-get product lines, the rule's target product, or three of the
// tenant's products, each at the preview quantity.
func previewLines(r *web.Request, tenantID int64, rule *models.PricingRule, form *SaveRule) ([]actions.PricingInput, error) {
	products, err := previewProducts(r, tenantID, form)
	if err != nil {
		return nil, err
	}
	if len(products) == 0 {
		return nil, nil
	}

	qty := previewQuantity(r, rule, form)

	lines := make([]actions.PricingInput, 0, len(products))
	for i := range products {
		lines = append(lines, actions.PricingInput{
			ProductID: products[i].ID,
			Qty:       qty,
			Price:     products[i].Price,
		})
	}

	return lines, nil
}

// previewProducts collects the sample cart's products: the rule's target
// product, its bundle/buy-get participants, or the tenant's products.
func previewProducts(r *web.Request, tenantID int64, form *SaveRule) ([]models.Product, error) {
	var ids []int64

	if form.ProductID != nil && *form.ProductID > 0 {
		ids = append(ids, *form.ProductID)
	}
	ids = append(ids, participantProductIDs(form)...)

	if len(ids) > 0 {
		products, err := model.Query[models.Product]().
			WhereEq("tenant_id", tenantID).
			WhereIn("id", ids).
			Get(r)
		if err != nil {
			return nil, err
		}

		return products, nil
	}

	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenantID).
		OrderBy("name").
		Limit(3).
		Get(r)
	if err != nil {
		return nil, err
	}

	return products, nil
}

// participantProductIDs returns the bundle and buy-get form products, in
// order and without duplicates.
func participantProductIDs(form *SaveRule) []int64 {
	ids := make([]int64, 0, len(form.BundleItems)+len(form.BuyGetItems))
	for i := range form.BundleItems {
		ids = append(ids, form.BundleItems[i].ProductID)
	}
	for i := range form.BuyGetItems {
		ids = append(ids, form.BuyGetItems[i].ProductID)
	}

	return slices.Compact(ids)
}

// previewQuantity is the sample cart quantity: the preview multiplier when
// set, else the lowest qty-break tier's min_qty, else one.
func previewQuantity(r *web.Request, rule *models.PricingRule, form *SaveRule) int {
	if rule.PreviewQuantityMultiplier > 1 {
		return rule.PreviewQuantityMultiplier
	}

	if rule.Kind == kindQtyBreak && len(form.QtyBreaks) > 0 {
		lowest := form.QtyBreaks[0].MinQty
		for i := range form.QtyBreaks {
			if form.QtyBreaks[i].MinQty < lowest {
				lowest = form.QtyBreaks[i].MinQty
			}
		}

		return lowest
	}

	return 1
}

// Store creates a pricing rule and syncs its relations.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveRule]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePricingRules()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	if invalid := checkRule(r, tenant.ID, &form); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	rule := ruleFromForm(tenant.ID, &form)
	rule.CreatedBy = createdBy(r)
	// is_active carries db:",default", so an explicit false would be omitted
	// from the insert and the column default (true) would win; write it back.
	inactive := form.IsActive != nil && !*form.IsActive
	if err := model.Create(r, &rule); err != nil {
		return web.Fail(err)
	}
	if inactive {
		if _, err := model.Query[models.PricingRule]().
			WhereEq("id", rule.ID).
			Update(r, db.Values{"is_active": false}); err != nil {
			return web.Fail(err)
		}
		rule.IsActive = false
	}

	if err := syncRelations(r, rule.ID, &form); err != nil {
		return web.Fail(err)
	}

	auditRule(r, tenant.ID, rule.ID, "pricing_rule.created", "Rule promo/harga dibuat.", nil, rulePayload(r, &rule))

	return web.Back().With("success", "Rule promo berhasil dibuat.")
}

// Update changes a pricing rule and re-syncs its relations: the old child
// rows are deleted and the form's rows recreated, PHP-style.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SaveRule]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePricingRules()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	rule, err := scopedRule(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	if invalid := checkRule(r, tenant.ID, &form); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	before := rulePayload(r, &rule)

	updated := ruleFromForm(tenant.ID, &form)
	rule.Name = updated.Name
	rule.Kind = updated.Kind
	rule.IsActive = updated.IsActive
	rule.Priority = updated.Priority
	rule.TargetType = updated.TargetType
	rule.ProductID = updated.ProductID
	rule.CategoryID = updated.CategoryID
	rule.CustomerScope = updated.CustomerScope
	rule.EligibleLoyaltyTiers = updated.EligibleLoyaltyTiers
	rule.DiscountType = updated.DiscountType
	rule.DiscountValue = updated.DiscountValue
	rule.PreviewQuantityMultiplier = updated.PreviewQuantityMultiplier
	rule.StartsAt = updated.StartsAt
	rule.EndsAt = updated.EndsAt
	rule.Notes = updated.Notes
	if err := model.Save(r, &rule); err != nil {
		return web.Fail(err)
	}

	if err := syncRelations(r, rule.ID, &form); err != nil {
		return web.Fail(err)
	}

	auditRule(r, tenant.ID, rule.ID, "pricing_rule.updated", "Rule promo/harga diperbarui.", before, rulePayload(r, &rule))

	return web.Back().With("success", "Rule promo berhasil diperbarui.")
}

// Destroy deletes a pricing rule; its child rows go with it on cascade.
func Destroy(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	rule, err := scopedRule(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManagePricingRules()); err != nil {
		return web.Fail(err)
	}

	before := rulePayload(r, &rule)

	if err := model.Delete(r, &rule); err != nil {
		return web.Fail(err)
	}

	auditRule(r, tenant.ID, rule.ID, "pricing_rule.deleted", "Rule promo/harga dihapus.", before, nil)

	return web.Back().With("success", "Rule promo berhasil dihapus.")
}

// checkRule reports the PHP withValidator rules Rules can't express:
// kind-conditional presence, the percentage ceiling, and unknown target
// product/category ids.
func checkRule(r *web.Request, tenantID int64, form *SaveRule) validation.Errors {
	var invalid validation.Errors

	switch form.TargetType {
	case targetProduct:
		if form.ProductID == nil || *form.ProductID == 0 {
			invalid.Add("product_id", "Produk wajib dipilih untuk target produk.")
		}
	case targetCategory:
		if form.CategoryID == nil || *form.CategoryID == 0 {
			invalid.Add("category_id", "Kategori wajib dipilih untuk target kategori.")
		}
	}

	switch form.Kind {
	case kindQtyBreak:
		if len(form.QtyBreaks) < 1 {
			invalid.Add("qty_breaks", "Qty break minimal satu langkah diskon.")
		}
	case kindBundlePrice:
		if len(form.BundleItems) < 2 {
			invalid.Add("bundle_items", "Bundle price minimal dua produk.")
		}
	case kindBuyXGetY:
		buyCount := 0
		for i := range form.BuyGetItems {
			if form.BuyGetItems[i].Role == roleBuy {
				buyCount++
			}
		}
		if buyCount < 1 || len(form.BuyGetItems)-buyCount < 1 {
			invalid.Add("buy_get_items", "Buy X Get Y minimal satu item buy dan satu item get.")
		}
	}

	if form.DiscountType == typePercentage && form.DiscountValue > 100 {
		invalid.Add("discount_value", "Nilai diskon percentage maksimal 100.")
	}

	if form.StartsAt != nil {
		starts := parseMoment(*form.StartsAt)
		if form.EndsAt != nil {
			if ends := parseMoment(*form.EndsAt); starts != nil && ends != nil && ends.Before(*starts) {
				invalid.Add("ends_at", "Tanggal selesai harus setelah atau sama dengan tanggal mulai.")
			}
		}
	}

	productIDs := slices.Clone(targetProductIDs(form))
	if len(productIDs) > 0 {
		found, err := model.Query[models.Product]().
			WhereEq("tenant_id", tenantID).
			WhereIn("id", productIDs).
			Count(r)
		if err == nil && int(found) != len(productIDs) {
			invalid.Add("product_id", "Produk tidak ditemukan.")
		}
	}
	if form.CategoryID != nil && *form.CategoryID > 0 {
		found, err := model.Query[models.Category]().
			WhereEq("tenant_id", tenantID).
			WhereEq("id", *form.CategoryID).
			Count(r)
		if err == nil && found == 0 {
			invalid.Add("category_id", "Kategori tidak ditemukan.")
		}
	}

	return invalid
}

// targetProductIDs collects every product id the form references: the rule
// target plus bundle and buy-get participants.
func targetProductIDs(form *SaveRule) []int64 {
	ids := make([]int64, 0, len(form.BundleItems)+len(form.BuyGetItems)+1)
	if form.ProductID != nil && *form.ProductID > 0 {
		ids = append(ids, *form.ProductID)
	}
	for i := range form.BundleItems {
		ids = append(ids, form.BundleItems[i].ProductID)
	}
	for i := range form.BuyGetItems {
		ids = append(ids, form.BuyGetItems[i].ProductID)
	}

	return slices.Compact(ids)
}

// ruleFromForm builds the rule model from a validated form, applying the PHP
// normalization: mismatched target fields nulled, tiers only under member
// scope (deduplicated), preview multiplier floored at 1, bundle discounts
// forced to fixed_price, and buy-x-get-y to a zero fixed_amount.
func ruleFromForm(tenantID int64, form *SaveRule) models.PricingRule {
	if form.TargetType != targetProduct {
		form.ProductID = nil
	}
	if form.TargetType != targetCategory {
		form.CategoryID = nil
	}
	if form.CustomerScope != scopeMember {
		form.EligibleLoyaltyTiers = nil
	} else {
		tiers := slices.Clone(form.EligibleLoyaltyTiers)
		slices.Sort(tiers)
		form.EligibleLoyaltyTiers = slices.Compact(tiers)
	}

	rule := models.PricingRule{
		TenantID:                  tenantID,
		OutletID:                  nil,
		Name:                      form.Name,
		Kind:                      form.Kind,
		IsActive:                  form.IsActive == nil || *form.IsActive,
		Priority:                  form.Priority,
		TargetType:                form.TargetType,
		ProductID:                 form.ProductID,
		CategoryID:                form.CategoryID,
		CustomerScope:             form.CustomerScope,
		EligibleLoyaltyTiers:      form.EligibleLoyaltyTiers,
		DiscountType:              form.DiscountType,
		DiscountValue:             form.DiscountValue,
		PreviewQuantityMultiplier: max(form.PreviewQuantityMultiplier, 1),
	}

	switch form.Kind {
	case kindBundlePrice:
		rule.DiscountType = typeFixedPrice
	case kindBuyXGetY:
		rule.DiscountType = typeFixedAmount
		rule.DiscountValue = 0
	}

	if form.StartsAt != nil && strings.TrimSpace(*form.StartsAt) != "" {
		rule.StartsAt = parseMoment(*form.StartsAt)
	}
	if form.EndsAt != nil && strings.TrimSpace(*form.EndsAt) != "" {
		rule.EndsAt = parseMoment(*form.EndsAt)
	}

	return rule
}

// parseMoment converts a posted date string to time.Time, accepting
// "2006-01-02" and RFC 3339 timestamps.
func parseMoment(raw string) *time.Time {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return &t
	}
	if t, err := time.Parse(dateLayout, raw); err == nil {
		return &t
	}

	return nil
}

// syncRelations deletes every child row of the three kinds and recreates the
// form's rows, PHP-style: only the active kind's rows are stored, qty-break
// rows sorted by min_qty.
func syncRelations(r *web.Request, ruleID int64, form *SaveRule) error {
	qtyBreaks := slices.Clone(form.QtyBreaks)
	slices.SortFunc(qtyBreaks, func(a, b QtyBreak) int {
		if a.MinQty < b.MinQty {
			return -1
		}
		if a.MinQty > b.MinQty {
			return 1
		}

		return 0
	})

	rel := &relations{}
	switch form.Kind {
	case kindQtyBreak:
		for i := range qtyBreaks {
			rel.qtyBreaks = append(rel.qtyBreaks, models.PricingRuleQtyBreak{
				MinQty:        qtyBreaks[i].MinQty,
				DiscountType:  qtyBreaks[i].DiscountType,
				DiscountValue: qtyBreaks[i].DiscountValue,
				SortOrder:     qtyBreaks[i].SortOrder,
			})
		}
	case kindBundlePrice:
		for i := range form.BundleItems {
			rel.bundleItems = append(rel.bundleItems, models.PricingRuleBundleItem{
				ProductID: form.BundleItems[i].ProductID,
				Qty:       form.BundleItems[i].Qty,
				SortOrder: form.BundleItems[i].SortOrder,
			})
		}
	case kindBuyXGetY:
		for i := range form.BuyGetItems {
			rel.buyGetItems = append(rel.buyGetItems, models.PricingRuleBuyGetItem{
				ProductID: form.BuyGetItems[i].ProductID,
				Role:      form.BuyGetItems[i].Role,
				Qty:       form.BuyGetItems[i].Qty,
				SortOrder: form.BuyGetItems[i].SortOrder,
			})
		}
	}

	if _, err := model.Query[models.PricingRuleQtyBreak]().WhereEq("pricing_rule_id", ruleID).Delete(r); err != nil {
		return err
	}
	if _, err := model.Query[models.PricingRuleBundleItem]().WhereEq("pricing_rule_id", ruleID).Delete(r); err != nil {
		return err
	}
	if _, err := model.Query[models.PricingRuleBuyGetItem]().WhereEq("pricing_rule_id", ruleID).Delete(r); err != nil {
		return err
	}

	for i := range rel.qtyBreaks {
		rel.qtyBreaks[i].PricingRuleID = ruleID
		if err := model.Create(r, &rel.qtyBreaks[i]); err != nil {
			return err
		}
	}
	for i := range rel.bundleItems {
		rel.bundleItems[i].PricingRuleID = ruleID
		if err := model.Create(r, &rel.bundleItems[i]); err != nil {
			return err
		}
	}
	for i := range rel.buyGetItems {
		rel.buyGetItems[i].PricingRuleID = ruleID
		if err := model.Create(r, &rel.buyGetItems[i]); err != nil {
			return err
		}
	}

	return nil
}

// relations holds the normalized child rows of one pricing rule.
type relations struct {
	qtyBreaks   []models.PricingRuleQtyBreak
	bundleItems []models.PricingRuleBundleItem
	buyGetItems []models.PricingRuleBuyGetItem
}

// scopedRule finds the tenant's rule for the {pricing_rule} route parameter.
func scopedRule(r *web.Request, tenantID int64) (models.PricingRule, error) {
	return model.Query[models.PricingRule]().
		WhereEq("tenant_id", tenantID).
		FromRoute(r, "pricing_rule")
}

// children loads one rule's three child row sets, ordered.
func children(r *web.Request, ruleID int64) ([]models.PricingRuleQtyBreak, []models.PricingRuleBundleItem, []models.PricingRuleBuyGetItem, error) {
	qtyBreaks, err := model.Query[models.PricingRuleQtyBreak]().
		WhereEq("pricing_rule_id", ruleID).
		OrderBy("min_qty").
		Get(r)
	if err != nil {
		return nil, nil, nil, err
	}
	bundleItems, err := model.Query[models.PricingRuleBundleItem]().
		WhereEq("pricing_rule_id", ruleID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return nil, nil, nil, err
	}
	buyGetItems, err := model.Query[models.PricingRuleBuyGetItem]().
		WhereEq("pricing_rule_id", ruleID).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return nil, nil, nil, err
	}

	return qtyBreaks, bundleItems, buyGetItems, nil
}

// childCounts counts the qty-break, bundle, and buy-get rows per rule in
// three queries, keyed by rule ID.
func childCounts(r *web.Request, rules []models.PricingRule) (map[int64][3]int, error) {
	counts := make(map[int64][3]int, len(rules))
	if len(rules) == 0 {
		return counts, nil
	}

	ruleIDs := make([]int64, 0, len(rules))
	for i := range rules {
		ruleIDs = append(ruleIDs, rules[i].ID)
	}

	qtyBreaks, err := model.Query[models.PricingRuleQtyBreak]().WhereIn("pricing_rule_id", ruleIDs).Get(r)
	if err != nil {
		return nil, err
	}
	bundleItems, err := model.Query[models.PricingRuleBundleItem]().WhereIn("pricing_rule_id", ruleIDs).Get(r)
	if err != nil {
		return nil, err
	}
	buyGetItems, err := model.Query[models.PricingRuleBuyGetItem]().WhereIn("pricing_rule_id", ruleIDs).Get(r)
	if err != nil {
		return nil, err
	}

	for i := range qtyBreaks {
		count := counts[qtyBreaks[i].PricingRuleID]
		count[0]++
		counts[qtyBreaks[i].PricingRuleID] = count
	}
	for i := range bundleItems {
		count := counts[bundleItems[i].PricingRuleID]
		count[1]++
		counts[bundleItems[i].PricingRuleID] = count
	}
	for i := range buyGetItems {
		count := counts[buyGetItems[i].PricingRuleID]
		count[2]++
		counts[buyGetItems[i].PricingRuleID] = count
	}

	return counts, nil
}

func createdBy(r *web.Request) *int64 {
	user := models.CurrentUser(r)
	if user == nil {
		return nil
	}

	return new(user.ID)
}

// auditRule logs one pricing rule change with its before/after payload.
func auditRule(r *web.Request, tenantID, ruleID int64, event, description string, before, after *auditPayload) {
	_ = actions.Audit(r, tenantID, createdBy(r), event, "pricing_rules", new("pricing_rule"), new(ruleID), description, before, after)
}

// auditPayload is the before/after audit snapshot of a rule and its children.
type auditPayload struct {
	Name                      string          `json:"name"`
	Kind                      string          `json:"kind"`
	IsActive                  bool            `json:"is_active"`
	Priority                  int             `json:"priority"`
	TargetType                string          `json:"target_type"`
	ProductID                 *int64          `json:"product_id"`
	CategoryID                *int64          `json:"category_id"`
	CustomerScope             string          `json:"customer_scope"`
	EligibleLoyaltyTiers      []string        `json:"eligible_loyalty_tiers"`
	DiscountType              string          `json:"discount_type"`
	DiscountValue             int64           `json:"discount_value"`
	PreviewQuantityMultiplier int             `json:"preview_quantity_multiplier"`
	Notes                     *string         `json:"notes"`
	QtyBreaks                 []auditQtyBreak `json:"qty_breaks"`
	BundleItems               []auditBundle   `json:"bundle_items"`
	BuyGetItems               []auditBuyGet   `json:"buy_get_items"`
}

type auditQtyBreak struct {
	MinQty        int    `json:"min_qty"`
	DiscountType  string `json:"discount_type"`
	DiscountValue int64  `json:"discount_value"`
	SortOrder     int    `json:"sort_order"`
}

type auditBundle struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
	SortOrder int   `json:"sort_order"`
}

type auditBuyGet struct {
	ProductID int64  `json:"product_id"`
	Role      string `json:"role"`
	Qty       int    `json:"qty"`
	SortOrder int    `json:"sort_order"`
}

func rulePayload(r *web.Request, rule *models.PricingRule) *auditPayload {
	qtyBreaks, bundleItems, buyGetItems, err := children(r, rule.ID)
	if err != nil {
		return nil
	}

	payload := &auditPayload{
		Name:                      rule.Name,
		Kind:                      rule.Kind,
		IsActive:                  rule.IsActive,
		Priority:                  rule.Priority,
		TargetType:                rule.TargetType,
		ProductID:                 rule.ProductID,
		CategoryID:                rule.CategoryID,
		CustomerScope:             rule.CustomerScope,
		EligibleLoyaltyTiers:      rule.EligibleLoyaltyTiers,
		DiscountType:              rule.DiscountType,
		DiscountValue:             rule.DiscountValue,
		PreviewQuantityMultiplier: rule.PreviewQuantityMultiplier,
		Notes:                     rule.Notes,
	}
	for i := range qtyBreaks {
		payload.QtyBreaks = append(payload.QtyBreaks, auditQtyBreak{
			MinQty:        qtyBreaks[i].MinQty,
			DiscountType:  qtyBreaks[i].DiscountType,
			DiscountValue: qtyBreaks[i].DiscountValue,
			SortOrder:     qtyBreaks[i].SortOrder,
		})
	}
	for i := range bundleItems {
		payload.BundleItems = append(payload.BundleItems, auditBundle{
			ProductID: bundleItems[i].ProductID,
			Qty:       bundleItems[i].Qty,
			SortOrder: bundleItems[i].SortOrder,
		})
	}
	for i := range buyGetItems {
		payload.BuyGetItems = append(payload.BuyGetItems, auditBuyGet{
			ProductID: buyGetItems[i].ProductID,
			Role:      buyGetItems[i].Role,
			Qty:       buyGetItems[i].Qty,
			SortOrder: buyGetItems[i].SortOrder,
		})
	}

	return payload
}
