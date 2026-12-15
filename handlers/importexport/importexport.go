// Package importexport is the port of Dikasir's ImportExportController:
// XLSX exports of products, customers, and transactions, spreadsheet imports
// of products and customers, and heading-only import templates.
package importexport

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/tenants"
)

// ImportFile is the upload form shared by the product and customer imports:
// xlsx, xls, or csv, at most 5 MB (Dikasir's ImportFileRequest).
type ImportFile struct {
	File *web.Upload `json:"file"`
}

func (f *ImportFile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Mimes("xlsx", "xls", "csv"), rule.Max(5120)),
	)
}

// ExportProducts streams the tenant's catalog as an XLSX.
func ExportProducts(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	categories, err := model.Query[models.Category]().
		WhereEq("tenant_id", tenant.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	products, err := model.Query[models.Product]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	nameByID := map[int64]string{}
	for _, category := range categories {
		nameByID[category.ID] = category.Name
	}

	stockByProduct, err := productStock(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return xlsxDownload("produk.xlsx", func(f *excelize.File) error {
		sheet := namedSheet(f, "Produk")

		headings := []string{"Barcode", "SKU", "Nama", "Kategori", "Harga Beli", "Harga Jual", "Stok", "Tipe Pajak", "Tarif Pajak"}
		if err := writeRow(f, sheet, 1, headings); err != nil {
			return err
		}

		for i, product := range products {
			categoryName := ""
			if product.CategoryID != nil {
				categoryName = nameByID[*product.CategoryID]
			}

			row := []string{
				stringOr(product.Barcode, ""),
				stringOr(product.SKU, ""),
				product.Name,
				categoryName,
				strconv.FormatInt(product.Cost, 10),
				strconv.FormatInt(product.Price, 10),
				strconv.Itoa(stockByProduct[product.ID]),
				product.TaxType,
				strconv.FormatFloat(product.TaxRate, 'f', 2, 64),
			}

			if err := writeRow(f, sheet, i+2, row); err != nil {
				return err
			}
		}

		return nil
	})
}

// ExportCustomers streams the tenant's customers as an XLSX.
func ExportCustomers(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	customers, err := model.Query[models.Customer]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return xlsxDownload("customer.xlsx", func(f *excelize.File) error {
		sheet := namedSheet(f, "Customer")

		headings := []string{"Nama", "Telepon", "Alamat", "Member", "Poin"}
		if err := writeRow(f, sheet, 1, headings); err != nil {
			return err
		}

		for i, customer := range customers {
			row := []string{
				customer.Name,
				stringOr(customer.NoTelp, ""),
				stringOr(customer.Address, ""),
				map[bool]string{true: "Ya", false: "Tidak"}[customer.IsLoyaltyMember],
				strconv.Itoa(customer.LoyaltyPoints),
			}

			if err := writeRow(f, sheet, i+2, row); err != nil {
				return err
			}
		}

		return nil
	})
}

// ExportTransactions streams the tenant's transactions as an XLSX, honouring
// the sales report's date filters.
func ExportTransactions(r *web.Request) *web.Response {
	tenant, _ := tenants.Tenant(r)

	query := model.Query[models.Transaction]().
		WhereEq("tenant_id", tenant.ID).
		OrderByDesc("id")

	filters, err := r.Query[salesFilters]()
	if err != nil {
		return web.Fail(err)
	}

	if filters.From != "" {
		query.WhereGe("created_at", filters.From)
	}
	if filters.To != "" {
		query.WhereLe("created_at", filters.To)
	}

	transactions, err := query.With("customer").With("cashier").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return xlsxDownload("transaksi.xlsx", func(f *excelize.File) error {
		sheet := namedSheet(f, "Transaksi")

		headings := []string{"Invoice", "Tanggal", "Kasir", "Pelanggan", "Metode", "Status", "Subtotal", "Diskon", "Kredit", "PPN", "Grand Total"}
		if err := writeRow(f, sheet, 1, headings); err != nil {
			return err
		}

		for i, transaction := range transactions {
			customer := "Umum"
			if transaction.Customer != nil {
				customer = transaction.Customer.Name
			}

			cashier := ""
			if transaction.Cashier != nil {
				cashier = transaction.Cashier.Name
			}

			row := []string{
				transaction.Invoice,
				transaction.CreatedAt.Format("2006-01-02 15:04"),
				cashier,
				customer,
				transaction.PaymentMethod,
				transaction.PaymentStatus,
				strconv.FormatInt(transaction.GrandTotal, 10),
				strconv.FormatInt(transaction.Discount, 10),
				strconv.FormatInt(transaction.CreditUsed, 10),
				strconv.FormatInt(transaction.TaxTotal, 10),
				strconv.FormatInt(transaction.GrandTotal, 10),
			}

			if err := writeRow(f, sheet, i+2, row); err != nil {
				return err
			}
		}

		return nil
	})
}

// ImportProducts creates or updates the tenant's products from an uploaded
// spreadsheet: one row per product, keyed by barcode, matching Dikasir's
// ProductsImport. An existing barcode is updated in place; a new product gets
// its stock in the tenant's PUSAT warehouse.
func ImportProducts(r *web.Request) *web.Response {
	form, err := r.Validate[ImportFile]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageProducts()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)
	user := models.CurrentUser(r)

	warehouse, err := mainWarehouse(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	rows, err := readRows(form.File)
	if err != nil {
		return web.Fail(err)
	}

	userID := int64(0)
	if user != nil {
		userID = user.ID
	}

	imported := 0
	for _, row := range rows {
		if blank(row) {
			continue
		}

		if err := importProductRow(r, tenant.ID, warehouse.ID, userID, row); err != nil {
			return web.Fail(err)
		}

		imported++
	}

	if imported == 0 {
		return web.Back().With("error", "File import kosong.")
	}

	return web.Back().With("success", fmt.Sprintf("Import selesai. %d produk diimport.", imported))
}

// ImportCustomers creates the tenant's customers from an uploaded spreadsheet:
// one row per customer, matching Dikasir's CustomersImport.
func ImportCustomers(r *web.Request) *web.Response {
	form, err := r.Validate[ImportFile]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageCustomers()); err != nil {
		return web.Fail(err)
	}

	tenant, _ := tenants.Tenant(r)

	rows, err := readRows(form.File)
	if err != nil {
		return web.Fail(err)
	}

	imported := 0
	for _, row := range rows {
		if blank(row) || strings.TrimSpace(row[0]) == "" {
			continue
		}

		customer := models.Customer{TenantID: tenant.ID, Name: strings.TrimSpace(row[0])}
		if len(row) > 1 {
			customer.NoTelp = nullIfEmpty(row[1])
		}
		if len(row) > 2 {
			customer.Address = nullIfEmpty(row[2])
		}

		if err := model.Create(r, &customer); err != nil {
			return web.Fail(err)
		}

		imported++
	}

	if imported == 0 {
		return web.Back().With("error", "File import kosong.")
	}

	return web.Back().With("success", fmt.Sprintf("Import customer selesai. %d pelanggan diimport.", imported))
}

// Template streams a heading-only spreadsheet for the given type (products or
// customers), mirroring Dikasir's downloadTemplate.
func Template(r *web.Request) *web.Response {
	templateType := r.PathValue("type")

	var (
		headings []string
		name     string
	)

	switch templateType {
	case "products":
		headings = []string{"barcode", "sku", "nama", "deskripsi", "kategori", "harga_beli", "harga_jual", "stok", "min_stok", "max_stok", "tipe_pajak", "tarif_pajak"}
		name = "template-products.xlsx"
	case "customers":
		headings = []string{"nama", "telepon", "alamat"}
		name = "template-customers.xlsx"
	default:
		return web.Abort(404)
	}

	return xlsxDownload(name, func(f *excelize.File) error {
		sheet := namedSheet(f, "Template")

		return writeRow(f, sheet, 1, headings)
	})
}

type salesFilters struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// importProductRow upserts one product row keyed by barcode: barcode, sku,
// nama, deskripsi, kategori, harga_beli, harga_jual, stok, min_stok, max_stok,
// tipe_pajak, tarif_pajak (the template's column order).
func importProductRow(r *web.Request, tenantID, warehouseID, userID int64, row []string) error {
	name := strings.TrimSpace(get(row, 2))
	if name == "" {
		return fmt.Errorf("nama produk wajib diisi")
	}

	categoryID, err := resolveCategory(r, tenantID, get(row, 4))
	if err != nil {
		return err
	}

	barcode := nullIfEmpty(strings.TrimSpace(get(row, 0)))
	sku := nullIfEmpty(strings.TrimSpace(get(row, 1)))
	product := models.Product{
		TenantID:   tenantID,
		Name:       name,
		SKU:        sku,
		Barcode:    barcode,
		Cost:       parseInt(get(row, 5)),
		Price:      parseInt(get(row, 6)),
		CategoryID: categoryID,
		TaxType:    taxTypeOf(get(row, 10)),
		TaxRate:    parseTaxRate(get(row, 11)),
		IsActive:   true,
	}

	if barcode != nil {
		existing, err := model.Query[models.Product]().
			WhereEq("tenant_id", tenantID).
			WhereEq("barcode", *barcode).
			First(r)

		switch {
		case db.IsNotFound(err):
			// New product below.
		case err != nil:
			return err
		default:
			if err := updateExisting(r, existing, &product); err != nil {
				return err
			}

			return adjustStock(r, tenantID, warehouseID, userID, existing.ID, int(parseInt(get(row, 7))))
		}
	}

	if sku == nil {
		product.SKU = barcode
	}

	if err := model.Create(r, &product); err != nil {
		return err
	}

	return adjustStock(r, tenantID, warehouseID, userID, product.ID, int(parseInt(get(row, 7))))
}

// updateExisting applies an imported row onto the product keyed by the same
// barcode.
func updateExisting(r *web.Request, existing models.Product, product *models.Product) error {
	existing.Name = product.Name
	existing.SKU = product.SKU
	existing.Cost = product.Cost
	existing.Price = product.Price
	existing.CategoryID = product.CategoryID
	existing.TaxType = product.TaxType
	existing.TaxRate = product.TaxRate

	return model.Save(r, &existing)
}

// adjustStock moves the product's PUSAT stock to the imported quantity with a
// stock mutation trail.
func adjustStock(r *web.Request, tenantID, warehouseID, userID, productID int64, target int) error {
	before, err := actions.Stock(r, productID, warehouseID)
	if err != nil {
		return err
	}

	if before == target {
		return nil
	}

	row, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", productID).
		WhereEq("warehouse_id", warehouseID).
		First(r)

	switch {
	case db.IsNotFound(err):
		row = models.ProductWarehouse{TenantID: tenantID, ProductID: productID, WarehouseID: warehouseID}
		if err := model.Create(r, &row); err != nil {
			return err
		}
	case err != nil:
		return err
	}

	note := "Import produk."
	mutation := actions.Mutation{
		TenantID:      tenantID,
		ProductID:     productID,
		WarehouseID:   &warehouseID,
		ReferenceType: "product_import",
		MutationType:  "in",
		Qty:           target - before,
		StockBefore:   before,
		StockAfter:    target,
		Notes:         &note,
		CreatedBy:     &userID,
	}
	if err := actions.RecordMutation(r, mutation); err != nil {
		return err
	}

	return model.Update(r, &row, db.Values{"stock": target})
}

func resolveCategory(r *web.Request, tenantID int64, name string) (*int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}

	category, err := model.Query[models.Category]().
		WhereEq("tenant_id", tenantID).
		WhereEq("name", name).
		First(r)

	switch {
	case db.IsNotFound(err):
		category = models.Category{TenantID: tenantID, Name: name, IsActive: true}
		if err := model.Create(r, &category); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	}

	return &category.ID, nil
}

