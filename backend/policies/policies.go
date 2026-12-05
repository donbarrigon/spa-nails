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
