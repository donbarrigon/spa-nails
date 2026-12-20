package migrations

import (
	"context"

	"go.laravel.com/db"
)

// grantSupplyPermissions deja a todo el personal pedir insumos y manejar los
// envases, y al encargado aprobar los pedidos.
func grantSupplyPermissions(ctx context.Context) error {
	for _, permission := range StaffSupplyPermissions {
		_, err := db.Exec(ctx, `update roles set permissions = permissions || to_jsonb(?::text)
			where name = 'manicurist' and not jsonb_exists(permissions, ?)`, permission, permission)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `update users set permissions = permissions || to_jsonb(?::text)
			where jsonb_exists(roles, 'manicurist') and not jsonb_exists(permissions, ?)`, permission, permission)
		if err != nil {
			return err
		}
	}

	return grantManager(ctx, ManagerSupplyPermissions)
}

// StaffSupplyPermissions son los de todo el personal para los insumos;
// ManagerSupplyPermissions, los del encargado. El seeder los usa también.
var (
	StaffSupplyPermissions = []string{
		"internal_orders.create", "containers.viewAny", "containers.create", "containers.update",
	}
	ManagerSupplyPermissions = append([]string{
		"internal_orders.viewAny", "internal_orders.update", "internal_orders.delete", "internal_orders.restore",
		"containers.delete", "containers.restore",
	}, StaffSupplyPermissions...)
)
