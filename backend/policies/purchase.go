package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

var (
	stockMovements = models.Entity[models.StockMovement]()
	suppliers      = models.Entity[models.Supplier]()
	purchaseOrders = models.Entity[models.PurchaseOrder]()
	purchases      = models.Entity[models.Purchase]()
)

// ViewAnyStockMovement deja ver por qué cambiaron las existencias.
func ViewAnyStockMovement() auth.Ability[models.User] {
	return can(permission(stockMovements, "viewAny"))
}

// CreateStockMovement deja ajustar las existencias a mano y poner mínimos.
func CreateStockMovement() auth.Ability[models.User] {
	return can(permission(stockMovements, "create"))
}

func ViewAnySupplier() auth.Ability[models.User] { return can(permission(suppliers, "viewAny")) }

func CreateSupplier() auth.Ability[models.User] { return can(permission(suppliers, "create")) }

func UpdateSupplier(*models.Supplier) auth.Ability[models.User] {
	return can(permission(suppliers, "update"))
}

func DeleteSupplier(*models.Supplier) auth.Ability[models.User] {
	return can(permission(suppliers, "delete"))
}

func RestoreSupplier() auth.Ability[models.User] { return can(permission(suppliers, "restore")) }

func ForceDeleteSupplier() auth.Ability[models.User] { return adminOnly() }

func ViewAnyPurchaseOrder() auth.Ability[models.User] {
	return can(permission(purchaseOrders, "viewAny"))
}

func CreatePurchaseOrder() auth.Ability[models.User] {
	return can(permission(purchaseOrders, "create"))
}

func UpdatePurchaseOrder(*models.PurchaseOrder) auth.Ability[models.User] {
	return can(permission(purchaseOrders, "update"))
}

func DeletePurchaseOrder(*models.PurchaseOrder) auth.Ability[models.User] {
	return can(permission(purchaseOrders, "delete"))
}

func RestorePurchaseOrder() auth.Ability[models.User] {
	return can(permission(purchaseOrders, "restore"))
}

func ForceDeletePurchaseOrder() auth.Ability[models.User] { return adminOnly() }

// ViewAnyPurchase deja ver todas las compras.
func ViewAnyPurchase() auth.Ability[models.User] { return can(permission(purchases, "viewAny")) }

func CreatePurchase() auth.Ability[models.User] { return can(permission(purchases, "create")) }

// ViewPurchase deja ver una compra a quien las ve todas o la está ingresando.
func ViewPurchase(purchase *models.Purchase) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(purchase.HolderID == user.ID || user.HasPermission(permission(purchases, "viewAny")))
	})
}

// EditPurchase deja editar una compra solo a quien la está ingresando, ni
// siquiera al admin: otro primero la toma (TakePurchase).
func EditPurchase(purchase *models.Purchase) auth.Ability[models.User] {
	return func(user *models.User) error {
		if purchase.HolderID == user.ID {
			return nil
		}

		return auth.Deny("Este ingreso lo tiene otra persona.")
	}
}

// TakePurchase deja continuar el ingreso que otro dejó abierto.
func TakePurchase() auth.Ability[models.User] { return can(permission(purchases, "update")) }

// DiscardPurchase deja descartar un ingreso abierto a quien lo tiene o a
// quien maneja los de todos.
func DiscardPurchase(purchase *models.Purchase) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(purchase.HolderID == user.ID || user.HasPermission(permission(purchases, "update")))
	})
}

// ReopenPurchase deja volver a abrir una compra cerrada: solo el admin.
func ReopenPurchase() auth.Ability[models.User] {
	return func(user *models.User) error {
		if user.IsAdmin() {
			return nil
		}

		return auth.Deny("Solo un administrador puede reabrir una compra.")
	}
}

func RestorePurchase() auth.Ability[models.User] { return can(permission(purchases, "restore")) }

func ForceDeletePurchase() auth.Ability[models.User] { return adminOnly() }
