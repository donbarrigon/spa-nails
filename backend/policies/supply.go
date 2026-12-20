package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

var (
	internalOrders = models.Entity[models.InternalOrder]()
	containers     = models.Entity[models.Container]()
)

// ViewSupplies deja ver los productos de uso interno y lo que hay de cada
// uno, sin costos.
func ViewSupplies() auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(user.HasPermission(permission(internalOrders, "create")) ||
			user.HasPermission(permission(containers, "viewAny")))
	})
}

// ViewAnyInternalOrder deja ver los pedidos de todos y lo que costaron.
func ViewAnyInternalOrder() auth.Ability[models.User] {
	return can(permission(internalOrders, "viewAny"))
}

func CreateInternalOrder() auth.Ability[models.User] {
	return can(permission(internalOrders, "create"))
}

// ManageInternalOrder deja aprobar, rechazar, entregar y recibir
// devoluciones.
func ManageInternalOrder() auth.Ability[models.User] {
	return can(permission(internalOrders, "update"))
}

// DeleteInternalOrder deja cancelar el pedido propio, o cualquiera con el
// permiso.
func DeleteInternalOrder(order *models.InternalOrder) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(order.RequestedBy == user.ID || user.HasPermission(permission(internalOrders, "delete")))
	})
}

func RestoreInternalOrder() auth.Ability[models.User] {
	return can(permission(internalOrders, "restore"))
}

func ForceDeleteInternalOrder() auth.Ability[models.User] { return adminOnly() }

func ViewAnyContainer() auth.Ability[models.User] { return can(permission(containers, "viewAny")) }

// CreateContainer deja empezar un envase.
func CreateContainer() auth.Ability[models.User] { return can(permission(containers, "create")) }

// UpdateContainer deja terminarlo.
func UpdateContainer(*models.Container) auth.Ability[models.User] {
	return can(permission(containers, "update"))
}

// DeleteContainer deja deshacer la apertura a quien lo abrió, o a quien
// tenga el permiso.
func DeleteContainer(container *models.Container) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(container.OpenedBy == user.ID || user.HasPermission(permission(containers, "delete")))
	})
}

func RestoreContainer() auth.Ability[models.User] { return can(permission(containers, "restore")) }

func ForceDeleteContainer() auth.Ability[models.User] { return adminOnly() }
