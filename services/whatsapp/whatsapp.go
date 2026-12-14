package whatsapp

import (
	"context"
	"fmt"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

// Gateway talks to the tenant's Node WhatsApp service (the whatsapp-service
// in Dikasir: Express + whatsapp-web.js). Endpoints: /status, /start, /send,
// /disconnect. Configuration lives in the tenant's settings: wa_service_url
// and wa_enabled.
type Gateway struct{}

func New() *Gateway { return &Gateway{} }

// Status is the service's connection state.
type Status struct {
	Connected   bool   `json:"connected"`
	PhoneNumber string `json:"phoneNumber"`
	QR          string `json:"qr,omitempty"`
	Error       string `json:"error,omitempty"`
}

// IsAvailable reports whether the tenant has a service URL and the gateway
// enabled.
func IsAvailable(ctx context.Context, tenantID int64) bool {
	return setting(ctx, tenantID, "wa_service_url") != "" && setting(ctx, tenantID, "wa_enabled") == "1"
}

// setting reads one of the tenant's WhatsApp settings.
func setting(ctx context.Context, tenantID int64, key string) string {
	row, err := model.Query[models.Setting]().
		WhereEq("tenant_id", tenantID).
		WhereEq("key", key).
		First(ctx)
	if err != nil || row.ID == 0 {
		return ""
	}

	return row.Value
}

func baseURL(ctx context.Context, tenantID int64) (string, error) {
	base := setting(ctx, tenantID, "wa_service_url")
	if base == "" {
		return "", fmt.Errorf("wa_service_url belum disetel")
	}

	return base, nil
}

// Status asks the service for its connection state. A missing service URL or
// an unreachable service yields an error entry, not a failed call.
func (g *Gateway) Status(ctx context.Context, tenantID int64) (Status, error) {
	base, err := baseURL(ctx, tenantID)
	if err != nil {
		return Status{Error: err.Error()}, nil
	}

	status, err := httpclient.BaseURL(base).GetJSON[Status](ctx, "/status")
	if err != nil {
		return Status{Error: err.Error()}, nil
	}

	return status, nil
}

// Start asks the service to initialise the WhatsApp client (QR scan).
func (g *Gateway) Start(ctx context.Context, tenantID int64) error {
	base, err := baseURL(ctx, tenantID)
	if err != nil {
		return err
	}

	_, err = httpclient.BaseURL(base).PostJSON[struct{}](ctx, "/start")

	return err
}

// Send delivers a message to a target number.
func (g *Gateway) Send(ctx context.Context, tenantID int64, target, message string) error {
	base, err := baseURL(ctx, tenantID)
	if err != nil {
		return err
	}

	_, err = httpclient.BaseURL(base).PostJSON[struct{}](ctx, "/send")

	return err
}

// Disconnect drops the service's WhatsApp session.
func (g *Gateway) Disconnect(ctx context.Context, tenantID int64) error {
	base, err := baseURL(ctx, tenantID)
	if err != nil {
		return err
	}

	_, err = httpclient.BaseURL(base).PostJSON[struct{}](ctx, "/disconnect")

	return err
}
