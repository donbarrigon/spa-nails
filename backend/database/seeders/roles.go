package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// roles crea los roles iniciales. Al registrarse, el usuario recibe customer
// y sus permisos: sin este rol el registro falla. admin puede todo (las
// policies lo dejan pasar siempre) y es el único que borra de la papelera.
// Si ya existe no lo toca.
func roles(ctx context.Context) error {
	for _, role := range []models.Role{
		{Name: models.RoleCustomer, Permissions: db.NewJSON([]string{}), Description: "Cliente: reserva y ve sus citas y cuentas"},
		{Name: models.RoleAdmin, Permissions: db.NewJSON([]string{models.AllPermissions}), Description: "Administrador: todos los permisos y el borrado definitivo"},
	} {
		_, _, err := model.FirstOrCreate[models.Role](ctx,
			db.Values{"name": role.Name},
			db.Values{"permissions": role.Permissions, "description": role.Description},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
