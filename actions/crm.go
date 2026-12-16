package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// defaultAutoSegments are the tenant's built-in auto segments: spending,
// frequency, and receivable-behaviour rules, ported from Dikasir.
var defaultAutoSegments = []struct {
	Name         string
	Slug         string
	Description  string
	AutoRuleType string
	RuleConfig   map[string]any
}{
	{"High Spender", "high_spender", "Pelanggan dengan total belanja tinggi.", "spending", map[string]any{"min_total_spent": 1500000}},
	{"Frequent Buyer", "frequent_buyer", "Pelanggan yang aktif berbelanja dengan frekuensi tinggi.", "purchase_frequency", map[string]any{"min_transaction_count": 5, "recent_days": 45}},
	{"Inactive Customer", "inactive_customer", "Pelanggan yang sudah lama tidak melakukan pembelian ulang.", "purchase_frequency", map[string]any{"inactivity_days_min": 30, "min_transaction_count": 1}},
	{"Credit Customer", "credit_customer", "Pelanggan yang masih memiliki piutang aktif.", "receivable_behavior", map[string]any{"require_outstanding_receivable": true}},
	{"Overdue Customer", "overdue_customer", "Pelanggan dengan piutang jatuh tempo atau overdue.", "receivable_behavior", map[string]any{"overdue_only": true}},
}

// EnsureDefaultAutoSegments creates the tenant's built-in auto segments when
// missing (by slug), leaving user edits alone.
func EnsureDefaultAutoSegments(ctx context.Context, tenantID int64) error {
	for _, def := range defaultAutoSegments {
		existing, err := model.Query[models.CustomerSegment]().
			WhereEq("tenant_id", tenantID).
			WhereEq("slug", def.Slug).
			First(ctx)
		if err == nil && existing.ID != 0 {
			continue
		}

		config, err := json.Marshal(def.RuleConfig)
		if err != nil {
			return err
		}

		segment := models.CustomerSegment{
			TenantID:     tenantID,
			Name:         def.Name,
			Slug:         def.Slug,
			Type:         "auto",
			IsActive:     true,
			Description:  new(def.Description),
			AutoRuleType: new(def.AutoRuleType),
			RuleConfig:   new(string(config)),
		}
		if err := model.Create(ctx, &segment); err != nil {
			return err
		}
	}

	return nil
}

// SyncAutoSegments re-evaluates every auto segment against the tenant's
// customers: matching customers gain the membership, the rest lose it.
func SyncAutoSegments(ctx context.Context, tenantID int64) error {
	if err := EnsureDefaultAutoSegments(ctx, tenantID); err != nil {
		return err
	}

	segments, err := model.Query[models.CustomerSegment]().
		WhereEq("tenant_id", tenantID).
		WhereEq("type", "auto").
		WhereEq("is_active", true).
		Get(ctx)
	if err != nil {
		return err
	}

	customers, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenantID).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, customer := range customers {
		receivables, err := model.Query[models.Receivable]().
			WhereEq("customer_id", customer.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		for _, segment := range segments {
			matched := matchesAutoSegment(customer, segment, receivables, date.Now(ctx))

			if !matched {
				memberships, err := model.Query[models.CustomerSegmentMembership]().
					WhereEq("customer_id", customer.ID).
					WhereEq("customer_segment_id", segment.ID).
					Get(ctx)
				if err != nil {
					return err
				}

				if len(memberships) > 0 {
					if err := model.Delete(ctx, &memberships[0]); err != nil {
						return err
					}
				}

				continue
			}

			existing, err := model.Query[models.CustomerSegmentMembership]().
				WhereEq("customer_id", customer.ID).
				WhereEq("customer_segment_id", segment.ID).
				First(ctx)
			if err == nil && existing.ID != 0 {
				continue
			}

			membership := models.CustomerSegmentMembership{
				CustomerID:        customer.ID,
				CustomerSegmentID: segment.ID,
				Source:            "auto",
				MatchedAt:         new(date.Now(ctx)),
			}
			if err := model.Create(ctx, &membership); err != nil {
				return err
			}
		}
	}

	return nil
}

