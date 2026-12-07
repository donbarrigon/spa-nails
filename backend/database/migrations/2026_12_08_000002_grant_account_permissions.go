package migrations

import (
	"context"

	"go.laravel.com/db"
)

// grantAccountPermissions les da al encargado los permisos de cuentas,
// promociones y códigos (el seeder no toca un rol que ya existe), y a sus
// usuarios, que guardan una copia de los permisos del rol.
func grantAccountPermissions(ctx context.Context) error {
	for _, permission := range ManagerAccountPermissions {
		_, err := db.Exec(ctx, `update roles set permissions = permissions || to_jsonb(?::text)
			where name = 'manager' and not jsonb_exists(permissions, ?)`, permission, permission)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `update users set permissions = permissions || to_jsonb(?::text)
			where jsonb_exists(roles, 'manager') and not jsonb_exists(permissions, ?)`, permission, permission)
		if err != nil {
			return err
		}
	}

	return nil
}

// ManagerAccountPermissions son los del encargado para cuentas, promociones
// y códigos; el seeder los usa también.
var ManagerAccountPermissions = []string{
	"accounts.viewAny", "accounts.update",
	"promotions.viewAny", "promotions.create", "promotions.update", "promotions.delete", "promotions.restore",
	"promotions.publish",
	"discount_codes.viewAny", "discount_codes.create", "discount_codes.update", "discount_codes.delete",
	"discount_codes.restore",
}
