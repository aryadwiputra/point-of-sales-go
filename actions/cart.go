package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/str"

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
	return addWithOptions(ctx, cashierID, productID, qty, options, 0)
}

// AddWithUnit is the multi-unit twin: unitID selects a selling unit whose
// sell_price/conversion_factor come from product_units. Zero unitID keeps
// the base price.
func AddWithUnit(ctx context.Context, cashierID int64, productID int64, qty int, unitID int64) error {
	return addWithOptions(ctx, cashierID, productID, qty, nil, unitID)
}

func addWithOptions(ctx context.Context, cashierID, productID int64, qty int, options []ModifierOption, unitID int64) error {
	if qty <= 0 {
		qty = 1
	}

	product, err := model.Find[models.Product](ctx, productID)
	if err != nil {
		return err
	}

	var unitIDPtr *int64
	var factor float64 = 1
	linePrice := product.Price

	if unitID > 0 {
		pivot, err := model.Query[models.ProductUnit]().
			WhereEq("product_id", productID).
			WhereEq("unit_id", unitID).
			First(ctx)
		if err != nil {
			return err
		}

		unitIDPtr = &unitID
		factor = pivot.ConversionFactor
		if pivot.SellPrice != nil {
			linePrice = *pivot.SellPrice
		}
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
			Cost:            modifier.Cost,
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
		line.UnitID = unitIDPtr
		line.ConversionFactor = factor
		return model.Save(ctx, line)
	}

	// The line price includes the modifier deltas; checkout math then stays
	// unit-price times quantity.
	for _, option := range options {
		linePrice += option.PriceDelta
	}

	newLine := models.Cart{
		TenantID:         product.TenantID,
		CashierID:        cashierID,
		ProductID:        productID,
		Qty:              qty,
		Price:            linePrice,
		UnitID:           unitIDPtr,
		ConversionFactor: factor,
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
			Cost:            option.Cost,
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
	Cost            int64 // ingredient cost of the option, for the profit trail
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
			Cost:            modifier.Cost,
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

// HoldCart parks the cashier's active cart lines under a hold id and label
// (a held cart can be resumed later; one hold per cashier at a time).
func HoldCart(ctx context.Context, cashierID int64, label string) (string, error) {
	lines, err := model.Query[models.Cart]().
		WhereEq("cashier_id", cashierID).
		WhereNull("hold_id").
		Get(ctx)
	if err != nil {
		return "", err
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("keranjang kosong, tidak ada yang bisa ditahan")
	}

	holdID := "HOLD-" + strings.ToUpper(str.Random(10))
	if label == "" {
		label = "Transaksi " + time.Now().Format("15:04")
	}

	for i := range lines {
		lines[i].HoldID = &holdID
		lines[i].HoldLabel = &label
		now := time.Now()
		lines[i].HeldAt = &now

		if err := model.Save(ctx, &lines[i]); err != nil {
			return "", err
		}
	}

	return holdID, nil
}

// HeldCarts lists the cashier's held carts grouped by hold id, with the
// label, held time, total qty, and total value.
func HeldCarts(ctx context.Context, cashierID int64) ([]HeldCart, error) {
	lines, err := model.Query[models.Cart]().
		WhereEq("cashier_id", cashierID).
		WhereNotNull("hold_id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	byHold := map[string]*HeldCart{}
	order := make([]string, 0)

	for _, line := range lines {
		hold := byHold[*line.HoldID]
		if hold == nil {
			hold = &HeldCart{HoldID: *line.HoldID}
			if line.HoldLabel != nil {
				hold.Label = *line.HoldLabel
			}
			if line.HeldAt != nil {
				hold.HeldAt = *line.HeldAt
			}

			order = append(order, hold.HoldID)
			byHold[hold.HoldID] = hold
		}

		hold.ItemsCount += line.Qty
		hold.Total += int64(line.Qty) * line.Price
	}

	out := make([]HeldCart, 0, len(order))
	for _, holdID := range order {
		out = append(out, *byHold[holdID])
	}

	return out, nil
}

// HeldCart is one held cart in the summary list.
type HeldCart struct {
	HoldID     string    `json:"hold_id"`
	Label      string    `json:"label"`
	HeldAt     time.Time `json:"held_at"`
	ItemsCount int       `json:"items_count"`
	Total      int64     `json:"total"`
}

// ResumeHold activates a held cart (the cashier must have no active lines).
func ResumeHold(ctx context.Context, cashierID int64, holdID string) error {
	active, err := model.Query[models.Cart]().
		WhereEq("cashier_id", cashierID).
		WhereNull("hold_id").
		Count(ctx)
	if err != nil {
		return err
	}
	if active > 0 {
		return fmt.Errorf("selesaikan atau tahan transaksi aktif terlebih dahulu")
	}

	lines, err := model.Query[models.Cart]().
		WhereEq("cashier_id", cashierID).
		WhereEq("hold_id", holdID).
		Get(ctx)
	if err != nil {
		return err
	}
	if len(lines) == 0 {
		return fmt.Errorf("transaksi ditahan tidak ditemukan")
	}

	for i := range lines {
		lines[i].HoldID = nil
		lines[i].HoldLabel = nil
		lines[i].HeldAt = nil

		if err := model.Save(ctx, &lines[i]); err != nil {
			return err
		}
	}

	return nil
}
