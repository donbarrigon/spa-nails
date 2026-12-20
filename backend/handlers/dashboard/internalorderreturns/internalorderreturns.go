// Package internalorderreturns devuelve a la tienda lo que el spa no abrió
// de un pedido interno.
package internalorderreturns

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/dashboard/internalorders"
	"app/inventory"
	"app/models"
	"app/policies"
	"app/supply"
)

type Return struct {
	VariantID models.ID `json:"variant_id"`
	Quantity  int64     `json:"quantity"`
}

func (f *Return) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.VariantID, rule.Required),
		rule.Field(&f.Quantity, rule.Between(1, inventory.MaxQuantity).Message("Escribe la cantidad.")),
	)
}

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.InternalOrder](r, "internal_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInternalOrder()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Return]()
	if err != nil {
		return web.Fail(err)
	}
	if order, err = supply.Return(r, order.ID, []supply.Quantity{supply.Quantity(form)}); err != nil {
		return web.Fail(err)
	}

	return internalorders.Respond(r, order, web.JSON)
}
