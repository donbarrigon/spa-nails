// Package notificationsettings cambia por dónde recibe avisos el usuario: los
// de sus citas (además de la campana y el push) y las promociones, que solo
// le llegan por los canales que acepta.
package notificationsettings

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

type Settings struct {
	Appointments []models.Channel `json:"appointments"`
	Promotions   []models.Channel `json:"promotions"`
}

func (Settings) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Settings) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)
	whatsApp := services.From(r).WhatsApp
	noEmail := user.EmailVerifiedAt == nil
	noPhone := user.PhoneVerifiedAt == nil
	const verifyEmail = "Verifica tu correo para recibir avisos por correo."
	const verifyPhone = "Verifica tu teléfono para recibir avisos por WhatsApp."
	const noWhatsApp = "Por ahora no enviamos avisos por WhatsApp."

	return validation.For(f,
		rule.Field(&f.Appointments, rule.Max(2),
			rule.Each(rule.Distinct, rule.In(models.ChannelEmail, models.ChannelWhatsApp)),
			rule.When(noEmail, rule.DoesntContain(models.ChannelEmail).Message(verifyEmail)),
			rule.When(noPhone, rule.DoesntContain(models.ChannelWhatsApp).Message(verifyPhone)),
			rule.When(!whatsApp.NoticesEnabled(), rule.DoesntContain(models.ChannelWhatsApp).Message(noWhatsApp)),
		),
		rule.Field(&f.Promotions, rule.Max(3),
			rule.Each(rule.Distinct, rule.In(models.ChannelPush, models.ChannelEmail, models.ChannelWhatsApp)),
			rule.When(noEmail, rule.DoesntContain(models.ChannelEmail).Message(verifyEmail)),
			rule.When(noPhone, rule.DoesntContain(models.ChannelWhatsApp).Message(verifyPhone)),
			rule.When(!whatsApp.PromotionsEnabled(), rule.DoesntContain(models.ChannelWhatsApp).Message(noWhatsApp)),
		),
	), nil
}

// Update guarda los canales. Una promoción ya aceptada conserva su fecha; una
// nueva queda con la de hoy. Responde el usuario actualizado.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Settings]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	settings := user.Notifications.V
	settings.Appointments = append([]models.Channel{}, form.Appointments...)
	consents := []models.PromotionConsent{}
	for _, channel := range form.Promotions {
		i := slices.IndexFunc(settings.Promotions, func(c models.PromotionConsent) bool { return c.Channel == channel })
		if i >= 0 {
			consents = append(consents, settings.Promotions[i])
		} else {
			consents = append(consents, models.PromotionConsent{Channel: channel, GrantedAt: date.Now(r)})
		}
	}
	settings.Promotions = consents

	if err := model.Update(r, user, db.Values{"notifications": db.NewJSON(settings)}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
