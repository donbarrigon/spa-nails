// Package passwordresets recupera la contraseña olvidada: pide el enlace (por
// correo) o el código (por WhatsApp), y cambia la contraseña con el enlace.
// Con el código se cambia en phonepasswordresets.
package passwordresets

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/rules"
	"app/ui"
)

// Cada pedido envía un correo o un WhatsApp.
var (
	perAccount = rate.Per(3, 15*time.Minute)
	perIP      = rate.Per(10, 15*time.Minute)
)

type Forgot struct {
	// User es el correo o el teléfono con código de país.
	User string `json:"user"`
}

func (f *Forgot) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.User, rule.Required.Message("Escribe tu correo o tu teléfono."), rules.EmailOrPhone{}),
	)
}

type Reset struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (f *Reset) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required, rule.Regex(models.LinkPattern)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(32), hash.Password),
	)
}

// Create es la página para pedir el enlace o el código. No pide ni rechaza
// la sesión: también se llega desde el perfil.
func Create(r *web.Request) *web.Response {
	return web.View("auth.forgot-password", ui.NewPage(r, "Recuperar contraseña", ui.SectionNone))
}

// Edit es la página del enlace del correo (/reset-password?token=).
func Edit(r *web.Request) *web.Response {
	return web.View("auth.reset-password", ui.NewPage(r, "Nueva contraseña", ui.SectionNone))
}

// Store envía el enlace (correo) o el código (WhatsApp). Responde 202 con el
// método exista o no la cuenta, para no revelarlo.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Forgot]()
	if err != nil {
		return web.Fail(err)
	}
	login := rules.NormalizeLogin(form.User)

	if _, err := rate.Attempt(r, "forgot:account:"+login, perAccount); err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, "forgot:ip:"+r.IP(), perIP); err != nil {
		return web.Fail(err)
	}

	method := models.TwoFactorWhatsApp
	if strings.Contains(login, "@") {
		method = models.TwoFactorEmail
	}

	user, err := models.FindActiveUser(r, login)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err == nil {
		r.Background(func(ctx context.Context) error {
			if method == models.TwoFactorEmail {
				return accounts.SendResetPasswordLink(ctx, &user)
			}
			return accounts.SendResetPasswordCode(ctx, &user)
		})
	}

	return web.JSON(map[string]any{"method": method}).WithStatus(http.StatusAccepted)
}

// Update cambia la contraseña con el enlace del correo, marca el correo como
// verificado y cierra todas las sesiones.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Reset]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := models.ConsumeLink(r, models.TokenResetPassword, form.Token)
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
	if token.Data.V.Email != user.Email {
		return web.Abortf(http.StatusGone, "Tu correo cambió, pide un enlace nuevo.")
	}

	if err := accounts.ResetPassword(r, &user, form.Password, "email_verified_at"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
