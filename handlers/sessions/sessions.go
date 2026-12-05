package sessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type loginInput struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (input *loginInput) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&input.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", nil)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[loginInput]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + input.Email + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many sign-in attempts. Try again shortly."))
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, input.Email, input.Password, false); err != nil {
		if rateErr := rate.Hit(r, key, limit); rateErr != nil {
			return web.Fail(rateErr)
		}

		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
