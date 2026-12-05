package models

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Users es de donde Laravel saca los usuarios de la sesión. Deja fuera las
// cuentas cerradas (en la papelera): su sesión se cierra en el siguiente request.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().Find(ctx, id)

	return auth.Found(&user, err)
}

// FindForLogin busca por correo, o por teléfono si login no tiene @.
func (Users) FindForLogin(ctx context.Context, login string) (*User, error) {
	user, err := FindActiveUser(ctx, login)

	return auth.Found(&user, err)
}

// FindActiveUser busca una cuenta (las cerradas están en la papelera) por su correo o, si login no
// tiene @, por su teléfono.
func FindActiveUser(ctx context.Context, login string) (User, error) {
	column := "phone"
	if strings.Contains(login, "@") {
		column = "email"
	}

	return model.Query[User]().WhereEq(column, login).First(ctx)
}
