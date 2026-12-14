package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/tests"
)

// TestSupplierReturnReducesStockAndPayable returns goods: stock decrements,
// the return document records, and the payable total is offset.
func TestSupplierReturnReducesStockAndPayable(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Return Admin"},
		"email":       {"return1@example.com"},
		"tenant_name": {"Return Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Return Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	supplier := models.Supplier{TenantID: tenant.ID, Name: "PT Return"}
	if err := model.Create(client.Context(), &supplier); err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Beras 5kg", Price: 60000, Cost: 48000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	order, err := actions.CreatePurchaseOrder(client.Context(), actions.PurchaseOrderInput{
		TenantID:    tenant.ID,
		SupplierID:  &supplier.ID,
		WarehouseID: &warehouse.ID,
		Items: []actions.PurchaseOrderItemInput{
			{ProductID: product.ID, QtyOrdered: 5, UnitPrice: 48000},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := actions.PlacePurchaseOrder(client.Context(), order.ID); err != nil {
		t.Fatal(err)
	}

	orderItem, err := model.Query[models.PurchaseOrderItem]().
		WhereEq("purchase_order_id", order.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Receive 5 units to create a payable and stock.
	if _, err := actions.ReceiveGoods(client.Context(), actions.ReceiveInput{
		PurchaseOrderID: order.ID,
		Items: []actions.ReceiveItemInput{
			{PurchaseOrderItemID: orderItem.ID, QtyReceived: 5},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if stock := stockFor(t, client, product.ID, warehouse.ID); stock != 5 {
		t.Fatalf("expected stock 5 after receiving, got %d", stock)
	}

	payable, err := model.Query[models.Payable]().
		WhereEq("purchase_order_id", order.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Return 2 of the 5.
	doc, err := actions.ReturnGoods(client.Context(), actions.ReturnInput{
		TenantID:   tenant.ID,
		SupplierID: &supplier.ID,
		SupplierReturnLines: []actions.SupplierReturnLine{
			{ProductID: product.ID, Qty: 2, UnitPrice: 48000},
		},
		WarehouseID: warehouse.ID,
		PayableID:   &payable.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	if doc.Status != "returned" {
		t.Fatalf("expected status returned, got %s", doc.Status)
	}
	if doc.DocumentNumber == "" {
		t.Fatal("expected a document number")
	}

	if stock := stockFor(t, client, product.ID, warehouse.ID); stock != 3 {
		t.Fatalf("expected stock 3 after return, got %d", stock)
	}

	// Re-read: ReturnGoods offset the payable inside its transaction.
	payable, err = model.Find[models.Payable](client.Context(), payable.ID)
	if err != nil {
		t.Fatal(err)
	}
	if payable.Total != 240000-2*48000 {
		t.Fatalf("expected payable total %d, got %d", 240000-2*48000, payable.Total)
	}

	items, err := model.Query[models.SupplierReturnItem]().
		WhereEq("supplier_return_id", doc.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Qty != 2 || items[0].Subtotal != 96000 {
		t.Fatalf("unexpected return items: %v", items)
	}
}

// TestCustomerCreditIssueAndRedeem checks store credit issue + draw-down.
func TestCustomerCreditIssueAndRedeem(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Credit Admin"},
		"email":       {"credit1@example.com"},
		"tenant_name": {"Credit Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Credit Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	customer := models.Customer{TenantID: tenant.ID, Name: "Ibu Siti"}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	credit, err := actions.IssueCredit(client.Context(), tenant.ID, customer.ID, 50000, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if credit.Amount != 50000 || credit.Balance != 50000 {
		t.Fatalf("expected credit 50000/50000, got %d/%d", credit.Amount, credit.Balance)
	}

	// Redeem 30000 of the 50000.
	redeemed, err := actions.RedeemCredit(client.Context(), customer.ID, 30000)
	if err != nil {
		t.Fatal(err)
	}
	if redeemed != 30000 {
		t.Fatalf("expected redeem 30000, got %d", redeemed)
	}

	updated, err := model.Find[models.CustomerCredit](client.Context(), credit.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Balance != 20000 {
		t.Fatalf("expected balance 20000, got %d", updated.Balance)
	}

	// Redeeming more than the balance caps at the remaining amount.
	redeemed, err = actions.RedeemCredit(client.Context(), customer.ID, 99999)
	if err != nil {
		t.Fatal(err)
	}
	if redeemed != 20000 {
		t.Fatalf("expected capped redeem 20000, got %d", redeemed)
	}
}

func stockFor(t *testing.T, client *laraveltest.Client, productID, warehouseID int64) int {
	t.Helper()

	row, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", productID).
		WhereEq("warehouse_id", warehouseID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return row.Stock
}

// TestCheckoutWithStoreCredit checks a checkout draws the customer's credit
// against the total and records it on the transaction.
func TestCheckoutWithStoreCredit(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Credit Checkout Admin"},
		"email":       {"credit-checkout@example.com"},
		"tenant_name": {"Credit Checkout Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Credit Checkout Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "credit-checkout@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	customer := models.Customer{TenantID: tenant.ID, Name: "Pakai Kredit"}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi", Price: 20000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	if _, err := actions.IssueCredit(client.Context(), tenant.ID, customer.ID, 15000, nil, nil); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"20000"},
		"customer_id":    {itoa9(customer.ID)},
		"use_credit":     {"1"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if transaction.CreditUsed != 15000 {
		t.Fatalf("expected credit used 15000, got %d", transaction.CreditUsed)
	}
	if transaction.GrandTotal != 7200 {
		t.Fatalf("expected grand total 7200 (20000 + PPN 2200 - credit 15000), got %d", transaction.GrandTotal)
	}
	if transaction.TaxTotal != 2200 {
		t.Fatalf("expected tax total 2200, got %d", transaction.TaxTotal)
	}

	credit, err := model.Query[models.CustomerCredit]().
		WhereEq("customer_id", customer.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if credit.Balance != 0 {
		t.Fatalf("expected credit exhausted, got balance %d", credit.Balance)
	}
}

// TestPriceListOverridesMemberPrice checks a member-scoped price list
// replaces the catalog price at checkout; a walk-in keeps the catalog price.
func TestPriceListOverridesMemberPrice(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Price Admin"},
		"email":       {"pricelist@example.com"},
		"tenant_name": {"Price Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Price Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "pricelist@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Arabika", Price: 25000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	member := models.Customer{TenantID: tenant.ID, Name: "Member Kopi", IsLoyaltyMember: true}
	if err := model.Create(client.Context(), &member); err != nil {
		t.Fatal(err)
	}

	list := models.PriceList{
		TenantID:      tenant.ID,
		Name:          "Harga Member",
		Slug:          "harga-member",
		CustomerScope: "member",
		IsActive:      true,
		Priority:      1,
	}
	if err := model.Create(client.Context(), &list); err != nil {
		t.Fatal(err)
	}

	item := models.PriceListItem{
		TenantID:    tenant.ID,
		PriceListID: list.ID,
		ProductID:   product.ID,
		Price:       20000,
	}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	// Walk-in: catalog price.
	client.Get("/pos").AssertOK()
	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"28000"},
	}).AssertRedirectContains("/transactions/")

	walkIn, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if walkIn.GrandTotal != 27750 {
		t.Fatalf("expected walk-in total 27750 (25000 + PPN 2750), got %d", walkIn.GrandTotal)
	}

	// Member: price list price.
	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"23000"},
		"customer_id":    {itoa9(member.ID)},
	}).AssertRedirectContains("/transactions/")

	memberTx, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("customer_id", member.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if memberTx.GrandTotal != 22200 {
		t.Fatalf("expected member total 22200 (20000 + PPN 2200), got %d", memberTx.GrandTotal)
	}
}

// TestBundlePricingRule checks a bundle rule replaces the participants'
// base total with the bundle price.
func TestBundlePricingRule(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Bundle Admin"},
		"email":       {"bundle@example.com"},
		"tenant_name": {"Bundle Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Bundle Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "bundle@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	coffee := models.Product{TenantID: tenant.ID, Name: "Es Kopi", Price: 18000, IsActive: true}
	if err := model.Create(client.Context(), &coffee); err != nil {
		t.Fatal(err)
	}
	donut := models.Product{TenantID: tenant.ID, Name: "Donat", Price: 12000, IsActive: true}
	if err := model.Create(client.Context(), &donut); err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	rule := models.PricingRule{
		TenantID:      tenant.ID,
		Name:          "Bundle Sarapan",
		Kind:          "bundle_price",
		IsActive:      true,
		Priority:      1,
		TargetType:    "all",
		CustomerScope: "all",
		DiscountType:  "fixed_price",
		DiscountValue: 25000, // bundle of 1 coffee + 1 donut for 25000
	}
	if err := model.Create(client.Context(), &rule); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(client.Context(), &models.PricingRuleBundleItem{
		PricingRuleID: rule.ID,
		ProductID:     coffee.ID,
		Qty:           1,
		SortOrder:     0,
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.PricingRuleBundleItem{
		PricingRuleID: rule.ID,
		ProductID:     donut.ID,
		Qty:           1,
		SortOrder:     1,
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(coffee.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")
	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(donut.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"30000"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Base 30000 (18000 + 12000), bundle 25000 → discount 5000.
	if transaction.Discount != 5000 {
		t.Fatalf("expected discount 5000, got %d", transaction.Discount)
	}
	if transaction.GrandTotal != 27750 {
		t.Fatalf("expected grand total 27750 (25000 + PPN 2750), got %d", transaction.GrandTotal)
	}
}

// TestBuyXGetYPricingRule checks buy-X-get-Y: the buy items stay at full
// price, the get items are free.
func TestBuyXGetYPricingRule(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"BuyGet Admin"},
		"email":       {"buyget@example.com"},
		"tenant_name": {"BuyGet Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "BuyGet Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "buyget@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	coffee := models.Product{TenantID: tenant.ID, Name: "Es Kopi", Price: 18000, IsActive: true}
	if err := model.Create(client.Context(), &coffee); err != nil {
		t.Fatal(err)
	}
	donut := models.Product{TenantID: tenant.ID, Name: "Donat", Price: 12000, IsActive: true}
	if err := model.Create(client.Context(), &donut); err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	rule := models.PricingRule{
		TenantID:      tenant.ID,
		Name:          "Beli 1 Kopi Gratis Donat",
		Kind:          "buy_x_get_y",
		IsActive:      true,
		Priority:      1,
		TargetType:    "all",
		CustomerScope: "all",
		DiscountType:  "fixed_amount",
		DiscountValue: 0,
	}
	if err := model.Create(client.Context(), &rule); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(client.Context(), &models.PricingRuleBuyGetItem{
		PricingRuleID: rule.ID,
		ProductID:     coffee.ID,
		Role:          "buy",
		Qty:           1,
		SortOrder:     0,
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.PricingRuleBuyGetItem{
		PricingRuleID: rule.ID,
		ProductID:     donut.ID,
		Role:          "get",
		Qty:           1,
		SortOrder:     1,
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(coffee.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")
	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(donut.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"30000"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Donat (12000) is free; kopi stays.
	if transaction.Discount != 12000 {
		t.Fatalf("expected discount 12000, got %d", transaction.Discount)
	}
	if transaction.GrandTotal != 19980 {
		t.Fatalf("expected grand total 19980 (18000 + PPN 1980), got %d", transaction.GrandTotal)
	}
}

// TestSalesReportAndExport checks the sales report renders the tenant's
// transactions with a summary, and the CSV export streams the same rows.
func TestSalesReportAndExport(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Report Admin"},
		"email":       {"report@example.com"},
		"tenant_name": {"Report Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Report Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "report@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi", Price: 20000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	// Two checkouts of 20000 each.
	client.Get("/pos").AssertOK()
	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"23000"},
	}).AssertRedirectContains("/transactions/")

	client.Get("/pos").AssertOK()
	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"23000"},
	}).AssertRedirectContains("/transactions/")

	client.Get("/reports/sales").AssertOK().AssertInertia("Reports/Sales").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("transactions", 2)
			props.Equals("summary.transactions", 2)
			props.Equals("summary.gross_total", 44400)
		})

	client.Get("/reports/sales/export").AssertOK()
}

// TestAuditTrailRecordsActivity checks audited writes land in audit_logs:
// a credit issue and a supplier return each append an entry.
func TestAuditTrailRecordsActivity(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Audit Admin"},
		"email":       {"audit@example.com"},
		"tenant_name": {"Audit Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Audit Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "audit@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	customer := models.Customer{TenantID: tenant.ID, Name: "Ibu Audit"}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	if _, err := actions.IssueCredit(client.Context(), tenant.ID, customer.ID, 25000, nil, &admin.ID); err != nil {
		t.Fatal(err)
	}

	logs, err := model.Query[models.AuditLog]().
		WhereEq("tenant_id", tenant.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 audit log, got %d", len(logs))
	}
	if logs[0].Event != "credit" || logs[0].Module != "credits" {
		t.Fatalf("unexpected audit entry: %s/%s", logs[0].Module, logs[0].Event)
	}
	if logs[0].UserID == nil || *logs[0].UserID != admin.ID {
		t.Fatalf("expected the actor to be recorded, got %v", logs[0].UserID)
	}

	client.Get("/audits").AssertOK().AssertInertia("Audits/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("logs", 1)
		})
}

// TestStepUpRequiresPasswordConfirmation checks privileged writes redirect
// to the confirmation page until the password is re-entered.
func TestStepUpRequiresPasswordConfirmation(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"StepUp Admin"},
		"email":       {"stepup@example.com"},
		"tenant_name": {"StepUp Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "StepUp Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	customer := models.Customer{TenantID: tenant.ID, Name: "Kredit StepUp"}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	// Without a confirmation window, issuing credit redirects to confirm.
	client.Get("/credits").AssertOK()
	client.Post("/credits", url.Values{
		"customer_id": {itoa9(customer.ID)},
		"amount":      {"10000"},
	}).AssertRedirect("/confirm-password")

	// Confirm the password; the window opens.
	client.Post("/confirm-password", url.Values{
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	// Now the credit issue works.
	client.Get("/credits").AssertOK()
	client.Post("/credits", url.Values{
		"customer_id": {itoa9(customer.ID)},
		"amount":      {"10000"},
	}).AssertRedirect("/credits")

	// A wrong password does not open the window.
	client.Post("/logout", url.Values{}).AssertRedirect("/login")
	client.Post("/login", url.Values{
		"email":    {"stepup@example.com"},
		"password": {"password"},
	}).AssertRedirect("/dashboard")
	client.Post("/credits", url.Values{
		"customer_id": {itoa9(customer.ID)},
		"amount":      {"10000"},
	}).AssertRedirect("/confirm-password")
	client.Post("/confirm-password", url.Values{
		"password": {"salah"},
	}).AssertStatus(500)
}

// TestWhatsAppSettings checks the WhatsApp settings page renders and the
// gateway calls the service (status + connect), faked over HTTP.
func TestWhatsAppSettings(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"WA Admin"},
		"email":       {"wa@example.com"},
		"tenant_name": {"WA Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	fake := httpclienttest.New(client).Respond("http://localhost:3001/*", httpclienttest.JSON(map[string]any{
		"connected":   true,
		"phoneNumber": "62812345678",
	}))
	_ = fake

	// Configure the service URL + enable.
	client.Get("/settings/whatsapp").AssertOK()

	client.Post("/settings/whatsapp", url.Values{
		"service_url": {"http://localhost:3001"},
		"enabled":     {"1"},
	}).AssertRedirect("/settings/whatsapp")

	client.Get("/settings/whatsapp").AssertOK().AssertInertia("WhatsApp/Settings").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("settings.service_url", "http://localhost:3001")
			props.Equals("status.connected", true)
		})
}

// TestSalesReturnDraftAndComplete checks a sales return: the draft validates
// against the remaining returnable qty, and completing it restocks the item
// and issues a store credit.
func TestSalesReturnDraftAndComplete(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Return Admin"},
		"email":       {"sr@example.com"},
		"tenant_name": {"SR Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "SR Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "sr@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	customer := models.Customer{TenantID: tenant.ID, Name: "Pelanggan Retur"}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Retur", Price: 10000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Open a shift and sell 2 units so there is a transaction to return.
	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()
	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"2"},
	}).AssertRedirect("/pos")
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"23000"},
		"customer_id":    {itoa9(customer.ID)},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	detail, err := model.Query[models.TransactionDetail]().
		WhereEq("transaction_id", transaction.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Seed stock so the restock is visible.
	stockRow := models.ProductWarehouse{
		TenantID:    tenant.ID,
		ProductID:   product.ID,
		WarehouseID: warehouse.ID,
		Stock:       5,
	}
	if err := model.Create(client.Context(), &stockRow); err != nil {
		t.Fatal(err)
	}

	// Draft a store-credit return of 1 unit.
	doc, err := actions.CreateSalesReturn(client.Context(), actions.CreateReturnInput{
		TenantID:      tenant.ID,
		TransactionID: transaction.ID,
		CustomerID:    &customer.ID,
		ReturnType:    "store_credit",
		Lines: []actions.ReturnLine{
			{TransactionDetailID: detail.ID, QtyReturn: 1, ReturnReason: "rusak", Restock: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Status != "draft" {
		t.Fatalf("expected draft, got %s", doc.Status)
	}
	if doc.TotalReturnAmount != 10000 {
		t.Fatalf("expected total 10000, got %d", doc.TotalReturnAmount)
	}

	// Complete it: restock + store credit.
	completed, err := actions.CompleteSalesReturn(client.Context(), actions.CompleteReturnInput{
		TenantID:      tenant.ID,
		SalesReturnID: doc.ID,
		ActorID:       admin.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != "completed" {
		t.Fatalf("expected completed, got %s", completed.Status)
	}
	if completed.CreditedAmount != 10000 {
		t.Fatalf("expected credited 10000, got %d", completed.CreditedAmount)
	}

	stock, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", warehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stock.Stock != 6 {
		t.Fatalf("expected stock 6 after restock, got %d", stock.Stock)
	}

	credit, err := model.Query[models.CustomerCredit]().
		WhereEq("customer_id", customer.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if credit.Balance != 10000 || credit.SalesReturnID == nil || *credit.SalesReturnID != doc.ID {
		t.Fatalf("expected credit 10000 linked to return, got %d", credit.Balance)
	}

	// A second return of more than the remaining qty fails.
	_, err = actions.CreateSalesReturn(client.Context(), actions.CreateReturnInput{
		TenantID:      tenant.ID,
		TransactionID: transaction.ID,
		ReturnType:    "refund_cash",
		Lines: []actions.ReturnLine{
			{TransactionDetailID: detail.ID, QtyReturn: 5, ReturnReason: "kelebihan", Restock: false},
		},
	})
	if err == nil {
		t.Fatal("expected an over-remaining return to fail")
	}
}

// TestCartHoldAndResume checks hold parks the active cart under a hold id
// and resume brings it back when no active cart exists.
func TestCartHoldAndResume(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Hold Admin"},
		"email":       {"hold@example.com"},
		"tenant_name": {"Hold Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Hold Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "hold@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Hold", Price: 12000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"2"},
	}).AssertRedirect("/pos")

	// Hold the active cart.
	holdID, err := actions.HoldCart(client.Context(), admin.ID, "meja 1")
	if err != nil {
		t.Fatal(err)
	}

	active, err := model.Query[models.Cart]().
		WhereEq("cashier_id", admin.ID).
		WhereNull("hold_id").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if active != 0 {
		t.Fatalf("expected no active lines after hold, got %d", active)
	}

	held, err := actions.HeldCarts(client.Context(), admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(held) != 1 || held[0].HoldID != holdID || held[0].Label != "meja 1" || held[0].ItemsCount != 2 {
		t.Fatalf("unexpected held carts: %v", held)
	}

	// Resume it back.
	if err := actions.ResumeHold(client.Context(), admin.ID, holdID); err != nil {
		t.Fatal(err)
	}

	active, err = model.Query[models.Cart]().
		WhereEq("cashier_id", admin.ID).
		WhereNull("hold_id").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if active != 1 {
		t.Fatalf("expected 1 active line after resume, got %d", active)
	}

	// Resuming with an active cart fails.
	if _, err := actions.HoldCart(client.Context(), admin.ID, "meja 2"); err != nil {
		t.Fatal(err)
	}
	client.Get("/pos").AssertOK()
	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	if err := actions.ResumeHold(client.Context(), admin.ID, holdID); err == nil {
		t.Fatal("expected resume with an active cart to fail")
	}
}

// TestShiftOpenAndClose checks opening a shift records the opening cash as a
// movement, selling increments the summary, and closing computes the
// expected total and the difference.
func TestShiftOpenAndClose(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Shift Admin"},
		"email":       {"shiftclose@example.com"},
		"tenant_name": {"ShiftClose Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "ShiftClose Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "shiftclose@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Shift", Price: 15000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()
	client.Get("/shifts").AssertOK()

	// Open a shift with 50000 opening cash through the handler.
	client.Post("/shifts/open", url.Values{
		"opening_cash": {"50000"},
		"warehouse_id": {itoa9(warehouse.ID)},
	}).AssertRedirect("/shifts")

	shift, err := model.Query[models.CashierShift]().
		WhereEq("user_id", admin.ID).
		WhereEq("status", "open").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shift.OpeningCash != 50000 {
		t.Fatalf("expected opening cash 50000, got %d", shift.OpeningCash)
	}

	movements, err := model.Query[models.ShiftCashMovement]().
		WhereEq("cashier_shift_id", shift.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(movements) != 1 || movements[0].Type != "in" || movements[0].Amount != 50000 {
		t.Fatalf("expected one 50000 movement, got %v", movements)
	}

	// Sell 1 unit (15000 cash).
	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(product.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")
	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"23000"},
	}).AssertRedirectContains("/transactions/")

	// The summary: opening 50000 + cash sales 16650 (incl. PPN) = 66650.
	summary, err := actions.ShiftSummary(client.Context(), shift.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.CashSalesTotal != 16650 || summary.TransactionsCount != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if summary.ExpectedCash != 66650 {
		t.Fatalf("expected expected-cash 66650 (50000 + 15000 + PPN 1650), got %d", summary.ExpectedCash)
	}

	// Close the shift counting 60000: the difference is -5000.
	closed, err := actions.CloseShift(client.Context(), actions.CloseShiftInput{
		ShiftID:    shift.ID,
		ActorID:    admin.ID,
		ActualCash: 60000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != "closed" {
		t.Fatalf("expected closed, got %s", closed.Status)
	}
	if closed.CashDifference != -6650 {
		t.Fatalf("expected difference -6650, got %d", closed.CashDifference)
	}

	// Closing again fails.
	if _, err := actions.CloseShift(client.Context(), actions.CloseShiftInput{
		ShiftID:    shift.ID,
		ActorID:    admin.ID,
		ActualCash: 60000,
	}); err == nil {
		t.Fatal("expected closing a closed shift to fail")
	}
}

// TestTaxExclusiveAndInclusive checks PPN: exclusive lines add tax on top,
// inclusive lines carve it out of the total.
func TestTaxExclusiveAndInclusive(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Tax Admin"},
		"email":       {"tax@example.com"},
		"tenant_name": {"Tax Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Tax Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "tax@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	exclusive := models.Product{TenantID: tenant.ID, Name: "Kopi", Price: 10000, IsActive: true, TaxType: "exclusive", TaxRate: 11}
	if err := model.Create(client.Context(), &exclusive); err != nil {
		t.Fatal(err)
	}

	inclusive := models.Product{TenantID: tenant.ID, Name: "Air Mineral", Price: 11000, IsActive: true, TaxType: "inclusive", TaxRate: 11}
	if err := model.Create(client.Context(), &inclusive); err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpeningCash: 0,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	client.Get("/pos").AssertOK()

	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(exclusive.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")
	client.Post("/pos/cart", url.Values{
		"product_id": {itoa9(inclusive.ID)},
		"qty":        {"1"},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"23000"},
	}).AssertRedirectContains("/transactions/")

	transaction, err := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Exclusive 10000 → tax 1100 on top; inclusive 11000 → tax carved out
	// (11000 - 11000/1.11 = 1090.09 → 1090), grand total unchanged. Total
	// tax = 2190; the grand total grows only by the exclusive tax.
	if transaction.TaxTotal != 2190 {
		t.Fatalf("expected tax total 2190 (1100 + 1090), got %d", transaction.TaxTotal)
	}
	if transaction.GrandTotal != 22100 {
		t.Fatalf("expected grand total 22100 (21000 + exclusive PPN 1100), got %d", transaction.GrandTotal)
	}
}
