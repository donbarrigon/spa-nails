// Package templates son las plantillas de secciones para crear un servicio.
package templates

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/catalog"
	"app/policies"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateService()); err != nil {
		return web.Fail(err)
	}

	return web.JSON(catalog.Templates())
}
