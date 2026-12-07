// Package promotions son las promociones en el dashboard: crear, editar y
// mandar a la papelera. Publicar es otro recurso (promotionpublications).
package promotions

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
	"app/promotions"
	"app/trash"
)

type Promotion struct {
	Title       string              `json:"title"`
	Description string              `json:"description"`
	ServiceIDs  []models.ID         `json:"service_ids"`
	Kind        models.DiscountKind `json:"kind"`
	Value       int64               `json:"value"`
	StartsAt    time.Time           `json:"starts_at"`
	EndsAt      time.Time           `json:"ends_at"`
	PinnedUntil *time.Time          `json:"pinned_until"`
}

func (f *Promotion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(80)),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.ServiceIDs, rule.Required, rule.Max(100), rule.Each(rule.Distinct)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.KindPercent, models.KindAmount, models.KindPrice)),
		rule.Field(&f.Value, rule.Min(0), rule.Max(100_000_000),
			rule.When(f.Kind == models.KindPercent, rule.Between(1, 100)),
			rule.When(f.Kind == models.KindAmount, rule.Min(1))),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required),
	)
}

// Index son todas las promociones, también los borradores, las más nuevas
// primero.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyPromotion()); err != nil {
		return web.Fail(err)
	}
	all, err := model.Query[models.Promotion]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(promotions.Views(all, date.Now(r)))
}

// Store crea la promoción como borrador. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreatePromotion()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Promotion]()
	if err != nil {
		return web.Fail(err)
	}
	if response := check(r, &form); response != nil {
		return response
	}
	promotion := models.Promotion{}
	fill(&promotion, &form)
	if err := model.Create(r, &promotion); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionCreate, &promotion, "Promotion create"); err != nil {
		return web.Fail(err)
	}

	return web.Created(promotions.Views([]models.Promotion{promotion}, date.Now(r))[0])
}

func Update(r *web.Request) *web.Response {
	promotion, err := model.FromRoute[models.Promotion](r, "promotion")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdatePromotion(&promotion)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Promotion]()
	if err != nil {
		return web.Fail(err)
	}
	if response := check(r, &form); response != nil {
		return response
	}
	fill(&promotion, &form)
	if err := model.Save(r, &promotion); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &promotion, "Promotion update"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(promotions.Views([]models.Promotion{promotion}, date.Now(r))[0])
}

// Destroy manda la promoción a la papelera. Las citas ya reservadas
// conservan su descuento. Responde 204.
func Destroy(r *web.Request) *web.Response {
	promotion, err := model.FromRoute[models.Promotion](r, "promotion")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeletePromotion(&promotion)); err != nil {
		return web.Fail(err)
	}
	if err := trash.Send(r, &promotion, "Promotion delete"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func fill(promotion *models.Promotion, form *Promotion) {
	promotion.Title = catalog.Squish(form.Title)
	promotion.Description = form.Description
	promotion.ServiceIDs = db.NewJSON(form.ServiceIDs)
	promotion.Kind, promotion.Value = form.Kind, form.Value
	promotion.StartsAt, promotion.EndsAt, promotion.PinnedUntil = form.StartsAt, form.EndsAt, form.PinnedUntil
}

// check pide fechas en orden y servicios que existen.
func check(r *web.Request, form *Promotion) *web.Response {
	if !form.EndsAt.After(form.StartsAt) {
		return web.Invalid("ends_at", "Termina después de empezar.")
	}
	if form.PinnedUntil != nil && form.PinnedUntil.After(form.EndsAt) {
		return web.Invalid("pinned_until", "No puede ir primero después de que termine.")
	}
	found, err := catalog.Services().WhereIn("id", form.ServiceIDs).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if found != len(form.ServiceIDs) {
		return web.Invalid("service_ids", "Alguno de los servicios ya no existe.")
	}

	return nil
}
