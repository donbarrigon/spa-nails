// Package previews es el borrador de un servicio con la misma forma que el
// detalle público, para verlo antes de publicarlo.
package previews

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/catalog"
	"app/policies"
)

func Show(r *web.Request) *web.Response {
	service, err := catalog.Services().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewService(&service)); err != nil {
		return web.Fail(err)
	}

	draft := service.Draft.V
	extras, recommended, err := catalog.Related(r, draft)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(catalog.DetailOf(service.ID, draft, extras, recommended))
}
