// Package authenticators configura la app de autenticación (TOTP) del
// usuario con sesión: un secreto nuevo, y su confirmación con un primer código.
package authenticators

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/policies"
	"app/totp"
)

type Setup struct {
	Password string `json:"password"`
}

func (Setup) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Setup) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required.Message("Escribe tu contraseña.")))
}

type Confirm struct {
	Code string `json:"code"`
}

func (Confirm) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Confirm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Regex(`^[0-9]{6}$`)))
}

// Store genera un secreto nuevo y responde el secreto, el otpauth:// y el QR
// (totp.Setup). No sirve hasta confirmarlo con Update. 409 si la app es el
// método del segundo paso: el secreto nuevo dejaría sin servir a la app.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Setup]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := accounts.CheckPassword(r, user, form.Password); err != nil {
		return web.Fail(err)
	}
	if user.TwoFactor != nil && *user.TwoFactor == models.TwoFactorTOTP {
		return web.Abortf(http.StatusConflict, "Tu app de autenticación es tu método de verificación, cámbialo antes de configurar una nueva.")
	}

	setup, err := totp.Generate(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(setup)
}

// Update confirma la app con el código que muestra; desde ahí se puede elegir
// como segundo paso. Responde el usuario actualizado.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if user.TOTPConfirmedAt != nil {
		return web.Abortf(http.StatusConflict, "Tu app de autenticación ya está configurada.")
	}
	if err := totp.Verify(r, user, form.Code); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"totp_confirmed_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
