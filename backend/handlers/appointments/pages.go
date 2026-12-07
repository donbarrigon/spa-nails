package appointments

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"

	"app/booking"
	"app/catalog"
	"app/models"
	"app/ui"
)

// IndexPage es "Mis citas": las próximas y las pasadas.
type IndexPage struct {
	ui.Page
	Upcoming []Card
	Past     []Card
}

func NewIndexPage(ctx context.Context, views []booking.View) IndexPage {
	page := IndexPage{Page: ui.NewPage(ctx, "Mis citas", ui.SectionAppointments)}
	now := date.Now(ctx)
	for i := len(views) - 1; i >= 0; i-- {
		card := NewCard(views[i], now)
		if card.Upcoming {
			page.Upcoming = append(page.Upcoming, card)
		}
	}
	for _, view := range views {
		card := NewCard(view, now)
		if !card.Upcoming {
			page.Past = append(page.Past, card)
		}
	}

	return page
}

// ShowPage es el detalle de una cita.
type ShowPage struct {
	ui.Page
	Appointment Card
}

// Card es una cita lista para mostrar.
type Card struct {
	ID         string
	Day        string
	Time       string
	Status     string
	StatusTone string
	Total      string
	Notes      string
	Items      []ItemRow
	// Upcoming es una cita que no ha terminado y sigue en pie.
	Upcoming bool
	// Pending avisa que la manicurista aún no confirma.
	Pending bool
	// Change es cancelar o reprogramar; nil si ya no hay nada que cambiar o
	// hay una solicitud pendiente.
	Change   *Change
	Requests []RequestRow
}

// Change es lo que el cliente puede cambiar de la cita y cómo.
type Change struct {
	// OnTime: dentro del plazo es al momento; si no, una solicitud.
	OnTime bool
	// Until es "lunes 7 de diciembre, 3:30 p. m.".
	Until string
	// Scopes son a qué aplica: toda la cita (valor vacío), una persona o un
	// servicio; el valor son los ids separados por coma.
	Scopes []ui.Option
	// MinDate es hoy, para el <input type="date">.
	MinDate string
}

// RequestRow es una solicitud de cancelar o reprogramar.
type RequestRow struct {
	Kind      string
	Status    string
	Items     string
	Preferred string
	Reason    string
	Surcharge string
	Note      string
}

type ItemRow struct {
	Person     string
	Service    string
	Extras     string
	Employee   string
	Time       string
	Price      string
	Status     string
	StatusTone string
	Reason     string
}

func NewCard(view booking.View, now time.Time) Card {
	starts := view.StartsAt.In(booking.Location)
	card := Card{
		ID:         strconv.FormatInt(view.ID, 10),
		Day:        LongDay(starts),
		Time:       Clock(starts) + " – " + Clock(view.EndsAt),
		Status:     booking.StatusLabel(view.Status),
		StatusTone: Tone(view.Status),
		Total:      catalog.Money(view.Total),
		Notes:      view.Notes,
		Upcoming:   view.EndsAt.After(now) && view.Status.IsActive() && view.Status != models.StatusCompleted,
		Pending:    view.Status == models.StatusPending,
	}
	for _, item := range view.Items {
		var extras []string
		for _, extra := range item.Extras.V {
			extras = append(extras, extra.Name)
		}
		row := ItemRow{
			Person:     item.PersonName,
			Service:    item.ServiceName,
			Extras:     strings.Join(extras, ", "),
			Employee:   item.EmployeeName,
			Time:       Clock(item.StartsAt),
			Price:      catalog.Money(item.Price()),
			Status:     booking.StatusLabel(item.Status),
			StatusTone: Tone(item.Status),
		}
		if item.StatusReason != nil {
			row.Reason = *item.StatusReason
		}
		card.Items = append(card.Items, row)
	}
	card.Requests = requestRows(view)
	card.Change = newChange(view, now)

	return card
}

