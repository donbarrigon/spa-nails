// Package accountproducts vende productos en una cuenta: la de una venta en
// el local o la de una cita. Salen del inventario de la tienda.
package accountproducts

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/inventory"
	"app/models"
	"app/policies"
)

type Sale struct {
	VariantID models.ID `json:"variant_id"`
	// Quantity 0 = 1.
	Quantity int `json:"quantity"`
}

func (f *Sale) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.VariantID, rule.Required),
		rule.Field(&f.Quantity, rule.Between(0, inventory.MaxQuantity).Message("La cantidad no es válida.")),
	)
}

// Store agrega el producto. Responde la cuenta.
func Store(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.SellOnAccount)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Sale]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		return billing.AddProduct(ctx, &account, int64(form.VariantID), max(form.Quantity, 1))
	})
	if err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