// SyncManualSegments replaces one customer's manual segment memberships with
// the given segment set.
func SyncManualSegments(ctx context.Context, customerID int64, segmentIDs []int64) error {
	memberships, err := model.Query[models.CustomerSegmentMembership]().
		WhereEq("customer_id", customerID).
		WhereEq("source", "manual").
		Get(ctx)
	if err != nil {
		return err
	}

	for _, membership := range memberships {
		keep := false
		for _, id := range segmentIDs {
			if membership.CustomerSegmentID == id {
				keep = true
				break
			}
		}

		if !keep {
			if err := model.Delete(ctx, &membership); err != nil {
				return err
			}
		}
	}

	for _, id := range segmentIDs {
		existing, err := model.Query[models.CustomerSegmentMembership]().
			WhereEq("customer_id", customerID).
			WhereEq("customer_segment_id", id).
			First(ctx)
		if err == nil && existing.ID != 0 {
			continue
		}

		membership := models.CustomerSegmentMembership{
			CustomerID:        customerID,
			CustomerSegmentID: id,
			Source:            "manual",
			MatchedAt:         new(date.Now(ctx)),
		}
		if err := model.Create(ctx, &membership); err != nil {
			return err
		}
	}

	return nil
}

// matchesAutoSegment applies one auto segment's rule to one customer. The
// rule config is a map over the rule's knobs; the Dikasir defaults apply
// when a key is absent.
func matchesAutoSegment(customer models.Customer, segment models.CustomerSegment, receivables []models.Receivable, at time.Time) bool {
	config := map[string]any{}
	if segment.RuleConfig != nil {
		if err := json.Unmarshal([]byte(*segment.RuleConfig), &config); err != nil {
			return false
		}
	}

	switch segment.Slug {
	case "high_spender":
		return customer.LoyaltyTotalSpent >= int64(configInt(config, "min_total_spent", 1500000))

	case "frequent_buyer":
		recentDays := configInt(config, "recent_days", 45)
		minCount := configInt(config, "min_transaction_count", 5)
		if customer.LoyaltyTransactionCount < minCount || customer.LastPurchaseAt == nil {
			return false
		}

		return !customer.LastPurchaseAt.Before(at.AddDate(0, 0, -recentDays))

	case "inactive_customer":
		minCount := configInt(config, "min_transaction_count", 1)
		inactivityDays := configInt(config, "inactivity_days_min", 30)
		if customer.LoyaltyTransactionCount < minCount {
			return false
		}
		if customer.LastPurchaseAt == nil {
			return true
		}

		return customer.LastPurchaseAt.Before(at.AddDate(0, 0, -inactivityDays))

	case "credit_customer":
		for _, receivable := range receivables {
			if receivable.Status != "paid" && receivable.Remaining() > 0 {
				return true
			}
		}

		return false

	case "overdue_customer":
		for _, receivable := range receivables {
			if receivable.Status != "paid" && receivable.DueDate != nil && at.After(*receivable.DueDate) {
				return true
			}
		}

		return false
	}

	return false
}

func configInt(config map[string]any, key string, fallback int) int {
	value, ok := config[key]
	if !ok {
		return fallback
	}

	float, ok := value.(float64)
	if !ok {
		return fallback
	}

	return int(float)
}

// CampaignFilter is the audience the campaign targets: customer type,
// receivable behaviour, active vouchers, and manual/auto segments.
type CampaignFilter struct {
	SegmentIDs       []int64
	CustomerType     string // all | member | non_member
	ReceivableStatus string // all | has_receivable | overdue | due_soon
	VoucherFilter    string // all | has_active_voucher | no_active_voucher
}

// BuildAudience resolves the campaign's audience: the tenant's customers
// narrowed by segment, type, receivable behaviour, and voucher state.
func BuildAudience(ctx context.Context, tenantID int64, filters CampaignFilter) ([]models.Customer, error) {
	customers, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenantID).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	audience := make([]models.Customer, 0, len(customers))

	for _, customer := range customers {
		if !matchesAudience(ctx, customer, filters) {
			continue
		}

		audience = append(audience, customer)
	}

	return audience, nil
}

