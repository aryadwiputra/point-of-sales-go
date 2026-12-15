package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

// TestBatchFEFOSaleDrawsOldestBatch checks a sale draws batch stock
// oldest-expiring-first and records the allocation trail; the pivot stock
// follows the draw.
func TestBatchFEFOSaleDrawsOldestBatch(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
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

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Batch", Price: 12000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	// Two batches: one expires sooner, one later. FEFO must take the soonest.
	soon := time.Now().AddDate(0, 0, 5)
	later := time.Now().AddDate(0, 1, 0)

	if _, err := actions.CreateBatch(client.Context(), product.ID, warehouse.ID, "BATCH-SOON", &soon, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CreateBatch(client.Context(), product.ID, warehouse.ID, "BATCH-LATER", &later, 5); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(client.Context(), &models.ProductWarehouse{
		TenantID: tenant.ID, ProductID: product.ID, WarehouseID: warehouse.ID, Stock: 7,
	}); err != nil {
		t.Fatal(err)
	}

	// Sell 3 units: 2 from the soon batch, 1 from the later one.
	client.Get("/pos").AssertOK().AssertInertia("POS")

	client.Post("/pos/cart", url.Values{
		"product_id": {strconv.FormatInt(product.ID, 10)},
		"qty":        {"3"},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"40000"},
		"order_type":     {"in_store"},
	}).AssertRedirectContains("/transactions/")

	details, err := model.Query[models.TransactionDetail]().
		WhereEq("tenant_id", tenant.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(details) != 1 || details[0].Qty != 3 {
		t.Fatalf("expected one detail with qty 3, got %v", details)
	}

	allocations, err := model.Query[models.TransactionDetailBatchAllocation]().
		WhereEq("transaction_detail_id", details[0].ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(allocations) != 2 {
		t.Fatalf("expected 2 allocations (2 soon + 1 later), got %d", len(allocations))
	}

	soonBatch, err := model.Query[models.ProductBatch]().
		WhereEq("batch_number", "BATCH-SOON").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if soonBatch.Stock != 0 {
		t.Errorf("expected soon batch drained, got stock %d", soonBatch.Stock)
	}

	laterBatch, err := model.Query[models.ProductBatch]().
		WhereEq("batch_number", "BATCH-LATER").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if laterBatch.Stock != 4 {
		t.Errorf("expected later batch at 4, got %d", laterBatch.Stock)
	}

	if stock := stockFor(t, client, product.ID, warehouse.ID); stock != 4 {
		t.Errorf("expected pivot stock 4 after sale, got %d", stock)
	}
}

// TestGoodsReceivingOpensBatch checks an inbound line with a batch number
// opens the FEFO lot.
func TestGoodsReceivingOpensBatch(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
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

	product := models.Product{TenantID: tenant.ID, Name: "Teh Batch", Price: 8000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	order, err := actions.CreatePurchaseOrder(client.Context(), actions.PurchaseOrderInput{
		TenantID:    tenant.ID,
		SupplierID:  nil,
		WarehouseID: &warehouse.ID,
		Items:       []actions.PurchaseOrderItemInput{{ProductID: product.ID, QtyOrdered: 10, UnitPrice: 5000}},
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

	expired := time.Now().AddDate(0, 3, 0)

	if _, err := actions.ReceiveGoods(client.Context(), actions.ReceiveInput{
		PurchaseOrderID: order.ID,
		Items: []actions.ReceiveItemInput{
			{PurchaseOrderItemID: orderItem.ID, QtyReceived: 10, BatchNumber: "TEH-001", ExpiredAt: &expired},
		},
	}); err != nil {
		t.Fatal(err)
	}

	batch, err := model.Query[models.ProductBatch]().
		WhereEq("batch_number", "TEH-001").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if batch.Stock != 10 || batch.ProductID != product.ID {
		t.Errorf("expected batch stock 10 for product, got stock %d product %d", batch.Stock, batch.ProductID)
	}
}

// TestMultiUnitCartConversion checks a cart line sold in a non-base unit:
// the line snapshots the unit + conversion factor, the stock pivot drops by
// the base quantity (conversion), and the FEFO draw follows it.
func TestMultiUnitCartConversion(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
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

	unit, err := model.Query[models.Unit]().WhereEq("code", "BOX").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Sachet", Price: 5000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	// One BOX = 12 sachets, sold at 50000 per box.
	sellPrice := int64(50000)
	if err := model.Create(client.Context(), &models.ProductUnit{
		ProductID: product.ID, UnitID: unit.ID, IsBase: false,
		ConversionFactor: 12, SellPrice: &sellPrice,
	}); err != nil {
		t.Fatal(err)
	}

	// 24 sachets of pivot stock, one batch to FEFO from.
	expired := time.Now().AddDate(0, 0, 10)
	if _, err := actions.CreateBatch(client.Context(), product.ID, warehouse.ID, "KOPI-BOX", &expired, 24); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.ProductWarehouse{
		TenantID: tenant.ID, ProductID: product.ID, WarehouseID: warehouse.ID, Stock: 24,
	}); err != nil {
		t.Fatal(err)
	}

	shift, err := model.Query[models.CashierShift]().
		WhereEq("user_id", admin.ID).
		WhereEq("status", "open").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shift.WarehouseID == nil || *shift.WarehouseID != warehouse.ID {
		t.Fatal("expected shift warehouse set for the conversion test")
	}

	client.Get("/pos").AssertOK().AssertInertia("POS")

	// 2 boxes at the unit's sell price.
	client.Post("/pos/cart", url.Values{
		"product_id": {strconv.FormatInt(product.ID, 10)},
		"qty":        {"2"},
		"unit_id":    {strconv.FormatInt(unit.ID, 10)},
	}).AssertRedirect("/pos")

	client.Post("/pos/checkout", url.Values{
		"payment_method": {"cash"},
		"tendered":       {"120000"},
		"order_type":     {"in_store"},
	}).AssertRedirectContains("/transactions/")

	details, err := model.Query[models.TransactionDetail]().
		WhereEq("tenant_id", tenant.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(details) != 1 {
		t.Fatalf("expected 1 detail, got %d", len(details))
	}
	if details[0].UnitID == nil || *details[0].UnitID != unit.ID {
		t.Errorf("expected detail unit %d, got %v", unit.ID, details[0].UnitID)
	}
	if details[0].ConversionFactor != 12 {
		t.Errorf("expected conversion factor 12, got %v", details[0].ConversionFactor)
	}
	if details[0].Price != 50000 {
		t.Errorf("expected unit sell price 50000, got %d", details[0].Price)
	}

	// 2 boxes x 12 = 24 base units sold: pivot and batch both hit zero.
	if stock := stockFor(t, client, product.ID, warehouse.ID); stock != 0 {
		t.Errorf("expected pivot stock 0 after conversion sale, got %d", stock)
	}

	batch, err := model.Query[models.ProductBatch]().
		WhereEq("batch_number", "KOPI-BOX").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if batch.Stock != 0 {
		t.Errorf("expected batch stock 0 after conversion sale, got %d", batch.Stock)
	}

	allocations, err := model.Query[models.TransactionDetailBatchAllocation]().
		WhereEq("transaction_detail_id", details[0].ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(allocations) != 1 || allocations[0].Qty != 24 {
		t.Errorf("expected one allocation of 24 base units, got %v", allocations)
	}
}
