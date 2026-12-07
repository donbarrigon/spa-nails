// Package appointmentrequests resuelve las solicitudes de cancelar o
// reprogramar fuera de plazo: aprobar (con recargo, o con el nuevo
// horario) o rechazar. Lo hace la manicurista de la cita o el encargado.
package appointmentrequests

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/policies"
)

type Decision struct {
	Status models.RequestStatus `json:"status"`
	Note   string               `json:"note"`
	// Surcharge es el recargo por cancelar tarde, en pesos.
	Surcharge int64 `json:"surcharge"`
	// StartsAt es el nuevo horario al aprobar una reprogramación.
	StartsAt *time.Time `json:"starts_at"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.RequestApproved, models.RequestRejected)),
		rule.Field(&f.Note, rule.Max(500)),
		rule.Field(&f.Surcharge, rule.Min(0)),
	)
}

// Update resuelve la solicitud y responde la cita.
func Update(r *web.Request) *web.Response {
	request, err := model.FromRoute[models.AppointmentRequest](r, "appointment_request")
	if err != nil {
		return web.Fail(err)
	}
	appointment, err := booking.Appointments().Find(r, request.AppointmentID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DecideRequest(&appointment, &request)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		return booking.Decide(ctx, &appointment, &request, booking.Decision{
			Approve:   form.Status == models.RequestApproved,
			Note:      form.Note,
			Surcharge: form.Surcharge,
			StartsAt:  form.StartsAt,
		})
	})
	if err != nil {
		return web.Fail(err)
	}
	fresh, err := booking.Appointments().Find(r, appointment.ID)
	if err != nil {
		return web.Fail(err)
	}
	views, err := booking.Views(r, []models.Appointment{fresh})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views[0])
}
