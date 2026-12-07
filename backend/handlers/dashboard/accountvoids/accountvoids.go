// Package accountvoids anula una cuenta: deja de cobrarse y lo pagado en
// línea o con saldo pasa al saldo a favor del cliente.
package accountvoids

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/catalog"
	"app/policies"
)

type Void struct {
	Reason string `json:"reason"`
}

func (f *Void) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(300)))
}

// Store anula la cuenta. Responde la cuenta.
func Store(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.EditAccount)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Void]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		return billing.Void(ctx, &account, catalog.Squish(form.Reason))
	})
	if err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
