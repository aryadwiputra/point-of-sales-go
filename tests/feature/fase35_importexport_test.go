package feature_test

import (
	"bytes"
	"net/url"
	"strconv"
	"testing"

	"github.com/xuri/excelize/v2"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

// buildXLSX writes rows to a real xlsx spreadsheet.
func buildXLSX(t *testing.T, sheet string, rows [][]string) []byte {
	t.Helper()

	f := excelize.NewFile()
	if sheet != "Sheet1" {
		if err := f.SetSheetName("Sheet1", sheet); err != nil {
			t.Fatal(err)
		}
	}

	for i, row := range rows {
		for j, value := range row {
			if err := f.SetCellValue(sheet, name(j)+strconv.Itoa(i+1), value); err != nil {
				t.Fatal(err)
			}
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func name(col int) string {
	n, err := excelize.ColumnNumberToName(col + 1)
	if err != nil {
		panic(err)
	}

	return n
}

// TestExportProductsDownload downloads the tenant catalog as XLSX.
func TestExportProductsDownload(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.From("/products").Post("/products", url.Values{
		"name":  {"Kopi Susu"},
		"sku":   {"KOPI-1"},
		"price": {"18000"},
		"cost":  {"9000"},
	}).AssertRedirect("/products")

	client.Get("/export/products").
		AssertDownload("produk.xlsx").
		AssertOK()
}

// TestExportCustomersAndTransactionsDownload covers the customer and
// transaction exports.
func TestExportCustomersAndTransactionsDownload(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.From("/customers").Post("/customers", url.Values{
		"name":  {"Budi Hartono"},
		"phone": {"081234567890"},
	}).AssertRedirect("/customers")

	client.Get("/export/customers").
		AssertDownload("customer.xlsx").
		AssertOK()

	client.Get("/export/transactions").
		AssertDownload("transaksi.xlsx").
		AssertOK()
}

// TestImportTemplateDownload covers both heading-only templates and the 404
// for an unknown type.
func TestImportTemplateDownload(t *testing.T) {
	client := tests.New(t)
	register(client)

	client.Get("/import/template/products").
		AssertDownload("template-products.xlsx").
		AssertOK()

	client.Get("/import/template/customers").
		AssertDownload("template-customers.xlsx").
		AssertOK()

	client.Get("/import/template/unknown").AssertNotFound()
}

// TestImportProductsFromCSV covers the CSV import: a new product is created
// with its PUSAT stock, and an existing barcode updates the product in place.
func TestImportProductsFromCSV(t *testing.T) {
	client := tests.New(t)
	register(client)

	csvFile := "barcode,sku,nama,deskripsi,kategori,harga_beli,harga_jual,stok\n" +
		"8991234567890,KOPI-1,Kopi Susu,,Minuman,9000,18000,10\n" +
		"8991234567891,TEH-1,Es Teh Manis,,Minuman,3000,8000,20\n"

	client.From("/products").Upload("/import/products", url.Values{}, webtest.File{
		Field:   "file",
		Name:    "produk.csv",
		Content: []byte(csvFile),
	}).AssertRedirect("/products").
		AssertSessionHas("success", "Import selesai. 2 produk diimport.")

	products, err := model.Query[models.Product]().WhereEq("barcode", "8991234567890").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 1 {
		t.Fatalf("want 1 imported product, got %d", len(products))
	}

	product := products[0]
	if product.Name != "Kopi Susu" || product.Price != 18000 || product.Cost != 9000 {
		t.Fatalf("imported product wrong: %+v", product)
	}

	// The imported stock lands in the tenant's PUSAT warehouse.
	warehouse, err := model.Query[models.Warehouse]().
		WhereEq("tenant_id", product.TenantID).
		WhereEq("type", "main").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if warehouse.TenantID != product.TenantID {
		t.Fatalf("warehouse %d belongs to another tenant: %d vs %d", warehouse.ID, warehouse.TenantID, product.TenantID)
	}

	stock, err := model.Query[models.ProductWarehouse]().
		WhereEq("product_id", product.ID).
		WhereEq("warehouse_id", warehouse.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stock.Stock != 10 {
		t.Fatalf("want stock 10, got %d", stock.Stock)
	}

	// Re-importing the same barcode updates the product in place instead of
	// duplicating it.
	client.From("/products").Upload("/import/products", url.Values{}, webtest.File{
		Field:   "file",
		Name:    "produk.csv",
		Content: []byte("barcode,sku,nama,deskripsi,kategori,harga_beli,harga_jual,stok\n8991234567890,KOPI-1-JUMBO,Kopi Susu Jumbo,,Minuman,10000,20000,5\n"),
	}).AssertRedirect("/products").
		AssertSessionHas("success", "Import selesai. 1 produk diimport.")

	updated, err := model.Query[models.Product]().WhereEq("barcode", "8991234567890").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(updated) != 1 {
		t.Fatalf("want 1 product after re-import, got %d", len(updated))
	}
	if updated[0].Name != "Kopi Susu Jumbo" || updated[0].Price != 20000 {
		t.Fatalf("re-import did not update product: %+v", updated[0])
	}
}

// TestImportProductsFromXLSX covers the xlsx import path.
func TestImportProductsFromXLSX(t *testing.T) {
	client := tests.New(t)
	register(client)

	content := buildXLSX(t, "Produk", [][]string{
		{"barcode", "sku", "nama", "deskripsi", "kategori", "harga_beli", "harga_jual", "stok"},
		{"8999000111", "ROTI-1", "Roti Bakar", "", "Makanan", "5000", "12000", "3"},
	})

	client.From("/products").Upload("/import/products", url.Values{}, webtest.File{
		Field:   "file",
		Name:    "produk.xlsx",
		Content: content,
	}).AssertRedirect("/products").
		AssertSessionHas("success", "Import selesai. 1 produk diimport.")

	product, err := model.Query[models.Product]().WhereEq("barcode", "8999000111").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if product.Name != "Roti Bakar" || product.Price != 12000 {
		t.Fatalf("imported product wrong: %+v", product)
	}
}

// TestImportCustomers covers the customer import.
func TestImportCustomers(t *testing.T) {
	client := tests.New(t)
	register(client)

	content := "nama,telepon,alamat\nSari Dewi,08111222333,Jl. Mawar 12\nAgus,P08199887766,\n"

	client.From("/customers").Upload("/import/customers", url.Values{}, webtest.File{
		Field:   "file",
		Name:    "customer.csv",
		Content: []byte(content),
	}).AssertRedirect("/customers").
		AssertSessionHas("success", "Import customer selesai. 2 pelanggan diimport.")

	customers, err := model.Query[models.Customer]().WhereEq("name", "Sari Dewi").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(customers) != 1 {
		t.Fatalf("want 1 imported customer, got %d", len(customers))
	}
	if customers[0].NoTelp == nil || *customers[0].NoTelp != "08111222333" {
		t.Fatalf("customer phone wrong: %+v", customers[0])
	}
}

// TestImportProductsRequiresAuth covers the unauthenticated redirect and the
// validation failure for a missing file.
func TestImportProductsRequiresAuth(t *testing.T) {
	client := tests.New(t)

	client.Get("/export/products").AssertRedirect("/login")

	register(client)

	client.From("/products").Upload("/import/products", url.Values{}, webtest.File{
		Field:   "file",
		Name:    "x.txt",
		Content: []byte("plain text"),
	}).AssertInvalid("file")
}
