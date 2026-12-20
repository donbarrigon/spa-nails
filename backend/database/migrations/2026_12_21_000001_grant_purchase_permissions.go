package migrations

import "context"

// grantPurchasePermissions le da al encargado los permisos de inventario,
// proveedores y compras.
func grantPurchasePermissions(ctx context.Context) error {
	return grantManager(ctx, ManagerPurchasePermissions)
}

// ManagerPurchasePermissions son los del encargado para el inventario y las
// compras; el seeder los usa también.
var ManagerPurchasePermissions = []string{
	"stock_movements.viewAny", "stock_movements.create",
	"suppliers.viewAny", "suppliers.create", "suppliers.update", "suppliers.delete", "suppliers.restore",
	"purchase_orders.viewAny", "purchase_orders.create", "purchase_orders.update", "purchase_orders.delete",
	"purchase_orders.restore",
	"purchases.viewAny", "purchases.create", "purchases.update", "purchases.restore",
}
