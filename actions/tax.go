package actions

import (
	"context"
	"math"
	"strconv"
)

// TaxLine is one priced line with its product's tax configuration.
type TaxLine struct {
	LineTotal int64
	TaxType   string // "exclusive" or "inclusive"
	TaxRate   float64
}

// TaxResult is the tax picture of a transaction: TaxTotal is the whole PPN
// (for reporting), and ExclusiveTax is the portion that grows the grand
// total (inclusive lines keep their price).
type TaxResult struct {
	TaxTotal     int64
	ExclusiveTax int64
	TaxRate      float64
}

// CalculateTax adds PPN to the priced lines: exclusive lines get tax on top
// (the grand total grows), inclusive lines have tax carved out of their total
// (the grand total stays). A per-product rate overrides the default rate.
func CalculateTax(ctx context.Context, tenantID int64, lines []TaxLine, defaultRate float64) TaxResult {
	var taxTotal, exclusiveTax int64

	for _, line := range lines {
		rate := defaultRate
		if line.TaxRate > 0 {
			rate = line.TaxRate
		}

		if rate <= 0 || line.LineTotal <= 0 {
			continue
		}

		if line.TaxType == "inclusive" {
			taxTotal += int64(math.Round(float64(line.LineTotal) - (float64(line.LineTotal) / (1 + rate/100))))

			continue
		}

		tax := int64(math.Round(float64(line.LineTotal) * rate / 100))
		taxTotal += tax
		exclusiveTax += tax
	}

	return TaxResult{TaxTotal: taxTotal, ExclusiveTax: exclusiveTax, TaxRate: defaultRate}
}

// DefaultTaxRate reads the tenant's tax_default_rate setting (11% when unset).
func DefaultTaxRate(ctx context.Context, tenantID int64) float64 {
	rate, err := strconv.ParseFloat(GetSetting(ctx, tenantID, "tax_default_rate", "11.00"), 64)
	if err != nil || rate < 0 {
		return 11.00
	}

	return rate
}
