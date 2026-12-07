package booking

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Need es un ítem que hay que ubicar: una persona, lo que se le hace y,
// si el cliente la eligió, la manicurista.
type Need struct {
	Person     string
	ServiceID  int64
	ExtraIDs   []int64
	EmployeeID *int64
	Duration   time.Duration
}

// Placement es dónde quedó un Need: quién lo hace y cuándo.
type Placement struct {
	Employee *models.User
	StartsAt time.Time
	EndsAt   time.Time
}

// Slot es un horario en que encaja todo lo pedido, desde StartsAt.
type Slot struct {
	StartsAt   time.Time
	EndsAt     time.Time
	Placements []Placement
}

// Agenda es lo que se sabe de un día para ubicar citas: quién trabaja, sus
// bloqueos y sus citas, y si el local cierra.
type Agenda struct {
	Day      date.Date
	Closure  *models.Closure
	Settings Settings
	// Bypass ignora horario, cierres, bloqueos y anticipación: así agenda el
	// personal. Las citas existentes se respetan siempre.
	Bypass  bool
	Now     time.Time
	workers []*worker
}

type worker struct {
	user   models.User
	shifts []span
	off    []span
	busy   []span
	// booked son los ítems que ya tiene el día, para repartir las citas.
	booked int
}

type span struct{ start, end time.Time }

func (s span) overlaps(o span) bool { return s.start.Before(o.end) && o.start.Before(s.end) }

func (s span) contains(o span) bool { return !o.start.Before(s.start) && !o.end.After(s.end) }

// Load arma la agenda de day. exceptItems no cuentan como ocupados: son los
// que se están moviendo.
func Load(ctx context.Context, day date.Date, bypass bool, exceptItems ...int64) (*Agenda, error) {
	settings, err := LoadSettings(ctx)
	if err != nil {
		return nil, err
	}
	start := day.In(Location)
	end := start.AddDate(0, 0, 1)
	agenda := &Agenda{Day: day, Settings: settings, Bypass: bypass, Now: date.Now(ctx)}

	closure, err := model.Query[models.Closure]().WhereEq("date", day).First(ctx)
	if err == nil {
		agenda.Closure = &closure
	} else if !db.IsNotFound(err) {
		return nil, err
	}

	employees, err := Employees().Get(ctx)
	if err != nil {
		return nil, err
	}
	offs, err := model.Query[models.TimeOff]().WhereLt("starts_at", end).WhereGt("ends_at", start).Get(ctx)
	if err != nil {
		return nil, err
	}
	items, err := model.Query[models.AppointmentItem]().
		WhereIn("status", statuses(models.BusyStatuses)).
		WhereLt("starts_at", end.Add(24*time.Hour)).
		WhereGt("ends_at", start.Add(-24*time.Hour)).
		WhereNotIn("id", exceptItems).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for _, employee := range employees {
		w := &worker{user: employee, shifts: shifts(employee.Employee.V, start)}
		for _, off := range offs {
			if off.UserID == employee.ID {
				w.off = append(w.off, span{off.StartsAt, off.EndsAt})
			}
		}
		for _, item := range items {
			if item.EmployeeID == employee.ID {
				w.busy = append(w.busy, span{item.StartsAt, item.EndsAt})
				if !item.StartsAt.Before(start) && item.StartsAt.Before(end) {
					w.booked++
				}
			}
		}
		agenda.workers = append(agenda.workers, w)
	}

	return agenda, nil
}

// Employees son los usuarios del personal, por ID.
func Employees() *model.Builder[models.User] {
	return model.Query[models.User]().WhereNotNull("employee").OrderBy("id")
}

// CanDo dice si employee sabe hacer el servicio y todos los extras.
func CanDo(employee *models.User, serviceID int64, extraIDs []int64) bool {
	if employee.Employee == nil {
		return false
	}
	skills := employee.Employee.V.Skills
	if !slices.Contains(skills.ServiceIDs, models.ID(serviceID)) {
		return false
	}
	for _, id := range extraIDs {
		if !slices.Contains(skills.ExtraIDs, models.ID(id)) {
			return false
		}
	}

	return true
}

// IsClosed dice si el cliente no puede reservar este día.
func (a *Agenda) IsClosed() bool {
	return !a.Bypass && a.Closure != nil
}

// Slots son los horarios del día en que encaja todo lo pedido, cada
// Settings.SlotMinutes, en orden.
func (a *Agenda) Slots(needs []Need) []Slot {
	if a.IsClosed() {
		return nil
	}
	first, last, ok := a.window(needs)
	if !ok {
		return nil
	}

	step := time.Duration(max(a.Settings.SlotMinutes, 5)) * time.Minute
	slots := []Slot{}
	for start := first; start.Before(last); start = start.Add(step) {
		if !a.IsBookable(start) {
			continue
		}
		if placements, ok := a.Plan(start, needs); ok {
			slots = append(slots, Slot{StartsAt: start, EndsAt: end(placements), Placements: placements})
		}
	}

	return slots
}

// Plan ubica los needs empezando en start, o dice que no encajan. Ver
// place para las reglas.
func (a *Agenda) Plan(start time.Time, needs []Need) ([]Placement, bool) {
	if a.IsClosed() || len(needs) == 0 {
		return nil, false
	}
	plan := &plan{agenda: a, start: start, needs: needs, placements: make([]Placement, len(needs)), budget: 5000}

	return plan.placements, plan.place(0)
}

