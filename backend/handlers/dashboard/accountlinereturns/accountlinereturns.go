// Package accountlinereturns es la revisión de un producto de una cuenta
// anulada: el encargado dice si volvió a la tienda o no.
package accountlinereturns

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
	"app/policies"
)

type Review struct {
	Returned bool `json:"returned"`
}

func (f *Review) Rules() validation.Rules { return validation.For(f, rule.Field(&f.Returned)) }

// Update guarda la revisión. Responde la cuenta.
func Update(r *web.Request) *web.Response {
	line, err := model.FromRoute[models.AccountLine](r, "account_line")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateAccount()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Review]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		account, err := model.Query[models.Account]().LockForUpdate().Find(ctx, line.AccountID)
		if err != nil {
			return err
		}

		return billing.ReviewReturn(ctx, &account, &line, form.Returned)
	})
	if err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, line.AccountID)
}
