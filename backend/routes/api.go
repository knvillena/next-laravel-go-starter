package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/newpasswords"
	"app/handlers/passwordresetlinks"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/users"
	"app/handlers/verificationnotifications"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/register", registrations.Store)
	route.Post("/login", sessions.Store)
	route.Post("/forgot-password", passwordresetlinks.Store)
	route.Post("/reset-password", newpasswords.Store)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/user", users.Show)
		route.Post("/logout", sessions.Destroy)
		route.Post("/email/verification-notification", verificationnotifications.Store)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
