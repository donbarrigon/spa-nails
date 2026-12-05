// Package phonereversals deshace un cambio de teléfono con el enlace que llegó
// al teléfono anterior (por WhatsApp).
package phonereversals

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/ui"
)

type Revert struct {
	Token string `json:"token"`
}

func (f *Revert) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Regex(models.LinkPattern)))
}

// Create es la página del enlace (/revert-phone?token=).
func Create(r *web.Request) *web.Response {
	return web.View("auth.token-link", ui.NewLinkPage(r, ui.LinkPage{
		Page:      ui.Page{Title: "Deshacer el cambio de teléfono"},
		Intro:     "Tu cuenta vuelve a este teléfono y se cierran todas las sesiones abiertas: si el cambio no lo hiciste tú, quien lo hizo pierde el acceso.",
		Button:    "Deshacer el cambio",
		DoneTitle: "Cambio deshecho",
		DoneText:  "Tu cuenta volvió a este teléfono y cerramos todas las sesiones. Si no fuiste tú quien hizo el cambio, cambia también tu contraseña.",
		Endpoint:  "/api/users/auth/phone-reversal",
		Method:    "POST",
	}))
}

// Store vuelve al teléfono anterior (por WhatsApp) y cierra todas las sesiones del usuario: si
// el cambio no lo hizo él, quien lo hizo pierde el acceso. No pide sesión.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Revert]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := models.ConsumeLink(r, models.TokenRevertPhone, form.Token)
	if err != nil {
		return web.Fail(err)
	}
	// Si la cuenta se cerró, está en la papelera.
	user, err := model.Find[models.User](r, token.UserID)
	if db.IsNotFound(err) {
		return web.Abortf(http.StatusGone, "Esta cuenta ya no existe.")
	}
	if err != nil {
		return web.Fail(err)
	}
	oldPhone := token.Data.V.Phone

	taken, err := model.Query[models.User]().WhereEq("phone", oldPhone).WhereNe("id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Abortf(http.StatusConflict, "Este teléfono ahora es de otra cuenta.")
	}

	err = model.Update(r, &user, db.Values{
		"phone":             oldPhone,
		"phone_verified_at": date.Now(r),
		"pending_phone":     nil,
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := accounts.EndSessions(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