func matchesAudience(ctx context.Context, customer models.Customer, filters CampaignFilter) bool {
	if len(filters.SegmentIDs) > 0 {
		memberships, err := model.Query[models.CustomerSegmentMembership]().
			WhereEq("customer_id", customer.ID).
			Get(ctx)
		if err != nil {
			return false
		}

		found := false
		for _, membership := range memberships {
			for _, id := range filters.SegmentIDs {
				if membership.CustomerSegmentID == id {
					found = true
					break
				}
			}
		}

		if !found {
			return false
		}
	}

	switch filters.CustomerType {
	case "member":
		if !customer.IsLoyaltyMember {
			return false
		}
	case "non_member":
		if customer.IsLoyaltyMember {
			return false
		}
	}

	receivables, err := model.Query[models.Receivable]().
		WhereEq("customer_id", customer.ID).
		Get(ctx)
	if err != nil {
		return false
	}

	at := date.Now(ctx)

	switch filters.ReceivableStatus {
	case "has_receivable":
		for _, receivable := range receivables {
			if receivable.Status != "paid" && receivable.Remaining() > 0 {
				return true
			}
		}

		return false
	case "overdue":
		for _, receivable := range receivables {
			if receivable.Status != "paid" && receivable.DueDate != nil && at.After(*receivable.DueDate) {
				return true
			}
		}

		return false
	case "due_soon":
		end := at.AddDate(0, 0, 3)
		for _, receivable := range receivables {
			if receivable.Status != "paid" && receivable.DueDate != nil &&
				!receivable.DueDate.Before(at) && !receivable.DueDate.After(end) {
				return true
			}
		}

		return false
	}

	switch filters.VoucherFilter {
	case "has_active_voucher":
		return hasActiveVoucher(ctx, customer)
	case "no_active_voucher":
		return !hasActiveVoucher(ctx, customer)
	}

	return true
}

// hasActiveVoucher reports whether the customer holds an active, unused,
// not-yet-expired voucher.
func hasActiveVoucher(ctx context.Context, customer models.Customer) bool {
	vouchers, err := model.Query[models.CustomerVoucher]().
		WhereEq("customer_id", customer.ID).
		Get(ctx)
	if err != nil {
		return false
	}

	now := date.Now(ctx)

	for _, voucher := range vouchers {
		if voucher.IsUsed || !voucher.IsActive {
			continue
		}
		if voucher.StartsAt != nil && voucher.StartsAt.After(now) {
			continue
		}
		if voucher.ExpiresAt != nil && voucher.ExpiresAt.Before(now) {
			continue
		}

		return true
	}

	return false
}

// CreateCampaign parks a draft campaign: the audience is not resolved yet.
func CreateCampaign(ctx context.Context, tenantID, userID int64, name, campaignType, channel string, filters CampaignFilter, template *string) (*models.CustomerCampaign, error) {
	filterJSON, err := json.Marshal(map[string]any{
		"segment_ids":       filters.SegmentIDs,
		"customer_type":     filters.CustomerType,
		"receivable_status": filters.ReceivableStatus,
		"voucher_filter":    filters.VoucherFilter,
	})
	if err != nil {
		return nil, err
	}

	campaign := models.CustomerCampaign{
		TenantID:        tenantID,
		Name:            name,
		Type:            campaignType,
		Status:          "draft",
		Channel:         channel,
		AudienceFilters: new(string(filterJSON)),
		MessageTemplate: template,
		CreatedBy:       &userID,
	}
	if err := model.Create(ctx, &campaign); err != nil {
		return nil, err
	}

	return &campaign, nil
}

