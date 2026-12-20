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
	"slices"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/mails"
	"app/models"
	"app/push"
	"app/whatsapp"
)

// Notice es un aviso. Link es la pantalla que abre (ej. /appointments/12);
// Tag agrupa los push del mismo tema: el nuevo reemplaza al anterior.
// Outside lo manda también por los canales que el usuario eligió para sus
// citas (correo, WhatsApp): los avisos al cliente, no los del personal.
type Notice struct {
	Kind    string
	Title   string
	Body    string
	Link    string
	Tag     string
	Outside bool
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

	err := Push(ctx, push.Message{Title: notice.Title, Body: notice.Body, Link: notice.Link, Tag: notice.Tag}, userIDs...)
	if err != nil || !notice.Outside {
		return err
	}

	return outside(ctx, notice, userIDs)
}

// outside manda notice por correo y WhatsApp a quienes los eligieron.
func outside(ctx context.Context, notice Notice, userIDs []int64) error {
	users, err := model.Query[models.User]().WhereIn("id", unique(userIDs)).Get(ctx)
	if err != nil {
		return err
	}
	users = slices.DeleteFunc(users, func(u models.User) bool {
		return !u.WantsAppointmentsBy(models.ChannelEmail) && !u.WantsAppointmentsBy(models.ChannelWhatsApp)
	})
	if len(users) == 0 {
		return nil
	}

	return notification.QueueAll(ctx, OutsideNotification{notice}, users)
}

// OutsideNotification es un aviso de cita por correo y WhatsApp, según lo
// que eligió cada usuario. El correo solo si está verificado; el WhatsApp
// solo si el teléfono lo está (models.User.WhatsAppNumber).
type OutsideNotification struct {
	Notice Notice
}

func (n OutsideNotification) Messages(user *models.User) (notification.Messages, error) {
	messages := notification.Messages{}
	if user.WantsAppointmentsBy(models.ChannelEmail) && user.EmailVerifiedAt != nil {
		messages.Mail = mails.Notice{Name: user.Nickname, Title: n.Notice.Title, Body: n.Notice.Body, Link: n.Notice.Link}
	}
	if user.WantsAppointmentsBy(models.ChannelWhatsApp) {
		messages.Channels = append(messages.Channels, whatsapp.Notice{Title: n.Notice.Title, Text: n.Notice.Body})
	}

	return messages, nil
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
