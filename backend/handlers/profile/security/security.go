// Package security es la página de autenticación del perfil: correo,
// teléfono y segundo paso. En la web por ahora solo se consulta.
package security

import (
	"go.laravel.com/web"

	"app/ui"
)

func Show(r *web.Request) *web.Response {
	return web.View("profile.account", ui.NewProfilePage(r, ui.TabAccount))
}