func mainWarehouse(r *web.Request, tenantID int64) (models.Warehouse, error) {
	return model.Query[models.Warehouse]().
		WhereEq("tenant_id", tenantID).
		WhereEq("type", "main").
		First(r)
}

// productStock maps each product to its PUSAT stock, read once for the whole
// export.
func productStock(r *web.Request, tenantID int64) (map[int64]int, error) {
	warehouse, err := mainWarehouse(r, tenantID)
	if err != nil {
		return nil, err
	}

	rows, err := model.Query[models.ProductWarehouse]().
		WhereEq("tenant_id", tenantID).
		WhereEq("warehouse_id", warehouse.ID).
		Get(r)
	if err != nil {
		return nil, err
	}

	stock := map[int64]int{}
	for _, row := range rows {
		stock[row.ProductID] = row.Stock
	}

	return stock, nil
}

func readRows(upload *web.Upload) ([][]string, error) {
	file, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if strings.HasSuffix(strings.ToLower(upload.Name), ".csv") {
		return readCSV(file)
	}

	return readXLSX(file)
}

func readCSV(reader io.Reader) ([][]string, error) {
	rows, err := csv.NewReader(reader).ReadAll()
	if err != nil {
		return nil, err
	}

	return dropHeading(rows), nil
}

func readXLSX(reader io.Reader) ([][]string, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, nil
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}

	return dropHeading(rows), nil
}

