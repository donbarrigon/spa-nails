// Package services son los servicios del catálogo en el dashboard (la app):
// la lista, el borrador y guardarlo. Los clientes siguen viendo lo publicado
// hasta que se publique (handlers/dashboard/publications).
package services

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
	"app/trash"
)

// Index son todos los servicios en el orden del catálogo, con su borrador y
// lo publicado.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyService()); err != nil {
		return web.Fail(err)
	}
	services, err := catalog.Services().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(services)
}

// Show es el servicio con su borrador.
func Show(r *web.Request) *web.Response {
	service, err := catalog.Services().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewService(&service)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service)
}

// Store crea el borrador al final del catálogo, sin publicar. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateService()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Draft]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid, err := form.check(r, 0); err != nil {
		return web.Fail(err)
	} else if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	last, err := model.Query[models.Service]().Max[*int](r, "position")
	if err != nil {
		return web.Fail(err)
	}
	position := 0
	if last != nil {
		position = *last + 1
	}

	service := models.Service{Draft: db.NewJSON(form.content(models.Card{})), Position: position}
	if err := model.Create(r, &service); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionCreate, &service, "Service create"); err != nil {
		return web.Fail(err)
	}

	return web.Created(service)
}

// Update cambia solo el borrador.
func Update(r *web.Request) *web.Response {
	service, err := catalog.Services().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateService(&service)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Draft]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid, err := form.check(r, service.ID); err != nil {
		return web.Fail(err)
	} else if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	draft := db.NewJSON(form.content(service.Draft.V.Card))
	if err := model.Update(r, &service, db.Values{"draft": draft}); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &service, "Service update draft"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service)
}

// Destroy manda el servicio a la papelera: sale del catálogo. Responde 204.
func Destroy(r *web.Request) *web.Response {
	service, err := catalog.Services().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteService(&service)); err != nil {
		return web.Fail(err)
	}
	if err := trash.Send(r, &service, "Service delete"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
