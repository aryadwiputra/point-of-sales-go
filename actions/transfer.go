package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// TransferStock moves product lines between warehouses: draft → in_transit
// (send: decrement source, record out mutations) → completed (receive:
// increment destination, record in mutations), or cancelled (return stock to
// source when it was sent).
func TransferStock(ctx context.Context, in TransferInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		transfer := models.StockTransfer{
			TenantID:               in.TenantID,
			SourceWarehouseID:      in.SourceWarehouseID,
			DestinationWarehouseID: in.DestinationWarehouseID,
			DocumentNumber:         "TRF-" + str.Random(8),
			Status:                 "draft",
			Notes:                  in.Notes,
			CreatedBy:              in.CreatedBy,
		}
		if err := model.Create(ctx, &transfer); err != nil {
			return err
		}

		for _, item := range in.Items {
			line := models.StockTransferItem{
				TenantID:        in.TenantID,
				StockTransferID: transfer.ID,
				ProductID:       item.ProductID,
				Qty:             item.Qty,
			}
			if err := model.Create(ctx, &line); err != nil {
				return err
			}
		}

		return nil
	})
}

// TransferInput is the input of TransferStock.
type TransferInput struct {
	TenantID               int64
	SourceWarehouseID      int64
	DestinationWarehouseID int64
	Notes                  *string
	CreatedBy              *int64
	Items                  []TransferItem
}

// TransferItem is one product line to move.
type TransferItem struct {
	ProductID int64
	Qty       int
}

// SendTransfer validates stock and decrements the source warehouse, moving
// the transfer to in_transit.
func SendTransfer(ctx context.Context, transferID int64, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		transfer, err := model.Find[models.StockTransfer](ctx, transferID)
		if err != nil {
			return err
		}
		if transfer.Status != "draft" {
			return fmt.Errorf("hanya transfer draft yang bisa dikirim")
		}

		items, err := model.Query[models.StockTransferItem]().
			WhereEq("stock_transfer_id", transfer.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		for _, item := range items {
			stock, err := Stock(ctx, item.ProductID, transfer.SourceWarehouseID)
			if err != nil {
				return err
			}
			if stock < item.Qty {
				return fmt.Errorf("stok produk %d tidak mencukupi di gudang asal (tersedia: %d)", item.ProductID, stock)
			}

			if _, err := AdjustStock(ctx, item.ProductID, transfer.SourceWarehouseID, stock-item.Qty, "stock_transfer", new(transfer.ID), new(userID)); err != nil {
				return err
			}
		}

		transfer.Status = "in_transit"

		return model.Save(ctx, &transfer)
	})
}

// ReceiveTransfer increments the destination warehouse and completes the
// transfer.
func ReceiveTransfer(ctx context.Context, transferID int64, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		transfer, err := model.Find[models.StockTransfer](ctx, transferID)
		if err != nil {
			return err
		}
		if transfer.Status != "in_transit" {
			return fmt.Errorf("hanya transfer in_transit yang bisa diterima")
		}

		items, err := model.Query[models.StockTransferItem]().
			WhereEq("stock_transfer_id", transfer.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		for _, item := range items {
			stock, err := Stock(ctx, item.ProductID, transfer.DestinationWarehouseID)
			if err != nil {
				return err
			}

			if _, err := AdjustStock(ctx, item.ProductID, transfer.DestinationWarehouseID, stock+item.Qty, "stock_transfer", new(transfer.ID), new(userID)); err != nil {
				return err
			}
		}

		now := date.Now(ctx)
		transfer.Status = "completed"
		transfer.CompletedAt = &now

		return model.Save(ctx, &transfer)
	})
}

// CancelTransfer returns stock to the source when the transfer was sent and
// marks it cancelled.
func CancelTransfer(ctx context.Context, transferID int64, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		transfer, err := model.Find[models.StockTransfer](ctx, transferID)
		if err != nil {
			return err
		}
		if transfer.Status != "draft" && transfer.Status != "in_transit" {
			return fmt.Errorf("hanya transfer draft atau in_transit yang bisa dibatalkan")
		}

		if transfer.Status == "in_transit" {
			items, err := model.Query[models.StockTransferItem]().
				WhereEq("stock_transfer_id", transfer.ID).
				Get(ctx)
			if err != nil {
				return err
			}

			for _, item := range items {
				stock, err := Stock(ctx, item.ProductID, transfer.SourceWarehouseID)
				if err != nil {
					return err
				}

				if _, err := AdjustStock(ctx, item.ProductID, transfer.SourceWarehouseID, stock+item.Qty, "stock_transfer", new(transfer.ID), new(userID)); err != nil {
					return err
				}
			}
		}

		transfer.Status = "cancelled"

		return model.Save(ctx, &transfer)
	})
}
