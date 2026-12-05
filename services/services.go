package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/services/openrouter"
)

type Services struct {
	OpenRouter *openrouter.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		OpenRouter: openrouter.New(env.String("OPENROUTER_API_KEY", "")),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
