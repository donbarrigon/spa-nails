// Package customerrefunds registra que el encargado devolvió saldo a favor
// fuera de la app (efectivo, transferencia, Nequi o reverso en Wompi).
package customerrefunds

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/catalog"
	"app/handlers/billing/balance"
	"app/models"
	"app/policies"
)

type Refund struct {
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

func (f *Refund) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.Note, rule.Required, rule.Max(300)),
	)
}

// Store registra la devolución. Responde el saldo.
func Store(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.User](r, "customer")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateAccount()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Refund]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		_, err := billing.Refund(ctx, customer.ID, form.Amount, catalog.Squish(form.Note))
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return balance.Of(r, customer.ID)
}
