package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// BatchDraw is one FEFO draw of a batch by the caller.
type BatchDraw struct {
	BatchID  int64
	Qty      int
	TenantID int64
}

// AllocateBatches draws qty from the product's batches in the warehouse,
// oldest-expiring first (FEFO), decrementing each batch it draws from. The
// caller records the draws on the sale's detail (or dine item).
func AllocateBatches(ctx context.Context, productID, warehouseID int64, qty int) ([]BatchDraw, error) {
	if qty <= 0 {
		return nil, nil
	}

	batches, err := model.Query[models.ProductBatch]().
		WhereEq("product_id", productID).
		WhereEq("warehouse_id", warehouseID).
		Where("stock", ">", 0).
		WhereGroup(func(q *model.Builder[models.ProductBatch]) *model.Builder[models.ProductBatch] {
			return q.WhereNull("expired_at").OrWhere("expired_at", ">", date.Now(ctx))
		}).
		OrderBy("expired_at").
		OrderBy("received_at").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	// Products without batch tracking draw no batches; the caller records
	// nothing and the pivot stock stays the source of truth.
	if len(batches) == 0 {
		return nil, nil
	}

	var covered int
	for _, batch := range batches {
		covered += batch.Stock
	}

	if covered < qty {
		return nil, fmt.Errorf("stok batch tidak mencukupi: dibutuhkan %d, tersedia %d", qty, covered)
	}

	var draws []BatchDraw

	remaining := qty
	for _, batch := range batches {
		if remaining <= 0 {
			break
		}

		take := min(batch.Stock, remaining)
		batch.Stock -= take
		if err := model.Save(ctx, &batch); err != nil {
			return nil, err
		}

		remaining -= take
		draws = append(draws, BatchDraw{BatchID: batch.ID, Qty: take, TenantID: batch.TenantID})
	}

	return draws, nil
}

// CreateBatch records one inbound batch (FEFO stock) from a goods receiving.
func CreateBatch(ctx context.Context, productID, warehouseID int64, batchNumber string, expiredAt *time.Time, qty int) (*models.ProductBatch, error) {
	receivedAt := date.Now(ctx)

	batch := models.ProductBatch{
		TenantID:    tenantOfProduct(ctx, productID),
		ProductID:   productID,
		WarehouseID: &warehouseID,
		BatchNumber: batchNumber,
		ReceivedAt:  &receivedAt,
		Stock:       qty,
		ExpiredAt:   expiredAt,
	}

	if err := model.Create(ctx, &batch); err != nil {
		return nil, err
	}

	return &batch, nil
}
