package accounts

import (
	"crypto/rand"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// EndSessions cierra las sesiones del usuario en los demás dispositivos y
// anula sus cookies de "Recordarme". Para cerrar también la de este request,
// llama después a auth.Logout.
//
// Las sesiones se borran al guardar la de este request, y solo con el driver
// database (el de producción).
func EndSessions(r *web.Request, user *models.User) error {
	if err := model.Update(r, user, db.Values{"remember_token": rand.Text()}); err != nil {
		return err
	}
	r.Session().DestroyOtherSessions(strconv.FormatInt(user.ID, 10))

	return nil
}
