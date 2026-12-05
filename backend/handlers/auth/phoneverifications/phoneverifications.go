// Package phoneverifications confirma el teléfono con el código que llegó por
// WhatsApp, y reenvía el código.
package phoneverifications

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
)

// resendLimit son los reenvíos por usuario: cada uno envía un WhatsApp.
var resendLimit = rate.Per(3, 15*time.Minute)

type Verify struct {
	Code string `json:"code"`
}

func (Verify) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Verify) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Regex(`^[0-9]{6}$`)))
}

// Store reenvía el código al usuario con sesión; el anterior deja de servir.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := auth.Authorize(r, policies.UpdateUser(user)); err != nil {
		return web.Fail(err)
	}
	if user.PhoneVerifiedAt != nil {
		return web.Abortf(http.StatusConflict, "Tu teléfono ya está verificado.")
	}
	if _, err := rate.Attempt(r, "resend:verify-phone:"+strconv.FormatInt(user.ID, 10), resendLimit); err != nil {
		return web.Fail(err)
	}
	if err := accounts.SendVerifyPhone(r, user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Update confirma el teléfono. Pide sesión: el código son 6 dígitos y solo
// vale junto al usuario. Responde el usuario actualizado.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Verify]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	token, err := models.ConsumeCode(r, user.ID, models.TokenVerifyPhone, form.Code)
	if err != nil {
		return web.Fail(err)
	}
	if token.Data.V.Phone != user.Phone {
		return web.Abortf(http.StatusGone, "Tu teléfono cambió, pide un código nuevo.")
	}

	if user.PhoneVerifiedAt == nil {
		if err := model.Update(r, user, db.Values{"phone_verified_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(user)
}
