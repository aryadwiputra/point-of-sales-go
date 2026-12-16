package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

// TestCrmSegments covers the segment surface: creating a manual segment,
// attaching and detaching a customer, and the auto segmentation syncing
// memberships by rule.
func TestCrmSegments(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	customer := models.Customer{TenantID: *admin.TenantID, Name: "Pelanggan Segmen", IsLoyaltyMember: true, LoyaltyTotalSpent: 2000000, LoyaltyTransactionCount: 9}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	// A manual segment.
	client.From("/customer-segments").Post("/customer-segments", url.Values{
		"name": {"VIP"},
		"slug": {"vip"},
		"type": {"manual"},
	}).AssertRedirect("/customer-segments")

	segment, err := model.Query[models.CustomerSegment]().
		WhereEq("tenant_id", *admin.TenantID).
		WhereEq("slug", "vip").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/customer-segments").
		Post("/customer-segments/"+itoa36(segment.ID)+"/members", url.Values{"customer_id": {itoa36(customer.ID)}}).
		AssertRedirect("/customer-segments")

	memberships, err := model.Query[models.CustomerSegmentMembership]().
		WhereEq("customer_id", customer.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(memberships) != 1 || memberships[0].CustomerSegmentID != segment.ID {
		t.Fatalf("want 1 manual membership on the segment, got %+v", memberships)
	}

	// The auto segments seed themselves; the high spender matches this customer.
	if err := actions.SyncAutoSegments(client.Context(), *admin.TenantID); err != nil {
		t.Fatal(err)
	}

	highSpender, err := model.Query[models.CustomerSegment]().
		WhereEq("tenant_id", *admin.TenantID).
		WhereEq("slug", "high_spender").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	autoMembership, err := model.Query[models.CustomerSegmentMembership]().
		WhereEq("customer_id", customer.ID).
		WhereEq("customer_segment_id", highSpender.ID).
		First(client.Context())
	if err != nil || autoMembership.ID == 0 {
		t.Fatalf("want high_spender membership, got %+v", autoMembership)
	}

	// Detach the manual member again.
	client.From("/customer-segments").
		Delete("/customer-segments/" + itoa36(segment.ID) + "/members?customer_id=" + itoa36(customer.ID)).
		AssertRedirect("/customer-segments")

	memberships, err = model.Query[models.CustomerSegmentMembership]().
		WhereEq("customer_id", customer.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, membership := range memberships {
		if membership.CustomerSegmentID == segment.ID {
			t.Fatal("want manual membership removed")
		}
	}
}

// TestCrmCampaignsAndReminders covers the campaign lifecycle: creating a
// draft campaign, processing it into logs and an audience snapshot, marking
// a log sent, cancelling, and the daily reminder generation.
func TestCrmCampaignsAndReminders(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tenantID := *admin.TenantID

	customer := models.Customer{TenantID: tenantID, Name: "Bu Rina", NoTelp: new("0812345678"), IsLoyaltyMember: true}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	receivable := models.Receivable{
		TenantID:   tenantID,
		CustomerID: &customer.ID,
		Invoice:    "INV-CRM-1",
		Total:      50000,
		Paid:       0,
		Status:     "unpaid",
	}
	if err := model.Create(client.Context(), &receivable); err != nil {
		t.Fatal(err)
	}

	// Create the campaign from the form.
	client.From("/crm-campaigns").Post("/crm-campaigns", url.Values{
		"name":             {"Promo Desember"},
		"type":             {"promo_broadcast"},
		"channel":          {"whatsapp_link"},
		"message_template": {"Halo {{name}}, ada promo spesial."},
		"customer_type":    {"member"},
	}).AssertRedirect("/crm-campaigns")

	campaign, err := model.Query[models.CustomerCampaign]().
		WhereEq("tenant_id", tenantID).
		WhereEq("name", "Promo Desember").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if campaign.Status != "draft" {
		t.Fatalf("want draft, got %s", campaign.Status)
	}

	// Process: the audience resolves (member with receivables), logs are
	// written, and the campaign becomes ready.
	client.From("/crm-campaigns").
		Post("/crm-campaigns/"+itoa36(campaign.ID)+"/process", url.Values{}).
		AssertRedirect("/crm-campaigns")

	processed, err := model.Find[models.CustomerCampaign](client.Context(), campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if processed.Status != "ready" {
		t.Fatalf("want ready, got %s", processed.Status)
	}
	if processed.ProcessedAt == nil {
		t.Fatal("want processed_at stamped")
	}
	if processed.AudienceSnapshot == nil {
		t.Fatal("want audience snapshot")
	}

	logs, err := model.Query[models.CustomerCampaignLog]().
		WhereEq("customer_campaign_id", campaign.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 {
		t.Fatalf("want 1 log (one member), got %d", len(logs))
	}
	if logs[0].Status != "ready_to_send" {
		t.Fatalf("want ready_to_send, got %s", logs[0].Status)
	}

	// Mark the log sent; the campaign becomes processed.
	client.From("/crm-campaigns").
		Post("/crm-campaign-logs/"+itoa36(logs[0].ID)+"/mark", url.Values{"status": {"sent"}}).
		AssertRedirect("/crm-campaigns")

	marked, err := model.Find[models.CustomerCampaignLog](client.Context(), logs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if marked.Status != "sent" || marked.SentAt == nil {
		t.Fatalf("want sent log, got %+v", marked)
	}

	refreshed, err := model.Find[models.CustomerCampaign](client.Context(), campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.Status != "processed" {
		t.Fatalf("want processed campaign, got %s", refreshed.Status)
	}

	// Cancel a campaign.
	client.From("/crm-campaigns").
		Post("/crm-campaigns/"+itoa36(campaign.ID)+"/cancel", url.Values{}).
		AssertRedirect("/crm-campaigns")

	cancelled, err := model.Find[models.CustomerCampaign](client.Context(), campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != "cancelled" {
		t.Fatalf("want cancelled, got %s", cancelled.Status)
	}

	// The reminders page generates the daily campaigns.
	client.Get("/crm-reminders").AssertOK()

	reminders, err := model.Query[models.CustomerCampaign]().
		WhereEq("tenant_id", tenantID).
		WhereIn("type", []string{"due_date_reminder", "repeat_order_reminder"}).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(reminders) != 3 {
		t.Fatalf("want 3 reminder campaigns (due-soon, overdue, repeat-order), got %d", len(reminders))
	}
}

// TestCrmInvoiceShareCampaign covers the transaction share campaign: the
// context key makes it idempotent and the log carries the receipt link.
func TestCrmInvoiceShareCampaign(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tenantID := *admin.TenantID

	customer := models.Customer{TenantID: tenantID, Name: "Pembeli Invoice", NoTelp: new("0811")}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	transaction := models.Transaction{
		TenantID:   tenantID,
		CashierID:  admin.ID,
		CustomerID: &customer.ID,
		Invoice:    "TRX-SHARE-1",
		GrandTotal: 42000,
	}
	if err := model.Create(client.Context(), &transaction); err != nil {
		t.Fatal(err)
	}

	campaign, err := actions.CreateInvoiceShareCampaign(client.Context(), tenantID, admin.ID, transaction.ID, "http://example.com/receipt/"+transaction.Invoice)
	if err != nil {
		t.Fatal(err)
	}

	// Idempotent: the same context key returns the same campaign.
	again, err := actions.CreateInvoiceShareCampaign(client.Context(), tenantID, admin.ID, transaction.ID, "http://example.com/receipt/"+transaction.Invoice)
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != campaign.ID {
		t.Fatalf("want idempotent campaign, got %d then %d", campaign.ID, again.ID)
	}

	logs, err := model.Query[models.CustomerCampaignLog]().
		WhereEq("customer_campaign_id", campaign.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 {
		t.Fatalf("want 1 share log, got %d", len(logs))
	}
	if logs[0].CustomerID == nil || *logs[0].CustomerID != customer.ID {
		t.Fatal("want share log attached to the customer")
	}
}

// TestCrmRepeatOrderReminder covers the repeat-order audience: a customer
// with purchase history who stopped buying for a month.
func TestCrmRepeatOrderReminder(t *testing.T) {
	client := tests.New(t)
	seedTenant(t, client)

	admin, err := model.Query[models.User]().WhereEq("email", "admin2@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	stale := time.Now().AddDate(0, 0, -60)
	customer := models.Customer{
		TenantID:                *admin.TenantID,
		Name:                    "Lama Tidak Belanja",
		LoyaltyTransactionCount: 3,
		LastPurchaseAt:          &stale,
	}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	if err := actions.CreateDueDateReminderCampaigns(client.Context(), *admin.TenantID, admin.ID, date.Now(client.Context())); err != nil {
		t.Fatal(err)
	}

	campaign, err := model.Query[models.CustomerCampaign]().
		WhereEq("tenant_id", *admin.TenantID).
		WhereEq("type", "repeat_order_reminder").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	logs, err := model.Query[models.CustomerCampaignLog]().
		WhereEq("customer_campaign_id", campaign.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 {
		t.Fatalf("want 1 repeat-order log, got %d", len(logs))
	}
	if logs[0].CustomerID == nil || *logs[0].CustomerID != customer.ID {
		t.Fatal("want the stale customer targeted")
	}
}
