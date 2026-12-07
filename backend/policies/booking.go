package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

var (
	closures = models.Entity[models.Closure]()
	timeOffs = models.Entity[models.TimeOff]()
	settings = models.Entity[models.Setting]()
)

// ViewAnyStaff deja ver el personal con su horario y habilidades.
func ViewAnyStaff() auth.Ability[models.User] { return can(permission(users, "viewAny")) }

// UpdateStaff deja agregar o quitar personal y editar su horario y
// habilidades.
func UpdateStaff() auth.Ability[models.User] { return can(permission(users, "update")) }

func ViewAnyClosure() auth.Ability[models.User] { return can(permission(closures, "viewAny")) }

func CreateClosure() auth.Ability[models.User] { return can(permission(closures, "create")) }

func UpdateClosure(*models.Closure) auth.Ability[models.User] {
	return can(permission(closures, "update"))
}

func DeleteClosure(*models.Closure) auth.Ability[models.User] {
	return can(permission(closures, "delete"))
}

func RestoreClosure() auth.Ability[models.User] { return can(permission(closures, "restore")) }

func ForceDeleteClosure() auth.Ability[models.User] { return adminOnly() }

// ViewAnyTimeOff deja ver los bloqueos de employee: los propios siempre.
func ViewAnyTimeOff(employee *models.User) auth.Ability[models.User] {
	return ownOr(employee.ID, permission(timeOffs, "viewAny"))
}

func CreateTimeOff() auth.Ability[models.User] { return can(permission(timeOffs, "create")) }

func UpdateTimeOff(*models.TimeOff) auth.Ability[models.User] {
	return can(permission(timeOffs, "update"))
}

func DeleteTimeOff(*models.TimeOff) auth.Ability[models.User] {
	return can(permission(timeOffs, "delete"))
}

func RestoreTimeOff() auth.Ability[models.User] { return can(permission(timeOffs, "restore")) }

func ForceDeleteTimeOff() auth.Ability[models.User] { return adminOnly() }

func ViewSettings() auth.Ability[models.User] { return can(permission(settings, "view")) }

func UpdateSettings() auth.Ability[models.User] { return can(permission(settings, "update")) }

// ownOr deja pasar al usuario userID, a quien tenga el permiso name o al
// admin.
func ownOr(userID int64, name string) auth.Ability[models.User] {
	return orAdmin(func(user *models.User) error {
		return auth.Allow(user.ID == userID || user.HasPermission(name))
	})
}
