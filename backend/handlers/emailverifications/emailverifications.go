package emailverifications

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(services.From(r).FrontendURL + "/dashboard?verified=1")
}
