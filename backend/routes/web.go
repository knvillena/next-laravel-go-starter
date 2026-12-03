package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/emailverifications"
	"app/handlers/newpasswords"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", sessions.Create).Name("login")
	route.Get("/reset-password/{token}", newpasswords.Create).Name("password.reset")

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/email/verify/{id}/{hash}", emailverifications.Show).Name("verification.verify")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
