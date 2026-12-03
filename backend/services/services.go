package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	FrontendURL string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		FrontendURL: env.String("FRONTEND_URL", "http://localhost:3000"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
