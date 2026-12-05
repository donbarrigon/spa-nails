package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

var services = models.Entity[models.Service]()

func ViewAnyService() auth.Ability[models.User] { return can(permission(services, "viewAny")) }

func ViewService(*models.Service) auth.Ability[models.User] { return can(permission(services, "view")) }

func CreateService() auth.Ability[models.User] { return can(permission(services, "create")) }

func UpdateService(*models.Service) auth.Ability[models.User] {
	return can(permission(services, "update"))
}

// ReorderServices cambia el orden de todo el catálogo: es editar servicios.
func ReorderServices() auth.Ability[models.User] { return can(permission(services, "update")) }

func DeleteService(*models.Service) auth.Ability[models.User] {
	return can(permission(services, "delete"))
}

func RestoreService() auth.Ability[models.User] { return can(permission(services, "restore")) }

func ForceDeleteService() auth.Ability[models.User] { return adminOnly() }

// PublishService pasa el borrador al catálogo público, o lo quita.
func PublishService(*models.Service) auth.Ability[models.User] {
	return can(permission(services, "publish"))
}