func dropHeading(rows [][]string) [][]string {
	if len(rows) == 0 {
		return nil
	}

	return rows[1:]
}

func xlsxDownload(name string, produce func(*excelize.File) error) *web.Response {
	return web.StreamDownload(name, func(w io.Writer) error {
		f := excelize.NewFile()
		defer f.Close()

		if err := produce(f); err != nil {
			return err
		}

		return f.Write(w)
	})
}

func namedSheet(f *excelize.File, name string) string {
	_ = f.SetSheetName("Sheet1", name)

	return name
}

func writeRow(f *excelize.File, sheet string, row int, values []string) error {
	for col, value := range values {
		if err := f.SetCellValue(sheet, cell(col, row), value); err != nil {
			return err
		}
	}

	return nil
}

func cell(col, row int) string {
	name, err := excelize.ColumnNumberToName(col + 1)
	if err != nil {
		return ""
	}

	return name + strconv.Itoa(row)
}

func get(row []string, index int) string {
	if index < len(row) {
		return row[index]
	}

	return ""
}

func blank(row []string) bool {
	for _, value := range row {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}

	return true
}

func nullIfEmpty(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func stringOr(value *string, fallback string) string {
	if value == nil {
		return fallback
	}

	return *value
}

func taxTypeOf(value string) string {
	switch trimmed := strings.TrimSpace(value); trimmed {
	case "inclusive":
		return "inclusive"
	default:
		return "exclusive"
	}
}

func parseTaxRate(value string) float64 {
	rate, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || rate < 0 || rate > 100 {
		return 11.0
	}

	return rate
}

func parseInt(value string) int64 {
	number, err := strconv.ParseInt(strings.TrimSpace(strings.ReplaceAll(value, ".", "")), 10, 64)
	if err != nil {
		return 0
	}

	return number
}
