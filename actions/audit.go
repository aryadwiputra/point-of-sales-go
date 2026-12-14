package actions

import (
	"context"
	"encoding/json"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// Audit logs one audited change: who did what to which record, with the
// before/after payloads. Append-only; the UI shows it per tenant.
func Audit(ctx context.Context, tenantID int64, actorID *int64, event, module string, auditableType *string, auditableID *int64, description string, before, after any) error {
	entry := models.AuditLog{
		TenantID:      tenantID,
		UserID:        actorID,
		Event:         event,
		Module:        module,
		AuditableType: auditableType,
		AuditableID:   auditableID,
		Description:   description,
		CreatedAt:     date.Now(ctx),
	}

	if before != nil {
		if payload, err := json.Marshal(before); err == nil {
			entry.Before = new(string(payload))
		}
	}
	if after != nil {
		if payload, err := json.Marshal(after); err == nil {
			entry.After = new(string(payload))
		}
	}

	return model.Create(ctx, &entry)
}
