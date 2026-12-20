package booking

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/billing"
	"app/catalog"
	"app/history"
	"app/models"
	"app/notify"
)

// changeable son los estados de un ítem que se pueden cancelar o mover.
var changeable = []models.ItemStatus{models.StatusPending, models.StatusConfirmed}

// Scope son los ítems de la cita a los que aplica un cambio: los de ids, o
// todos los que siguen en pie si ids viene vacío (toda la cita). Los de una
// persona los elige el cliente por ids.
func Scope(appointment *models.Appointment, ids []models.ID) ([]models.AppointmentItem, error) {
	var items []models.AppointmentItem
	for _, item := range appointment.Items {
		if !slices.Contains(changeable, item.Status) {
			continue
		}
		if len(ids) == 0 || slices.Contains(ids, models.ID(item.ID)) {
			items = append(items, item)
		}
	}
	if len(items) == 0 || (len(ids) > 0 && len(items) != len(ids)) {
		return nil, InvalidField("item_ids", "Elige servicios de esta cita que no hayan empezado ni se hayan cancelado.")
	}

	return items, nil
}

// InWindow dice si el cliente todavía cambia items solo: falta al menos
// Settings.ChangeHours para el primero.
func InWindow(ctx context.Context, settings Settings, items []models.AppointmentItem) bool {
	return !date.Now(ctx).After(settings.ChangeDeadline(earliest(items)))
}

func earliest(items []models.AppointmentItem) time.Time {
	var first time.Time
	for _, item := range items {
		if first.IsZero() || item.StartsAt.Before(first) {
			first = item.StartsAt
		}
	}

	return first
}

func itemIDs(items []models.AppointmentItem) []int64 {
	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}

	return ids
}

// Cancel cancela items y libera sus horarios. byStaff avisa también al
// titular (con gift, si el encargado le regaló un código); el encargado se
// entera siempre.
func Cancel(ctx context.Context, appointment *models.Appointment, items []models.AppointmentItem, reason string, byStaff bool, gift ...string) error {
	values := db.Values{"status": models.StatusCancelled, "status_reason": nil}
	if reason != "" {
		values["status_reason"] = reason
	}
	if _, err := model.Query[models.AppointmentItem]().WhereIn("id", itemIDs(items)).Update(ctx, values); err != nil {
		return err
	}
	if err := reload(ctx, appointment); err != nil {
		return err
	}
	if err := Refresh(ctx, appointment, "Appointment cancel"); err != nil {
		return err
	}

	notice := notify.Notice{
		Kind:  "appointment.cancelled",
		Title: "Cita cancelada",
		Body:  fmt.Sprintf("%s · %s", appointment.CustomerName, describe(items)),
		Link:  StaffLink(appointment.ID),
		Tag:   fmt.Sprintf("appointment-%d", appointment.ID),
	}
	if reason != "" {
		notice.Body += ". Motivo: " + reason
	}
	if err := notifyStaff(ctx, notice, items); err != nil {
		return err
	}
	if byStaff && appointment.UserID != nil {
		return notify.Users(ctx, notify.Notice{
			Kind:    "appointment.cancelled",
			Outside: true,
			Title:   "Cancelamos tu cita",
			Body:    strings.TrimSpace(describe(items) + reasonSuffix(reason) + " " + strings.Join(gift, " ")),
			Link:    CustomerLink(appointment.ID),
			Tag:     notice.Tag,
		}, *appointment.UserID)
	}

	return nil
}

