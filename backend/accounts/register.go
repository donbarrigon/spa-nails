package accounts

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// Register crea la cuenta de un cliente con password en claro. Limpia el
// apodo, el nombre y el teléfono, y falla con 422 si el teléfono ya es de otra
// cuenta, o con 409 si otra cuenta tomó un dato único mientras tanto.
func Register(r *web.Request, user *models.User, password string) error {
	user.Nickname = strings.TrimSpace(user.Nickname)
	user.Name = strings.Join(strings.Fields(user.Name), " ")
	user.Phone = rules.NormalizePhone(user.Phone)

	taken, err := model.Query[models.User]().WhereEq("phone", user.Phone).Exists(r)
	if err != nil {
		return err
	}
	if taken {
		return &web.InputError{Fields: validation.Errors{{Field: "phone", Messages: []string{"Ya hay una cuenta con este teléfono."}}}}
	}

	if user.Password, err = hash.Make(r, password); err != nil {
		return err
	}
	if err := model.Create(r, user); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Errorf(http.StatusConflict, "Ya hay una cuenta con este nombre de usuario, correo, teléfono o cuenta de Google.")
		}
		return err
	}

	return nil
}
