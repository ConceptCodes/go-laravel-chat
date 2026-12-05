package chat

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/chatstore"
)

type titleInput struct {
	Title string `json:"title"`
}

func (input *titleInput) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Title, rule.Required, rule.Max(80)))
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("chat")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[titleInput]()
	if err != nil {
		return web.Fail(err)
	}

	renamed, err := chatstore.Rename(r, models.CurrentUser(r).ID, id, input.Title)
	if err != nil {
		return web.Fail(err)
	}
	if !renamed {
		return web.Abort(http.StatusNotFound)
	}
	return web.RedirectRoute("chat.show", "chat", id)
}

type deleteInput struct {
	Confirmation string `json:"confirmation"`
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("chat")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[deleteInput]()
	if err != nil {
		return web.Fail(err)
	}
	if input.Confirmation != "delete" {
		return web.Invalid("confirmation", "Type delete to confirm.")
	}

	deleted, err := chatstore.Delete(r, models.CurrentUser(r).ID, id)
	if err != nil {
		return web.Fail(err)
	}
	if !deleted {
		return web.Abort(http.StatusNotFound)
	}
	return web.RedirectRoute("dashboard")
}
