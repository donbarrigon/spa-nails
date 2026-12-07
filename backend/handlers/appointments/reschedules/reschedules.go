// Package reschedules es reprogramar una cita como cliente: dentro del
// plazo elige otro horario libre y el anterior se libera en el mismo paso;
// fuera de plazo envía una solicitud con el horario que prefiere.
package reschedules

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/policies"
)

// Reschedule son los ítems (vacío = toda la cita) y el nuevo horario. Fuera
// de plazo StartsAt es solo el preferido y el motivo es obligatorio.
type Reschedule struct {
	ItemIDs  []models.ID `json:"item_ids"`
	StartsAt *time.Time  `json:"starts_at"`
	Reason   string      `json:"reason"`
}

func (f *Reschedule) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ItemIDs, rule.Max(booking.MaxItems), rule.Each(rule.Distinct)),
		rule.Field(&f.Reason, rule.Max(500)),
	)
}

// Store mueve o pide mover la cita y la responde.
func Store(r *web.Request) *web.Response {
	appointment, err := booking.Appointments().FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ChangeAppointment(&appointment)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Reschedule]()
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
			if form.StartsAt == nil {
				return booking.InvalidField("starts_at", "Elige el nuevo horario.")
			}
			return booking.Reschedule(ctx, &appointment, items, *form.StartsAt, false)
		}
		if form.Reason == "" {
			return booking.InvalidField("reason", "Cuéntanos por qué la mueves: ya pasó el plazo para hacerlo sola.")
		}
		_, err = booking.Request(ctx, &appointment, models.RequestReschedule, items, form.Reason, form.StartsAt)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(booking.NewView(appointment, settings))
}