// Reschedule mueve items para que empiecen en startsAt, con quien esté
// libre. El cliente respeta horario, cierres y anticipación y su cita
// vuelve a quedar por confirmar; el personal (byStaff) la deja confirmada.
// Bloquea al personal mientras reserva, como Book.
func Reschedule(ctx context.Context, appointment *models.Appointment, items []models.AppointmentItem, startsAt time.Time, byStaff bool) error {
	if _, err := Employees().LockForUpdate().Get(ctx); err != nil {
		return err
	}
	agenda, err := Load(ctx, date.Of(startsAt.In(Location)), byStaff, itemIDs(items)...)
	if err != nil {
		return err
	}
	if !byStaff && !agenda.IsBookable(startsAt) {
		return ErrSlotTaken
	}
	placements, ok := agenda.Plan(startsAt, needsOf(items))
	if !ok {
		return ErrSlotTaken
	}

	status := models.StatusPending
	if byStaff {
		status = models.StatusConfirmed
	}
	before := describe(items)
	for i, item := range items {
		err := model.Update(ctx, &item, db.Values{
			"employee_id":      placements[i].Employee.ID,
			"employee_name":    placements[i].Employee.Name,
			"starts_at":        placements[i].StartsAt,
			"ends_at":          placements[i].EndsAt,
			"status":           status,
			"status_reason":    nil,
			"late_notified_at": nil,
		})
		if err != nil {
			return err
		}
	}
	if err := reload(ctx, appointment); err != nil {
		return err
	}
	if err := Refresh(ctx, appointment, "Appointment reschedule"); err != nil {
		return err
	}

	moved := scoped(appointment, items)
	notice := notify.Notice{
		Kind:  "appointment.rescheduled",
		Title: "Cita reprogramada",
		Body:  fmt.Sprintf("%s · antes %s, ahora %s", appointment.CustomerName, before, When(earliest(moved))),
		Link:  StaffLink(appointment.ID),
		Tag:   fmt.Sprintf("appointment-%d", appointment.ID),
	}
	if !byStaff {
		notice.Title = "Cita reprogramada: por confirmar"
	}
	if err := notifyStaff(ctx, notice, append(items, moved...)); err != nil {
		return err
	}
	if byStaff && appointment.UserID != nil {
		return notify.Users(ctx, notify.Notice{
			Kind:    "appointment.rescheduled",
			Outside: true,
			Title:   "Movimos tu cita",
			Body:    describe(moved),
			Link:    CustomerLink(appointment.ID),
			Tag:     notice.Tag,
		}, *appointment.UserID)
	}

	return nil
}

// RescheduleDay son los horarios de day a los que el cliente puede mover
// items: sus propios horarios cuentan como libres.
func RescheduleDay(ctx context.Context, items []models.AppointmentItem, day date.Date) (Day, error) {
	agenda, err := Load(ctx, day, false, itemIDs(items)...)
	if err != nil {
		return Day{}, err
	}

	return dayView(agenda, needsOf(items)), nil
}

// needsOf son items como necesidades para la agenda, con la duración que ya
// tienen y quien esté libre.
func needsOf(items []models.AppointmentItem) []Need {
	needs := make([]Need, len(items))
	for i, item := range items {
		extraIDs := make([]int64, len(item.Extras.V))
		for j, extra := range item.Extras.V {
			extraIDs[j] = int64(extra.ExtraID)
		}
		needs[i] = Need{
			Person: item.PersonName, ServiceID: item.ServiceID, ExtraIDs: extraIDs, Duration: item.EndsAt.Sub(item.StartsAt),
		}
	}

	return needs
}

// ErrPendingRequest es la respuesta si ya hay una solicitud sin decidir
// para alguno de los ítems.
var ErrPendingRequest = web.Errorf(http.StatusConflict, "Ya enviaste una solicitud para esta cita. Te avisamos cuando la revisemos.")

