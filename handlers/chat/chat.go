package chat

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/openrouter"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	inertia.EncryptHistory(r)

	return inertia.Render("Chat", inertia.Props{
		"email":          user.Email,
		"enterToSend":    user.EnterToSend,
		"approvedModels": openrouter.ApprovedModels(),
		"defaultModel":   openrouter.DefaultModel,
	}).WithHeader("Cache-Control", "no-store")
}
