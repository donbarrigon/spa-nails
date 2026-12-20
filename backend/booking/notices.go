package booking

import (
	"context"
	"fmt"
	"slices"
	"time"

	"app/models"
	"app/notify"
)

// CustomerLink es la cita en "Mis citas"; StaffLink, en la agenda del
// personal. Son las pantallas que abren los avisos.
func CustomerLink(id int64) string { return fmt.Sprintf("/appointments/%d", id) }
func StaffLink(id int64) string    { return fmt.Sprintf("/agenda/appointments/%d", id) }

// NotifyRequested avisa a cada manicurista de una cita que pidió el cliente
// que tiene ítems por confirmar.
func NotifyRequested(ctx context.Context, appointment *models.Appointment) error {
	for _, employee := range employeesOf(appointment) {
		item := firstItemOf(appointment, employee)
		err := notify.Users(ctx, notify.Notice{
			Kind:  "appointment.requested",
			Title: "Nueva cita por confirmar",
			Body:  fmt.Sprintf("%s · %s · %s", appointment.CustomerName, item.ServiceName, When(item.StartsAt)),
			Link:  StaffLink(appointment.ID),
			Tag:   fmt.Sprintf("appointment-%d", appointment.ID),
		}, employee)
		if err != nil {
			return err
		}
	}

	return nil
}

// NotifyBookedByStaff avisa al titular que le agendaron una cita, y a las
// manicuristas que no la agendaron ellas mismas.
func NotifyBookedByStaff(ctx context.Context, appointment *models.Appointment, by int64) error {
	if appointment.UserID != nil {
		err := notify.Users(ctx, notify.Notice{
			Kind:    "appointment.booked",
			Outside: true,
			Title:   "Te agendamos una cita",
			Body:    When(appointment.StartsAt),
			Link:    CustomerLink(appointment.ID),
			Tag:     fmt.Sprintf("appointment-%d", appointment.ID),
		}, *appointment.UserID)
		if err != nil {
			return err
		}
	}
	for _, employee := range employeesOf(appointment) {
		if employee == by {
			continue
		}
		if err := NotifyAssigned(ctx, appointment, firstItemOf(appointment, employee)); err != nil {
			return err
		}
	}

	return nil
}

// NotifyAssigned avisa a la manicurista de item que se lo asignaron.
func NotifyAssigned(ctx context.Context, appointment *models.Appointment, item models.AppointmentItem) error {
	return notify.Users(ctx, notify.Notice{
		Kind:  "appointment.assigned",
		Title: "Te asignaron una cita",
		Body:  fmt.Sprintf("%s · %s · %s", appointment.CustomerName, item.ServiceName, When(item.StartsAt)),
		Link:  StaffLink(appointment.ID),
		Tag:   fmt.Sprintf("appointment-%d", appointment.ID),
	}, item.EmployeeID)
}

// NotifyItemStatus avisa al titular cuando confirman o rechazan un ítem de
// su cita. Los demás cambios (en atención, completado) no avisan.
func NotifyItemStatus(ctx context.Context, appointment *models.Appointment, item models.AppointmentItem) error {
	if appointment.UserID == nil {
		return nil
	}
	notice := notify.Notice{
		Outside: true,
		Link:    CustomerLink(appointment.ID),
		Tag:     fmt.Sprintf("appointment-%d", appointment.ID),
		Body:    fmt.Sprintf("%s para %s, %s con %s", item.ServiceName, item.PersonName, When(item.StartsAt), item.EmployeeName),
	}
	switch item.Status {
	case models.StatusConfirmed:
		notice.Kind, notice.Title = "appointment.confirmed", "Tu cita está confirmada"
	case models.StatusRejected:
		notice.Kind, notice.Title = "appointment.rejected", "No pudimos confirmar tu cita"
		if item.StatusReason != nil && *item.StatusReason != "" {
			notice.Body += ". Motivo: " + *item.StatusReason
		}
	default:
		return nil
	}

	return notify.Users(ctx, notice, *appointment.UserID)
}

func employeesOf(appointment *models.Appointment) []int64 {
	var ids []int64
	for _, item := range appointment.Items {
		if item.Status.IsActive() && !slices.Contains(ids, item.EmployeeID) {
			ids = append(ids, item.EmployeeID)
		}
	}

	return ids
}

func firstItemOf(appointment *models.Appointment, employee int64) models.AppointmentItem {
	for _, item := range appointment.Items {
		if item.EmployeeID == employee {
			return item
		}
	}

	return models.AppointmentItem{}
}

var (
	weekdays = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
	months   = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre",
		"octubre", "noviembre", "diciembre"}
)

// Clock es la hora en el local: "3:30 p. m.".
func Clock(t time.Time) string {
	t = t.In(Location)
	suffix := "a. m."
	if t.Hour() >= 12 {
		suffix = "p. m."
	}

	return t.Format("3:04") + " " + suffix
}

// LongDay es "lunes 7 de diciembre".
func LongDay(t time.Time) string {
	t = t.In(Location)

	return fmt.Sprintf("%s %d de %s", weekdays[t.Weekday()], t.Day(), months[t.Month()-1])
}

// When es "lunes 7 de diciembre, 3:30 p. m.".
func When(t time.Time) string {
	return LongDay(t) + ", " + Clock(t)
}
