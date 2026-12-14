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

func seedInventoryTenant(t *testing.T, client *laraveltest.Client) (models.Tenant, models.User, models.Warehouse) {
	t.Helper()

	client.Post("/register", url.Values{
		"name":        {"Stock Admin"},
		"email":       {"stock@example.com"},
		"tenant_name": {"Stock Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	admin, err := model.Query[models.User]().WhereEq("email", "stock@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := model.Find[models.Tenant](client.Context(), *admin.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return tenant, admin, warehouse
}

func TestProductStoreRecordsInitialStockMutation(t *testing.T) {
	client := tests.New(t)
	tenant, _, warehouse := seedInventoryTenant(t, client)

	client.Post("/products", url.Values{
		"name":  {"Test Product"},
		"price": {"12000"},
	}).AssertRedirect("/dashboard")

	product, err := model.Query[models.Product]().WhereEq("tenant_id", tenant.ID).WhereEq("name", "Test Product").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	mutations, err := model.Query[models.StockMutation]().
		WhereEq("product_id", product.ID).
		WhereEq("reference_type", "product_create").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(mutations) != 1 {
		t.Fatalf("expected one initial mutation, got %d", len(mutations))
	}
	if mutations[0].MutationType != "in" || mutations[0].StockAfter != 12000 {
		t.Errorf("expected in-mutation to 12000, got %s to %d", mutations[0].MutationType, mutations[0].StockAfter)
	}

	stock, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", warehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stock.Stock != 12000 {
		t.Errorf("expected stock 12000 in warehouse, got %d", stock.Stock)
	}

}

func TestStockOpnameFinalizeAdjustsStock(t *testing.T) {
	client := tests.New(t)
	tenant, _, warehouse := seedInventoryTenant(t, client)

	// Create a product with initial stock via the handler.
	client.Post("/products", url.Values{
		"name":  {"Opname Product"},
		"price": {"10000"},
	})

	product, err := model.Query[models.Product]().WhereEq("tenant_id", tenant.ID).WhereEq("name", "Opname Product").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Start an opname session for the warehouse.
	client.Post("/stock-opnames", url.Values{
		"warehouse_id": {itoa(warehouse.ID)},
	})

	opname, err := model.Query[models.StockOpname]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Add the product to the session.
	client.Post("/stock-opnames/items", url.Values{
		"opname_id":  {itoa(opname.ID)},
		"product_id": {itoa(product.ID)},
	})

	item, err := model.Query[models.StockOpnameItem]().WhereEq("stock_opname_id", opname.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Count 7 physical stock (system was 10000).
	client.Patch("/stock-opnames/items/"+itoa(item.ID), url.Values{
		"item_id":        {itoa(item.ID)},
		"physical_stock": {"7"},
	})

	// Finalize.
	client.Post("/stock-opnames/"+itoa(opname.ID)+"/finalize", url.Values{}).AssertRedirect("/stock-opnames/" + itoa(opname.ID))

	updated, err := model.Find[models.StockOpname](client.Context(), opname.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "finalized" {
		t.Errorf("expected finalized, got %s", updated.Status)
	}

	stock, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", warehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stock.Stock != 7 {
		t.Errorf("expected stock 7 after finalize, got %d", stock.Stock)
	}
}

func TestStockTransferMovesStock(t *testing.T) {
	client := tests.New(t)
	tenant, _, sourceWarehouse := seedInventoryTenant(t, client)

	// Create a destination warehouse directly.
	outlet, err := model.Query[models.Outlet]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	destination := models.Warehouse{
		TenantID:  tenant.ID,
		OutletID:  outlet.ID,
		Code:      "GUD-2",
		Name:      "Gudang 2",
		Type:      "branch",
		IsActive:  true,
		SortOrder: 1,
	}
	if err := model.Create(client.Context(), &destination); err != nil {
		t.Fatal(err)
	}

	// Create a product with stock in the source warehouse.
	product := models.Product{
		TenantID: tenant.ID,
		Name:     "Transfer Product",
		Price:    5000,
		IsActive: true,
	}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	stockRow := models.ProductWarehouse{
		TenantID:    tenant.ID,
		ProductID:   product.ID,
		WarehouseID: sourceWarehouse.ID,
		Stock:       10,
	}
	if err := model.Create(client.Context(), &stockRow); err != nil {
		t.Fatal(err)
	}

	// Create a draft transfer.
	client.Post("/stock-transfers", url.Values{
		"source_warehouse_id":      {itoa(sourceWarehouse.ID)},
		"destination_warehouse_id": {itoa(destination.ID)},
	})

	transfer, err := model.Query[models.StockTransfer]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Add an item to the transfer via the action (handler Store only creates
	// the document; items come with the form in the real app).
	item := models.StockTransferItem{
		TenantID:        tenant.ID,
		StockTransferID: transfer.ID,
		ProductID:       product.ID,
		Qty:             4,
	}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	// Send.
	client.Post("/stock-transfers/"+itoa(transfer.ID)+"/send", url.Values{}).AssertRedirect("/dashboard")

	sent, err := model.Find[models.StockTransfer](client.Context(), transfer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sent.Status != "in_transit" {
		t.Errorf("expected in_transit, got %s", sent.Status)
	}

	sourceStock, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", sourceWarehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sourceStock.Stock != 6 {
		t.Errorf("expected source stock 6 after send, got %d", sourceStock.Stock)
	}

	// Receive.
	client.Post("/stock-transfers/"+itoa(transfer.ID)+"/receive", url.Values{}).AssertRedirect("/dashboard")

	received, err := model.Find[models.StockTransfer](client.Context(), transfer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if received.Status != "completed" {
		t.Errorf("expected completed, got %s", received.Status)
	}

	destStock, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", destination.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if destStock.Stock != 4 {
		t.Errorf("expected destination stock 4 after receive, got %d", destStock.Stock)
	}
}

func itoa(v int64) string {
	return strconv.FormatInt(v, 10)
}
