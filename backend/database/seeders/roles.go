package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/migrations"
	"app/models"
)

// roles crea los roles iniciales. Al registrarse, el usuario recibe customer
// y sus permisos: sin este rol el registro falla. admin puede todo (las
// policies lo dejan pasar siempre) y es el único que borra de la papelera.
// Quien se agrega al personal recibe manicurist; manager es el encargado.
// Si ya existe no lo toca.
func roles(ctx context.Context) error {
	managerPermissions := []string{
		"users.viewAny", "users.update", "services.viewAny", "extras.viewAny",
		"closures.viewAny", "closures.create", "closures.update", "closures.delete", "closures.restore",
		"time_offs.viewAny", "time_offs.create", "time_offs.update", "time_offs.delete", "time_offs.restore",
		"settings.view", "settings.update",
		"appointments.viewAny", "appointments.view", "appointments.create", "appointments.update",
		"conversations.viewAny", "conversations.create", "conversations.update",
	}
	managerPermissions = append(managerPermissions, migrations.ManagerAccountPermissions...)
	managerPermissions = append(managerPermissions, migrations.ManagerProductPermissions...)
	managerPermissions = append(managerPermissions, migrations.ManagerPurchasePermissions...)
	managerPermissions = append(managerPermissions, migrations.ManagerSupplyPermissions...)
	managerPermissions = append(managerPermissions, migrations.StaffSalePermissions...)
	// Todo el personal atiende los mensajes de los clientes, vende, pide
	// insumos y abre y termina envases.
	manicuristPermissions := append([]string{"conversations.viewAny"}, migrations.StaffSupplyPermissions...)
	manicuristPermissions = append(manicuristPermissions, migrations.StaffSalePermissions...)

	for _, role := range []models.Role{
		{Name: models.RoleCustomer, Permissions: db.NewJSON([]string{}), Description: "Cliente: reserva y ve sus citas y cuentas"},
		{Name: models.RoleAdmin, Permissions: db.NewJSON([]string{models.AllPermissions}), Description: "Administrador: todos los permisos y el borrado definitivo"},
		{Name: models.RoleManicurist, Permissions: db.NewJSON(manicuristPermissions), Description: "Manicurista: ve su agenda y confirma o atiende sus citas"},
		{Name: models.RoleManager, Permissions: db.NewJSON(managerPermissions), Description: "Encargado: agenda, reasigna, maneja el personal, los cierres, la configuración, las cuentas y las promociones"},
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
