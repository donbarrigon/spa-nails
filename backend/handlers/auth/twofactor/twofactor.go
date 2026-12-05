// Package twofactor activa, cambia y desactiva el segundo paso del login del
// usuario con sesión. Pide la contraseña: con solo una sesión robada no se
// puede cambiar.
package twofactor

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/policies"
)

type Enable struct {
	Method   models.TwoFactorMethod `json:"method"`
	Password string                 `json:"password"`
}

func (Enable) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Enable) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rule.Required, rule.In(models.TwoFactorEmail, models.TwoFactorWhatsApp, models.TwoFactorTOTP)),
		rule.Field(&f.Password, rule.Required.Message("Escribe tu contraseña.")),
	)
}

type Disable struct {
	Password string `json:"password"`
}

func (Disable) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Disable) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required.Message("Escribe tu contraseña.")))
}

// Update activa el segundo paso o cambia el método preferido. Solo acepta un
// canal ya verificado. Responde el usuario actualizado.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Enable]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := accounts.CheckPassword(r, user, form.Password); err != nil {
		return web.Fail(err)
	}
	if !user.CanUseTwoFactor(form.Method) {
		if form.Method == models.TwoFactorTOTP {
			return web.Abortf(http.StatusUnprocessableEntity, "Configura tu app de autenticación antes de usarla para la verificación en dos pasos.")
		}
		return web.Abortf(http.StatusUnprocessableEntity, "Verifica este correo o teléfono antes de usarlo para la verificación en dos pasos.")
	}

	if err := model.Update(r, user, db.Values{"two_factor": form.Method}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

// Destroy desactiva el segundo paso y borra la app de autenticación, y avisa
// por correo. Responde el usuario actualizado.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Disable]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := accounts.CheckPassword(r, user, form.Password); err != nil {
		return web.Fail(err)
	}
	if user.TwoFactor == nil && user.TOTPSecret == nil {
		return web.JSON(user)
	}

	err = model.Update(r, user, db.Values{
		"two_factor":        nil,
		"totp_secret":       nil,
		"totp_confirmed_at": nil,
		"totp_last_step":    nil,
	})
	if err != nil {
		return web.Fail(err)
	}

	changed := *user
	r.Background(func(ctx context.Context) error {
		return accounts.SendTwoFactorDisabled(ctx, &changed)
	})

	return web.JSON(user)
}
