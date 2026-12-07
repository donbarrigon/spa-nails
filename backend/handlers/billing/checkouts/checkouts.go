// Package checkouts empieza el pago en línea de una cuenta con Wompi:
// responde el enlace al Web Checkout. El pago se aprueba cuando Wompi avisa
// al webhook.
package checkouts

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
	"app/policies"
	"app/services"
	"app/wompi"
)

type Checkout struct {
	URL string `json:"url"`
}

// Store deja un pago en línea pendiente por lo que falta y responde
// {"url": ...}. 409 si el pago en línea no está configurado.
func Store(r *web.Request) *web.Response {
	client := services.From(r).Wompi
	if !client.Enabled() {
		return web.Fail(web.Errorf(http.StatusConflict, "El pago en línea todavía no está disponible. Paga en el local."))
	}
	account, _, err := billing.FromRoute(r, policies.PayOwn)
	if err != nil {
		return web.Fail(err)
	}

	var payment models.AccountPayment
	err = db.Transaction(r, func(ctx context.Context) error {
		payment, err = billing.StartOnline(ctx, &account)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	return web.JSON(Checkout{URL: client.CheckoutURL(wompi.Checkout{
		Reference:   *payment.Reference,
		Pesos:       payment.Amount,
		RedirectURL: urls.To(r, "/accounts/"+strconv.FormatInt(account.ID, 10)+"?payment=return"),
		Email:       user.Email,
		FullName:    user.Name,
	})})
}
