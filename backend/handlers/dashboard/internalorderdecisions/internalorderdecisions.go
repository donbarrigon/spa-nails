// Package internalorderdecisions aprueba un pedido interno, con las
// cantidades que decida el encargado, o lo rechaza.
package internalorderdecisions

import (
	"strings"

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

// Decision: las líneas que no vengan quedan en cero; sin ninguna cantidad,
// el pedido se rechaza y hay que decir por qué.
type Decision struct {
	Approve bool   `json:"approve"`
	Note    string `json:"note"`
	Lines   []Line `json:"lines"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rule.When(!f.Approve, rule.Required.Message("Di por qué se rechaza.")), rule.Max(1000)),
		rule.Field(&f.Lines, rule.When(f.Approve, rule.Required), rule.Max(100)),
	)
}

type Line struct {
	VariantID models.ID `json:"variant_id"`
	Quantity  int64     `json:"quantity"`
}

func (l *Line) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.VariantID, rule.Required),
		rule.Field(&l.Quantity, rule.Between(0, inventory.MaxQuantity)),
	)
}

func Update(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.InternalOrder](r, "internal_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInternalOrder()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	approved, total := []supply.Quantity{}, int64(0)
	if form.Approve {
		for _, line := range form.Lines {
			approved = append(approved, supply.Quantity(line))
			total += line.Quantity
		}
		if total == 0 {
			return web.Invalid("lines", "Aprueba al menos un producto, o rechaza el pedido.")
		}
	}
	order, err = supply.Decide(r, order.ID, approved, strings.TrimSpace(form.Note))
	if err != nil {
		return web.Fail(err)
	}

	return internalorders.Respond(r, order, web.JSON)
}
