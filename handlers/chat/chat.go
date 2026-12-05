package chat

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	inertia.EncryptHistory(r)

	return inertia.Render("Chat", inertia.Props{
		"email":       user.Email,
		"enterToSend": user.EnterToSend,
	}).WithHeader("Cache-Control", "no-store")
}
