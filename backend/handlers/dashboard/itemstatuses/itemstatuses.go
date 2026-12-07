// Package itemstatuses cambia el estado de un ítem de una cita: la
// manicurista confirma o rechaza lo suyo, lo empieza y lo termina, o marca
// que la persona no llegó. El encargado puede hacerlo con cualquier ítem.
package itemstatuses

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/booking"
	"app/models"
	"app/policies"
)

// next son los estados a los que puede pasar cada uno. Cancelar es otro
// flujo (con plazo y solicitudes); reasignar un rechazado, otro
// (itemassignments).
var next = map[models.ItemStatus][]models.ItemStatus{
	models.StatusPending:    {models.StatusConfirmed, models.StatusRejected},
	models.StatusConfirmed:  {models.StatusInProgress, models.StatusNoShow},
	models.StatusInProgress: {models.StatusCompleted},
}

type Status struct {
	Status models.ItemStatus `json:"status"`
	// Reason es el motivo del rechazo; se le muestra al cliente.
	Reason string `json:"reason"`
}

func (f *Status) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(
			models.StatusConfirmed, models.StatusRejected, models.StatusInProgress, models.StatusCompleted,
			models.StatusNoShow,
		)),
		rule.Field(&f.Reason, rule.Max(300)),
	)
}

// Update pasa el ítem al estado pedido y responde la cita completa. 409 si
// el ítem no puede pasar a ese estado desde el que tiene.
func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.AppointmentItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateItemStatus(&item)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Status]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(next[item.Status], form.Status) {
		return web.Fail(web.Errorf(http.StatusConflict, "Esta cita está %s: no se puede marcar como %s.",
			lower(booking.StatusLabel(item.Status)), lower(booking.StatusLabel(form.Status))))
	}

	var appointment models.Appointment
	err = db.Transaction(r, func(ctx context.Context) error {
		values := db.Values{"status": form.Status, "status_reason": nil}
		if form.Status == models.StatusRejected && form.Reason != "" {
			values["status_reason"] = form.Reason
		}
		if err := model.Update(ctx, &item, values); err != nil {
			return err
		}
		appointment, err = booking.Appointments().Find(ctx, item.AppointmentID)
		if err != nil {
			return err
		}

		if err := booking.Refresh(ctx, &appointment, "Appointment item "+string(form.Status)); err != nil {
			return err
		}
		if form.Status == models.StatusCompleted {
			if _, err := billing.ItemClosed(ctx, &appointment); err != nil {
				return err
			}
		}
		for _, updated := range appointment.Items {
			if updated.ID == item.ID {
				return booking.NotifyItemStatus(ctx, &appointment, updated)
			}
		}

		return nil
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

func lower(s string) string {
	return strings.ToLower(s)
}