// Request guarda una solicitud fuera de plazo y avisa al encargado y a las
// manicuristas. La cita sigue en pie hasta que se decida.
func Request(ctx context.Context, appointment *models.Appointment, kind models.RequestKind, items []models.AppointmentItem, reason string, preferred *time.Time) (models.AppointmentRequest, error) {
	ids := make([]models.ID, len(items))
	for i, item := range items {
		ids[i] = models.ID(item.ID)
	}
	for _, pending := range appointment.Requests {
		if pending.Status != models.RequestPending {
			continue
		}
		for _, id := range ids {
			if slices.Contains(pending.ItemIDs.V, id) {
				return models.AppointmentRequest{}, ErrPendingRequest
			}
		}
	}

	request := models.AppointmentRequest{
		AppointmentID:     appointment.ID,
		Kind:              kind,
		ItemIDs:           db.NewJSON(ids),
		Reason:            reason,
		PreferredStartsAt: preferred,
		Status:            models.RequestPending,
		CreatedBy:         history.Actor(ctx),
	}
	if err := model.Create(ctx, &request); err != nil {
		return request, err
	}
	if err := history.Record(ctx, models.ActionCreate, &request, "Appointment request "+string(kind)); err != nil {
		return request, err
	}
	appointment.Requests = append(appointment.Requests, request)

	title, body := "Piden cancelar una cita", fmt.Sprintf("%s · %s", appointment.CustomerName, describe(items))
	if kind == models.RequestReschedule {
		title = "Piden reprogramar una cita"
		if preferred != nil {
			body += ". Prefiere " + When(*preferred)
		}
	}

	return request, notifyStaff(ctx, notify.Notice{
		Kind:  "appointment.change_requested",
		Title: title,
		Body:  body + reasonSuffix(reason),
		Link:  StaffLink(appointment.ID),
		Tag:   fmt.Sprintf("appointment-%d", appointment.ID),
	}, items)
}

// Decision es lo que resuelve el personal sobre una solicitud.
type Decision struct {
	Approve bool
	Note    string
	// Surcharge es el recargo por cancelar tarde, en pesos.
	Surcharge int64
	// StartsAt es el nuevo horario al aprobar una reprogramación; sin él,
	// el que prefirió el cliente.
	StartsAt *time.Time
}

// Decide aprueba o rechaza request: al aprobar cancela o mueve sus ítems
// (los que sigan en pie) y avisa al titular.
func Decide(ctx context.Context, appointment *models.Appointment, request *models.AppointmentRequest, d Decision) error {
	if request.Status != models.RequestPending {
		return web.Errorf(http.StatusConflict, "Esta solicitud ya se resolvió.")
	}
	status := models.RequestRejected
	if d.Approve {
		status = models.RequestApproved
	}
	surcharge := int64(0)
	if d.Approve && request.Kind == models.RequestCancel {
		surcharge = d.Surcharge
	}

	if d.Approve {
		items, err := Scope(appointment, request.ItemIDs.V)
		if err != nil {
			return web.Errorf(http.StatusConflict, "Los servicios de esta solicitud ya empezaron o se cancelaron.")
		}
		switch request.Kind {
		case models.RequestCancel:
			if err := Cancel(ctx, appointment, items, request.Reason, false); err != nil {
				return err
			}
		case models.RequestReschedule:
			startsAt := d.StartsAt
			if startsAt == nil {
				startsAt = request.PreferredStartsAt
			}
			if startsAt == nil {
				return InvalidField("starts_at", "Elige el nuevo horario.")
			}
			if err := Reschedule(ctx, appointment, items, *startsAt, true); err != nil {
				return err
			}
		}
	}

	now := date.Now(ctx)
	err := model.Update(ctx, request, db.Values{
		"status": status, "decided_by": history.Actor(ctx), "decided_at": now, "decision_note": d.Note, "surcharge": surcharge,
	})
	if err != nil {
		return err
	}
	if err := history.Record(ctx, models.ActionUpdate, request, "Appointment request "+string(status)); err != nil {
		return err
	}
	var account *models.Account
	if surcharge > 0 {
		charged, err := billing.Surcharge(ctx, appointment.ID, surcharge, request.Reason)
		if err != nil {
			return err
		}
		account = &charged
	}
	if appointment.UserID == nil {
		return nil
	}

	notice := notify.Notice{
		Kind:    "appointment.request_decided",
		Outside: true,
		Link:    CustomerLink(appointment.ID),
		Tag:     fmt.Sprintf("appointment-%d", appointment.ID),
		Body:    d.Note,
	}
	switch {
	case !d.Approve:
		notice.Title = "No pudimos aceptar tu solicitud"
		if notice.Body == "" {
			notice.Body = "Tu cita sigue en pie. Escríbenos si necesitas algo."
		}
	case request.Kind == models.RequestCancel:
		notice.Title = "Cancelamos tu cita"
		if account != nil {
			notice.Body = strings.TrimSpace(fmt.Sprintf("Recargo por cancelación: %s. %s", catalog.Money(surcharge), d.Note))
			notice.Link = billing.Link(account.ID)
		}
	default:
		notice.Title = "Reprogramamos tu cita"
		if notice.Body == "" {
			notice.Body = When(appointment.StartsAt)
		}
	}

	return notify.Users(ctx, notice, *appointment.UserID)
}

