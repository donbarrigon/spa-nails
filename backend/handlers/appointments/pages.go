package appointments

import (
	"context"
	"fmt"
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

	return card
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

var (
	weekdays = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
	months   = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre",
		"octubre", "noviembre", "diciembre"}
)

// Clock es la hora en el local: "3:30 p. m.".
func Clock(t time.Time) string {
	t = t.In(booking.Location)
	suffix := "a. m."
	if t.Hour() >= 12 {
		suffix = "p. m."
	}

	return t.Format("3:04") + " " + suffix
}

// LongDay es "lunes 7 de diciembre".
func LongDay(t time.Time) string {
	return fmt.Sprintf("%s %d de %s", weekdays[t.Weekday()], t.Day(), months[t.Month()-1])
}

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