// window es desde el turno más temprano hasta el más tarde de quienes
// pueden hacer algo de lo pedido, alineado a los intervalos de la agenda.
// El personal ve el día de 6:00 a 22:00.
func (a *Agenda) window(needs []Need) (time.Time, time.Time, bool) {
	dayStart := a.Day.In(Location)
	if a.Bypass {
		return dayStart.Add(6 * time.Hour), dayStart.Add(22 * time.Hour), true
	}

	var first, last time.Time
	for _, w := range a.workers {
		if !w.canDoAny(needs) {
			continue
		}
		for _, shift := range w.shifts {
			if first.IsZero() || shift.start.Before(first) {
				first = shift.start
			}
			if shift.end.After(last) {
				last = shift.end
			}
		}
	}
	if first.IsZero() {
		return first, last, false
	}
	step := time.Duration(max(a.Settings.SlotMinutes, 5)) * time.Minute
	offset := first.Sub(dayStart) % step
	if offset > 0 {
		first = first.Add(step - offset)
	}

	return first, last, true
}

func (w *worker) canDoAny(needs []Need) bool {
	for _, need := range needs {
		if (need.EmployeeID == nil || *need.EmployeeID == w.user.ID) && CanDo(&w.user, need.ServiceID, need.ExtraIDs) {
			return true
		}
	}

	return false
}

// isFree dice si el empleado puede atender en s: dentro de su turno, sin
// bloqueos ni otras citas (salvo con Bypass, que solo mira las citas).
func (a *Agenda) isFree(w *worker, s span) bool {
	for _, busy := range w.busy {
		if busy.overlaps(s) {
			return false
		}
	}
	if a.Bypass {
		return true
	}
	for _, off := range w.off {
		if off.overlaps(s) {
			return false
		}
	}
	for _, shift := range w.shifts {
		if shift.contains(s) {
			return true
		}
	}

	return false
}

// plan es una búsqueda de dónde ubicar cada need, en orden:
//
//   - Una persona con varios servicios los recibe seguidos.
//   - Una manicurista con varios ítems de la cita los hace seguidos.
//   - Distintas manicuristas trabajan en paralelo.
//   - Sin manicurista elegida, se prueba primero la que empieza antes y,
//     a igual hora, la que tiene menos citas ese día.
//
// Si una elección deja sin lugar a los que siguen, prueba la siguiente.
type plan struct {
	agenda     *Agenda
	start      time.Time
	needs      []Need
	placements []Placement
	budget     int
}

func (p *plan) place(i int) bool {
	if i == len(p.needs) {
		return true
	}
	if p.budget--; p.budget < 0 {
		return false
	}

	need := p.needs[i]
	ready := p.start
	for j := range i {
		if samePerson(p.needs[j].Person, need.Person) && p.placements[j].EndsAt.After(ready) {
			ready = p.placements[j].EndsAt
		}
	}

	type option struct {
		worker *worker
		start  time.Time
		load   int
	}
	var options []option
	for _, w := range p.agenda.workers {
		if need.EmployeeID != nil && *need.EmployeeID != w.user.ID {
			continue
		}
		if !CanDo(&w.user, need.ServiceID, need.ExtraIDs) {
			continue
		}
		start, load := ready, w.booked
		for j := range i {
			if p.placements[j].Employee.ID == w.user.ID {
				load++
				if p.placements[j].EndsAt.After(start) {
					start = p.placements[j].EndsAt
				}
			}
		}
		if p.agenda.isFree(w, span{start, start.Add(need.Duration)}) {
			options = append(options, option{w, start, load})
		}
	}
	slices.SortStableFunc(options, func(a, b option) int {
		if c := a.start.Compare(b.start); c != 0 {
			return c
		}
		return a.load - b.load
	})

	for _, o := range options {
		p.placements[i] = Placement{Employee: &o.worker.user, StartsAt: o.start, EndsAt: o.start.Add(need.Duration)}
		if p.place(i + 1) {
			return true
		}
	}

	return false
}

func samePerson(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func end(placements []Placement) time.Time {
	var last time.Time
	for _, p := range placements {
		if p.EndsAt.After(last) {
			last = p.EndsAt
		}
	}

	return last
}

// shifts son los rangos de trabajo de employee el día que empieza en
// dayStart (medianoche en Location).
func shifts(employee models.Employee, dayStart time.Time) []span {
	weekday := strings.ToLower(dayStart.Weekday().String())
	var out []span
	for _, day := range employee.Schedule {
		if day.Day != weekday {
			continue
		}
		for _, r := range day.Ranges {
			from, okFrom := clock(r.Start)
			to, okTo := clock(r.End)
			if okFrom && okTo && from < to {
				out = append(out, span{dayStart.Add(from), dayStart.Add(to)})
			}
		}
	}

	return out
}

// clock lee "HH:MM" como el tiempo desde medianoche.
func clock(text string) (time.Duration, bool) {
	t, err := time.Parse("15:04", text)
	if err != nil {
		return 0, false
	}

	return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute, true
}

func statuses(list []models.ItemStatus) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = string(s)
	}

	return out
}
