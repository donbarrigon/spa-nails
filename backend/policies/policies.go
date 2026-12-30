// Package policies decide quién puede hacer cada acción, con las habilidades
// usuales de Laravel por modelo: ViewAny, View, Create, Update, Delete,
// Restore y ForceDelete, más las propias (ej. PublishService).
//
// El permiso de cada habilidad se llama <tabla>.<habilidad>, ej.
// services.update, y está en Permissions (el seeder los crea). El rol admin
// puede todo. ForceDelete (borrar de la papelera) solo lo hace el rol admin.
package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

// Permissions son los permisos que revisan las policies, para el seeder.
var Permissions = []models.Permission{
	{Name: "services.viewAny", Description: "Ver todos los servicios del catálogo, también los borradores"},
	{Name: "services.view", Description: "Ver un servicio con su borrador"},
	{Name: "services.create", Description: "Crear servicios"},
	{Name: "services.update", Description: "Editar el borrador de un servicio y el orden del catálogo"},
	{Name: "services.delete", Description: "Mandar servicios a la papelera"},
	{Name: "services.restore", Description: "Recuperar servicios de la papelera"},
	{Name: "services.publish", Description: "Publicar y quitar servicios del catálogo"},
	{Name: "extras.viewAny", Description: "Ver todos los extras"},
	{Name: "extras.view", Description: "Ver un extra"},
	{Name: "extras.create", Description: "Crear extras"},
	{Name: "extras.update", Description: "Editar extras"},
	{Name: "extras.delete", Description: "Mandar extras a la papelera"},
	{Name: "extras.restore", Description: "Recuperar extras de la papelera"},
	{Name: "users.restore", Description: "Recuperar cuentas cerradas de la papelera"},
	{Name: "users.viewAny", Description: "Ver el personal con su horario y habilidades"},
	{Name: "users.update", Description: "Agregar o quitar personal y editar su horario y habilidades"},
	{Name: "closures.viewAny", Description: "Ver los cierres del local"},
	{Name: "closures.create", Description: "Agregar cierres del local (festivos y fechas especiales)"},
	{Name: "closures.update", Description: "Editar cierres del local"},
	{Name: "closures.delete", Description: "Mandar cierres del local a la papelera"},
	{Name: "closures.restore", Description: "Recuperar cierres del local de la papelera"},
	{Name: "time_offs.viewAny", Description: "Ver los bloqueos (fuera de servicio) de todo el personal"},
	{Name: "time_offs.create", Description: "Bloquear horas o días del personal"},
	{Name: "time_offs.update", Description: "Editar bloqueos del personal"},
	{Name: "time_offs.delete", Description: "Mandar bloqueos a la papelera"},
	{Name: "time_offs.restore", Description: "Recuperar bloqueos de la papelera"},
	{Name: "settings.view", Description: "Ver la configuración de la agenda"},
	{Name: "settings.update", Description: "Editar la configuración de la agenda"},
	{Name: "appointments.viewAny", Description: "Ver la agenda de todo el personal"},
	{Name: "appointments.view", Description: "Ver cualquier cita"},
	{Name: "appointments.create", Description: "Agendar citas para clientes, también fuera de horario"},
	{Name: "appointments.update", Description: "Confirmar, rechazar, reasignar y cambiar el estado de cualquier cita"},
	{Name: "conversations.viewAny", Description: "Ver y responder los mensajes de todos los clientes con el spa"},
	{Name: "conversations.create", Description: "Crear grupos de conversación, internos o con clientes"},
	{Name: "conversations.update", Description: "Cambiar el título y los miembros de cualquier grupo"},
	{Name: "accounts.viewAny", Description: "Ver todas las cuentas y el saldo a favor de los clientes"},
	{Name: "accounts.create", Description: "Vender en el local: abrir cuentas sin cita y agregar productos a una cuenta"},
	{Name: "accounts.update", Description: "Agregar conceptos y descuentos, aplicar códigos, registrar pagos, anular cuentas y devolver saldo a favor"},
	{Name: "promotions.viewAny", Description: "Ver todas las promociones, también los borradores"},
	{Name: "promotions.create", Description: "Crear promociones"},
	{Name: "promotions.update", Description: "Editar promociones"},
	{Name: "promotions.delete", Description: "Mandar promociones a la papelera"},
	{Name: "promotions.restore", Description: "Recuperar promociones de la papelera"},
	{Name: "promotions.publish", Description: "Publicar y quitar promociones"},
	{Name: "discount_codes.viewAny", Description: "Ver los códigos de descuento y sus usos"},
	{Name: "discount_codes.create", Description: "Crear códigos de descuento"},
	{Name: "discount_codes.update", Description: "Editar códigos de descuento"},
	{Name: "discount_codes.delete", Description: "Mandar códigos de descuento a la papelera"},
	{Name: "discount_codes.restore", Description: "Recuperar códigos de descuento de la papelera"},
	{Name: "products.viewAny", Description: "Ver todos los productos de la tienda, también los borradores"},
	{Name: "products.create", Description: "Crear productos"},
	{Name: "products.update", Description: "Editar productos, sus variantes y sus fotos"},
	{Name: "products.delete", Description: "Mandar productos y variantes a la papelera"},
	{Name: "products.restore", Description: "Recuperar productos y variantes de la papelera"},
	{Name: "products.publish", Description: "Publicar y quitar productos de la tienda"},
	{Name: "stock_movements.viewAny", Description: "Ver los movimientos del inventario"},
	{Name: "stock_movements.create", Description: "Ajustar las existencias a mano y poner los mínimos"},
	{Name: "suppliers.viewAny", Description: "Ver proveedores"},
	{Name: "suppliers.create", Description: "Crear proveedores"},
	{Name: "suppliers.update", Description: "Editar proveedores"},
	{Name: "suppliers.delete", Description: "Mandar proveedores a la papelera"},
	{Name: "suppliers.restore", Description: "Recuperar proveedores de la papelera"},
	{Name: "purchase_orders.viewAny", Description: "Ver órdenes de compra"},
	{Name: "purchase_orders.create", Description: "Crear órdenes de compra"},
	{Name: "purchase_orders.update", Description: "Editar órdenes de compra"},
	{Name: "purchase_orders.delete", Description: "Mandar órdenes de compra a la papelera"},
	{Name: "purchase_orders.restore", Description: "Recuperar órdenes de compra de la papelera"},
	{Name: "purchases.viewAny", Description: "Ver todas las compras con sus facturas"},
	{Name: "purchases.create", Description: "Ingresar facturas de compra"},
	{Name: "purchases.update", Description: "Continuar o descartar el ingreso que otro dejó abierto"},
	{Name: "purchases.restore", Description: "Recuperar ingresos de compra descartados"},
	{Name: "internal_orders.viewAny", Description: "Ver todos los pedidos internos con su costo"},
	{Name: "internal_orders.create", Description: "Pedir productos de la tienda para el spa"},
	{Name: "internal_orders.update", Description: "Aprobar, rechazar, entregar y recibir devoluciones de pedidos internos"},
	{Name: "internal_orders.delete", Description: "Mandar a la papelera pedidos internos de otros que no se han entregado"},
	{Name: "internal_orders.restore", Description: "Recuperar pedidos internos de la papelera"},
	{Name: "containers.viewAny", Description: "Ver los envases del spa y cuánto rindieron"},
	{Name: "containers.create", Description: "Empezar un envase"},
	{Name: "containers.update", Description: "Terminar un envase"},
	{Name: "containers.delete", Description: "Deshacer la apertura de un envase que abrió otro"},
	{Name: "containers.restore", Description: "Recuperar envases de la papelera"},
}

// permission es el nombre del permiso de una habilidad: "services.update".
func permission(entity, ability string) string {
	return entity + "." + ability
}

// can deja pasar a quien tenga el permiso name, o al admin.
func can(name string) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(user.HasPermission(name))
	})
}

// orAdmin deja pasar al rol admin sin preguntarle a ability.
func orAdmin(ability auth.Ability[models.User]) auth.Ability[models.User] {
	return func(user *models.User) error {
		if user.IsAdmin() {
			return nil
		}

		return ability(user)
	}
}

// adminOnly es solo para el rol admin, ej. borrar de la papelera.
func adminOnly() auth.Ability[models.User] {
	return func(user *models.User) error {
		if user.IsAdmin() {
			return nil
		}

		return auth.Deny("Solo un administrador puede borrar definitivamente.")
	}
}
