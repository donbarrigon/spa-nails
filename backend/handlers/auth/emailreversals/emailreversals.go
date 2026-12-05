// Package emailreversals deshace un cambio de correo con el enlace que llegó
// al correo anterior.
package emailreversals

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

// Create es la página del enlace (/revert-email?token=).
func Create(r *web.Request) *web.Response {
	return web.View("auth.token-link", ui.NewLinkPage(r, ui.LinkPage{
		Page:      ui.Page{Title: "Deshacer el cambio de correo"},
		Intro:     "Tu cuenta vuelve a este correo y se cierran todas las sesiones abiertas: si el cambio no lo hiciste tú, quien lo hizo pierde el acceso.",
		Button:    "Deshacer el cambio",
		DoneTitle: "Cambio deshecho",
		DoneText:  "Tu cuenta volvió a este correo y cerramos todas las sesiones. Si no fuiste tú quien hizo el cambio, cambia también tu contraseña.",
		Endpoint:  "/api/users/auth/email-reversal",
		Method:    "POST",
	}))
}

// Store vuelve al correo anterior y cierra todas las sesiones del usuario: si
// el cambio no lo hizo él, quien lo hizo pierde el acceso. No pide sesión.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Revert]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := models.ConsumeLink(r, models.TokenRevertEmail, form.Token)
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
	oldEmail := token.Data.V.Email

	taken, err := model.Query[models.User]().WhereEq("email", oldEmail).WhereNe("id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Abortf(http.StatusConflict, "Este correo ahora es de otra cuenta.")
	}

	err = model.Update(r, &user, db.Values{
		"email":             oldEmail,
		"email_verified_at": date.Now(r),
		"pending_email":     nil,
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := accounts.EndSessions(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
