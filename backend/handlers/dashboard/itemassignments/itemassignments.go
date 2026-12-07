// Package itemassignments reasigna un ítem de una cita a otra manicurista
// o a otra hora: así se arregla un rechazo o un bloqueo sin tocar el resto
// de la cita. Lo hace el encargado, como personal: el ítem queda
// confirmado y solo se cuida que la manicurista no tenga otra cita a esa
// hora.
package itemassignments

import (
	"context"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/policies"
)

// movable son los estados de un ítem que todavía se puede mover.
var movable = []models.ItemStatus{models.StatusPending, models.StatusConfirmed, models.StatusRejected}

type Assignment struct {
	EmployeeID models.ID `json:"employee_id"`
	// StartsAt es la nueva hora; sin ella se queda la de antes.
	StartsAt *time.Time `json:"starts_at"`
}

func (f *Assignment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.EmployeeID, rule.Required))
}

// Update mueve el ítem y responde la cita completa. 409 si el ítem ya
// empezó o la manicurista está ocupada.
func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.AppointmentItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReassignItem(&item)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Assignment]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(movable, item.Status) {
		return web.Fail(web.Errorf(http.StatusConflict, "Esta cita ya empezó o terminó: no se puede reasignar."))
	}

	starts := item.StartsAt
	if form.StartsAt != nil {
		starts = *form.StartsAt
	}
	extraIDs := make([]int64, len(item.Extras.V))
	for i, extra := range item.Extras.V {
		extraIDs[i] = int64(extra.ExtraID)
	}
	employeeID := int64(form.EmployeeID)
	need := booking.Need{
		Person:     item.PersonName,
		ServiceID:  item.ServiceID,
		ExtraIDs:   extraIDs,
		EmployeeID: &employeeID,
		Duration:   item.EndsAt.Sub(item.StartsAt),
	}

	var appointment models.Appointment
	err = db.Transaction(r, func(ctx context.Context) error {
		employees, err := booking.Employees().LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(employees, func(e models.User) bool { return e.ID == employeeID })
		if i < 0 || !booking.CanDo(&employees[i], need.ServiceID, need.ExtraIDs) {
			var invalid validation.Errors
			invalid.Add("employee_id", "Esta manicurista no hace este servicio con esos extras.")
			return &web.InputError{Fields: invalid}
		}
		agenda, err := booking.Load(ctx, date.Of(starts.In(booking.Location)), true, item.ID)
		if err != nil {
			return err
		}
		placements, ok := agenda.Plan(starts, []booking.Need{need})
		if !ok {
			return web.Errorf(http.StatusConflict, "%s ya tiene otra cita a esa hora.", employees[i].Name)
		}

		err = model.Update(ctx, &item, db.Values{
			"employee_id":   employeeID,
			"employee_name": employees[i].Name,
			"starts_at":     placements[0].StartsAt,
			"ends_at":       placements[0].EndsAt,
			"status":        models.StatusConfirmed,
			"status_reason": nil,
		})
		if err != nil {
			return err
		}
		appointment, err = booking.Appointments().Find(ctx, item.AppointmentID)
		if err != nil {
			return err
		}

		if err := booking.Refresh(ctx, &appointment, "Appointment item reassign"); err != nil {
			return err
		}
		for _, updated := range appointment.Items {
			if updated.ID != item.ID {
				continue
			}
			if updated.EmployeeID != models.CurrentUser(r).ID {
				if err := booking.NotifyAssigned(ctx, &appointment, updated); err != nil {
					return err
				}
			}

			return booking.NotifyItemStatus(ctx, &appointment, updated)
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
