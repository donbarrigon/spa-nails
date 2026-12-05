// Package googlesessions inicia sesión con el ID token de Google Sign-In.
package googlesessions

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/services"
)

type Login struct {
	IDToken  string                  `json:"id_token"`
	Remember bool                    `json:"remember"`
	Method   *models.TwoFactorMethod `json:"method"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDToken, rule.Required),
		rule.Field(&f.Method, rule.In(models.TwoFactorEmail, models.TwoFactorWhatsApp, models.TwoFactorTOTP)),
	)
}

// Store responde como el login con contraseña: 200 con el usuario o 202 con el
// challenge. Sin cuenta vinculada a ese Google responde 409 si su correo ya
// tiene cuenta (debe entrar con contraseña y vincularlo desde el perfil) y 404
// si no (debe registrarse). Una cuenta nunca se vincula sola por tener el
// mismo correo.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	identity, err := services.From(r).Google.Verify(r, form.IDToken)
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("google_sub", identity.Sub).First(r)
	if db.IsNotFound(err) {
		// El correo es de quien tiene el token (Google lo verificó): decirle
		// que ya tiene cuenta no revela nada de otra persona.
		taken, err := model.Query[models.User]().WhereEq("email", identity.Email).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Abortf(http.StatusConflict, "Ya hay una cuenta con este correo. Inicia sesión con tu contraseña y vincula Google desde tu perfil.")
		}
		return web.Abortf(http.StatusNotFound, "No hay una cuenta vinculada a este Google, completa tu registro.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return accounts.StartSession(r, &user, form.Remember, form.Method, accounts.ByGoogle)
}
