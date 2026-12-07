// Package push manda avisos push a los dispositivos de un usuario: Firebase
// Cloud Messaging a la app (Android e iOS, también con la app cerrada) y Web
// Push al navegador (celular o PC, también con la página cerrada).
//
// El canal de notificaciones "push" (services.PushChannel) usa Sender: una
// notificación que trae un push.Message en sus Channels se envía, en la
// cola, a todos los dispositivos que el usuario registró (tabla
// push_subscriptions).
package push

import (
	"context"
	"errors"
	"log/slog"
	"unicode/utf8"

	"go.laravel.com/config"
	"go.laravel.com/model"

	"app/models"
)

// Message es lo que muestra el aviso. Link es la pantalla que abre al
// tocarlo, ej. /messages/3; Tag agrupa: un aviso nuevo con el mismo Tag
// reemplaza al anterior (ej. los mensajes de una conversación).
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Link  string `json:"link"`
	Tag   string `json:"tag,omitzero"`
}

// Validate revisa los límites: un Web Push cifrado cabe en 4 KB.
func (m Message) Validate() error {
	if m.Title == "" {
		return errors.New("push: the message needs a title")
	}
	if utf8.RuneCountInString(m.Title) > 120 || utf8.RuneCountInString(m.Body) > 500 || len(m.Link) > 200 {
		return errors.New("push: title up to 120 characters, body up to 500, link up to 200 bytes")
	}

	return nil
}

// Notifiable es quien recibe push: el usuario dueño de los dispositivos.
type Notifiable interface {
	PushUserID() int64
}

// Sender envía por FCM y Web Push con la configuración del .env.
type Sender struct {
	fcm *fcm
	web *webPush
}

// New lee FIREBASE_CREDENTIALS (ruta al JSON de la cuenta de servicio) y
// WEBPUSH_PUBLIC_KEY, WEBPUSH_PRIVATE_KEY y WEBPUSH_SUBJECT. Sin ellas no
// falla: ese servicio se salta y queda en el log.
func New(env *config.Env) *Sender {
	return &Sender{fcm: newFCM(env), web: newWebPush(env)}
}

// Send manda message a cada dispositivo de userID. Un dispositivo que ya no
// existe (app desinstalada, permiso quitado) se borra. Los demás errores
// quedan en el log y no se reintentan: reintentar repetiría el aviso en los
// dispositivos a los que sí llegó.
func (s *Sender) Send(ctx context.Context, userID int64, message Message) error {
	subscriptions, err := model.Query[models.PushSubscription]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return err
	}
	for _, subscription := range subscriptions {
		var err error
		switch subscription.Kind {
		case models.PushFCM:
			err = s.fcm.send(ctx, subscription.Endpoint, message)
		case models.PushWeb:
			err = s.web.send(ctx, subscription, message)
		}
		if errors.Is(err, errGone) {
			if err := model.Delete(ctx, &subscription); err != nil {
				return err
			}
			continue
		}
		if errors.Is(err, errNotConfigured) {
			slog.WarnContext(ctx, "push: not configured, notification not sent",
				"kind", subscription.Kind, "user_id", userID, "title", message.Title)
			continue
		}
		if err != nil {
			slog.ErrorContext(ctx, "push: send failed", "kind", subscription.Kind, "subscription", subscription.ID, "error", err)
		}
	}

	return nil
}

// WebPushPublicKey es la llave VAPID pública que el navegador necesita para
// suscribirse; "" si Web Push no está configurado.
func (s *Sender) WebPushPublicKey() string {
	if s.web.privateKey == nil {
		return ""
	}

	return s.web.publicKey
}

var (
	// errGone es un dispositivo que ya no recibe: se borra su suscripción.
	errGone          = errors.New("push: subscription is gone")
	errNotConfigured = errors.New("push: not configured")
)
