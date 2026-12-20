// Package internalorderdeliveries entrega un pedido interno aprobado: sale
// de la tienda y entra al spa.
package internalorderdeliveries

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/dashboard/internalorders"
	"app/models"
	"app/policies"
	"app/supply"
)

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.InternalOrder](r, "internal_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInternalOrder()); err != nil {
		return web.Fail(err)
	}
	if order, err = supply.Deliver(r, order.ID); err != nil {
		return web.Fail(err)
	}

	return internalorders.Respond(r, order, web.JSON)
}
