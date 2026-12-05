// Package phonechanges cambia el teléfono de la cuenta. El nuevo queda en
// pending_phone hasta escribir el código que le llega por WhatsApp. Al
// confirmar se avisa al anterior con un enlace para deshacerlo
// (phonereversals).
package phonechanges

import (
	"context"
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
	"app/rules"
)

type Change struct {
	// Phone va con código de país, ej. +573001234567.
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func (Change) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Phone, rule.Required, rules.Phone{}),
		rule.Field(&f.Password, rule.Required.Message("Escribe tu contraseña.")),
	)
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

// Store guarda el teléfono nuevo como pendiente y le envía el código.
// Responde el usuario actualizado.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := accounts.CheckPassword(r, user, form.Password); err != nil {
		return web.Fail(err)
	}
	phone := rules.NormalizePhone(form.Phone)
	if phone == user.Phone {
		return web.Invalid("phone", "Este ya es tu teléfono.")
	}
	if taken, err := phoneTaken(r, phone, 0); err != nil || taken {
		return conflictOr(err, "Ya hay una cuenta con este teléfono.")
	}

	if err := model.Update(r, user, db.Values{"pending_phone": phone}); err != nil {
		return web.Fail(err)
	}
	if err := accounts.SendChangePhone(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

// Update confirma el cambio con el código que llegó al teléfono nuevo. Pide
// sesión: el código son 6 dígitos y solo vale junto al usuario. Responde el
// usuario actualizado.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	token, err := models.ConsumeCode(r, user.ID, models.TokenChangePhone, form.Code)
	if err != nil {
		return web.Fail(err)
	}
	newPhone := token.Data.V.Phone
	if user.PendingPhone == nil || *user.PendingPhone != newPhone {
		return web.Abortf(http.StatusGone, "El cambio de teléfono se canceló, pide un código nuevo.")
	}
	if taken, err := phoneTaken(r, newPhone, user.ID); err != nil || taken {
		return conflictOr(err, "Ya hay una cuenta con este teléfono.")
	}

	oldPhone, wasVerified := user.Phone, user.PhoneVerifiedAt != nil
	err = model.Update(r, user, db.Values{
		"phone":             newPhone,
		"phone_verified_at": date.Now(r),
		"pending_phone":     nil,
	})
	if err != nil {
		return web.Fail(err)
	}

	if wasVerified {
		changed := *user
		r.Background(func(ctx context.Context) error {
			return accounts.SendPhoneChanged(ctx, &changed, oldPhone)
		})
	}

	return web.JSON(user)
}

// Destroy descarta el teléfono pendiente; su código deja de servir. Responde
// el usuario actualizado.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := auth.Authorize(r, policies.UpdateUser(user)); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"pending_phone": nil}); err != nil {
		return web.Fail(err)
	}
	if err := models.Forget(r, user.ID, models.TokenChangePhone); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

func phoneTaken(ctx context.Context, phone string, except int64) (bool, error) {
	return model.Query[models.User]().WhereEq("phone", phone).WhereNe("id", except).Exists(ctx)
}

func conflictOr(err error, message string) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Abortf(http.StatusConflict, "%s", message)
}
