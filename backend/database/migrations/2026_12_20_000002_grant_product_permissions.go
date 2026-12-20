package migrations

import "context"

// grantProductPermissions le da al encargado los permisos de productos.
func grantProductPermissions(ctx context.Context) error {
	return grantManager(ctx, ManagerProductPermissions)
}

// ManagerProductPermissions son los del encargado para los productos de la
// tienda; el seeder los usa también.
var ManagerProductPermissions = []string{
	"products.viewAny", "products.create", "products.update", "products.delete", "products.restore",
	"products.publish",
}
