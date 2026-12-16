package crm

import (
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/services"
	"app/tenants"
)

// ManageCrm is the CRM ability: tenants manage their customer segments and
// campaigns with the same rule as the other customer-side modules.
type manageCrm struct{}

// Segment forms ----------------------------------------------------------------

type SaveSegment struct {
	Name         string  `json:"name"`
	Slug         string  `json:"slug"`
	Type         string  `json:"type"`
	Description  *string `json:"description"`
	AutoRuleType *string `json:"auto_rule_type"`
	RuleConfig   *string `json:"rule_config"`
	IsActive     bool    `json:"is_active"`
}

func (f *SaveSegment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255)),
		rule.Field(&f.Type, rule.Required),
	)
}

// MemberForm is the query string of the segment member endpoints (the test
// client and the DELETE form both send the customer id in the query).
type MemberForm struct {
	CustomerID string `json:"customer_id"`
}

// Index lists the tenant's segments with their membership counts.
func Index(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	segments, err := model.Query[models.CustomerSegment]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		With("memberships").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CRM/Segments/Index", inertia.Props{"segments": segments})
}

// Store creates one segment (manual or auto).
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveSegment]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	segment := models.CustomerSegment{
		TenantID:     tenant.ID,
		Name:         form.Name,
		Slug:         form.Slug,
		Type:         form.Type,
		IsActive:     form.IsActive,
		Description:  form.Description,
		AutoRuleType: form.AutoRuleType,
		RuleConfig:   form.RuleConfig,
	}
	if err := model.Create(r, &segment); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Update edits one segment.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SaveSegment]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	segment, err := model.FromRoute[models.CustomerSegment](r, "segment")
	if err != nil {
		return web.Fail(err)
	}

	segment.Name = form.Name
	segment.Slug = form.Slug
	segment.Type = form.Type
	segment.IsActive = form.IsActive
	segment.Description = form.Description
	segment.AutoRuleType = form.AutoRuleType
	segment.RuleConfig = form.RuleConfig

	if err := model.Save(r, &segment); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy deletes one segment (its memberships cascade).
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	segment, err := model.FromRoute[models.CustomerSegment](r, "segment")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &segment); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// AddMember attaches one customer to a segment, manually.
func AddMember(r *web.Request) *web.Response {
	form, err := r.Validate[MemberForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	segment, err := model.FromRoute[models.CustomerSegment](r, "segment")
	if err != nil {
		return web.Fail(err)
	}

	customerID, err := strconv.ParseInt(form.CustomerID, 10, 64)
	if err != nil {
		return web.Fail(err)
	}

	membership := models.CustomerSegmentMembership{
		CustomerID:        customerID,
		CustomerSegmentID: segment.ID,
		Source:            "manual",
	}
	if err := model.Create(r, &membership); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// RemoveMember detaches one customer from a segment.
func RemoveMember(r *web.Request) *web.Response {
	form, err := r.Query[MemberForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	segment, err := model.FromRoute[models.CustomerSegment](r, "segment")
	if err != nil {
		return web.Fail(err)
	}

	customerID, err := strconv.ParseInt(form.CustomerID, 10, 64)
	if err != nil {
		return web.Fail(err)
	}

	memberships, err := model.Query[models.CustomerSegmentMembership]().
		WhereEq("customer_id", customerID).
		WhereEq("customer_segment_id", segment.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if len(memberships) == 0 {
		return web.Back()
	}

	if err := model.Delete(r, &memberships[0]); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Resync re-evaluates the tenant's auto segments against its customers.
func Resync(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	if err := actions.SyncAutoSegments(r, tenant.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Campaign forms ---------------------------------------------------------------

type SaveCampaign struct {
	Name             string  `json:"name"`
	Type             string  `json:"type"`
	Channel          string  `json:"channel"`
	MessageTemplate  *string `json:"message_template"`
	SegmentIDs       string  `json:"segment_ids"`
	CustomerType     string  `json:"customer_type"`
	ReceivableStatus string  `json:"receivable_status"`
	VoucherFilter    string  `json:"voucher_filter"`
}

func (f *SaveCampaign) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Type, rule.Required),
	)
}

func (f SaveCampaign) filters() actions.CampaignFilter {
	return actions.CampaignFilter{
		SegmentIDs:       parseIDs(f.SegmentIDs),
		CustomerType:     f.CustomerType,
		ReceivableStatus: f.ReceivableStatus,
		VoucherFilter:    f.VoucherFilter,
	}
}

func parseIDs(raw string) []int64 {
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			continue
		}

		ids = append(ids, id)
	}

	return ids
}

// Campaigns lists the tenant's campaigns.
func Campaigns(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	campaigns, err := model.Query[models.CustomerCampaign]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id").
		With("logs").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CRM/Campaigns/Index", inertia.Props{"campaigns": campaigns})
}

// StoreCampaign creates a draft campaign.
func StoreCampaign(r *web.Request) *web.Response {
	form, err := r.Validate[SaveCampaign]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	channel := form.Channel
	if channel == "" {
		channel = "internal"
	}

	if _, err := actions.CreateCampaign(r, tenant.ID, userIDOf(r), form.Name, form.Type, channel, form.filters(), form.MessageTemplate); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// ProcessCampaign resolves the audience and writes the send logs; when the
// tenant's WhatsApp gateway is configured and connected, the logs are also
// sent through it.
func ProcessCampaign(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	campaign, err := model.FromRoute[models.CustomerCampaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	gateway := services.From(r).Whatsapp

	var send func(to, message string) error
	if actions.GetSettingBool(r, tenant.ID, "wa_enabled", false) && actions.GetSetting(r, tenant.ID, "wa_service_url", "") != "" {
		if status, err := gateway.Status(r, tenant.ID); err == nil && status.Connected {
			send = func(to, message string) error {
				return gateway.Send(r, tenant.ID, to, message)
			}
		}
	}

	if _, err := actions.ProcessCampaign(r, campaign.ID, send); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// CancelCampaign drops a campaign to cancelled.
func CancelCampaign(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	campaign, err := model.FromRoute[models.CustomerCampaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CancelCampaign(r, campaign.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Reminders generates the tenant's daily reminder campaigns (due soon,
// overdue, repeat order) and lists them.
func Reminders(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	if err := actions.CreateDueDateReminderCampaigns(r, tenant.ID, userIDOf(r), date.Now(r)); err != nil {
		return web.Fail(err)
	}

	campaigns, err := model.Query[models.CustomerCampaign]().
		WhereEq("tenant_id", tenant.ID).
		WhereIn("type", []string{"due_date_reminder", "repeat_order_reminder"}).
		OrderByDesc("id").
		With("logs").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CRM/Reminders/Index", inertia.Props{"campaigns": campaigns})
}

// MarkLogForm moves one campaign log through the send lifecycle; the log
// comes from the route, the status from the form.
type MarkLogForm struct {
	Status string `json:"status"`
}

func (f *MarkLogForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required))
}

// MarkLog moves one campaign log to sent or skipped.
func MarkLog(r *web.Request) *web.Response {
	form, err := r.Validate[MarkLogForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	log, err := model.FromRoute[models.CustomerCampaignLog](r, "log")
	if err != nil {
		return web.Fail(err)
	}

	status := "skipped"
	if form.Status == "sent" {
		status = "sent"
	}

	if err := actions.MarkCampaignLog(r, log.ID, status); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func userIDOf(r *web.Request) int64 {
	user := models.CurrentUser(r)
	if user == nil {
		return 0
	}

	return user.ID
}
