package migrations

import (
	"context"

	"go.laravel.com/db"
)

// grantSalePermissions deja a todo el personal vender en el local.
func grantSalePermissions(ctx context.Context) error {
	for _, permission := range StaffSalePermissions {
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

	return grantManager(ctx, StaffSalePermissions)
}

// StaffSalePermissions son los de todo el personal para vender; el seeder
// los usa también.
var StaffSalePermissions = []string{"accounts.create"}
