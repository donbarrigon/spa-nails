// Package publications publica el borrador de un servicio (lo que ve el
// cliente) o lo quita del catálogo.
package publications

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
)

// Store publica el borrador. Responde el servicio.
func Store(r *web.Request) *web.Response {
	service, err := catalog.Services().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PublishService(&service)); err != nil {
		return web.Fail(err)
	}

	published := db.NewJSON(service.Draft.V)
	err = model.Update(r, &service, db.Values{"published": &published, "published_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &service, "Service publish"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service)
}

// Destroy quita el servicio del catálogo público; el borrador se conserva.
func Destroy(r *web.Request) *web.Response {
	service, err := catalog.Services().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PublishService(&service)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &service, db.Values{"published": nil, "published_at": nil}); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &service, "Service unpublish"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service)
}
