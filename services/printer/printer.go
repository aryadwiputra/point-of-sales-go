package printer

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// Gateway sends receipt/shift text to a network (TCP/IP) thermal printer:
// ESC/POS wrapped bytes over a raw socket, mirroring Dikasir's
// NetworkPrintService. USB printing is left to the browser (WebUSB); the
// gateway only serves the network mode. Settings are read inline (like the
// whatsapp gateway) because the actions package depends on services.
type Gateway struct{}

func New() *Gateway { return &Gateway{} }

// setting reads one of the tenant's printer settings.
func setting(ctx context.Context, tenantID int64, key, fallback string) string {
	row, err := model.Query[models.Setting]().
		WhereEq("tenant_id", tenantID).
		WhereEq("key", key).
		First(ctx)
	if err != nil || row.ID == 0 {
		return fallback
	}

	return row.Value
}

// Mode reports the tenant's printer mode ("usb" or "network").
func (g *Gateway) Mode(ctx context.Context, tenantID int64) string {
	if setting(ctx, tenantID, "printer_mode", "usb") == "network" {
		return "network"
	}

	return "usb"
}

// Configured reports whether a network printer is configured.
func (g *Gateway) Configured(ctx context.Context, tenantID int64) bool {
	return g.Mode(ctx, tenantID) == "network" &&
		setting(ctx, tenantID, "printer_host", "") != "" &&
		settingInt(ctx, tenantID, "printer_port", 9100) > 0
}

// Host returns the tenant's printer host, if any.
func (g *Gateway) Host(ctx context.Context, tenantID int64) string {
	return setting(ctx, tenantID, "printer_host", "")
}

// Port returns the tenant's printer port (default 9100).
func (g *Gateway) Port(ctx context.Context, tenantID int64) int {
	return settingInt(ctx, tenantID, "printer_port", 9100)
}

// AutoPrint reports whether receipts print automatically after checkout.
func (g *Gateway) AutoPrint(ctx context.Context, tenantID int64) bool {
	return setting(ctx, tenantID, "printer_auto_print", "0") == "1"
}

// PaperSize returns the tenant's paper size ("80mm" or "58mm").
func (g *Gateway) PaperSize(ctx context.Context, tenantID int64) string {
	if setting(ctx, tenantID, "printer_paper_size", "80mm") == "58mm" {
		return "58mm"
	}

	return "80mm"
}

func settingInt(ctx context.Context, tenantID int64, key string, fallback int) int {
	value, err := strconv.Atoi(setting(ctx, tenantID, key, strconv.Itoa(fallback)))
	if err != nil {
		return fallback
	}

	return value
}

// Send writes ESC/POS-wrapped bytes to the network printer. A failure to
// connect or write returns an error the caller can surface.
func (g *Gateway) Send(ctx context.Context, tenantID int64, text string) error {
	host := g.Host(ctx, tenantID)
	port := g.Port(ctx, tenantID)

	if host == "" || port <= 0 {
		return fmt.Errorf("printer jaringan belum dikonfigurasi (host/port kosong)")
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))

	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("gagal terhubung ke printer %s (%v)", addr, err)
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}

	// ESC @ (initialize) + text + line feeds.
	payload := "\x1b@" + text + "\n\n\n"

	if _, err := conn.Write([]byte(payload)); err != nil {
		return fmt.Errorf("gagal menulis ke printer %s (%v)", addr, err)
	}

	return nil
}
