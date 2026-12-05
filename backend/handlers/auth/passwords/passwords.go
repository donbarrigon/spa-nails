// Package passwords cambia la contraseña del usuario con sesión.
package passwords

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/policies"
)

type ChangePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (ChangePassword) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *ChangePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required.Message("Escribe tu contraseña actual.")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(32), hash.Password,
			rule.Different(&f.CurrentPassword).Message("La contraseña nueva debe ser distinta de la actual.")),
	)
}

// Update cambia la contraseña, cierra las demás sesiones (esta sigue abierta)
// y avisa por correo.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := accounts.CheckPassword(r, user, form.CurrentPassword); err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	changed := *user
	r.Background(func(ctx context.Context) error {
		return accounts.SendPasswordChanged(ctx, &changed)
	})

	return web.NoContent()
}
