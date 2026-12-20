package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/notification"

	"app/google"
	"app/push"
	"app/whatsapp"
	"app/wompi"
)

type Services struct {
	WhatsApp *whatsapp.Client
	Google   *google.Verifier
	Push     *push.Sender
	// Wompi es el pago en línea; Enabled() dice si está configurado.
	Wompi *wompi.Client
	// Realtime es el servidor de WebSockets (Reverb) al que se conectan la
	// app y la web para recibir mensajes y avisos en vivo.
	Realtime Realtime
}

// Realtime es lo público de Reverb: nunca el secreto.
type Realtime struct {
	Enabled bool   `json:"enabled"`
	Key     string `json:"key"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	Scheme  string `json:"scheme"`
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		WhatsApp: whatsapp.New(env),
		Google:   google.New(env),
		Push:     push.New(env),
		Wompi:    wompi.New(env),
		Realtime: Realtime{
			Enabled: env.String("BROADCAST_CONNECTION", "") == "reverb",
			Key:     env.String("REVERB_APP_KEY", ""),
			// REVERB_PUBLIC_HOST es como lo ven los clientes, si no es
			// REVERB_HOST (ej. detrás de un proxy).
			Host:   env.String("REVERB_PUBLIC_HOST", env.String("REVERB_HOST", "localhost")),
			Port:   env.Int("REVERB_PUBLIC_PORT", env.Int("REVERB_PORT", 8080)),
			Scheme: env.String("REVERB_PUBLIC_SCHEME", env.String("REVERB_SCHEME", "http")),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// PushChannel es el canal de notificaciones "push": manda el aviso a los
// dispositivos del usuario con el push.Sender de los servicios.
var PushChannel = notification.NewChannel("push", push.Notifiable.PushUserID,
	func(ctx context.Context, userID int64, message push.Message) error {
		return From(ctx).Push.Send(ctx, userID, message)
	})

// WhatsAppChannel es el canal de notificaciones "whatsapp": manda el aviso
// con la plantilla de avisos o la de promociones.
var WhatsAppChannel = notification.NewChannel("whatsapp", whatsapp.Notifiable.WhatsAppNumber,
	func(ctx context.Context, phone string, notice whatsapp.Notice) error {
		return From(ctx).WhatsApp.SendNotice(ctx, phone, notice.Title, notice.Text, notice.Promotion)
	})
