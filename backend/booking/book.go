package booking

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/promotions"
)

// MaxItems es cuántos ítems lleva como mucho una cita.
const MaxItems = 8

// Item es un ítem como llega del cliente o del personal: para quién, qué
// servicio con qué extras y, si se eligió, qué manicurista.
type Item struct {
	PersonName string      `json:"person_name"`
	ServiceID  models.ID   `json:"service_id"`
	ExtraIDs   []models.ID `json:"extra_ids"`
	EmployeeID *models.ID  `json:"employee_id"`
}

func (i *Item) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.PersonName, rule.Required, rule.Max(60)),
		rule.Field(&i.ServiceID, rule.Required),
		rule.Field(&i.ExtraIDs, rule.Max(20), rule.Each(rule.Distinct)),
	)
}

// Line es un Item ya revisado contra el catálogo, con las copias de nombre,
// precio y duración que guarda la cita.
type Line struct {
	Need
	ServiceName  string
	ServicePrice int64
	DurationMin  int
	Extras       []models.ItemExtra
	// La promoción vigente del servicio, si tiene: queda congelada en el ítem.
	PromotionID       *int64
	PromotionName     string
	PromotionDiscount int64
}

// Lines revisa los items: el servicio publicado y activo, los extras que
// ese servicio ofrece y la manicurista que sabe hacerlo. Los errores van
// por campo (items.0.service_id).
func Lines(ctx context.Context, items []Item) ([]Line, validation.Errors, error) {
	var invalid validation.Errors
	lines := make([]Line, 0, len(items))
	active, err := promotions.LoadActive(ctx)
	if err != nil {
		return nil, nil, err
	}
	for i, item := range items {
		field := func(name string) string { return fmt.Sprintf("items.%d.%s", i, name) }
		service, err := catalog.Published().Find(ctx, int64(item.ServiceID))
		if db.IsNotFound(err) {
			invalid.Add(field("service_id"), "Este servicio ya no está disponible.")
			continue
		}
		if err != nil {
			return nil, nil, err
		}

		content := service.Published.V
		line := Line{
			Need:         Need{Person: catalog.Squish(item.PersonName), ServiceID: service.ID},
			ServiceName:  content.Name,
			ServicePrice: content.Price,
			DurationMin:  content.DurationMin,
			Extras:       []models.ItemExtra{},
		}
		if promotion, discount, ok := active.Best(service.ID, content.Price); ok {
			line.PromotionID, line.PromotionName, line.PromotionDiscount = &promotion.ID, promotion.Title, discount
		}
		extras, err := offeredExtras(ctx, content, item.ExtraIDs)
		if err != nil {
			return nil, nil, err
		}
		if len(extras) != len(item.ExtraIDs) {
			invalid.Add(field("extra_ids"), "Alguno de los extras ya no está disponible para este servicio.")
			continue
		}
		for _, extra := range extras {
			line.Extras = append(line.Extras, extra)
			line.ExtraIDs = append(line.ExtraIDs, int64(extra.ExtraID))
			line.DurationMin += extra.DurationMin
		}
		line.Duration = time.Duration(line.DurationMin) * time.Minute

		if item.EmployeeID != nil {
			employee, err := Employees().Find(ctx, int64(*item.EmployeeID))
			if err != nil && !db.IsNotFound(err) {
				return nil, nil, err
			}
			if err != nil || !CanDo(&employee, line.ServiceID, line.ExtraIDs) {
				invalid.Add(field("employee_id"), "Esta manicurista no hace este servicio con esos extras.")
				continue
			}
			line.EmployeeID = &employee.ID
		}
		lines = append(lines, line)
	}

	return lines, invalid, nil
}

// offeredExtras son los ids que el servicio ofrece activos y que siguen
// activos en el catálogo, con el precio y la duración del servicio.
func offeredExtras(ctx context.Context, content models.ServiceContent, ids []models.ID) ([]models.ItemExtra, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	active, err := model.Query[models.Extra]().WhereEq("active", true).WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}

	var out []models.ItemExtra
	for _, offered := range content.Extras {
		if !offered.Active || !slices.Contains(ids, offered.ExtraID) {
			continue
		}
		for _, extra := range active {
			if extra.ID == int64(offered.ExtraID) {
				out = append(out, models.ItemExtra{
					ExtraID: offered.ExtraID, Name: extra.Name, Price: offered.Price, DurationMin: offered.DurationMin,
				})
			}
		}
	}

	return out, nil
}

