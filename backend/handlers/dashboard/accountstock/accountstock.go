// Package accountstock saca de la tienda lo que faltó al pagar en línea una
// cuenta con productos, cuando ya llegó.
package accountstock

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/billing"
	"app/policies"
)

// Store saca lo que haya. Responde la cuenta.
func Store(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.EditAccount)
	if err != nil {
		return web.Fail(err)
	}
	if err := db.Transaction(r, func(ctx context.Context) error { return billing.TakeMissing(ctx, &account) }); err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
