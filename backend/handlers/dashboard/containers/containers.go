// Package containers son los envases que el spa empieza: los abiertos y los
// últimos terminados, con lo que rindieron.
package containers

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/policies"
	"app/supply"
)

type Container struct {
	VariantID models.ID `json:"variant_id"`
	// UserID es quien lo usa; null = todo el spa.
	UserID *models.ID `json:"user_id"`
}

func (f *Container) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.VariantID, rule.Required))
}

// Index son todos los abiertos y los últimos 100 terminados.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyContainer()); err != nil {
		return web.Fail(err)
	}
	open, err := model.Query[models.Container]().WhereNull("finished_at").OrderByDesc("opened_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	finished, err := model.Query[models.Container]().WhereNotNull("finished_at").OrderByDesc("finished_at").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := supply.ContainerViews(r, seesYield(r), append(open, finished...)...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views)
}

// Store empieza un envase. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateContainer()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Container]()
	if err != nil {
		return web.Fail(err)
	}
	var userID *int64
	if form.UserID != nil {
		employee, err := booking.Employees().Find(r, int64(*form.UserID))
		if db.IsNotFound(err) {
			return web.Invalid("user_id", "Esa persona ya no está en el personal.")
		}
		if err != nil {
			return web.Fail(err)
		}
		userID = &employee.ID
	}
	container, err := supply.Open(r, int64(form.VariantID), userID)
	if err != nil {
		return web.Fail(err)
	}

	return Respond(r, container, web.Created)
}

// Destroy deshace la apertura de un envase que no se ha terminado. Responde
// 204.
func Destroy(r *web.Request) *web.Response {
	container, err := model.FromRoute[models.Container](r, "container")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteContainer(&container)); err != nil {
		return web.Fail(err)
	}
	if err := supply.Undo(r, container.ID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Respond responde container como lo ve el usuario de la sesión.
func Respond(r *web.Request, container models.Container, with func(any) *web.Response) *web.Response {
	views, err := supply.ContainerViews(r, seesYield(r), container)
	if err != nil {
		return web.Fail(err)
	}

	return with(views[0])
}

// seesYield: solo el encargado ve marcado lo que rindió poco.
func seesYield(r *web.Request) bool {
	return auth.Authorize(r, policies.ViewAnyInternalOrder()) == nil
}
