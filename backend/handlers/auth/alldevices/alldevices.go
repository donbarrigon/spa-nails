// Package alldevices cierra todas las sesiones del usuario, incluida la de
// este request.
package alldevices

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	if err := accounts.EndSessions(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
