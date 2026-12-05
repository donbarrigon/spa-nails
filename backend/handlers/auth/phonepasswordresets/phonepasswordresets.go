// Package phonepasswordresets cambia la contraseña olvidada con el código que
// llegó por WhatsApp (se pide en passwordresets).
package phonepasswordresets

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/rules"
)

type Reset struct {
	Phone    string `json:"phone"`
	Code     string `json:"code"`
	Password string `json:"password"`
}

func (f *Reset) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Phone, rule.Required, rules.Phone{}),
		rule.Field(&f.Code, rule.Required, rule.Regex(`^[0-9]{6}$`)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(32), hash.Password),
	)
}

// Update cambia la contraseña, marca el teléfono como verificado (el código
// lo prueba) y cierra todas las sesiones.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Reset]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := models.FindActiveUser(r, rules.NormalizePhone(form.Phone))
	if db.IsNotFound(err) {
		return web.Abortf(http.StatusNotFound, "El código no es válido o ya venció.")
	}
	if err != nil {
		return web.Fail(err)
	}

	token, err := models.ConsumeCode(r, user.ID, models.TokenResetPasswordCode, form.Code)
	if err != nil {
		return web.Fail(err)
	}
	if token.Data.V.Phone != user.Phone {
		return web.Abortf(http.StatusGone, "Tu teléfono cambió, pide un código nuevo.")
	}

	if err := accounts.ResetPassword(r, &user, form.Password, "phone_verified_at"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
