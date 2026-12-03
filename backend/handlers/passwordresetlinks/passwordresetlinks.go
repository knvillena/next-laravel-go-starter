package passwordresetlinks

import (
	"context"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type ForgotPassword struct {
	Email string `json:"email"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(r, form.Email, func(ctx context.Context, user *models.User, link string) error {
		reset, err := url.Parse(link)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, auth.ResetPasswordEmail{URL: services.From(r).FrontendURL + reset.RequestURI()})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": "If that email has an account, we've sent it a reset link."})
}