// NotifyLateArrivals avisa al encargado y a la manicurista de cada ítem
// confirmado que pasó la tolerancia de llegada sin empezar, una sola vez.
// Lo corre el schedule cada minuto.
func NotifyLateArrivals(ctx context.Context) error {
	settings, err := LoadSettings(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	late, err := model.Query[models.AppointmentItem]().
		WhereEq("status", models.StatusConfirmed).
		WhereNull("late_notified_at").
		Where("starts_at", "<=", now.Add(-time.Duration(settings.ToleranceMinutes)*time.Minute)).
		Where("starts_at", ">", now.Add(-12*time.Hour)).
		Get(ctx)
	if err != nil {
		return err
	}
	for _, item := range late {
		appointment, err := model.Query[models.Appointment]().Find(ctx, item.AppointmentID)
		if err != nil {
			return err
		}
		err = notifyStaff(ctx, notify.Notice{
			Kind:  "appointment.late",
			Title: "No ha llegado",
			Body: fmt.Sprintf("%s · %s con %s a las %s. Contáctala y marca no asistió, reprograma o cancela.",
				item.PersonName, item.ServiceName, item.EmployeeName, Clock(item.StartsAt)),
			Link: StaffLink(appointment.ID),
			Tag:  fmt.Sprintf("appointment-%d", appointment.ID),
		}, []models.AppointmentItem{item})
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &item, db.Values{"late_notified_at": now}); err != nil {
			return err
		}
	}

	return nil
}

// Managers son quienes reciben los avisos de toda cancelación,
// reprogramación y llegada tarde: el permiso appointments.update o admin.
func Managers(ctx context.Context) ([]int64, error) {
	return db.Table("users").
		WhereRaw("jsonb_exists(permissions, ?) or jsonb_exists(permissions, ?) or jsonb_exists(roles, ?)",
			"appointments.update", models.AllPermissions, models.RoleAdmin).
		Pluck[int64](ctx, "id")
}

// notifyStaff avisa a los encargados y a las manicuristas de items, menos
// a quien hizo el cambio.
func notifyStaff(ctx context.Context, notice notify.Notice, items []models.AppointmentItem) error {
	to, err := Managers(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		to = append(to, item.EmployeeID)
	}
	if actor := history.Actor(ctx); actor != nil {
		to = slices.DeleteFunc(to, func(id int64) bool { return id == *actor })
	}

	return notify.Users(ctx, notice, to...)
}

func reload(ctx context.Context, appointment *models.Appointment) error {
	fresh, err := Appointments().Find(ctx, appointment.ID)
	if err != nil {
		return err
	}
	*appointment = fresh

	return nil
}

// scoped son los ítems de appointment con los ids de items, ya actualizados.
func scoped(appointment *models.Appointment, items []models.AppointmentItem) []models.AppointmentItem {
	ids := itemIDs(items)
	var out []models.AppointmentItem
	for _, item := range appointment.Items {
		if slices.Contains(ids, item.ID) {
			out = append(out, item)
		}
	}

	return out
}

// describe es "Manicure rusa para Ana, lunes 7 de diciembre, 3:30 p. m." o,
// con varios ítems, "3 servicios desde ...".
func describe(items []models.AppointmentItem) string {
	if len(items) == 1 {
		return fmt.Sprintf("%s para %s, %s", items[0].ServiceName, items[0].PersonName, When(items[0].StartsAt))
	}

	return fmt.Sprintf("%d servicios desde %s", len(items), When(earliest(items)))
}

// InvalidField es un error 422 en field, para devolver desde una transacción.
func InvalidField(field, message string) error {
	var invalid validation.Errors
	invalid.Add(field, message)

	return &web.InputError{Fields: invalid}
}

func reasonSuffix(reason string) string {
	if reason == "" {
		return ""
	}

	return ". Motivo: " + reason
}
