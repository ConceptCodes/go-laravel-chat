package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/agent"
	"app/services/exa"
	"app/services/openrouter"
)

type Services struct {
	Research   *agent.Agent
	Exa        *exa.Client
	OpenRouter *openrouter.Client
}

func New(env *config.Env, app *laravel.App) Services {
	search := exa.New(env.String("EXA_API_KEY", ""))
	model := openrouter.New(env.String("OPENROUTER_API_KEY", ""))
	return Services{Exa: search, OpenRouter: model, Research: researchAgent(model, search)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