// Needs son las necesidades de las líneas, para la agenda.
func Needs(lines []Line) []Need {
	needs := make([]Need, len(lines))
	for i, line := range lines {
		needs[i] = line.Need
	}

	return needs
}

// Booking es una cita por reservar.
type Booking struct {
	UserID        *int64
	CustomerName  string
	CustomerPhone *string
	Source        models.AppointmentSource
	Notes         string
	PaymentMethod *models.PaymentMethod
	StartsAt      time.Time
	Lines         []Line
}

// ErrSlotTaken es la respuesta cuando el horario se ocupó mientras el
// cliente elegía.
var ErrSlotTaken = web.Errorf(http.StatusConflict, "Ese horario ya no está disponible. Elige otro.")

// Book ubica las líneas desde StartsAt y guarda la cita. La del cliente
// queda pendiente de confirmar y respeta horario, cierres, bloqueos y la
// anticipación mínima; la del personal entra confirmada y solo respeta las
// otras citas. Bloquea al personal mientras reserva, así dos clientes no
// toman el mismo horario.
func Book(ctx context.Context, b Booking) (models.Appointment, error) {
	var appointment models.Appointment
	staff := b.Source == models.SourceStaff

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := Employees().LockForUpdate().Get(ctx); err != nil {
			return err
		}
		agenda, err := Load(ctx, date.Of(b.StartsAt.In(Location)), staff)
		if err != nil {
			return err
		}
		if !staff && !agenda.IsBookable(b.StartsAt) {
			return ErrSlotTaken
		}
		placements, ok := agenda.Plan(b.StartsAt, Needs(b.Lines))
		if !ok {
			return ErrSlotTaken
		}

		status := models.StatusPending
		if staff {
			status = models.StatusConfirmed
		}
		appointment = models.Appointment{
			UserID:        b.UserID,
			CustomerName:  b.CustomerName,
			CustomerPhone: b.CustomerPhone,
			Source:        b.Source,
			CreatedBy:     history.Actor(ctx),
			Notes:         b.Notes,
			PaymentMethod: b.PaymentMethod,
			StartsAt:      b.StartsAt,
			EndsAt:        end(placements),
		}
		if err := model.Create(ctx, &appointment); err != nil {
			return err
		}
		appointment.Items = []models.AppointmentItem{}
		for i, line := range b.Lines {
			item := models.AppointmentItem{
				AppointmentID:      appointment.ID,
				Position:           i,
				PersonName:         line.Person,
				ServiceID:          line.ServiceID,
				ServiceName:        line.ServiceName,
				ServicePrice:       line.ServicePrice,
				ServiceDurationMin: line.DurationMin - extrasMinutes(line.Extras),
				Extras:             db.NewJSON(line.Extras),
				EmployeeID:         placements[i].Employee.ID,
				EmployeeName:       placements[i].Employee.Name,
				StartsAt:           placements[i].StartsAt,
				EndsAt:             placements[i].EndsAt,
				Status:             status,
				PromotionID:        line.PromotionID,
				PromotionName:      line.PromotionName,
				PromotionDiscount:  line.PromotionDiscount,
			}
			if err := model.Create(ctx, &item); err != nil {
				return err
			}
			appointment.Items = append(appointment.Items, item)
		}

		return history.Record(ctx, models.ActionCreate, &appointment, "Appointment create")
	})

	return appointment, err
}

// IsBookable dice si el cliente puede reservar a la hora start: con la
// anticipación mínima y dentro de los días que se abren.
func (a *Agenda) IsBookable(start time.Time) bool {
	if a.Bypass {
		return true
	}
	earliest := a.Now.Add(time.Duration(a.Settings.MinNoticeMinutes) * time.Minute)
	today := date.Of(a.Now.In(Location))

	return !start.Before(earliest) && !a.Day.After(today.AddDays(a.Settings.DaysAhead))
}

func extrasMinutes(extras []models.ItemExtra) int {
	total := 0
	for _, extra := range extras {
		total += extra.DurationMin
	}

	return total
}

// PaymentMethodOf es el método que eligió el cliente; nil si no eligió.
func PaymentMethodOf(method string) *models.PaymentMethod {
	if method == "" {
		return nil
	}

	return new(models.PaymentMethod(method))
}
