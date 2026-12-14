package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestCustomerStore(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Finance Admin"},
		"email":       {"finance@example.com"},
		"tenant_name": {"Finance Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	client.Post("/customers", url.Values{
		"name":    {"Budi Pelanggan"},
		"no_telp": {"0812345678"},
	}).AssertRedirect("/dashboard")

	customer, err := model.Query[models.Customer]().WhereEq("name", "Budi Pelanggan").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if customer.NoTelp == nil || *customer.NoTelp != "0812345678" {
		t.Errorf("expected phone 0812345678, got %v", customer.NoTelp)
	}
}

func TestSupplierStore(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Finance Admin"},
		"email":       {"finance2@example.com"},
		"tenant_name": {"Finance Retail"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	client.Post("/suppliers", url.Values{
		"name":  {"PT Supplier"},
		"email": {"halo@supplier.com"},
	}).AssertRedirect("/dashboard")

	supplier, err := model.Query[models.Supplier]().WhereEq("name", "PT Supplier").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if supplier.Email == nil || *supplier.Email != "halo@supplier.com" {
		t.Errorf("expected email halo@supplier.com, got %v", supplier.Email)
	}
}

func TestPurchaseOrderPlaceAndCancel(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Finance Admin"},
		"email":       {"finance3@example.com"},
		"tenant_name": {"Finance Store"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	// Create a supplier.
	client.Post("/suppliers", url.Values{"name": {"PT Supplier"}})

	supplier, err := model.Query[models.Supplier]().WhereEq("name", "PT Supplier").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Create a product.
	client.Post("/products", url.Values{"name": {"Produk PO"}, "price": {"10000"}})

	product, err := model.Query[models.Product]().WhereEq("name", "Produk PO").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Create a purchase order via the action (handler Store needs items form).
	tenant, err := model.Find[models.Tenant](client.Context(), supplier.TenantID)
	if err != nil {
		t.Fatal(err)
	}

	order, err := actions.CreatePurchaseOrder(client.Context(), actions.PurchaseOrderInput{
		TenantID:   tenant.ID,
		SupplierID: &supplier.ID,
		Items: []actions.PurchaseOrderItemInput{
			{ProductID: product.ID, QtyOrdered: 5, UnitPrice: 8000},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Place it.
	client.Post("/purchase-orders/"+itoa(order.ID)+"/place", url.Values{}).AssertRedirect("/dashboard")

	placed, err := model.Find[models.PurchaseOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if placed.Status != "ordered" {
		t.Errorf("expected ordered, got %s", placed.Status)
	}

	// Cancel it.
	client.Post("/purchase-orders/"+itoa(order.ID)+"/cancel", url.Values{}).AssertRedirect("/dashboard")

	cancelled, err := model.Find[models.PurchaseOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != "cancelled" {
		t.Errorf("expected cancelled, got %s", cancelled.Status)
	}
}

func TestGoodsReceivingCreatesPayableAndStock(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Finance Admin"},
		"email":       {"finance4@example.com"},
		"tenant_name": {"Finance Warehouse"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Finance Warehouse").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	supplier := models.Supplier{TenantID: tenant.ID, Name: "PT Supplier"}
	if err := model.Create(client.Context(), &supplier); err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Produk GR", Price: 10000, IsActive: true}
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
			{ProductID: product.ID, QtyOrdered: 5, UnitPrice: 8000},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Place the order.
	if err := actions.PlacePurchaseOrder(client.Context(), order.ID); err != nil {
		t.Fatal(err)
	}

	// Receive all items.
	items, err := model.Query[models.PurchaseOrderItem]().WhereEq("purchase_order_id", order.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "finance4@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user := &admin

	receiving, err := actions.ReceiveGoods(client.Context(), actions.ReceiveInput{
		PurchaseOrderID: order.ID,
		ReceivedBy:      &user.ID,
		Items: []actions.ReceiveItemInput{
			{PurchaseOrderItemID: items[0].ID, QtyReceived: 5},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Payable created.
	payable, err := model.Query[models.Payable]().WhereEq("purchase_order_id", order.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if payable.Total != 40000 {
		t.Errorf("expected payable total 40000, got %d", payable.Total)
	}

	// Order completed.
	completed, err := model.Find[models.PurchaseOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != "completed" {
		t.Errorf("expected completed, got %s", completed.Status)
	}

	// Stock incremented in the warehouse.
	stock, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", warehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stock.Stock != 5 {
		t.Errorf("expected stock 5, got %d", stock.Stock)
	}

	_ = receiving
}

func TestReceivablePaymentFlow(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Finance Admin"},
		"email":       {"finance5@example.com"},
		"tenant_name": {"Finance Pay"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Finance Pay").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	customer := models.Customer{TenantID: tenant.ID, Name: "Budi"}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	receivable := models.Receivable{
		TenantID:   tenant.ID,
		CustomerID: &customer.ID,
		Invoice:    "TRX-TEST",
		Total:      50000,
		Paid:       0,
		Status:     "unpaid",
	}
	if err := model.Create(client.Context(), &receivable); err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "finance5@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user := &admin

	// Pay 20000 (under threshold 0 → approved immediately).
	payment, err := actions.PayReceivable(client.Context(), receivable.ID, user.ID, 20000, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if payment.ApprovalStatus != "approved" {
		t.Errorf("expected approved, got %s", payment.ApprovalStatus)
	}

	updated, err := model.Find[models.Receivable](client.Context(), receivable.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Paid != 20000 || updated.Status != "partial" {
		t.Errorf("expected partial 20000, got %s %d", updated.Status, updated.Paid)
	}

	// Pay the rest → paid.
	if _, err := actions.PayReceivable(client.Context(), receivable.ID, user.ID, 30000, nil, nil, 0); err != nil {
		t.Fatal(err)
	}

	paid, err := model.Find[models.Receivable](client.Context(), receivable.ID)
	if err != nil {
		t.Fatal(err)
	}
	if paid.Status != "paid" {
		t.Errorf("expected paid, got %s", paid.Status)
	}
}
