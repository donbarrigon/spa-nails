// Package prepayments genera la cuenta de una cita antes del servicio, para
// que el titular la pague por adelantado.
package prepayments

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/billing"
	"app/booking"
	"app/models"
	"app/policies"
)

// Store responde la cuenta de la cita (la crea si no existe). 409 si la
// cita ya no tiene nada en pie.
func Store(r *web.Request) *web.Response {
	appointment, err := booking.Appointments().FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PrepayAppointment(&appointment)); err != nil {
		return web.Fail(err)
	}
	if appointment.Total() == 0 {
		return web.Fail(web.Errorf(http.StatusConflict, "Esta cita no tiene nada por pagar."))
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
