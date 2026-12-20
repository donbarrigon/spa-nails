// Package stockminimums son las existencias mínimas de una variante: con
// menos o igual, sale como "por acabarse". 0 = sin aviso.
package stockminimums

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/history"
	"app/inventory"
	"app/models"
	"app/policies"
)

type Minimums struct {
	Store int64 `json:"store"`
	Spa   int64 `json:"spa"`
}

func (f *Minimums) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Store, rule.Between(0, inventory.MaxQuantity)),
		rule.Field(&f.Spa, rule.Between(0, inventory.MaxQuantity)),
	)
}

func Update(r *web.Request) *web.Response {
	variant, err := model.FromRoute[models.ProductVariant](r, "variant")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.CreateStockMovement()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Minimums]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &variant, db.Values{"min_store": form.Store, "min_spa": form.Spa}); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &variant, "Product variant minimums"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(variant)
}
