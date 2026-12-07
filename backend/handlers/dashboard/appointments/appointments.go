// Package appointments es la agenda en el dashboard: las citas de un día y
// agendar como personal. El encargado ve las de todos; una manicurista, las
// que tienen algún ítem suyo.
package appointments

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/catalog"
	"app/models"
	"app/policies"
	"app/rules"
)

// Filters son el día (por defecto hoy) y, opcional, una manicurista.
type Filters struct {
	Date       *date.Date `json:"date"`
	EmployeeID *models.ID `json:"employee_id"`
}

// Index son las citas que empiezan el día pedido, por hora.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAgenda()); err != nil {
		return web.Fail(err)
	}
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	day := date.TodayIn(r, booking.Location)
	if filters.Date != nil {
		day = *filters.Date
	}
	start := day.In(booking.Location)

	query := booking.Appointments().
		WhereGe("starts_at", start).
		WhereLt("starts_at", start.AddDate(0, 0, 1)).
		OrderBy("starts_at")
	seesAll, err := auth.Can(r, policies.ViewAnyAppointment())
	if err != nil {
		return web.Fail(err)
	}
	employeeID := filters.EmployeeID
	if !seesAll {
		employeeID = new(models.ID(models.CurrentUser(r).ID))
	}
	if employeeID != nil {
		query = query.WhereIn("id", db.Table("appointment_items").Select("appointment_id").
			WhereEq("employee_id", int64(*employeeID)))
	}
	all, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := booking.Views(r, all)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views)
}

func Show(r *web.Request) *web.Response {
	appointment, err := booking.Appointments().FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewAppointment(&appointment)); err != nil {
		return web.Fail(err)
	}
	views, err := booking.Views(r, []models.Appointment{appointment})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views[0])
}

// StaffAppointment es una cita que agenda el personal: para un cliente
// registrado (UserID) o para uno sin cuenta, con nombre y teléfono.
type StaffAppointment struct {
	UserID        *models.ID     `json:"user_id"`
	CustomerName  string         `json:"customer_name"`
	CustomerPhone string         `json:"customer_phone"`
	StartsAt      time.Time      `json:"starts_at"`
	Notes         string         `json:"notes"`
	Items         []booking.Item `json:"items"`
}

func (f *StaffAppointment) Rules() validation.Rules {
	guest := f.UserID == nil
	return validation.For(f,
		rule.Field(&f.CustomerName, rule.When(guest, rule.Required), rule.Max(120)),
		rule.Field(&f.CustomerPhone, rule.When(guest, rule.Required, rules.Phone{})),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.Notes, rule.Max(500)),
		rule.Field(&f.Items, rule.Required, rule.Max(booking.MaxItems)),
	)
}

// Store agenda como personal: entra confirmada, aunque sea fuera de
// horario, un día cerrado o sobre un bloqueo; solo choca con otras citas.
// Responde 201, o 409 si alguna manicurista ya está ocupada.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateAppointment()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StaffAppointment]()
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

	b := booking.Booking{
		Source:   models.SourceStaff,
		Notes:    form.Notes,
		StartsAt: form.StartsAt,
		Lines:    lines,
	}
	if form.UserID != nil {
		customer, err := model.Find[models.User](r, int64(*form.UserID))
		if db.IsNotFound(err) {
			return web.Invalid("user_id", "Este cliente ya no existe.")
		}
		if err != nil {
			return web.Fail(err)
		}
		b.UserID, b.CustomerName, b.CustomerPhone = &customer.ID, customer.Name, &customer.Phone
	} else {
		phone := rules.NormalizePhone(form.CustomerPhone)
		b.CustomerName, b.CustomerPhone = catalog.Squish(form.CustomerName), &phone
	}

	appointment, err := booking.Book(r, b)
	if err != nil {
		return web.Fail(err)
	}
	if err := booking.NotifyBookedByStaff(r, &appointment, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}
	views, err := booking.Views(r, []models.Appointment{appointment})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(views[0])
}
