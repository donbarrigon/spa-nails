// Package stockmovements son los movimientos de inventario de una variante:
// verlos y ajustar a mano (conteo, daño o pérdida).
package stockmovements

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/inventory"
	"app/models"
	"app/policies"
)

// Adjustment: en count, Quantity es lo que se contó; en damage y loss, lo
// que sale.
type Adjustment struct {
	Location models.StockLocation `json:"location"`
	Kind     models.StockKind     `json:"kind"`
	Quantity int64                `json:"quantity"`
	Reason   string               `json:"reason"`
}

func (f *Adjustment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Location, rule.Required, rule.In(models.StockStore, models.StockSpa)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.StockCount, models.StockDamage, models.StockLoss)),
		rule.Field(&f.Quantity, rule.Between(0, inventory.MaxQuantity),
			rule.When(f.Kind != models.StockCount, rule.Min(1))),
		rule.Field(&f.Reason, rule.Required, rule.Max(300)),
	)
}

// Movement agrega quién lo hizo.
type Movement struct {
	models.StockMovement
	CreatedByName string `json:"created_by_name"`
}

// Index son los últimos 100 movimientos de la variante.
func Index(r *web.Request) *web.Response {
	variant, err := model.FromRoute[models.ProductVariant](r, "variant")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewAnyStockMovement()); err != nil {
		return web.Fail(err)
	}
	movements, err := model.Query[models.StockMovement]().WhereEq("variant_id", variant.ID).OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	names := map[int64]string{}
	ids := []int64{}
	for _, m := range movements {
		if m.CreatedBy != nil {
			ids = append(ids, *m.CreatedBy)
		}
	}
	if len(ids) > 0 {
		users, err := model.Query[models.User]().WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, user := range users {
			names[user.ID] = user.Name
		}
	}
	views := []Movement{}
	for _, m := range movements {
		view := Movement{StockMovement: m}
		if m.CreatedBy != nil {
			view.CreatedByName = names[*m.CreatedBy]
		}
		views = append(views, view)
	}

	return web.JSON(views)
}

// Store ajusta las existencias a mano. Responde la variante.
func Store(r *web.Request) *web.Response {
	variant, err := model.FromRoute[models.ProductVariant](r, "variant")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.CreateStockMovement()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Adjustment]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		if variant, err = inventory.Lock(ctx, variant.ID); err != nil {
			return err
		}
		quantity := -form.Quantity
		if form.Kind == models.StockCount {
			quantity = form.Quantity - inventory.Stock(&variant, form.Location)
		}

		return inventory.Move(ctx, &variant, models.StockMovement{
			Location: form.Location, Kind: form.Kind, Quantity: quantity, UnitCost: variant.AverageCost,
			Reason: catalog.Squish(form.Reason),
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(variant)
}
