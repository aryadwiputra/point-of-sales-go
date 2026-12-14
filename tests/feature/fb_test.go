package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestDineOrderSubmitAndAccept(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Dine Admin"},
		"email":       {"dine@example.com"},
		"tenant_name": {"Dine Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Dine Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Kopi Susu", Price: 18000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	table := models.DiningTable{
		TenantID: tenant.ID,
		Name:     "M1",
		Token:    "token-m1",
		Capacity: 4,
		IsActive: true,
	}
	if err := model.Create(client.Context(), &table); err != nil {
		t.Fatal(err)
	}

	// Submit an order via the action.
	order, err := actions.SubmitDineOrder(client.Context(), actions.DineOrderInput{
		TenantID:    tenant.ID,
		DineTableID: table.ID,
		Items: []actions.DineOrderItemInput{
			{ProductID: product.ID, Qty: 2},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if order.Status != "submitted" {
		t.Errorf("expected submitted, got %s", order.Status)
	}
	if order.Subtotal != 36000 {
		t.Errorf("expected subtotal 36000, got %d", order.Subtotal)
	}
	if order.ItemCount != 2 {
		t.Errorf("expected item count 2, got %d", order.ItemCount)
	}

	// Accept: stock leaves.
	admin, err := model.Query[models.User]().WhereEq("email", "dine@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Seed stock so accept can decrement.
	stockRow := models.ProductWarehouse{
		TenantID:    tenant.ID,
		ProductID:   product.ID,
		WarehouseID: warehouse.ID,
		Stock:       10,
	}
	if err := model.Create(client.Context(), &stockRow); err != nil {
		t.Fatal(err)
	}

	if err := actions.AcceptDineOrder(client.Context(), order.ID, admin.ID); err != nil {
		t.Fatal(err)
	}

	accepted, err := model.Find[models.DineOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if accepted.Status != "accepted" {
		t.Errorf("expected accepted, got %s", accepted.Status)
	}

	stock, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", warehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stock.Stock != 8 {
		t.Errorf("expected stock 8 after accept, got %d", stock.Stock)
	}
}

func TestModifierGroupStore(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Modifier Admin"},
		"email":       {"modifier@example.com"},
		"tenant_name": {"Modifier Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	client.Post("/modifiers", url.Values{
		"name":           {"Ukuran"},
		"selection_type": {"single"},
		"min_select":     {"1"},
		"max_select":     {"1"},
	}).AssertRedirect("/dashboard")

	group, err := model.Query[models.ModifierGroup]().WhereEq("name", "Ukuran").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if group.SelectionType != "single" {
		t.Errorf("expected single, got %s", group.SelectionType)
	}

	// Add an option.
	client.Post("/modifiers/options", url.Values{
		"group_id":    {itoa(group.ID)},
		"name":        {"Large"},
		"price_delta": {"5000"},
	}).AssertRedirect("/dashboard")

	modifier, err := model.Query[models.Modifier]().WhereEq("name", "Large").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if modifier.PriceDelta != 5000 {
		t.Errorf("expected delta 5000, got %d", modifier.PriceDelta)
	}
}

func TestKitchenTicketStatus(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Kitchen Admin"},
		"email":       {"kitchen@example.com"},
		"tenant_name": {"Kitchen Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Kitchen Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	station := models.KitchenStation{TenantID: tenant.ID, Name: "Bar", IsActive: true}
	if err := model.Create(client.Context(), &station); err != nil {
		t.Fatal(err)
	}

	ticket, err := actions.CreateTicket(client.Context(), tenant.ID, station.ID, nil, nil, "in_store", []actions.TicketLine{
		{ProductName: "Kopi Susu", Qty: 1},
	})
	if err != nil {
		t.Fatal(err)
	}

	if ticket.Status != "open" {
		t.Errorf("expected open, got %s", ticket.Status)
	}

	items, err := model.Query[models.KitchenTicketItem]().WhereEq("kitchen_ticket_id", ticket.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one item, got %d", len(items))
	}

	// Move item queued → cooking → ready.
	if err := actions.UpdateItemStatus(client.Context(), items[0].ID, "cooking"); err != nil {
		t.Fatal(err)
	}
	if err := actions.UpdateItemStatus(client.Context(), items[0].ID, "ready"); err != nil {
		t.Fatal(err)
	}

	// Clear the ticket.
	if err := actions.ClearTicket(client.Context(), ticket.ID); err != nil {
		t.Fatal(err)
	}

	closed, err := model.Find[models.KitchenTicket](client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != "closed" {
		t.Errorf("expected closed, got %s", closed.Status)
	}
}

// TestDineOrderSettlement settles an accepted order into a transaction and
// checks the order is linked + marked settled.
func TestDineOrderSettlement(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":        {"Dine Settle Admin"},
		"email":       {"dine-settle@example.com"},
		"tenant_name": {"Dine Settle Coffee"},
		"password":    {"password"},
	}).AssertRedirect("/dashboard")

	tenant, err := model.Query[models.Tenant]().WhereEq("name", "Dine Settle Coffee").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "dine-settle@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product := models.Product{TenantID: tenant.ID, Name: "Es Teh", Price: 8000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	table := models.DiningTable{
		TenantID: tenant.ID,
		Name:     "M1",
		Token:    "token-settle",
		Capacity: 4,
		IsActive: true,
	}
	if err := model.Create(client.Context(), &table); err != nil {
		t.Fatal(err)
	}

	order, err := actions.SubmitDineOrder(client.Context(), actions.DineOrderInput{
		TenantID:    tenant.ID,
		DineTableID: table.ID,
		Items:       []actions.DineOrderItemInput{{ProductID: product.ID, Qty: 3}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := actions.AcceptDineOrder(client.Context(), order.ID, admin.ID); err != nil {
		t.Fatal(err)
	}

	// Settlement needs an open shift for the cashier.
	warehouse, err := model.Query[models.Warehouse]().WhereEq("tenant_id", tenant.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(client.Context())
	shift := models.CashierShift{
		TenantID:    tenant.ID,
		UserID:      admin.ID,
		WarehouseID: &warehouse.ID,
		OpenedBy:    &admin.ID,
		OpenedAt:    &now,
		Status:      "open",
	}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}

	transaction, err := actions.SettleDineOrder(client.Context(), actions.SettleDineOrderInput{
		OrderID:       order.ID,
		CashierID:     admin.ID,
		PaymentMethod: "cash",
		Tendered:      30000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if transaction.GrandTotal != 26640 {
		t.Errorf("expected grand total 26640 (24000 + PPN 2640), got %d", transaction.GrandTotal)
	}
	if transaction.Change != 3360 {
		t.Errorf("expected change 3360, got %d", transaction.Change)
	}

	settled, err := model.Find[models.DineOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if settled.Status != "settled" {
		t.Errorf("expected settled, got %s", settled.Status)
	}
	if settled.TransactionID == nil || *settled.TransactionID != transaction.ID {
		t.Errorf("expected order linked to transaction %d, got %v", transaction.ID, settled.TransactionID)
	}

	details, err := model.Query[models.TransactionDetail]().
		WhereEq("transaction_id", transaction.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(details) != 1 || details[0].Qty != 3 {
		t.Errorf("expected 1 detail with qty 3, got %v", details)
	}
}
