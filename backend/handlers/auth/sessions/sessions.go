// Package sessions inicia y cierra la sesión con correo o teléfono y
// contraseña, y responde el usuario de la sesión.
package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/rules"
	"app/ui"
)

type Login struct {
	// User es el correo o el teléfono con código de país.
	User     string `json:"user"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
	// Method elige por dónde llega el código si la cuenta tiene segundo paso;
	// sin él se usa el preferido del usuario.
	Method *models.TwoFactorMethod `json:"method"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.User, rule.Required.Message("Escribe tu correo o tu teléfono."), rules.EmailOrPhone{}),
		rule.Field(&f.Password, rule.Required.Message("Escribe tu contraseña.")),
		rule.Field(&f.Method, rule.In(models.TwoFactorEmail, models.TwoFactorWhatsApp, models.TwoFactorTOTP)),
	)
}

// Create es la página de login.
func Create(r *web.Request) *web.Response {
	return web.View("auth.login", ui.NewPage(r, "Iniciar sesión", ui.SectionNone))
}

// Show responde el usuario de la sesión, o 401.
func Show(r *web.Request) *web.Response {
	return web.JSON(models.CurrentUser(r))
}

// Store inicia sesión: 200 con el usuario, o 202 con el challenge si la cuenta
// pide segundo paso (ver accounts.StartSession).
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := accounts.CheckLogin(r, rules.NormalizeLogin(form.User), form.Password)
	if err != nil {
		return web.Fail(err)
	}

	return accounts.StartSession(r, user, form.Remember, form.Method, accounts.ByPassword)
}

// Destroy cierra la sesión. Sin sesión no es error.
func Destroy(r *web.Request) *web.Response {
	if !auth.Check(r) {
		return web.NoContent()
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
