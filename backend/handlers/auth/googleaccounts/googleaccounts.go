// Package googleaccounts vincula y desvincula la cuenta de Google del usuario
// con sesión, para iniciar sesión con ella.
package googleaccounts

import (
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
	"app/services"
)

type Link struct {
	IDToken  string `json:"id_token"`
	Password string `json:"password"`
}

func (Link) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Link) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDToken, rule.Required),
		rule.Field(&f.Password, rule.Required.Message("Escribe tu contraseña.")),
	)
}

type Unlink struct {
	Password string `json:"password"`
}

func (Unlink) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Unlink) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required.Message("Escribe tu contraseña.")))
}

// Store vincula Google. 409 si la cuenta ya tiene uno o si ese Google es de
// otra cuenta. Responde el usuario actualizado.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Link]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := accounts.CheckPassword(r, user, form.Password); err != nil {
		return web.Fail(err)
	}
	if user.GoogleSub != nil {
		return web.Abortf(http.StatusConflict, "Tu cuenta ya tiene Google vinculado, desvincúlalo primero.")
	}
	identity, err := services.From(r).Google.Verify(r, form.IDToken)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, user, db.Values{"google_sub": identity.Sub}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Abortf(http.StatusConflict, "Esta cuenta de Google ya está vinculada a otra cuenta.")
		}
		return web.Fail(err)
	}

	return web.JSON(user)
}

// Destroy desvincula Google: desde ahí solo entra con contraseña o WhatsApp.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Unlink]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := accounts.CheckPassword(r, user, form.Password); err != nil {
		return web.Fail(err)
	}
	if user.GoogleSub != nil {
		if err := model.Update(r, user, db.Values{"google_sub": nil}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(user)
}
