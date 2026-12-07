// Package customerbalances es el saldo a favor de un cliente, para el
// personal.
package customerbalances

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/billing/balance"
	"app/models"
	"app/policies"
)

// Show es el saldo y sus movimientos.
func Show(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.User](r, "customer")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewAnyAccount()); err != nil {
		return web.Fail(err)
	}

	return balance.Of(r, customer.ID)
}
