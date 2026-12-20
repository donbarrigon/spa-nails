package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/lang"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/ui"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			// La API usa la misma sesión por cookie que las páginas, también
			// en la app, así que lleva la misma protección CSRF.
			m.API.Append(m.Web...)
		},
		Views:     resources.Views,
		ViewFuncs: ui.Funcs,

		Register: func(app *laravel.Registrar) error {
			app.Mailer("smtp", mails.NewSMTP(app.Env()))

			return nil
		},

		Errors: web.Errors{Render: lang.Render, Respond: lang.Respond},

		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services:             laravel.BuildServices(services.New),
		NotificationChannels: []notification.Channel{services.PushChannel, services.WhatsAppChannel},
	}
}
