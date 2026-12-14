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

// AddWithOptions puts a product into the cashier's active cart with the
// selected modifier options. Options of the same group replace each other;
// an identical line is matched by its option set and bumped.
func AddWithOptions(ctx context.Context, cashierID int64, productID int64, qty int, options []ModifierOption) error {
	if qty <= 0 {
		qty = 1
	}

	product, err := model.Find[models.Product](ctx, productID)
	if err != nil {
		return err
	}

	// Snapshot the catalog side of each option (name, delta, group) so the
	// line keeps its meaning when the option changes.
	for i, option := range options {
		modifier, err := model.Find[models.Modifier](ctx, option.ModifierID)
		if err != nil {
			return err
		}
		options[i] = ModifierOption{
			ModifierID:      modifier.ID,
			ModifierGroupID: modifier.ModifierGroupID,
			Name:            modifier.Name,
			PriceDelta:      modifier.PriceDelta,
		}
	}

	lines, err := model.Query[models.Cart]().
		WhereEq("cashier_id", cashierID).
		WhereEq("product_id", productID).
		WhereNull("hold_id").
		Get(ctx)
	if err != nil {
		return err
	}

	line := lineWithSameOptions(ctx, lines, options)

	if line != nil {
		line.Qty += qty
		return model.Save(ctx, line)
	}

	// The line price includes the modifier deltas; checkout math then stays
	// unit-price times quantity.
	linePrice := product.Price
	for _, option := range options {
		linePrice += option.PriceDelta
	}

	newLine := models.Cart{
		TenantID:  product.TenantID,
		CashierID: cashierID,
		ProductID: productID,
		Qty:       qty,
		Price:     linePrice,
	}
	if err := model.Create(ctx, &newLine); err != nil {
		return err
	}

	return addOptions(ctx, &newLine, options)
}

func lineWithSameOptions(ctx context.Context, lines []models.Cart, options []ModifierOption) *models.Cart {
	if len(options) == 0 {
		return nil
	}

	for i := range lines {
		existing := optionsOfCart(ctx, lines[i].ID)
		if len(existing) != len(options) {
			continue
		}

		same := true
		for _, option := range options {
			if !containsOption(existing, option) {
				same = false

				break
			}
		}
		if same {
			return &lines[i]
		}
	}

	return nil
}

func containsOption(existing []ModifierOption, option ModifierOption) bool {
	for _, item := range existing {
		if item.ModifierID == option.ModifierID {
			return true
		}
	}

	return false
}

func addOptions(ctx context.Context, line *models.Cart, options []ModifierOption) error {
	for _, option := range options {
		if err := model.Create(ctx, &models.CartModifier{
			TenantID:        line.TenantID,
			CartID:          line.ID,
			ModifierID:      option.ModifierID,
			ModifierGroupID: option.ModifierGroupID,
			Name:            option.Name,
			PriceDelta:      option.PriceDelta,
		}); err != nil {
			return err
		}
	}

	return nil
}

// ModifierOption is one selected option of a product.
type ModifierOption struct {
	ModifierID      int64
	ModifierGroupID int64
	Name            string
	PriceDelta      int64
}

func optionsOfCart(ctx context.Context, cartID int64) []ModifierOption {
	modifiers, err := model.Query[models.CartModifier]().
		WhereEq("cart_id", cartID).
		Get(ctx)
	if err != nil {
		return nil
	}

	options := make([]ModifierOption, 0, len(modifiers))
	for _, modifier := range modifiers {
		options = append(options, ModifierOption{
			ModifierID:      modifier.ModifierID,
			ModifierGroupID: modifier.ModifierGroupID,
			Name:            modifier.Name,
			PriceDelta:      modifier.PriceDelta,
		})
	}

	return options
}

// snapshotLineModifiers copies the chosen options of a cart line onto its
// transaction detail (receipt trail), after the detail row exists.
func snapshotLineModifiers(ctx context.Context, tenantID, detailID, cartID int64) error {
	modifiers, err := model.Query[models.CartModifier]().
		WhereEq("cart_id", cartID).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, modifier := range modifiers {
		if err := model.Create(ctx, &models.TransactionDetailModifier{
			TenantID:        tenantID,
			DetailID:        detailID,
			ModifierID:      modifier.ModifierID,
			ModifierGroupID: modifier.ModifierGroupID,
			Name:            modifier.Name,
			PriceDelta:      modifier.PriceDelta,
		}); err != nil {
			return err
		}
	}

	return nil
}

// deleteCartModifiers removes a line's chosen options before the line itself
// is deleted (the snapshot rows reference it).
func deleteCartModifiers(ctx context.Context, cartID int64) error {
	modifiers, err := model.Query[models.CartModifier]().
		WhereEq("cart_id", cartID).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, modifier := range modifiers {
		if err := model.Delete(ctx, &modifier); err != nil {
			return err
		}
	}

	return nil
}
