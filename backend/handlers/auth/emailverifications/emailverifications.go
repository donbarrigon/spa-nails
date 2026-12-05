// Package emailverifications confirma el correo con el enlace que se envió, y
// reenvía el enlace.
package emailverifications

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/policies"
	"app/ui"
)

// resendLimit son los reenvíos por usuario: cada uno envía un correo.
var resendLimit = rate.Per(3, 15*time.Minute)

type Verify struct {
	Token string `json:"token"`
}

func (f *Verify) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Regex(models.LinkPattern)))
}

// Show es la página del enlace del correo (/verify-email?token=). No pide
// sesión: se puede abrir en otro dispositivo.
func Show(r *web.Request) *web.Response {
	return web.View("auth.verify-email", ui.NewPage(r, "Verificar correo", ui.SectionNone))
}

// Store reenvía el enlace al usuario con sesión; el anterior deja de servir.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := auth.Authorize(r, policies.UpdateUser(user)); err != nil {
		return web.Fail(err)
	}
	if user.EmailVerifiedAt != nil {
		return web.Abortf(http.StatusConflict, "Tu correo ya está verificado.")
	}
	if _, err := rate.Attempt(r, "resend:verify-email:"+strconv.FormatInt(user.ID, 10), resendLimit); err != nil {
		return web.Fail(err)
	}
	if err := accounts.SendVerifyEmail(r, user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Update confirma el correo. No pide sesión: el enlace se puede abrir en otro
// navegador, y el token (32 bytes aleatorios) prueba que el correo es suyo.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Verify]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := models.ConsumeLink(r, models.TokenVerifyEmail, form.Token)
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Find[models.User](r, token.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if token.Data.V.Email != user.Email {
		return web.Abortf(http.StatusGone, "Tu correo cambió, pide un enlace nuevo.")
	}

	if user.EmailVerifiedAt == nil {
		if err := model.Update(r, &user, db.Values{"email_verified_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	return web.NoContent()
}
