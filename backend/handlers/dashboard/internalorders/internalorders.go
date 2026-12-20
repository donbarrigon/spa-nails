// Package internalorders son los pedidos internos: lo que el spa le pide a
// la tienda. Aprobar, entregar y devolver son otros recursos.
package internalorders

import (
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/inventory"
	"app/models"
	"app/policies"
	"app/supply"
)

type Order struct {
	Note  string `json:"note"`
	Lines []Line `json:"lines"`
}

func (f *Order) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rule.Max(1000)),
		rule.Field(&f.Lines, rule.Required, rule.Max(100)),
	)
}

type Line struct {
	VariantID models.ID `json:"variant_id"`
	Quantity  int64     `json:"quantity"`
}

func (l *Line) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.VariantID, rule.Required),
		rule.Field(&l.Quantity, rule.Between(1, inventory.MaxQuantity).Message("Escribe la cantidad.")),
	)
}

// Index son los últimos 200 pedidos, los más nuevos primero: todos para
// quien los ve todos; si no, los propios.
func Index(r *web.Request) *web.Response {
	all := auth.Authorize(r, policies.ViewAnyInternalOrder()) == nil
	query := model.Query[models.InternalOrder]().OrderByDesc("id").Limit(200)
	if !all {
		if err := auth.Authorize(r, policies.CreateInternalOrder()); err != nil {
			return web.Fail(err)
		}
		query = query.WhereEq("requested_by", models.CurrentUser(r).ID)
	}
	orders, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := supply.OrderViews(r, all, orders...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views)
}

// Store hace un pedido y avisa a los encargados. Responde 201.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateInternalOrder()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Order]()
	if err != nil {
		return web.Fail(err)
	}
	wanted, seen := []supply.Quantity{}, map[models.ID]bool{}
	for i, line := range form.Lines {
		if seen[line.VariantID] {
			return web.Invalid(fmt.Sprintf("lines.%d.variant_id", i), "Este producto está repetido.")
		}
		seen[line.VariantID] = true
		wanted = append(wanted, supply.Quantity(line))
	}
	order, err := supply.Request(r, models.CurrentUser(r), strings.TrimSpace(form.Note), wanted)
	if err != nil {
		return web.Fail(err)
	}

	return Respond(r, order, web.Created)
}

// Destroy cancela un pedido que no se ha entregado: va a la papelera.
// Responde 204.
func Destroy(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.InternalOrder](r, "internal_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteInternalOrder(&order)); err != nil {
		return web.Fail(err)
	}
	if err := supply.Cancel(r, order.ID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Respond responde order como lo ve el usuario de la sesión.
func Respond(r *web.Request, order models.InternalOrder, with func(any) *web.Response) *web.Response {
	views, err := supply.OrderViews(r, auth.Authorize(r, policies.ViewAnyInternalOrder()) == nil, order)
	if err != nil {
		return web.Fail(err)
	}

	return with(views[0])
}