// ProcessCampaign resolves the audience, snapshots it, and writes one log
// per customer (whatsapp_link, ready_to_send). When the WhatsApp gateway is
// configured and connected, the log is also sent through it. The campaign
// becomes ready.
func ProcessCampaign(ctx context.Context, campaignID int64, send func(to, message string) error) (*models.CustomerCampaign, error) {
	campaign, err := model.Find[models.CustomerCampaign](ctx, campaignID)
	if err != nil {
		return nil, err
	}

	filters, err := decodeAudienceFilters(campaign.AudienceFilters)
	if err != nil {
		return nil, err
	}

	audience, err := BuildAudience(ctx, campaign.TenantID, filters)
	if err != nil {
		return nil, err
	}

	// A re-process clears the previous logs.
	logs, err := model.Query[models.CustomerCampaignLog]().
		WhereEq("customer_campaign_id", campaign.ID).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, log := range logs {
		if err := model.Delete(ctx, &log); err != nil {
			return nil, err
		}
	}

	snapshot := make([]map[string]any, 0, len(audience))

	for _, customer := range audience {
		template := "Halo {{name}}, ada promo spesial untuk Anda."
		if campaign.MessageTemplate != nil {
			template = *campaign.MessageTemplate
		}

		message := strings.ReplaceAll(template, "{{name}}", customer.Name)
		if customer.NoTelp != nil {
			message = strings.ReplaceAll(message, "{{phone}}", *customer.NoTelp)
		}

		log := models.CustomerCampaignLog{
			CustomerCampaignID: campaign.ID,
			CustomerID:         &customer.ID,
			Channel:            "whatsapp_link",
			Status:             "ready_to_send",
			Payload:            new(fmt.Sprintf(`{"message":%q,"whatsapp_url":%q}`, message, whatsappLink(message))),
		}
		if err := model.Create(ctx, &log); err != nil {
			return nil, err
		}

		if send != nil && customer.NoTelp != nil && *customer.NoTelp != "" {
			if err := send(*customer.NoTelp, message); err != nil {
				return nil, err
			}

			log.Status = "sent"
			log.SentAt = new(date.Now(ctx))
			if err := model.Save(ctx, &log); err != nil {
				return nil, err
			}
		}

		snapshot = append(snapshot, map[string]any{
			"customer_id": customer.ID,
			"name":        customer.Name,
			"no_telp":     customer.NoTelp,
		})
	}

	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}

	campaign.Status = "ready"
	campaign.AudienceSnapshot = new(string(snapshotJSON))
	campaign.ProcessedAt = new(date.Now(ctx))
	if err := model.Save(ctx, &campaign); err != nil {
		return nil, err
	}

	return &campaign, nil
}

// CancelCampaign drops a campaign back to cancelled.
func CancelCampaign(ctx context.Context, campaignID int64) error {
	campaign, err := model.Find[models.CustomerCampaign](ctx, campaignID)
	if err != nil {
		return err
	}

	campaign.Status = "cancelled"

	return model.Save(ctx, &campaign)
}

// MarkCampaignLog moves one log through the send lifecycle and refreshes
// the campaign status: processed when nothing is pending anymore.
func MarkCampaignLog(ctx context.Context, logID int64, status string) error {
	log, err := model.Find[models.CustomerCampaignLog](ctx, logID)
	if err != nil {
		return err
	}

	log.Status = status
	if status == "sent" {
		log.SentAt = new(date.Now(ctx))
	}
	if err := model.Save(ctx, &log); err != nil {
		return err
	}

	campaign, err := model.Find[models.CustomerCampaign](ctx, log.CustomerCampaignID)
	if err != nil {
		return err
	}

	logs, err := model.Query[models.CustomerCampaignLog]().
		WhereEq("customer_campaign_id", campaign.ID).
		Get(ctx)
	if err != nil {
		return err
	}

	pending := false
	for _, other := range logs {
		if other.Status == "pending" || other.Status == "ready_to_send" {
			pending = true
			break
		}
	}

	if pending {
		campaign.Status = "ready"
	} else {
		campaign.Status = "processed"
	}

	return model.Save(ctx, &campaign)
}

// CreateInvoiceShareCampaign creates (idempotently, by context key) the
// share campaign of one transaction: the log carries the public receipt
// link for WhatsApp.
func CreateInvoiceShareCampaign(ctx context.Context, tenantID, userID, transactionID int64, shareURL string) (*models.CustomerCampaign, error) {
	contextKey := fmt.Sprintf("invoice-share-transaction-%d", transactionID)

	transaction, err := model.Find[models.Transaction](ctx, transactionID)
	if err != nil {
		return nil, err
	}

	campaign, err := model.Query[models.CustomerCampaign]().
		WhereEq("tenant_id", tenantID).
		WhereEq("context_key", contextKey).
		First(ctx)
	if err == nil && campaign.ID != 0 {
		return &campaign, nil
	}

	message := fmt.Sprintf("Invoice %s: %s", transaction.Invoice, shareURL)
	campaign = models.CustomerCampaign{
		TenantID:         tenantID,
		Name:             fmt.Sprintf("Share Invoice %s", transaction.Invoice),
		Type:             "invoice_share",
		Status:           "ready",
		Channel:          "whatsapp_link",
		ContextKey:       new(contextKey),
		AudienceSnapshot: new(fmt.Sprintf(`[{"customer_id":%d,"transaction_id":%d,"invoice":%q}]`, optInt64(transaction.CustomerID), transaction.ID, transaction.Invoice)),
		MessageTemplate:  new(message),
		ProcessedAt:      new(date.Now(ctx)),
		CreatedBy:        &userID,
	}
	if err := model.Create(ctx, &campaign); err != nil {
		return nil, err
	}

	log := models.CustomerCampaignLog{
		CustomerCampaignID: campaign.ID,
		CustomerID:         transaction.CustomerID,
		TransactionID:      &transaction.ID,
		Channel:            "whatsapp_link",
		Status:             "ready_to_send",
		Payload:            new(fmt.Sprintf(`{"message":%q,"whatsapp_url":%q,"invoice":%q}`, message, whatsappLink(message), transaction.Invoice)),
	}
	if err := model.Create(ctx, &log); err != nil {
		return nil, err
	}

	return &campaign, nil
}

