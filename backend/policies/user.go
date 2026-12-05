package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

var users = models.Entity[models.User]()

// ViewUser deja ver los datos de la cuenta (perfil, verificaciones, segundo
// paso, sesiones) solo a su dueño.
func ViewUser(account *models.User) auth.Ability[models.User] { return owns(account) }

// UpdateUser deja cambiar los datos de la cuenta solo a su dueño.
func UpdateUser(account *models.User) auth.Ability[models.User] { return owns(account) }

// DeleteUser deja cerrar la cuenta (mandarla a la papelera) solo a su dueño.
func DeleteUser(account *models.User) auth.Ability[models.User] { return owns(account) }

func RestoreUser() auth.Ability[models.User] { return can(permission(users, "restore")) }

func ForceDeleteUser() auth.Ability[models.User] { return adminOnly() }

func owns(account *models.User) auth.Ability[models.User] {
	return func(user *models.User) error {
		return auth.Allow(user.ID == account.ID)
	}
}
