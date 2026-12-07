// Package cancellations es cancelar una cita como cliente: dentro del plazo
// se cancela al momento; fuera de plazo queda una solicitud para el
// personal.
package cancellations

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

// Cancellation son los ítems (vacío = toda la cita) y el motivo, que se
// pide fuera de plazo.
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

// Store cancela o pide cancelar y responde la cita.
func Store(r *web.Request) *web.Response {
	appointment, err := booking.Appointments().FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ChangeAppointment(&appointment)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Cancellation]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := booking.LoadSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		items, err := booking.Scope(&appointment, form.ItemIDs)
		if err != nil {
			return err
		}
		if booking.InWindow(ctx, settings, items) {
			return booking.Cancel(ctx, &appointment, items, form.Reason, false)
		}
		if form.Reason == "" {
			return booking.InvalidField("reason", "Cuéntanos por qué cancelas: ya pasó el plazo para hacerlo sola.")
		}
		_, err = booking.Request(ctx, &appointment, models.RequestCancel, items, form.Reason, nil)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(booking.NewView(appointment, settings))
}