// CreateDueDateReminderCampaigns creates the tenant's daily reminder
// campaigns (due-soon, overdue, repeat-order) for the given day, each by
// its context key, and fills their logs from the matching receivables or
// inactive customers.
func CreateDueDateReminderCampaigns(ctx context.Context, tenantID, userID int64, at time.Time) error {
	day := at.Format("2006-01-02")

	// Due soon: receivables whose due date falls in the next three days.
	if err := reminderCampaign(ctx, tenantID, userID, "due-soon-"+day,
		fmt.Sprintf("Reminder Jatuh Tempo H-3 %s", day),
		"due_date_reminder", map[string]any{"receivable_status": "due_soon"},
		func(ctx context.Context) ([]models.CustomerCampaignLog, []map[string]any, error) {
			return receivableReminderLogs(ctx, tenantID, at, 3, "jatuh tempo")
		}); err != nil {
		return err
	}

	// Overdue: receivables past their due date.
	if err := reminderCampaign(ctx, tenantID, userID, "overdue-"+day,
		fmt.Sprintf("Reminder Piutang Overdue %s", day),
		"due_date_reminder", map[string]any{"receivable_status": "overdue"},
		func(ctx context.Context) ([]models.CustomerCampaignLog, []map[string]any, error) {
			return receivableReminderLogs(ctx, tenantID, at, -1, "overdue")
		}); err != nil {
		return err
	}

	// Repeat order: customers with a purchase history who stopped buying.
	return reminderCampaign(ctx, tenantID, userID, "repeat-order-"+day,
		fmt.Sprintf("Repeat Order Reminder %s", day),
		"repeat_order_reminder", map[string]any{"segment_slugs": []string{"inactive_customer"}},
		func(ctx context.Context) ([]models.CustomerCampaignLog, []map[string]any, error) {
			return repeatOrderLogs(ctx, tenantID, at)
		})
}

// reminderCampaign is one daily reminder campaign: created by context key,
// with its logs filled only on first creation.
func reminderCampaign(ctx context.Context, tenantID, userID int64, contextKey, name, campaignType string, audienceFilters map[string]any, fill func(context.Context) ([]models.CustomerCampaignLog, []map[string]any, error)) error {
	existing, err := model.Query[models.CustomerCampaign]().
		WhereEq("tenant_id", tenantID).
		WhereEq("context_key", contextKey).
		First(ctx)
	if err == nil && existing.ID != 0 {
		return nil
	}

	filtersJSON, err := json.Marshal(audienceFilters)
	if err != nil {
		return err
	}

	campaign := models.CustomerCampaign{
		TenantID:        tenantID,
		Name:            name,
		Type:            campaignType,
		Status:          "ready",
		Channel:         "internal",
		ContextKey:      new(contextKey),
		AudienceFilters: new(string(filtersJSON)),
		ProcessedAt:     new(date.Now(ctx)),
		CreatedBy:       &userID,
	}
	if err := model.Create(ctx, &campaign); err != nil {
		return err
	}

	logs, snapshot, err := fill(ctx)
	if err != nil {
		return err
	}

	for _, log := range logs {
		log.CustomerCampaignID = campaign.ID
		if err := model.Create(ctx, &log); err != nil {
			return err
		}
	}

	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}

	campaign.AudienceSnapshot = new(string(snapshotJSON))
	if err := model.Save(ctx, &campaign); err != nil {
		return err
	}

	return nil
}

