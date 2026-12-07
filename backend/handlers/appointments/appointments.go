// Package appointments son las citas del cliente: reservar, "Mis citas" y
// el detalle de una. Responde la página, o JSON a la API.
package appointments

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/catalog"
	"app/models"
	"app/policies"
	"app/ui"
)

// NewAppointment es la reserva: el horario elegido entre los que da la
// agenda y los ítems, en el mismo orden con que se pidieron los horarios.
type NewAppointment struct {
	StartsAt time.Time      `json:"starts_at"`
	Notes    string         `json:"notes"`
	Items    []booking.Item `json:"items"`
	// PaymentMethod es cómo piensa pagar: cash, online o vacío (después).
	PaymentMethod string `json:"payment_method"`
}

func (f *NewAppointment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.Notes, rule.Max(500)),
		rule.Field(&f.Items, rule.Required, rule.Max(booking.MaxItems)),
		rule.Field(&f.PaymentMethod, rule.When(f.PaymentMethod != "", rule.In(models.PayCash, models.PayOnline))),
	)
}

// Index son las citas del usuario: las próximas primero, por hora, y
// después las pasadas, de la más reciente a la más vieja.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	all, err := booking.Appointments().WhereEq("user_id", user.ID).OrderByDesc("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := booking.Views(r, all)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(views)
	}

	return web.View("appointments.index", NewIndexPage(r, views))
}

// Create es la página para reservar. ?service= deja elegido ese servicio.
func Create(r *web.Request) *web.Response {
	var query struct {
		Service string `json:"service"`
	}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	services, err := catalog.Published().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := booking.LoadSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("appointments.create", NewCreatePage(r, services, query.Service, settings))
}

// Store reserva para el usuario: la cita queda pendiente de confirmar y ya
// ocupa el horario. Responde 201, o 409 si el horario se ocupó.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.BookAppointment()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewAppointment]()
	if err != nil {
		return web.Fail(err)
	}
	lines, invalid, err := booking.Lines(r, form.Items)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	user := models.CurrentUser(r)
	appointment, err := booking.Book(r, booking.Booking{
		UserID:        &user.ID,
		CustomerName:  user.Name,
		CustomerPhone: &user.Phone,
		Source:        models.SourceCustomer,
		Notes:         form.Notes,
		PaymentMethod: booking.PaymentMethodOf(form.PaymentMethod),
		StartsAt:      form.StartsAt,
		Lines:         lines,
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := booking.NotifyRequested(r, &appointment); err != nil {
		return web.Fail(err)
	}
	settings, err := booking.LoadSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(booking.NewView(appointment, settings))
}

// Show es el detalle de una cita del usuario.
func Show(r *web.Request) *web.Response {
	appointment, err := booking.Appointments().FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewAppointment(&appointment)); err != nil {
		return web.Fail(err)
	}
	settings, err := booking.LoadSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	view := booking.NewView(appointment, settings)
	if r.ExpectsJSON() {
		return web.JSON(view)
	}

	return web.View("appointments.show", ShowPage{
		Page:        ui.NewPage(r, "Tu cita", ui.SectionAppointments),
		Appointment: NewCard(view, date.Now(r)),
	})
}
