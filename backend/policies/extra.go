package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

var extras = models.Entity[models.Extra]()

func ViewAnyExtra() auth.Ability[models.User] { return can(permission(extras, "viewAny")) }

func ViewExtra(*models.Extra) auth.Ability[models.User] { return can(permission(extras, "view")) }

func CreateExtra() auth.Ability[models.User] { return can(permission(extras, "create")) }

func UpdateExtra(*models.Extra) auth.Ability[models.User] { return can(permission(extras, "update")) }

func DeleteExtra(*models.Extra) auth.Ability[models.User] { return can(permission(extras, "delete")) }

func RestoreExtra() auth.Ability[models.User] { return can(permission(extras, "restore")) }

func ForceDeleteExtra() auth.Ability[models.User] { return adminOnly() }
