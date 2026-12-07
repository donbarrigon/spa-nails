// Package appointmentaccounts abre la cuenta de una cita desde la agenda:
// la genera si todavía no existe.
package appointmentaccounts

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/billing"
	"app/booking"
	"app/models"
	"app/policies"
)

// Store responde la cuenta de la cita.
func Store(r *web.Request) *web.Response {
	appointment, err := booking.Appointments().FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.RecordPayment(&appointment)); err != nil {
		return web.Fail(err)
	}
	var account models.Account
	err = db.Transaction(r, func(ctx context.Context) error {
		account, err = billing.Ensure(ctx, &appointment)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
