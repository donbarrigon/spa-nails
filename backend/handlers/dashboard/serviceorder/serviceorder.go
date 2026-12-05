// Package serviceorder guarda el orden manual del catálogo.
package serviceorder

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
)

type Order struct {
	// IDs son todos los servicios, en el orden en que se muestran.
	IDs []models.ID `json:"ids"`
}

func (f *Order) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required, rule.Max(500), rule.Each(rule.Distinct.Message("No repitas servicios."))),
	)
}

// Update guarda el orden nuevo. Responde 204.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ReorderServices()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Order]()
	if err != nil {
		return web.Fail(err)
	}

	total, err := catalog.Services().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	found, err := catalog.Services().WhereIn("id", form.IDs).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if found != total || int(found) != len(form.IDs) {
		return web.Abortf(http.StatusUnprocessableEntity, "Envía cada servicio una sola vez.")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		services, err := catalog.Services().Get(ctx)
		if err != nil {
			return err
		}
		for position, id := range form.IDs {
			for _, service := range services {
				if service.ID != int64(id) || service.Position == position {
					continue
				}
				if err := model.Update(ctx, &service, db.Values{"position": position}); err != nil {
					return err
				}
				if err := history.Record(ctx, models.ActionUpdate, &service, "Service reorder"); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
