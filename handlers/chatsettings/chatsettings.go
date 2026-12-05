package chatsettings

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type settingsInput struct {
	EnterToSend bool `json:"enter_to_send"`
}

func (input *settingsInput) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.EnterToSend, rule.Required))
}

func Update(r *web.Request) *web.Response {
	input, err := r.Validate[settingsInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_, err = db.Table("users").WhereEq("id", user.ID).Update(r, db.Values{
		"enter_to_send": input.EnterToSend,
		"updated_at":    date.Now(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
