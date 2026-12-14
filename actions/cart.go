package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

// Add puts a product into the cashier's active cart, bumping the quantity of
// an identical line.
func Add(ctx context.Context, cashierID int64, productID int64, qty int) error {
	if qty <= 0 {
		qty = 1
	}

	product, err := model.Find[models.Product](ctx, productID)
	if err != nil {
		return err
	}

	lines, err := model.Query[models.Cart]().
		WhereEq("cashier_id", cashierID).
		WhereEq("product_id", productID).
		WhereNull("hold_id").
		Get(ctx)
	if err != nil {
		return err
	}

	if len(lines) > 0 {
		line := lines[0]
		line.Qty += qty
		line.Price = product.Price
		return model.Save(ctx, &line)
	}

	line := models.Cart{
		TenantID:  product.TenantID,
		CashierID: cashierID,
		ProductID: productID,
		Qty:       qty,
		Price:     product.Price,
	}

	return model.Create(ctx, &line)
}

// Update sets the quantity of a cart line; zero deletes it.
func Update(ctx context.Context, cartID int64, cashierID int64, qty int) error {
	line, err := model.Find[models.Cart](ctx, cartID)
	if err != nil {
		return err
	}
	if line.CashierID != cashierID {
		return fmt.Errorf("cart bukan milik kasir ini")
	}

	if qty <= 0 {
		return model.Delete(ctx, &line)
	}

	line.Qty = qty
	return model.Save(ctx, &line)
}
