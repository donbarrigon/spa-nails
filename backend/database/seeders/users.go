package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// users crea un cliente y un administrador de prueba, con la contraseña
// "password".
func users(ctx context.Context) error {
	for _, email := range []string{"test@example.com", "admin@example.com"} {
		exists, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
		if err != nil || exists {
			return err
		}
	}

	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Nickname = "cliente"
		user.Name = "Cliente de Prueba"
		user.Email = "test@example.com"
		user.Phone = "+573000000001"
	})
	if err != nil {
		return err
	}

	admin, err := models.FindRole(ctx, models.RoleAdmin)
	if err != nil {
		return err
	}
	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Nickname = "admin"
		user.Name = "Administrador"
		user.Email = "admin@example.com"
		user.Phone = "+573000000002"
		user.Roles = db.NewJSON([]string{admin.Name})
		user.Permissions = admin.Permissions
	})

	return err
}
