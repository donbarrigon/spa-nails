// Package appointmentcancellations es cancelar como personal, a cualquier
// hora y sin solicitud: se avisa al cliente y a los encargados.
package appointmentcancellations

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/policies"
)

type Cancellation struct {
	ItemIDs []models.ID `json:"item_ids"`
	Reason  string      `json:"reason"`
}

func (f *Cancellation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ItemIDs, rule.Max(booking.MaxItems), rule.Each(rule.Distinct)),
		rule.Field(&f.Reason, rule.Max(500)),
	)
}

// Store cancela los ítems y responde la cita.
func Store(r *web.Request) *web.Response {
	appointment, err := booking.Appointments().FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.CancelAppointment(&appointment)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Cancellation]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		items, err := booking.Scope(&appointment, form.ItemIDs)
		if err != nil {
			return err
		}

		return booking.Cancel(ctx, &appointment, items, form.Reason, true)
	})
	if err != nil {
		return web.Fail(err)
	}
	views, err := booking.Views(r, []models.Appointment{appointment})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views[0])
}
