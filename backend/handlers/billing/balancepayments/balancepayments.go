// Package balancepayments paga una cuenta con el saldo a favor del titular.
package balancepayments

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
	// Amount en pesos; 0 = todo lo que alcance del saldo.
	Amount int64 `json:"amount"`
}

func (f *Payment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Min(0)))
}

// Store paga con el saldo a favor. Responde la cuenta.
func Store(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.PayOwn)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Payment]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		amount := form.Amount
		if amount == 0 {
			balance, err := billing.LockBalance(ctx, *account.UserID)
			if err != nil {
				return err
			}
			amount = min(balance, account.Due())
		}

		return billing.Pay(ctx, &account, models.PayBalance, amount, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
