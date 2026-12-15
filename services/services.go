package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/services/gateway"
	"app/services/printer"
	"app/services/whatsapp"
)

// Services holds the application's shared dependencies, built once at
// startup: the payment gateway client, the WhatsApp service client, and the
// thermal printer gateway.
type Services struct {
	Gateway  *gateway.Gateway
	Whatsapp *whatsapp.Gateway
	Printer  *printer.Gateway
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{Gateway: gateway.New(), Whatsapp: whatsapp.New(), Printer: printer.New()}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
