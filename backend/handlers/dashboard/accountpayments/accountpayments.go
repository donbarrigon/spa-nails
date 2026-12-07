// Package accountpayments registra un pago en el local: en efectivo, o con
// el saldo a favor del cliente. Lo hace quien atiende la cita o el
// encargado.
package accountpayments

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
	"app/policies"
)

type Payment struct {
	Method models.PaymentMethod `json:"method"`
	// Amount en pesos; 0 = todo lo que falta.
	Amount int64 `json:"amount"`
}

func (f *Payment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rule.Required, rule.In(models.PayCash, models.PayBalance)),
		rule.Field(&f.Amount, rule.Min(0)),
	)
}

// Store registra el pago. Responde la cuenta.
func Store(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.RecordAccountPayment)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Payment]()
	if err != nil {
		return web.Fail(err)
	}
	amount := form.Amount
	if amount == 0 {
		amount = account.Due()
	}
	err = db.Transaction(r, func(ctx context.Context) error { return billing.Pay(ctx, &account, form.Method, amount) })
	if err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
