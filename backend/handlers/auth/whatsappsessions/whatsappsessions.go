// Package whatsappsessions inicia sesión con el código que llegó por WhatsApp
// (ver whatsappcodes).
package whatsappsessions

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
	"app/rules"
)

type Login struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
	// Method elige el segundo paso si la cuenta lo pide; nunca WhatsApp,
	// que ya fue el primero.
	Method *models.TwoFactorMethod `json:"method"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Phone, rule.Required, rules.Phone{}),
		rule.Field(&f.Code, rule.Required, rule.Regex(`^[0-9]{6}$`)),
		rule.Field(&f.Method, rule.In(models.TwoFactorEmail, models.TwoFactorTOTP)),
	)
}

// Store valida el código y responde como el login con contraseña: 200 con el
// usuario, o 202 con el challenge si la cuenta pide segundo paso. El código
// prueba que el teléfono es suyo, así que queda verificado.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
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

	token, err := models.ConsumeCode(r, user.ID, models.TokenLoginCode, form.Code)
	if err != nil {
		return web.Fail(err)
	}
	if token.Data.V.Phone != user.Phone {
		return web.Abortf(http.StatusGone, "Tu teléfono cambió, pide un código nuevo.")
	}

	if user.PhoneVerifiedAt == nil {
		if err := model.Update(r, &user, db.Values{"phone_verified_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	return accounts.StartSession(r, &user, token.Data.V.Remember, form.Method, accounts.ByWhatsApp)
}
