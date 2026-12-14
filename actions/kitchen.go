package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// RouteTicket resolves the kitchen station for a product through its
// category: the category mapping wins; without a match the tenant's first
// active station mapping is the fallback. No mapping at all means the item
// is skipped (no default station).
func RouteTicket(ctx context.Context, productID, tenantID int64) (*models.KitchenStation, error) {
	product, err := model.Find[models.Product](ctx, productID)
	if err != nil {
		return nil, nil
	}

	if product.CategoryID != nil {
		station, ok := stationForCategory(ctx, tenantID, *product.CategoryID)
		if ok {
			return station, nil
		}
	}

	mappings, err := model.Query[models.KitchenStationCategory]().
		WhereEq("tenant_id", tenantID).
		OrderBy("sort_order").
		Get(ctx)
	if err != nil || len(mappings) == 0 {
		return nil, nil
	}

	station, err := model.Find[models.KitchenStation](ctx, mappings[0].KitchenStationID)
	if err != nil || !station.IsActive {
		return nil, nil
	}

	return &station, nil
}

func stationForCategory(ctx context.Context, tenantID, categoryID int64) (*models.KitchenStation, bool) {
	mapping, err := model.Query[models.KitchenStationCategory]().
		WhereEq("tenant_id", tenantID).
		WhereEq("category_id", categoryID).
		First(ctx)
	if err != nil || mapping.ID == 0 {
		return nil, false
	}

	station, err := model.Find[models.KitchenStation](ctx, mapping.KitchenStationID)
	if err != nil || !station.IsActive {
		return nil, false
	}

	return &station, true
}

// CreateTicket opens a kitchen ticket for one station with snapshot items.
func CreateTicket(ctx context.Context, tenantID, stationID int64, dineOrderID *int64, transactionID *int64, orderType string, lines []TicketLine) (*models.KitchenTicket, error) {
	var ticket *models.KitchenTicket

	err := db.Transaction(ctx, func(ctx context.Context) error {
		ticket = &models.KitchenTicket{
			TenantID:         tenantID,
			KitchenStationID: stationID,
			DineOrderID:      dineOrderID,
			TransactionID:    transactionID,
			Status:           "open",
			OrderType:        orderType,
		}
		if err := model.Create(ctx, ticket); err != nil {
			return err
		}

		for _, line := range lines {
			item := models.KitchenTicketItem{
				TenantID:        tenantID,
				KitchenTicketID: ticket.ID,
				ProductName:     line.ProductName,
				Qty:             line.Qty,
				ModifiersText:   line.ModifiersText,
				Note:            line.Note,
				Status:          "queued",
			}
			if err := model.Create(ctx, &item); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return ticket, nil
}

// TicketLine is one snapshot line on a kitchen ticket.
type TicketLine struct {
	ProductName   string
	Qty           int
	ModifiersText *string
	Note          *string
}

// UpdateItemStatus moves a ticket item through queued → cooking → ready, or
// cancels it, then derives the ticket status from its items.
func UpdateItemStatus(ctx context.Context, itemID int64, status string) error {
	item, err := model.Find[models.KitchenTicketItem](ctx, itemID)
	if err != nil {
		return err
	}

	switch status {
	case "cooking":
		item.Status = "cooking"
	case "ready":
		item.Status = "ready"
		item.ReadyAt = new(date.Now(ctx))
	case "cancelled":
		item.Status = "cancelled"
		item.CancelledAt = new(date.Now(ctx))
	default:
		return fmt.Errorf("status tidak dikenal: %s", status)
	}

	if err := model.Save(ctx, &item); err != nil {
		return err
	}

	return deriveTicketStatus(ctx, item.KitchenTicketID)
}

// deriveTicketStatus sets the ticket status from its items: any queued or
// cooking item keeps it open; all non-cancelled ready makes it ready; all
// cancelled makes it cancelled.
func deriveTicketStatus(ctx context.Context, ticketID int64) error {
	items, err := model.Query[models.KitchenTicketItem]().
		WhereEq("kitchen_ticket_id", ticketID).
		Get(ctx)
	if err != nil {
		return err
	}

	open, ready, cancelled := 0, 0, 0
	for _, item := range items {
		switch item.Status {
		case "queued", "cooking":
			open++
		case "ready":
			ready++
		case "cancelled":
			cancelled++
		}
	}

	ticket, err := model.Find[models.KitchenTicket](ctx, ticketID)
	if err != nil {
		return err
	}

	switch {
	case open > 0:
		ticket.Status = "open"
	case ready > 0 && cancelled == len(items):
		ticket.Status = "cancelled"
	case ready == len(items):
		ticket.Status = "ready"
		ticket.ReadyAt = new(date.Now(ctx))
	case cancelled == len(items):
		ticket.Status = "cancelled"
	}

	return model.Save(ctx, &ticket)
}

// ClearTicket closes a ready ticket.
func ClearTicket(ctx context.Context, ticketID int64) error {
	ticket, err := model.Find[models.KitchenTicket](ctx, ticketID)
	if err != nil {
		return err
	}
	if ticket.Status != "ready" {
		return fmt.Errorf("hanya tiket ready yang bisa ditutup")
	}

	ticket.Status = "closed"
	ticket.ClosedAt = new(date.Now(ctx))

	return model.Save(ctx, &ticket)
}
