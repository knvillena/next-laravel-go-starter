package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/middleware"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	var frontendURL string

	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = []string{"127.0.0.1", "::1"}

			m.Replace(middleware.HandleCORS{
				Paths:            []string{"api/*"},
				AllowedOrigins:   []string{frontendURL},
				AllowCredentials: true,
			})
			m.Replace(middleware.ValidateCSRFToken{AllowSameSite: true})

			m.Web.Append(auth.Session[models.User]{})
			m.API.Append(m.Web...)
		},
		Register: func(app *laravel.Registrar) error {
			env := app.Env()
			frontendURL = env.String("FRONTEND_URL", "http://localhost:3000")

			app.Mailer("smtp", mails.SMTP{
				Host: env.String("MAIL_HOST", "127.0.0.1"),
				Port: env.Int("MAIL_PORT", 1025),
			})

			return nil
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
