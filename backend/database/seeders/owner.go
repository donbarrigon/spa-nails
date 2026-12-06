package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// owner crea la cuenta de administrador del dueño, con correo y teléfono
// verificados y el tema oscuro. Si ya existe no la toca.
func owner(ctx context.Context) error {
	exists, err := model.Query[models.User]().WhereEq("nickname", "donbarrigon").Exists(ctx)
	if err != nil || exists {
		return err
	}

	admin, err := models.FindRole(ctx, models.RoleAdmin)
	if err != nil {
		return err
	}
	password, err := hash.Make(ctx, "321654987*/")
	if err != nil {
		return err
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Nickname = "donbarrigon"
		user.Name = "Andrés Patiño"
		user.Email = "soydonbarrigon@gmail.com"
		user.Phone = "+573242481927"
		user.City = new("Apartadó")
		user.Password = password
		user.Roles = db.NewJSON([]string{admin.Name})
		user.Permissions = admin.Permissions
		user.Preferences = db.NewJSON(map[string]any{"theme": "dark"})
	})

	return err
}
