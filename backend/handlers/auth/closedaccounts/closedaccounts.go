// Package closedaccounts borra la cuenta del usuario con sesión.
package closedaccounts

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/policies"
	"app/trash"
)

type Close struct {
	Password string `json:"password"`
}

func (Close) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.DeleteUser(models.CurrentUser(r)))
}

func (f *Close) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required.Message("Escribe tu contraseña.")))
}

// Destroy manda la cuenta a la papelera: ya no puede iniciar sesión y su
// correo y teléfono quedan libres. Antes borra el segundo paso, los cambios
// pendientes y la vinculación con Google, y cierra todas las sesiones. Un
// admin la puede recuperar o borrar del todo.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Close]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := accounts.CheckPassword(r, user, form.Password); err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, user, db.Values{
		"two_factor":        nil,
		"totp_secret":       nil,
		"totp_confirmed_at": nil,
		"totp_last_step":    nil,
		"pending_email":     nil,
		"pending_phone":     nil,
		"google_sub":        nil,
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := accounts.EndSessions(r, user); err != nil {
		return web.Fail(err)
	}
	if err := trash.Send(r, user, "User delete account"); err != nil {
		return web.Fail(err)
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
