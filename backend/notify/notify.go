// Package notify avisa a los usuarios: guarda el aviso en su campana, se lo
// manda en vivo a las pantallas abiertas (canal privado users.{id}) y como
// push a sus dispositivos, también con la app cerrada.
//
//	notify.Users(ctx, notify.Notice{Kind: "appointment.confirmed", Title: "...", Link: "/appointments/12"}, userID)
//
// Dentro de una transacción todo espera al commit: un rollback no avisa.
package notify

import (
	"context"
	"fmt"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/models"
	"app/push"
)

// Notice es un aviso. Link es la pantalla que abre (ej. /appointments/12);
// Tag agrupa los push del mismo tema: el nuevo reemplaza al anterior.
type Notice struct {
	Kind  string
	Title string
	Body  string
	Link  string
	Tag   string
}

// Users guarda notice en la campana de cada usuario y se lo manda en vivo y
// como push.
func Users(ctx context.Context, notice Notice, userIDs ...int64) error {
	now := date.Now(ctx)
	for _, id := range unique(userIDs) {
		row := models.Notification{
			UserID: id, Kind: notice.Kind, Title: notice.Title, Body: notice.Body, Link: notice.Link, CreatedAt: now,
		}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
		if err := Live(ctx, id, "notification.created", row); err != nil {
			return err
		}
	}

	return Push(ctx, push.Message{Title: notice.Title, Body: notice.Body, Link: notice.Link, Tag: notice.Tag}, userIDs...)
}

// Push manda message solo como push, sin la campana (ej. un mensaje del
// chat, que ya tiene sus propios no leídos).
func Push(ctx context.Context, message push.Message, userIDs ...int64) error {
	recipients := []Recipient{}
	for _, id := range unique(userIDs) {
		recipients = append(recipients, Recipient(id))
	}
	if len(recipients) == 0 {
		return nil
	}

	return notification.Queue(ctx, PushNotification{message}, recipients...)
}

// Live manda event con payload a las pantallas abiertas de userID.
func Live(ctx context.Context, userID int64, event string, payload any) error {
	return broadcast.Send(ctx, UserChannel(userID), event, payload)
}

// UserChannel es el canal privado de un usuario: solo él se suscribe.
func UserChannel(userID int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("users.%d", userID))
}

// Recipient es un usuario que recibe push, por su ID.
type Recipient int64

func (r Recipient) PushUserID() int64 { return int64(r) }

// PushNotification es un aviso que solo va como push.
type PushNotification struct {
	Message push.Message
}

func (n PushNotification) Messages(Recipient) (notification.Messages, error) {
	return notification.Messages{Channels: []any{n.Message}}, nil
}

func unique(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := []int64{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}

	return out
}
