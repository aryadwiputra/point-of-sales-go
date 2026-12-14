package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/services/gateway"
)

// Services holds the application's shared dependencies, built once at
// startup: the payment gateway client.
type Services struct {
	Gateway *gateway.Gateway
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{Gateway: gateway.New()}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
