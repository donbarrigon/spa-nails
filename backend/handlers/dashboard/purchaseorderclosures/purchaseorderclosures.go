// Package purchaseorderclosures deja de esperar lo que falta de una orden, o
// la vuelve a abrir.
package purchaseorderclosures

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/history"
	"app/models"
	"app/policies"
	"app/purchasing"
)

func Store(r *web.Request) *web.Response { return set(r, date.Now(r), "Purchase order close") }

func Destroy(r *web.Request) *web.Response { return set(r, nil, "Purchase order reopen") }

func set(r *web.Request, at any, description string) *web.Response {
	order, err := model.FromRoute[models.PurchaseOrder](r, "purchase_order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdatePurchaseOrder(&order)); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &order, db.Values{"closed_at": at}); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &order, description); err != nil {
		return web.Fail(err)
	}
	views, err := purchasing.OrderViews(r, order)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views[0])
}
