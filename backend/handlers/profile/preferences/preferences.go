// Package preferences cambia las preferencias de la app del usuario: el
// tema. Los canales de los avisos se guardan en notificationsettings.
package preferences

import (
	"maps"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/ui"
)

type Preferences struct {
	Theme string `json:"theme"`
}

func (Preferences) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Preferences) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Theme, rule.Required, rule.In("light", "dark")))
}

// Page es la página de preferencias: el tema y por dónde llegan los avisos.
type Page struct {
	ui.ProfilePage
	Appointments []NoticeOption
	Promotions   []NoticeOption
}

// NoticeOption es un canal que el usuario puede marcar. Blocked es por qué
// no puede elegirlo todavía.
type NoticeOption struct {
	Channel models.Channel
	Label   string
	On      bool
	Blocked string
}

// Edit es la página de las preferencias.
func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	whatsApp := services.From(r).WhatsApp
	option := func(channel models.Channel, on bool) NoticeOption {
		o := NoticeOption{Channel: channel, Label: noticeLabels[channel], On: on}
		switch {
		case channel == models.ChannelEmail && user.EmailVerifiedAt == nil:
			o.Blocked = "Verifica tu correo en Cuenta para elegirlo."
		case channel == models.ChannelWhatsApp && user.PhoneVerifiedAt == nil:
			o.Blocked = "Verifica tu teléfono en Cuenta para elegirlo."
		}
		return o
	}
	page := Page{ProfilePage: ui.NewProfilePage(r, ui.TabPreferences)}
	page.Appointments = append(page.Appointments, option(models.ChannelEmail, user.WantsAppointmentsBy(models.ChannelEmail)))
	if whatsApp.NoticesEnabled() {
		page.Appointments = append(page.Appointments,
			option(models.ChannelWhatsApp, user.WantsAppointmentsBy(models.ChannelWhatsApp)))
	}
	channels := []models.Channel{models.ChannelPush, models.ChannelEmail}
	if whatsApp.PromotionsEnabled() {
		channels = append(channels, models.ChannelWhatsApp)
	}
	for _, channel := range channels {
		page.Promotions = append(page.Promotions, option(channel, user.AcceptsPromotionsBy(channel)))
	}

	return web.View("profile.preferences", page)
}

var noticeLabels = map[models.Channel]string{
	models.ChannelPush:     "Notificación en el celular o el navegador",
	models.ChannelEmail:    "Correo",
	models.ChannelWhatsApp: "WhatsApp",
}

// Update cambia las preferencias que llegan y conserva las demás. Responde el
// usuario actualizado.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Preferences]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	preferences := maps.Clone(user.Preferences.V)
	if preferences == nil {
		preferences = map[string]any{}
	}
	preferences["theme"] = form.Theme

	if err := model.Update(r, user, db.Values{"preferences": db.NewJSON(preferences)}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
