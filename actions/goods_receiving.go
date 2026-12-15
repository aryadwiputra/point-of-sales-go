package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// ReceiveGoods records one delivery against a purchase order: items received,
// stock incremented in the order's warehouse, the order's status advanced,
// and a payable created for the supplier.
func ReceiveGoods(ctx context.Context, in ReceiveInput) (*models.GoodsReceiving, error) {
	var receiving *models.GoodsReceiving

	err := db.Transaction(ctx, func(ctx context.Context) error {
		order, err := model.Find[models.PurchaseOrder](ctx, in.PurchaseOrderID)
		if err != nil {
			return err
		}
		if order.Status != "ordered" && order.Status != "partial_received" {
			return fmt.Errorf("hanya PO ordered/partial yang bisa diterima")
		}

		receiving = &models.GoodsReceiving{
			TenantID:        order.TenantID,
			PurchaseOrderID: order.ID,
			SupplierID:      order.SupplierID,
			WarehouseID:     order.WarehouseID,
			DocumentNumber:  "GR-" + str.Random(8),
			Notes:           in.Notes,
			ReceivedBy:      in.ReceivedBy,
			ReceivedAt:      new(date.Now(ctx)),
		}
		if err := model.Create(ctx, receiving); err != nil {
			return err
		}

		items, err := model.Query[models.PurchaseOrderItem]().
			WhereEq("purchase_order_id", order.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		var total int64
		received := false

		for _, line := range in.Items {
			index, ok := findItemIndex(items, line.PurchaseOrderItemID)
			if !ok {
				return fmt.Errorf("item tidak ditemukan di PO")
			}
			poItem := items[index]

			outstanding := poItem.QtyOrdered - poItem.QtyReceived
			if line.QtyReceived > outstanding {
				return fmt.Errorf("qty diterima melebihi sisa item %d", poItem.ProductID)
			}

			grItem := models.GoodsReceivingItem{
				TenantID:            order.TenantID,
				GoodsReceivingID:    receiving.ID,
				PurchaseOrderItemID: poItem.ID,
				ProductID:           poItem.ProductID,
				QtyReceived:         line.QtyReceived,
				Notes:               line.Notes,
			}
			if err := model.Create(ctx, &grItem); err != nil {
				return err
			}

			poItem.QtyReceived += line.QtyReceived
			if err := model.Save(ctx, &poItem); err != nil {
				return err
			}

			total += int64(line.QtyReceived) * poItem.UnitPrice

			if order.WarehouseID != nil {
				if _, err := AdjustStock(ctx, poItem.ProductID, *order.WarehouseID, stockOf(ctx, poItem.ProductID, *order.WarehouseID)+line.QtyReceived, "goods_receiving", &receiving.ID, in.ReceivedBy); err != nil {
					return err
				}

				// FEFO batch: an inbound line with a batch number opens a
				// lot that sales draw oldest-expiring-first.
				if line.BatchNumber != "" {
					if _, err := CreateBatch(ctx, poItem.ProductID, *order.WarehouseID, line.BatchNumber, line.ExpiredAt, line.QtyReceived); err != nil {
						return err
					}
				}
			}

			received = true
		}

		if !received {
			return fmt.Errorf("tidak ada item diterima")
		}

		// Advance the order status, re-reading items so qty_received is fresh.
		updatedItems, err := model.Query[models.PurchaseOrderItem]().
			WhereEq("purchase_order_id", order.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		allReceived := true
		for _, item := range updatedItems {
			if item.QtyReceived < item.QtyOrdered {
				allReceived = false
				break
			}
		}
		if allReceived {
			order.Status = "completed"
			order.CompletedAt = new(date.Now(ctx))
		} else {
			order.Status = "partial_received"
		}
		if err := model.Save(ctx, &order); err != nil {
			return err
		}

		// Create or update the payable from the receiving.
		if order.SupplierID != nil {
			payable, err := model.Query[models.Payable]().
				WhereEq("purchase_order_id", order.ID).
				First(ctx)
			if err != nil {
				dueDate := date.Now(ctx).AddDate(0, 0, 30)
				payable = models.Payable{
					TenantID:        order.TenantID,
					SupplierID:      order.SupplierID,
					PurchaseOrderID: &order.ID,
					DocumentNumber:  receiving.DocumentNumber,
					Total:           total,
					Paid:            0,
					DueDate:         &dueDate,
					Status:          "unpaid",
					Note:            new("Otomatis dari penerimaan PO " + order.DocumentNumber),
				}
				if err := model.Create(ctx, &payable); err != nil {
					return err
				}
			} else {
				payable.Total = total
				if err := model.Save(ctx, &payable); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return receiving, nil
}

// ReceiveInput is the input of ReceiveGoods.
type ReceiveInput struct {
	PurchaseOrderID int64
	Notes           *string
	ReceivedBy      *int64
	Items           []ReceiveItemInput
}

// ReceiveItemInput is one received line of a PO item. BatchNumber/ExpiredAt
// open an FEFO batch when given.
type ReceiveItemInput struct {
	PurchaseOrderItemID int64
	QtyReceived         int
	BatchNumber         string
	ExpiredAt           *time.Time
	Notes               *string
}

func findItemIndex(items []models.PurchaseOrderItem, id int64) (int, bool) {
	for i, item := range items {
		if item.ID == id {
			return i, true
		}
	}

	return 0, false
}

func stockOf(ctx context.Context, productID, warehouseID int64) int {
	stock, err := Stock(ctx, productID, warehouseID)
	if err != nil {
		return 0
	}

	return stock
}
