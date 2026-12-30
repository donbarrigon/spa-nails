// Package paymentreceipts es la imagen de un pago por transferencia o
// tarjeta. Va al disco privado: solo la ven el titular y el personal que ve
// la cuenta.
package paymentreceipts

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
	"app/policies"
)

// Show responde la imagen.
func Show(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.ViewAccount)
	if err != nil {
		return web.Fail(err)
	}
	payment, err := model.FromRoute[models.AccountPayment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	if payment.AccountID != account.ID || payment.Receipt == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.Use("local"), payment.Receipt.V.Path)
}
