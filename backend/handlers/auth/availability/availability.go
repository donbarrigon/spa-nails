// Package availability dice, mientras se llena el registro, si un nombre de
// usuario, correo o teléfono ya está en uso.
package availability

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// Check trae uno solo de los campos: el que el usuario acaba de dejar.
type Check struct {
	Nickname string `json:"nickname"`
	Email    string `json:"email" transform:"lowercase"`
	Phone    string `json:"phone"`
}

func (f *Check) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nickname, rules.Username{}),
		rule.Field(&f.Email, rule.Email),
		rule.Field(&f.Phone, rules.Phone{}),
	)
}

// Store responde 204 si el dato está libre y 409 si ya es de otra cuenta.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Check]()
	if err != nil {
		return web.Fail(err)
	}

	var column, value, message string
	filled := 0
	for _, field := range []struct{ column, value, message string }{
		{"nickname", form.Nickname, "Este nombre de usuario ya está en uso."},
		{"email", form.Email, "Ya hay una cuenta con este correo."},
		{"phone", rules.NormalizePhone(form.Phone), "Ya hay una cuenta con este teléfono."},
	} {
		if field.value != "" {
			column, value, message = field.column, field.value, field.message
			filled++
		}
	}
	if filled != 1 {
		return web.Abortf(http.StatusUnprocessableEntity, "Envía solo uno de nickname, email o phone.")
	}

	query := model.Query[models.User]().WhereEq(column, value)
	if column == "nickname" {
		// Como en el registro: el apodo no se repite sin importar mayúsculas.
		query = model.Query[models.User]().WhereRaw("lower(nickname) = lower(?)", value)
	}
	taken, err := query.Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Abortf(http.StatusConflict, "%s", message)
	}

	return web.NoContent()
}
