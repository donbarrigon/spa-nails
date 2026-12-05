package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/google"
	"app/whatsapp"
)

type Services struct {
	WhatsApp *whatsapp.Client
	Google   *google.Verifier
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		WhatsApp: whatsapp.New(env),
		Google:   google.New(env),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
