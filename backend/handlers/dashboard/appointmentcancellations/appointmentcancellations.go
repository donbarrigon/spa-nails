// Package appointmentcancellations es cancelar como personal, a cualquier
// hora y sin solicitud: se avisa al cliente y a los encargados.
package appointmentcancellations

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/booking"
	"app/models"
	"app/policies"
)

type Cancellation struct {
	ItemIDs []models.ID `json:"item_ids"`
	Reason  string      `json:"reason"`
	// Gift es el código de descuento personal para el próximo servicio que
	// el encargado le regala al cliente; nil = sin regalo.
	Gift *Gift `json:"gift"`
}

type Gift struct {
	Kind  models.DiscountKind `json:"kind"`
	Value int64               `json:"value"`
	// Days es cuántos días sirve.
	Days int `json:"days"`
}

func (f *Gift) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.KindPercent, models.KindAmount)),
		rule.Field(&f.Value, rule.Required, rule.Min(1), rule.Max(100_000_000),
			rule.When(f.Kind == models.KindPercent, rule.Max(100))),
		rule.Field(&f.Days, rule.Required, rule.Between(1, 365)),
	)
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

		var gift []string
		if form.Gift != nil && appointment.UserID != nil {
			code, err := billing.GiveCompensation(ctx, *appointment.UserID, billing.Compensation{
				Kind: form.Gift.Kind, Value: form.Gift.Value, Days: form.Gift.Days,
			}, fmt.Sprintf("Cancelación de la cita #%d", appointment.ID))
			if err != nil {
				return err
			}
			gift = append(gift, fmt.Sprintf("Te regalamos el código %s: %s en tu próximo servicio, hasta el %s.",
				code.Code, billing.Describe(code.Kind, code.Value), booking.LongDay(*code.EndsAt)))
		}

		return booking.Cancel(ctx, &appointment, items, form.Reason, true, gift...)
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
