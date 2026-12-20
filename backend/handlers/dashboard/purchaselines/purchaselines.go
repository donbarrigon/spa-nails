// Package purchaselines son los productos de una factura de compra. Cada uno
// se guarda al agregarlo. Todas responden la compra completa.
package purchaselines

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/handlers/dashboard/purchases"
	"app/inventory"
	"app/models"
	"app/policies"
	"app/purchasing"
)

type NewLine struct {
	VariantID models.ID `json:"variant_id"`
	Quantity  int64     `json:"quantity"`
	UnitCost  int64     `json:"unit_cost"`
}

func (f *NewLine) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.VariantID, rule.Required),
		rule.Field(&f.Quantity, rule.Between(1, inventory.MaxQuantity).Message("Escribe la cantidad.")),
		rule.Field(&f.UnitCost, rule.Between(0, catalog.MaxPrice).Message("El costo no es válido.")),
	)
}

type Line struct {
	Quantity int64 `json:"quantity"`
	UnitCost int64 `json:"unit_cost"`
}

func (f *Line) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Quantity, rule.Between(1, inventory.MaxQuantity).Message("Escribe la cantidad.")),
		rule.Field(&f.UnitCost, rule.Between(0, catalog.MaxPrice).Message("El costo no es válido.")),
	)
}

// Store agrega un producto, o suma a su línea si ya está. Responde 201.
func Store(r *web.Request) *web.Response {
	purchase, err := model.FromRoute[models.Purchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.EditPurchase(&purchase)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewLine]()
	if err != nil {
		return web.Fail(err)
	}
	purchase, err = purchasing.AddLine(r, purchase.ID, int64(form.VariantID), form.Quantity, form.UnitCost)

	return purchases.Respond(r, purchase, err, web.Created)
}

// Update deja la cantidad y el costo como vienen.
func Update(r *web.Request) *web.Response {
	line, err := fromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Line]()
	if err != nil {
		return web.Fail(err)
	}
	purchase, err := purchasing.SetLine(r, line, form.Quantity, form.UnitCost)

	return purchases.Respond(r, purchase, err, web.JSON)
}

// Destroy quita el producto de la compra.
func Destroy(r *web.Request) *web.Response {
	line, err := fromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	purchase, err := purchasing.RemoveLine(r, line)

	return purchases.Respond(r, purchase, err, web.JSON)
}

func fromRoute(r *web.Request) (models.PurchaseLine, error) {
	line, err := model.FromRoute[models.PurchaseLine](r, "purchase_line")
	if err != nil {
		return line, err
	}
	purchase, err := model.Find[models.Purchase](r, line.PurchaseID)
	if err != nil {
		return line, err
	}

	return line, auth.Authorize(r, policies.EditPurchase(&purchase))
}
