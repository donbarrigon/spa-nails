package promotions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/urls"

	"app/mails"
	"app/models"
	"app/notify"
	"app/whatsapp"
)

// Link es el catálogo: la pantalla que abren los avisos de promociones.
const Link = "/services"

// Announce envía una promoción recién publicada a quienes aceptaron
// recibirlas, por cada canal que aceptaron. Corre en la cola.
type Announce struct {
	Promotion models.Promotion `queue:"model"`
}

func (j Announce) Handle(ctx context.Context) error {
	users, err := model.Query[models.User]().
		WhereRaw("jsonb_array_length(coalesce(notifications->'promotions', '[]'::jsonb)) > 0").
		Get(ctx)
	if err != nil {
		return err
	}
	title, body := j.Promotion.Title, summary(j.Promotion.Description)

	var push []int64
	for _, user := range users {
		if user.AcceptsPromotionsBy(models.ChannelPush) {
			push = append(push, user.ID)
		}
		unsubscribe, err := urls.SignedRoute(ctx, "promotions.unsubscribe", "user", user.ID)
		if err != nil {
			return err
		}
		n := PromotionNotification{Title: title, Body: body, Unsubscribe: unsubscribe}
		if err := notification.Queue(ctx, n, &user); err != nil {
			return err
		}
	}
	if len(push) > 0 {
		err := notify.Users(ctx, notify.Notice{
			Kind: "promotion.published", Title: title, Body: body, Link: Link, Tag: "promotions",
		}, push...)
		if err != nil {
			return err
		}
	}

	return nil
}

// PromotionNotification es una promoción por correo y WhatsApp, a quien
// aceptó cada canal. El correo lleva el enlace para darse de baja.
type PromotionNotification struct {
	Title       string
	Body        string
	Unsubscribe string
}

func (n PromotionNotification) Messages(user *models.User) (notification.Messages, error) {
	messages := notification.Messages{}
	if user.AcceptsPromotionsBy(models.ChannelEmail) && user.EmailVerifiedAt != nil {
		messages.Mail = mails.Notice{
			Name: user.Nickname, Title: n.Title, Body: n.Body, Link: Link, Unsubscribe: n.Unsubscribe,
		}
	}
	if user.AcceptsPromotionsBy(models.ChannelWhatsApp) {
		messages.Channels = append(messages.Channels, whatsapp.Notice{Title: n.Title, Text: n.Body, Promotion: true})
	}

	return messages, nil
}

// StartAnnouncing marca la promoción como anunciada si es su primera
// publicación; dice si hay que encolar Announce.
func StartAnnouncing(ctx context.Context, promotion *models.Promotion) (bool, error) {
	if promotion.AnnouncedAt != nil {
		return false, nil
	}

	return true, model.Update(ctx, promotion, db.Values{"announced_at": date.Now(ctx)})
}

// Unsubscribe quita el consentimiento de promociones por channel.
func Unsubscribe(ctx context.Context, user *models.User, channel models.Channel) error {
	settings := user.Notifications.V
	kept := []models.PromotionConsent{}
	for _, consent := range settings.Promotions {
		if consent.Channel != channel {
			kept = append(kept, consent)
		}
	}
	settings.Promotions = kept

	return model.Update(ctx, user, db.Values{"notifications": db.NewJSON(settings)})
}

// summary es la descripción en una línea, cortada para un aviso.
func summary(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if runes := []rune(text); len(runes) > 300 {
		return string(runes[:299]) + "…"
	}

	return text
}
