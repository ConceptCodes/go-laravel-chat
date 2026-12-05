package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/chat"
	"app/handlers/chatfeedback"
	"app/handlers/chatmessages"
	"app/handlers/chatsettings"
	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("login"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/chat", chat.Show).Name("dashboard")
		route.Get("/chat/{chat}", chat.Show).Name("chat.show")
		route.Patch("/chat/{chat}", chat.Update)
		route.Delete("/chat/{chat}", chat.Destroy)
		route.Post("/chat/messages", chatmessages.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("chat.messages"))
		route.Delete("/chat/{chat}/reply/{version}", chatmessages.Destroy)
		route.Put("/chat/settings", chatsettings.Update)
		route.Put("/chat/{chat}/messages/{message}/feedback", chatfeedback.Update)
		route.Post("/logout", sessions.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
