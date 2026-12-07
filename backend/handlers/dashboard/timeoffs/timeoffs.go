// Package timeoffs son los bloqueos del personal (fuera de servicio), de
// horas o de días. Un bloqueo no borra las citas que se cruzan con él: las
// devuelve como conflictos para que el encargado las reasigne.
package timeoffs

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/history"
	"app/models"
	"app/policies"
	"app/trash"
)

type TimeOff struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Reason   string    `json:"reason"`
}

func (f *TimeOff) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required, rule.After(&f.StartsAt).Message("El fin debe ser después del inicio.")),
		rule.Field(&f.Reason, rule.Max(200)),
	)
}

// Saved es el bloqueo guardado y las citas suyas que quedan en conflicto.
type Saved struct {
	TimeOff   models.TimeOff           `json:"time_off"`
	Conflicts []models.AppointmentItem `json:"conflicts"`
}

// Index son los bloqueos del empleado que no han terminado, por inicio.
func Index(r *web.Request) *web.Response {
	employee, err := booking.Employees().FromRoute(r, "staff")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewAnyTimeOff(&employee)); err != nil {
		return web.Fail(err)
	}
	offs, err := model.Query[models.TimeOff]().
		WhereEq("user_id", employee.ID).
		WhereGt("ends_at", date.Now(r)).
		OrderBy("starts_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(offs)
}

// Store bloquea al empleado. Responde 201 con los conflictos.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateTimeOff()); err != nil {
		return web.Fail(err)
	}
	employee, err := booking.Employees().FromRoute(r, "staff")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TimeOff]()
	if err != nil {
		return web.Fail(err)
	}

	off := models.TimeOff{UserID: employee.ID}
	form.fill(&off)
	if err := model.Create(r, &off); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionCreate, &off, "Time off create"); err != nil {
		return web.Fail(err)
	}

	return saved(r, off, true)
}

func Update(r *web.Request) *web.Response {
	off, err := model.FromRoute[models.TimeOff](r, "time_off")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateTimeOff(&off)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TimeOff]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&off)
	if err := model.Save(r, &off); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &off, "Time off update"); err != nil {
		return web.Fail(err)
	}

	return saved(r, off, false)
}

// Destroy manda el bloqueo a la papelera. Responde 204.
func Destroy(r *web.Request) *web.Response {
	off, err := model.FromRoute[models.TimeOff](r, "time_off")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteTimeOff(&off)); err != nil {
		return web.Fail(err)
	}
	if err := trash.Send(r, &off, "Time off delete"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func (f *TimeOff) fill(off *models.TimeOff) {
	off.StartsAt = f.StartsAt
	off.EndsAt = f.EndsAt
	off.Reason = f.Reason
}

func saved(r *web.Request, off models.TimeOff, created bool) *web.Response {
	conflicts, err := model.Query[models.AppointmentItem]().
		WhereEq("employee_id", off.UserID).
		WhereIn("status", []string{string(models.StatusPending), string(models.StatusConfirmed)}).
		WhereLt("starts_at", off.EndsAt).
		WhereGt("ends_at", off.StartsAt).
		OrderBy("starts_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	body := Saved{TimeOff: off, Conflicts: conflicts}
	if created {
		return web.Created(body)
	}

	return web.JSON(body)
}
