// Package extras son los extras del catálogo en el dashboard (la app). El
// precio y la duración son sugeridos: cada servicio pone los suyos.
package extras

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
	"app/trash"
)

type Extra struct {
	Name                 string `json:"name"`
	Description          string `json:"description"`
	Category             string `json:"category"`
	SuggestedPrice       int64  `json:"suggested_price"`
	SuggestedDurationMin int    `json:"suggested_duration_min"`
	Active               bool   `json:"active"`
}

func (f *Extra) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(60)),
		rule.Field(&f.Description, rule.Max(300)),
		rule.Field(&f.Category, rule.Required, rule.Max(40)),
		rule.Field(&f.SuggestedPrice, rule.Between(0, catalog.MaxPrice)),
		rule.Field(&f.SuggestedDurationMin, rule.Between(0, catalog.MaxDuration)),
	)
}

func (f *Extra) fill(extra *models.Extra) {
	extra.Name = catalog.Squish(f.Name)
	extra.Description = f.Description
	extra.Category = catalog.Squish(f.Category)
	extra.SuggestedPrice = f.SuggestedPrice
	extra.SuggestedDurationMin = f.SuggestedDurationMin
	extra.Active = f.Active
}

// Index son los extras (activos e inactivos), por nombre.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyExtra()); err != nil {
		return web.Fail(err)
	}
	extras, err := model.Query[models.Extra]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(extras)
}

func Show(r *web.Request) *web.Response {
	extra, err := model.FromRoute[models.Extra](r, "extra")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewExtra(&extra)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(extra)
}

// Store crea un extra. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateExtra()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Extra]()
	if err != nil {
		return web.Fail(err)
	}

	var extra models.Extra
	form.fill(&extra)
	if err := model.Create(r, &extra); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionCreate, &extra, "Extra create"); err != nil {
		return web.Fail(err)
	}

	return web.Created(extra)
}

// Update cambia el extra. El precio y la duración sugeridos no cambian los
// que ya puso cada servicio.
func Update(r *web.Request) *web.Response {
	extra, err := model.FromRoute[models.Extra](r, "extra")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateExtra(&extra)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Extra]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&extra)
	if err := model.Save(r, &extra); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &extra, "Extra update"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(extra)
}

// Destroy manda el extra a la papelera: los servicios que lo tenían dejan de
// mostrarlo. Responde 204.
func Destroy(r *web.Request) *web.Response {
	extra, err := model.FromRoute[models.Extra](r, "extra")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteExtra(&extra)); err != nil {
		return web.Fail(err)
	}
	if err := trash.Send(r, &extra, "Extra delete"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
