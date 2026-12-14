package webhooks

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/gateway"
)

// midtransNotification is the Midtrans webhook payload.
type midtransNotification struct {
	OrderID           string `json:"order_id"`
	StatusCode        int64  `json:"status_code"`
	GrossAmount       int64  `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	TransactionID     string `json:"transaction_id"`
}

// Midtrans handles the Midtrans notification: verifies the signature, finds
// the transaction by order ID, and maps the provider status onto the
// transaction and its gateway tender.
func Midtrans(r *web.Request) *web.Response {
	note, err := r.Bind[midtransNotification]()
	if err != nil {
		return web.Fail(err)
	}

	orderID, signature := note.OrderID, note.SignatureKey
	code, gross := note.StatusCode, note.GrossAmount

	if orderID == "" || signature == "" {
		return web.JSON(map[string]string{"status": "error", "message": "missing fields"})
	}

	invoice := baseInvoice(orderID)
	transaction, err := model.Query[models.Transaction]().
		WhereEq("invoice", invoice).
		First(r)
	if err != nil {
		return web.JSON(map[string]string{"status": "error", "message": "transaction not found"})
	}

	setting, err := model.Query[models.PaymentSetting]().
		WhereEq("tenant_id", transaction.TenantID).
		First(r)
	if err != nil || setting.ID == 0 || setting.MidtransServerKey == nil {
		return web.JSON(map[string]string{"status": "error", "message": "midtrans not configured"})
	}

	if !gateway.VerifyMidtransSignature(orderID, code, gross, *setting.MidtransServerKey, signature) {
		return web.JSON(map[string]string{"status": "error", "message": "invalid signature"})
	}

	// Idempotency guard: terminal transactions ignore late webhooks.
	if transaction.PaymentStatus == "paid" || transaction.PaymentStatus == "failed" {
		return web.JSON(map[string]string{"status": "success"})
	}

	newStatus := gateway.MapMidtransStatus(note.TransactionStatus, note.FraudStatus)

	// Split payments: order IDs of invoice-method target one tender.
	if tender, ok := findGatewayTender(r, transaction.ID, orderID); ok {
		tender.PaymentStatus = newStatus
		if note.TransactionID != "" {
			tender.PaymentReference = &note.TransactionID
		}
		if err := model.Save(r, &tender); err != nil {
			return web.Fail(err)
		}

		if err := aggregateTransactionStatus(r, &transaction); err != nil {
			return web.Fail(err)
		}

		if note.TransactionID != "" {
			transaction.PaymentReference = &note.TransactionID
			if err := model.Save(r, &transaction); err != nil {
				return web.Fail(err)
			}
		}

		return web.JSON(map[string]string{"status": "success"})
	}

	transaction.PaymentStatus = newStatus
	if note.TransactionID != "" {
		transaction.PaymentReference = &note.TransactionID
	}
	if err := model.Save(r, &transaction); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": "success"})
}

// findGatewayTender matches a gateway tender whose order reference equals
// the webhook order ID.
func findGatewayTender(r *web.Request, transactionID int64, orderID string) (models.TransactionTender, bool) {
	tenders, err := model.Query[models.TransactionTender]().
		WhereEq("transaction_id", transactionID).
		WhereIn("method", []string{models.GatewayMidtrans, "qris", models.GatewayXendit}).
		Get(r)
	if err != nil {
		return models.TransactionTender{}, false
	}

	for _, tender := range tenders {
		if tender.OrderReference != nil && *tender.OrderReference == orderID {
			return tender, true
		}
	}

	return models.TransactionTender{}, false
}

// aggregateTransactionStatus recomputes the transaction payment status from
// its tenders: paid only when every gateway tender is paid.
func aggregateTransactionStatus(r *web.Request, transaction *models.Transaction) error {
	tenders, err := model.Query[models.TransactionTender]().
		WhereEq("transaction_id", transaction.ID).
		Get(r)
	if err != nil {
		return err
	}

	allPaid := len(tenders) > 0
	anyPending := false
	for _, tender := range tenders {
		if tender.PaymentStatus != "paid" {
			allPaid = false
		}
		if tender.PaymentStatus == "pending" {
			anyPending = true
		}
	}

	switch {
	case allPaid:
		transaction.PaymentStatus = "paid"
	case anyPending:
		transaction.PaymentStatus = "pending"
	default:
		transaction.PaymentStatus = "failed"
	}

	return model.Save(r, transaction)
}

// baseInvoice strips the split-payment suffix (invoice-method) a provider
// order ID may carry.
func baseInvoice(orderID string) string {
	for _, suffix := range []string{"-" + models.GatewayMidtrans, "-" + "qris", "-" + models.GatewayXendit} {
		if len(orderID) > len(suffix) && orderID[len(orderID)-len(suffix):] == suffix {
			return orderID[:len(orderID)-len(suffix)]
		}
	}

	return orderID
}
