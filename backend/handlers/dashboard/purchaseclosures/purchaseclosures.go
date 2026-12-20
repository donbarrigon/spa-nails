// Package purchaseclosures termina el ingreso de una compra, que entra al
// inventario, y la reabre (solo el admin).
package purchaseclosures

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/dashboard/purchases"
	"app/models"
	"app/policies"
	"app/purchasing"
)

func Store(r *web.Request) *web.Response {
	purchase, err := model.FromRoute[models.Purchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.EditPurchase(&purchase)); err != nil {
		return web.Fail(err)
	}
	purchase, err = purchasing.Close(r, purchase.ID)

	return purchases.Respond(r, purchase, err, web.JSON)
}

func Destroy(r *web.Request) *web.Response {
	purchase, err := model.FromRoute[models.Purchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReopenPurchase()); err != nil {
		return web.Fail(err)
	}
	purchase, err = purchasing.Reopen(r, purchase.ID, models.CurrentUser(r).ID)

	return purchases.Respond(r, purchase, err, web.JSON)
}
