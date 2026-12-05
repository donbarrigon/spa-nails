// Package home es la página de inicio, con o sin sesión.
package home

import (
	"go.laravel.com/web"

	"app/ui"
)

func Show(r *web.Request) *web.Response {
	return web.View("home", ui.NewPage(r, "Inicio", ui.SectionHome))
}
