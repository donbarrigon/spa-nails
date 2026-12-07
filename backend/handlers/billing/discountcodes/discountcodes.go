// Package discountcodes pone o quita el código de descuento de una cuenta:
// el titular, o el encargado por él. Código y promoción no se combinan.
package discountcodes

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/policies"
)

type Code struct {
	Code string `json:"code"`
}

func (f *Code) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(30)))
}

// Store aplica el código. Responde la cuenta.
func Store(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.ApplyAccountCode)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error { return billing.ApplyCode(ctx, &account, form.Code) })
	if err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}

// Destroy quita el código. Responde la cuenta.
func Destroy(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.ApplyAccountCode)
	if err != nil {
		return web.Fail(err)
	}
	if err := db.Transaction(r, func(ctx context.Context) error { return billing.RemoveCode(ctx, &account) }); err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
