package verificationnotifications

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.SendVerificationLink(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": "We've sent you a new verification link."}).WithStatus(http.StatusAccepted)
}