// receivableReminderLogs builds the reminder logs for the tenant's unpaid
// receivables: withinDays > 0 means due within the next N days, -1 means
// overdue.
func receivableReminderLogs(ctx context.Context, tenantID int64, at time.Time, withinDays int, reason string) ([]models.CustomerCampaignLog, []map[string]any, error) {
	receivables, err := model.Query[models.Receivable]().
		WhereEq("tenant_id", tenantID).
		WhereNe("status", "paid").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	logs := []models.CustomerCampaignLog{}
	snapshot := []map[string]any{}

	for _, receivable := range receivables {
		if receivable.DueDate == nil {
			continue
		}

		if withinDays > 0 {
			end := at.AddDate(0, 0, withinDays)
			if receivable.DueDate.Before(at) || receivable.DueDate.After(end) {
				continue
			}
		} else if !receivable.DueDate.Before(at) {
			continue
		}

		dueDate := receivable.DueDate.Format("02/01/2006")
		message := fmt.Sprintf("Pengingat %s untuk invoice %s. Sisa tagihan Rp %d. Jatuh tempo %s.", reason, receivable.Invoice, receivable.Remaining(), dueDate)

		logs = append(logs, models.CustomerCampaignLog{
			CustomerID:   receivable.CustomerID,
			ReceivableID: &receivable.ID,
			Channel:      "whatsapp_link",
			Status:       "ready_to_send",
			Payload:      new(fmt.Sprintf(`{"message":%q,"whatsapp_url":%q,"reason":%q,"invoice":%q}`, message, whatsappLink(message), reason, receivable.Invoice)),
		})

		snapshot = append(snapshot, map[string]any{
			"customer_id":   receivable.CustomerID,
			"receivable_id": receivable.ID,
			"invoice":       receivable.Invoice,
			"due_date":      receivable.DueDate.Format("2006-01-02"),
			"remaining":     receivable.Remaining(),
		})
	}

	return logs, snapshot, nil
}

// repeatOrderLogs builds the repeat-order logs: customers who bought at
// least once and have not bought for 30 days.
func repeatOrderLogs(ctx context.Context, tenantID int64, at time.Time) ([]models.CustomerCampaignLog, []map[string]any, error) {
	customers, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenantID).
		WhereGt("loyalty_transaction_count", 0).
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	cutoff := at.AddDate(0, 0, -30)
	logs := []models.CustomerCampaignLog{}
	snapshot := []map[string]any{}

	for _, customer := range customers {
		if customer.LastPurchaseAt != nil && !customer.LastPurchaseAt.Before(cutoff) {
			continue
		}

		message := fmt.Sprintf("Halo %s, kami merindukan kunjungan Anda. Yuk belanja lagi hari ini.", customer.Name)

		logs = append(logs, models.CustomerCampaignLog{
			CustomerID: &customer.ID,
			Channel:    "whatsapp_link",
			Status:     "ready_to_send",
			Payload:    new(fmt.Sprintf(`{"message":%q,"whatsapp_url":%q,"reason":"inactive_customer"}`, message, whatsappLink(message))),
		})

		snapshot = append(snapshot, map[string]any{
			"customer_id": customer.ID,
			"name":        customer.Name,
			"reason":      "inactive_customer",
		})
	}

	return logs, snapshot, nil
}

func decodeAudienceFilters(raw *string) (CampaignFilter, error) {
	filters := CampaignFilter{}
	if raw == nil || *raw == "" {
		return filters, nil
	}

	var decoded struct {
		SegmentIDs       []int64 `json:"segment_ids"`
		CustomerType     string  `json:"customer_type"`
		ReceivableStatus string  `json:"receivable_status"`
		VoucherFilter    string  `json:"voucher_filter"`
	}
	if err := json.Unmarshal([]byte(*raw), &decoded); err != nil {
		return filters, err
	}

	filters.SegmentIDs = decoded.SegmentIDs
	filters.CustomerType = decoded.CustomerType
	filters.ReceivableStatus = decoded.ReceivableStatus
	filters.VoucherFilter = decoded.VoucherFilter

	return filters, nil
}

func whatsappLink(message string) string {
	return "https://wa.me/?text=" + url.QueryEscape(message)
}

func optInt64(value *int64) int64 {
	if value == nil {
		return 0
	}

	return *value
}
