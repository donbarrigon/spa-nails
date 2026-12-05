// Package googleregistrations crea cuentas de cliente con Google: el correo
// sale del ID token, ya verificado por Google.
package googleregistrations

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/rules"
	"app/services"
)

type Register struct {
	IDToken  string `json:"id_token"`
	Nickname string `json:"nickname"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDToken, rule.Required),
		rule.Field(&f.Nickname, rule.Required, rules.Username{},
			model.Unique[models.User]().IgnoreCase().Message("Este nombre de usuario ya está en uso.")),
		rule.Field(&f.Name, rule.Required, rule.Regex(`^[\p{L}\p{M} ]+$`), rule.Min(3), rule.Max(80)),
		rule.Field(&f.Phone, rule.Required, rules.Phone{}),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(32), hash.Password),
	)
}

// Store crea la cuenta con el correo de Google verificado y Google
// vinculado, inicia sesión y envía el código para verificar el teléfono.
// Responde 201 con el usuario.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	identity, err := services.From(r).Google.Verify(r, form.IDToken)
	if err != nil {
		return web.Fail(err)
	}
	taken, err := model.Query[models.User]().WhereEq("email", identity.Email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Abortf(http.StatusConflict, "Ya hay una cuenta con este correo. Inicia sesión con tu contraseña y vincula Google desde tu perfil.")
	}

	verified := date.Now(r)
	user := models.User{
		Nickname:        form.Nickname,
		Name:            form.Name,
		Email:           identity.Email,
		Phone:           form.Phone,
		EmailVerifiedAt: &verified,
		GoogleSub:       &identity.Sub,
	}
	if err := accounts.Register(r, &user, form.Password); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, form.Remember); err != nil {
		return web.Fail(err)
	}

	r.Background(func(ctx context.Context) error {
		return accounts.SendVerifyPhone(ctx, &user)
	})

	return web.Created(user)
}
