package booking

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Query es lo que se pregunta a la agenda: un día y los ítems de la cita.
type Query struct {
	Date  date.Date `json:"date"`
	Items []Item    `json:"items"`
}

func (f *Query) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Items, rule.Required, rule.Max(MaxItems)),
	)
}

// Day son los horarios de un día para lo pedido. Closed dice que el local
// cierra ese día (con Closure, el motivo); el personal ve los horarios igual.
type Day struct {
	Date    date.Date  `json:"date"`
	Closed  bool       `json:"closed"`
	Closure *string    `json:"closure"`
	Slots   []SlotView `json:"slots"`
}

type SlotView struct {
	StartsAt time.Time       `json:"starts_at"`
	EndsAt   time.Time       `json:"ends_at"`
	Items    []PlacementView `json:"items"`
}

// PlacementView es quién hace cada ítem y cuándo, en el orden pedido.
type PlacementView struct {
	EmployeeID   models.ID `json:"employee_id"`
	EmployeeName string    `json:"employee_name"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
}

// Availability responde los horarios del día que encajan con query. Con
// bypass, como los ve el personal.
func Availability(r *web.Request, bypass bool) *web.Response {
	query, err := r.Validate[Query]()
	if err != nil {
		return web.Fail(err)
	}
	lines, invalid, err := Lines(r, query.Items)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	agenda, err := Load(r, query.Date, bypass)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(dayView(agenda, Needs(lines)))
}

// dayView son los horarios de la agenda en que encajan needs.
func dayView(agenda *Agenda, needs []Need) Day {
	day := Day{Date: agenda.Day, Slots: []SlotView{}}
	if agenda.Closure != nil {
		day.Closed = true
		day.Closure = &agenda.Closure.Name
	}
	for _, slot := range agenda.Slots(needs) {
		view := SlotView{StartsAt: slot.StartsAt.UTC(), EndsAt: slot.EndsAt.UTC()}
		for _, p := range slot.Placements {
			view.Items = append(view.Items, PlacementView{
				EmployeeID: models.ID(p.Employee.ID), EmployeeName: p.Employee.Name, StartsAt: p.StartsAt.UTC(), EndsAt: p.EndsAt.UTC(),
			})
		}
		day.Slots = append(day.Slots, view)
	}

	return day
}
