// Package accountlines son los conceptos adicionales y descuentos que el
// encargado agrega a una cuenta con precio libre y motivo obligatorio.
package accountlines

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
	"app/models"
	"app/policies"
)

type Line struct {
	// Kind es charge (cargo) o discount (descuento).
	Kind        string `json:"kind"`
	Description string `json:"description"`
	// Amount en pesos, siempre positivo.
	Amount int64  `json:"amount"`
	Reason string `json:"reason"`
}

func (f *Line) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("charge", "discount")),
		rule.Field(&f.Description, rule.Required, rule.Max(160)),
		rule.Field(&f.Amount, rule.Required, rule.Min(1), rule.Max(100_000_000)),
		rule.Field(&f.Reason, rule.Required, rule.Max(300)),
	)
}

// Store agrega la línea. Responde la cuenta.
func Store(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.EditAccount)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Line]()
	if err != nil {
		return web.Fail(err)
	}
	line := billing.Line{
		Kind: models.LineManual, Description: catalog.Squish(form.Description), Amount: form.Amount,
		Reason: catalog.Squish(form.Reason),
	}
	if form.Kind == "discount" {
		line.Kind, line.Amount = models.LineDiscount, -form.Amount
	}
	if err := db.Transaction(r, func(ctx context.Context) error { return billing.AddLine(ctx, &account, line) }); err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}

// Destroy quita una línea agregada a mano. Responde la cuenta.
func Destroy(r *web.Request) *web.Response {
	line, err := model.FromRoute[models.AccountLine](r, "account_line")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateAccount()); err != nil {
		return web.Fail(err)
	}
	account, err := billing.Accounts().Find(r, line.AccountID)
	if err != nil {
		return web.Fail(err)
	}
	if err := db.Transaction(r, func(ctx context.Context) error { return billing.RemoveLine(ctx, &account, &line) }); err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