func newChange(view booking.View, now time.Time) *Change {
	if view.ChangeUntil == nil {
		return nil
	}
	for _, request := range view.Requests {
		if request.Status == models.RequestPending {
			return nil
		}
	}
	change := &Change{
		OnTime:  !now.After(*view.ChangeUntil),
		Until:   booking.When(*view.ChangeUntil),
		MinDate: now.In(booking.Location).Format(time.DateOnly),
	}
	var items []models.AppointmentItem
	people := map[string][]string{}
	var order []string
	for _, item := range view.Items {
		if item.Status != models.StatusPending && item.Status != models.StatusConfirmed {
			continue
		}
		items = append(items, item)
		id := strconv.FormatInt(item.ID, 10)
		if _, ok := people[item.PersonName]; !ok {
			order = append(order, item.PersonName)
		}
		people[item.PersonName] = append(people[item.PersonName], id)
	}
	if len(items) <= 1 {
		return change
	}
	change.Scopes = append(change.Scopes, ui.Option{Value: "", Label: "Toda la cita"})
	if len(order) > 1 {
		for _, person := range order {
			if len(people[person]) > 1 {
				change.Scopes = append(change.Scopes, ui.Option{Value: strings.Join(people[person], ","), Label: "Todo lo de " + person})
			}
		}
	}
	for _, item := range items {
		change.Scopes = append(change.Scopes, ui.Option{
			Value: strconv.FormatInt(item.ID, 10), Label: item.ServiceName + " de " + item.PersonName + " · " + Clock(item.StartsAt),
		})
	}

	return change
}

func requestRows(view booking.View) []RequestRow {
	var rows []RequestRow
	for _, request := range view.Requests {
		row := RequestRow{Reason: request.Reason, Note: request.DecisionNote}
		row.Kind = "cancelar"
		if request.Kind == models.RequestReschedule {
			row.Kind = "reprogramar"
		}
		switch request.Status {
		case models.RequestApproved:
			row.Status = "Aprobada"
		case models.RequestRejected:
			row.Status = "Rechazada"
		default:
			row.Status = "Pendiente"
		}
		var names []string
		for _, item := range view.Items {
			for _, id := range request.ItemIDs.V {
				if int64(id) == item.ID {
					names = append(names, item.ServiceName+" de "+item.PersonName)
				}
			}
		}
		row.Items = strings.Join(names, ", ")
		if len(names) == len(view.Items) {
			row.Items = "Toda la cita"
		}
		if request.PreferredStartsAt != nil {
			row.Preferred = booking.When(*request.PreferredStartsAt)
		}
		if request.Surcharge > 0 {
			row.Surcharge = catalog.Money(request.Surcharge)
		}
		rows = append(rows, row)
	}

	return rows
}

// Tone es el color del StatusChip de un estado.
func Tone(status models.ItemStatus) string {
	switch status {
	case models.StatusConfirmed, models.StatusInProgress, models.StatusCompleted:
		return "success"
	case models.StatusPending:
		return "warning"
	case models.StatusRejected, models.StatusNoShow:
		return "error"
	}

	return "neutral"
}

// Clock es la hora en el local: "3:30 p. m.".
func Clock(t time.Time) string { return booking.Clock(t) }

// LongDay es "lunes 7 de diciembre".
func LongDay(t time.Time) string { return booking.LongDay(t) }

// CreatePage es la página para reservar. El JS arma los ítems, pide los
// horarios y reserva.
type CreatePage struct {
	ui.Page
	Services []ui.Option
	// Service es el servicio elegido al llegar desde su detalle.
	Service string
	// Person es el nombre del primer ítem: el del usuario.
	Person  string
	MinDate string
	MaxDate string
}

func NewCreatePage(ctx context.Context, services []models.Service, selected string, settings booking.Settings) CreatePage {
	page := CreatePage{Page: ui.NewPage(ctx, "Reservar", ui.SectionAppointments)}
	for _, service := range services {
		id := strconv.FormatInt(service.ID, 10)
		content := service.Published.V
		page.Services = append(page.Services, ui.Option{
			Value: id, Label: content.Name + " · " + catalog.Money(content.Price),
		})
		if id == selected {
			page.Service = id
		}
	}
	if page.User != nil {
		page.Person = page.User.FirstName
	}
	today := date.Now(ctx).In(booking.Location)
	page.MinDate = today.Format(time.DateOnly)
	page.MaxDate = today.AddDate(0, 0, settings.DaysAhead).Format(time.DateOnly)

	return page
}
