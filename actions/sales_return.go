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

// ReturnLine is one returned line of a sales return draft.
type ReturnLine struct {
	TransactionDetailID int64
	QtyReturn           int
	ReturnReason        string
	Restock             bool
}

// CreateReturnInput is the input of CreateSalesReturn.
type CreateReturnInput struct {
	TenantID       int64
	TransactionID  int64
	WarehouseID    *int64
	CustomerID     *int64
	CashierID      *int64
	CashierShiftID *int64
	ReturnType     string // "refund_cash" or "store_credit"
	Notes          *string
	Lines          []ReturnLine
}

// CreateSalesReturn drafts a return against a transaction: its items are
// validated against the remaining returnable quantity (qty sold minus what
// other returns already took), and the draft total is recorded.
func CreateSalesReturn(ctx context.Context, in CreateReturnInput) (*models.SalesReturn, error) {
	var doc *models.SalesReturn

	err := db.Transaction(ctx, func(ctx context.Context) error {
		transaction, err := model.Find[models.Transaction](ctx, in.TransactionID)
		if err != nil {
			return err
		}

		details, err := model.Query[models.TransactionDetail]().
			WhereEq("transaction_id", transaction.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		returnedBefore, err := returnedQtyMap(ctx, transaction.ID, 0)
		if err != nil {
			return err
		}

		doc = &models.SalesReturn{
			TenantID:       in.TenantID,
			Code:           "SR-" + str.Random(8),
			TransactionID:  transaction.ID,
			WarehouseID:    in.WarehouseID,
			CustomerID:     in.CustomerID,
			CashierID:      in.CashierID,
			CashierShiftID: in.CashierShiftID,
			Status:         "draft",
			ReturnType:     returnType(in.ReturnType),
			Notes:          in.Notes,
		}
		if err := model.Create(ctx, doc); err != nil {
			return err
		}

		var total int64

		for _, line := range in.Lines {
			if line.QtyReturn <= 0 {
				continue
			}

			detail, ok := findDetail(details, line.TransactionDetailID)
			if !ok {
				return fmt.Errorf("item retur tidak cocok dengan transaksi asal")
			}

			already := returnedBefore[detail.ID]
			remaining := detail.Qty - already
			if line.QtyReturn > remaining {
				return fmt.Errorf("qty retur melebihi sisa qty yang bisa diretur")
			}

			item := models.SalesReturnItem{
				TenantID:            in.TenantID,
				SalesReturnID:       doc.ID,
				TransactionDetailID: detail.ID,
				ProductID:           detail.ProductID,
				QtySold:             detail.Qty,
				QtyReturnedBefore:   already,
				QtyReturn:           line.QtyReturn,
				UnitPrice:           detail.Price,
				Subtotal:            int64(line.QtyReturn) * detail.Price,
				ReturnReason:        line.ReturnReason,
				RestockToInventory:  line.Restock,
			}
			if err := model.Create(ctx, &item); err != nil {
				return err
			}

			total += item.Subtotal
		}

		if len(in.Lines) == 0 {
			return fmt.Errorf("retur belum memiliki item")
		}

		doc.TotalReturnAmount = total

		return model.Save(ctx, doc)
	})
	if err != nil {
		return nil, err
	}

	return doc, nil
}

// CompleteReturnInput is the input of CompleteSalesReturn.
type CompleteReturnInput struct {
	TenantID      int64
	SalesReturnID int64
	ActorID       int64
}

// CompleteSalesReturn completes a draft return: restockable lines return to
// stock (with a mutation trail), the refund is issued as cash (refund_amount)
// or store credit (credited_amount), and the document is marked completed.
func CompleteSalesReturn(ctx context.Context, in CompleteReturnInput) (*models.SalesReturn, error) {
	var completed *models.SalesReturn

	err := db.Transaction(ctx, func(ctx context.Context) error {
		return_, err := model.Find[models.SalesReturn](ctx, in.SalesReturnID)
		if err != nil {
			return err
		}
		if return_.Status != "draft" {
			return fmt.Errorf("hanya retur draft yang bisa diselesaikan")
		}

		items, err := model.Query[models.SalesReturnItem]().
			WhereEq("sales_return_id", return_.ID).
			Get(ctx)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return fmt.Errorf("retur belum memiliki item")
		}

		allDetails, err := model.Query[models.TransactionDetail]().
			WhereEq("transaction_id", return_.TransactionID).
			Get(ctx)
		if err != nil {
			return err
		}

		// Restock each restockable line in the tenant's warehouse.
		warehouse, err := model.Query[models.Warehouse]().
			WhereEq("tenant_id", return_.TenantID).
			First(ctx)
		if err != nil {
			return err
		}

		for _, item := range items {
			// The profit trail: a returned line reverses the margin its sale
			// contributed — unit sell price minus unit cost, times qty.
			if detail, ok := findDetail(allDetails, item.TransactionDetailID); ok {
				if product, err := model.Find[models.Product](ctx, item.ProductID); err == nil {
					unitSell := detail.Price
					if detail.Qty > 0 {
						unitSell = detail.Price / int64(detail.Qty)
					}

					unitCost := int64(float64(product.Cost) * (detail.ConversionFactor))
					if _, err := RecordReturnProfit(ctx, return_.TenantID, return_.TransactionID, unitSell-unitCost, item.QtyReturn); err != nil {
						return err
					}
				}
			}

			if !item.RestockToInventory {
				continue
			}

			current, err := Stock(ctx, item.ProductID, warehouse.ID)
			if err != nil {
				return err
			}

			if _, err := AdjustStock(ctx, item.ProductID, warehouse.ID, current+item.QtyReturn, "sales_return", &return_.ID, &in.ActorID); err != nil {
				return err
			}
		}

		switch return_.ReturnType {
		case "store_credit":
			if return_.CustomerID == nil {
				return fmt.Errorf("retur store credit memerlukan pelanggan")
			}

			credit := models.CustomerCredit{
				TenantID:      return_.TenantID,
				CustomerID:    *return_.CustomerID,
				SalesReturnID: &return_.ID,
				Amount:        return_.TotalReturnAmount,
				Balance:       return_.TotalReturnAmount,
				Notes:         new("Kredit dari retur " + return_.Code),
			}
			if err := model.Create(ctx, &credit); err != nil {
				return err
			}

			return_.CreditedAmount = return_.TotalReturnAmount
		default: // refund_cash
			return_.RefundAmount = return_.TotalReturnAmount
		}

		return_.Status = "completed"
		return_.CompletedAt = new(date.Now(ctx))
		return_.CashierID = &in.ActorID

		if err := model.Save(ctx, &return_); err != nil {
			return err
		}

		completed = &return_

		return nil
	})
	if err != nil {
		return nil, err
	}

	return completed, nil
}

func returnType(value string) string {
	if value == "store_credit" {
		return "store_credit"
	}

	return "refund_cash"
}

// returnedQtyMap sums the returned quantity per transaction detail across
// completed returns (optionally excluding one return id).
func returnedQtyMap(ctx context.Context, transactionID int64, excludeID int64) (map[int64]int, error) {
	returns, err := model.Query[models.SalesReturn]().
		WhereEq("transaction_id", transactionID).
		WhereEq("status", "completed").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	excluded := map[int64]bool{}
	for _, return_ := range returns {
		if return_.ID == excludeID {
			excluded[return_.ID] = true
		}
	}

	mapOut := map[int64]int{}

	for _, return_ := range returns {
		if excluded[return_.ID] {
			continue
		}

		items, err := model.Query[models.SalesReturnItem]().
			WhereEq("sales_return_id", return_.ID).
			Get(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range items {
			mapOut[item.TransactionDetailID] += item.QtyReturn
		}
	}

	return mapOut, nil
}

func findDetail(details []models.TransactionDetail, id int64) (models.TransactionDetail, bool) {
	for _, detail := range details {
		if detail.ID == id {
			return detail, true
		}
	}

	return models.TransactionDetail{}, false
}
