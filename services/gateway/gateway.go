package gateway

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"strconv"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

// Gateway creates charges against the tenant's configured payment gateway.
// Midtrans (Snap) is preferred when ready; Xendit is the fallback; a bank
// transfer tender needs no gateway and is created pending at checkout.
// Gateway charges the tenant's configured payment gateway through the
// application's HTTP client, so tests can fake responses.
type Gateway struct{}

// New builds the gateway once at startup (services wiring).
func New() *Gateway {
	return &Gateway{}
}

// ChargeResult is what a gateway returns for one tender.
type ChargeResult struct {
	OrderID    string
	PaymentURL string
	QRString   string
	Token      string
}

// Charge creates a payment charge for one transaction tender. method is the
// tender method: "midtrans", "qris", or "xendit". The order ID is the
// transaction invoice, or invoice-method for split tenders so webhooks do
// not flip the whole transaction paid.
func (g *Gateway) Charge(ctx context.Context, setting *models.PaymentSetting, method string, transaction *models.Transaction, tender *models.TransactionTender, amount int64) (*ChargeResult, error) {
	orderID := transaction.Invoice
	if tender.ID != 0 {
		count, err := model.Query[models.TransactionTender]().
			WhereEq("transaction_id", transaction.ID).
			Count(ctx)
		if err != nil {
			return nil, err
		}
		if count > 1 {
			orderID = transaction.Invoice + "-" + tender.Method
		}
	}

	switch method {
	case "qris":
		return g.chargeQris(ctx, setting, transaction, tender, amount, orderID)
	case models.GatewayMidtrans:
		return g.chargeMidtrans(ctx, setting, transaction, tender, amount, orderID, nil)
	case models.GatewayXendit:
		return g.chargeXendit(ctx, setting, transaction, tender, amount, orderID)
	default:
		return nil, fmt.Errorf("gateway %s belum didukung", method)
	}
}

func (g *Gateway) chargeMidtrans(ctx context.Context, setting *models.PaymentSetting, transaction *models.Transaction, tender *models.TransactionTender, amount int64, orderID string, enabled []string) (*ChargeResult, error) {
	if !setting.MidtransReady() {
		return nil, fmt.Errorf("midtrans tidak aktif atau belum dikonfigurasi")
	}

	endpoint := "https://app.sandbox.midtrans.com/snap/v1/transactions"
	if setting.MidtransProduction {
		endpoint = "https://app.midtrans.com/snap/v1/transactions"
	}

	payload := map[string]any{
		"transaction_details": map[string]any{
			"order_id":     orderID,
			"gross_amount": amount,
		},
		"customer_details": map[string]any{
			"first_name": "Customer",
		},
	}
	if enabled != nil {
		payload["enabled_payments"] = enabled
	}

	res, err := httpclient.BasicAuth(*setting.MidtransServerKey, "").JSON(payload).PostJSON[midtransResponse](ctx, endpoint)
	if err != nil {
		return nil, err
	}
	if res.RedirectURL == "" && res.StatusMessage != "" {
		return nil, fmt.Errorf("midtrans error: %s", res.StatusMessage)
	}

	return &ChargeResult{OrderID: orderID, PaymentURL: res.RedirectURL, QRString: res.QRString, Token: res.Token}, nil
}

func (g *Gateway) chargeQris(ctx context.Context, setting *models.PaymentSetting, transaction *models.Transaction, tender *models.TransactionTender, amount int64, orderID string) (*ChargeResult, error) {
	if setting.MidtransReady() {
		return g.chargeMidtrans(ctx, setting, transaction, tender, amount, orderID, []string{"qris", "gopay", "shopeepay"})
	}
	if setting.XenditReady() {
		return g.chargeXendit(ctx, setting, transaction, tender, amount, orderID)
	}

	return nil, fmt.Errorf("tidak ada gateway aktif untuk QRIS")
}

func (g *Gateway) chargeXendit(ctx context.Context, setting *models.PaymentSetting, transaction *models.Transaction, tender *models.TransactionTender, amount int64, orderID string) (*ChargeResult, error) {
	if !setting.XenditReady() {
		return nil, fmt.Errorf("xendit tidak aktif atau belum dikonfigurasi")
	}

	endpoint := "https://api.xendit.co/v2/invoices"
	if setting.XenditProduction {
		endpoint = "https://api.xendit.co/v2/invoices"
	}

	payload := map[string]any{
		"external_id": orderID,
		"amount":      amount,
		"description": "Pembayaran " + transaction.Invoice,
	}

	res, err := httpclient.Token(*setting.XenditSecretKey).JSON(payload).PostJSON[xenditResponse](ctx, endpoint)
	if err != nil {
		return nil, err
	}

	qr := res.QRString
	if qr == "" {
		qr = res.InvoiceURL
	}

	return &ChargeResult{OrderID: orderID, PaymentURL: res.InvoiceURL, QRString: qr}, nil
}

// VerifyMidtransSignature checks Midtrans' SHA-512 signature:
// sha512(order_id + status_code + gross_amount + server_key).
func VerifyMidtransSignature(orderID string, statusCode int64, grossAmount int64, serverKey, signature string) bool {
	expected := fmt.Sprintf("%s%d%d%s", orderID, statusCode, grossAmount, serverKey)

	sum := sha512.Sum512([]byte(expected))

	return hex.EncodeToString(sum[:]) == signature
}

// MapMidtransStatus normalizes Midtrans transaction_status/fraud_status to
// the application's payment status.
func MapMidtransStatus(transactionStatus, fraudStatus string) string {
	switch transactionStatus {
	case "capture", "settlement":
		return "paid"
	case "pending":
		return "pending"
	case "deny", "cancel", "expire", "failure":
		return "failed"
	default:
		if fraudStatus == "challenge" {
			return "pending"
		}

		return "pending"
	}
}

// ParseGrossAmount parses a webhook gross_amount field.
func ParseGrossAmount(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}

	return n
}

type midtransResponse struct {
	OrderID       string `json:"order_id"`
	RedirectURL   string `json:"redirect_url"`
	Token         string `json:"token"`
	QRString      string `json:"qr_string"`
	StatusMessage string `json:"status_message"`
}

type xenditResponse struct {
	ID         string `json:"id"`
	InvoiceURL string `json:"invoice_url"`
	QRString   string `json:"qr_string"`
	Status     string `json:"status"`
}
