// Package purchaseholders pasa a quien lo pide el ingreso que otra persona
// dejó abierto, para continuarlo.
package purchaseholders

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
	if err := auth.Authorize(r, policies.TakePurchase()); err != nil {
		return web.Fail(err)
	}
	purchase, err = purchasing.Take(r, purchase.ID, models.CurrentUser(r).ID)

	return purchases.Respond(r, purchase, err, web.JSON)
}
