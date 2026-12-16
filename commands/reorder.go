package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// GenerateReorder creates a draft purchase order per active warehouse whose
// low-stock products have a restock suggestion (the Go port of the
// reorder:generate command).
type GenerateReorder struct{}

func (*GenerateReorder) Name() string { return "reorder:generate" }
func (*GenerateReorder) Description() string {
	return "Create draft purchase orders from low-stock products"
}

func (*GenerateReorder) Run(ctx context.Context, c *console.Console) error {
	tenants, err := model.Query[models.Tenant]().Get(ctx)
	if err != nil {
		return err
	}

	warehouses, err := model.Query[models.Warehouse]().
		WhereEq("is_active", true).
		Get(ctx)
	if err != nil {
		return err
	}

	created := 0

	for _, tenant := range tenants {
		for _, warehouse := range warehouses {
			if warehouse.TenantID != tenant.ID {
				continue
			}

			suggested, err := actions.LowStockProducts(ctx, warehouse.ID)
			if err != nil {
				return err
			}

			if len(suggested) == 0 {
				continue
			}

			items := make([]actions.RestockInput, 0, len(suggested))
			for _, product := range suggested {
				items = append(items, actions.RestockInput{
					ProductID:  product.Product.ID,
					QtyOrdered: product.QtyOrdered,
					UnitPrice:  product.Product.Cost,
				})
			}

			order, err := actions.GenerateRestockOrder(ctx, actions.RestockOrderInput{
				TenantID:    tenant.ID,
				WarehouseID: &warehouse.ID,
				Items:       items,
			})
			if err != nil {
				return err
			}

			created++
			c.Line(fmt.Sprintf("Draft PO #%d untuk %s (%d item)", order.ID, warehouse.Name, len(items)))
		}
	}

	if created == 0 {
		c.Line("Tidak ada produk low-stock yang perlu direstock.")
	}

	return nil
}
