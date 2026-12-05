// Package registrations crea cuentas de cliente.
package registrations

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/rules"
	"app/ui"
)

type Register struct {
	Nickname string `json:"nickname"`
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	// Phone va con código de país, ej. +573001234567.
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nickname, rule.Required, rules.Username{},
			model.Unique[models.User]().IgnoreCase().Message("Este nombre de usuario ya está en uso.")),
		rule.Field(&f.Name, rule.Required, rule.Regex(`^[\p{L}\p{M} ]+$`), rule.Min(3), rule.Max(80)),
		rule.Field(&f.Email, rule.Required, rule.Email,
			model.Unique[models.User]().Message("Ya hay una cuenta con este correo.")),
		rule.Field(&f.Phone, rule.Required, rules.Phone{}),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(32), hash.Password),
	)
}

// Create es la página de registro.
func Create(r *web.Request) *web.Response {
	return web.View("auth.register", ui.NewPage(r, "Crear cuenta", ui.SectionNone))
}

// Store crea la cuenta con el rol customer, inicia sesión y envía la
// verificación del correo y del teléfono. Responde 201 con el usuario.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Nickname: form.Nickname,
		Name:     form.Name,
		Email:    form.Email,
		Phone:    form.Phone,
	}
	if err := accounts.Register(r, &user, form.Password); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, form.Remember); err != nil {
		return web.Fail(err)
	}

	r.Background(func(ctx context.Context) error {
		return errors.Join(accounts.SendVerifyEmail(ctx, &user), accounts.SendVerifyPhone(ctx, &user))
	})

	return web.Created(user)
}
