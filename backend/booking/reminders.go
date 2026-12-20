package booking

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/notify"
)

// SendReminders le recuerda al titular su cita confirmada ReminderMinutes
// antes de su primer bloque confirmado. Una vez por cita.
func SendReminders(ctx context.Context) error {
	settings, err := LoadSettings(ctx)
	if err != nil || settings.ReminderMinutes == 0 {
		return err
	}
	now := date.Now(ctx)
	items, err := model.Query[models.AppointmentItem]().
		WhereEq("status", models.StatusConfirmed).
		Where("starts_at", ">", now).
		Where("starts_at", "<=", now.Add(time.Duration(settings.ReminderMinutes)*time.Minute)).
		OrderBy("starts_at").
		Get(ctx)
	if err != nil {
		return err
	}
	seen := map[int64]bool{}
	for _, item := range items {
		if seen[item.AppointmentID] {
			continue
		}
		seen[item.AppointmentID] = true
		appointment, err := model.Query[models.Appointment]().Find(ctx, item.AppointmentID)
		if err != nil {
			return err
		}
		if appointment.RemindedAt != nil || appointment.UserID == nil {
			continue
		}
		err = notify.Users(ctx, notify.Notice{
			Kind:    "appointment.reminder",
			Title:   "Tu cita es a las " + Clock(item.StartsAt),
			Body:    fmt.Sprintf("%s para %s con %s. Te esperamos.", item.ServiceName, item.PersonName, item.EmployeeName),
			Link:    CustomerLink(appointment.ID),
			Tag:     fmt.Sprintf("appointment-%d", appointment.ID),
			Outside: true,
		}, *appointment.UserID)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &appointment, db.Values{"reminded_at": now}); err != nil {
			return err
		}
	}

	return nil
}

// NotifyUnconfirmed avisa al encargado y a la manicurista de cada ítem que
// sigue por confirmar cuando vence el plazo de confirmación. Una vez por ítem.
func NotifyUnconfirmed(ctx context.Context) error {
	settings, err := LoadSettings(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	items, err := model.Query[models.AppointmentItem]().
		WhereEq("status", models.StatusPending).
		WhereNull("unconfirmed_notified_at").
		Where("starts_at", ">", now).
		Get(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		appointment, err := model.Query[models.Appointment]().Find(ctx, item.AppointmentID)
		if err != nil {
			return err
		}
		if settings.ConfirmBy(appointment.CreatedAt).After(now) {
			continue
		}
		err = notifyStaff(ctx, notify.Notice{
			Kind:  "appointment.unconfirmed",
			Title: "Cita sin confirmar",
			Body: fmt.Sprintf("%s · %s con %s, %s. Venció el plazo para confirmarla.",
				item.PersonName, item.ServiceName, item.EmployeeName, When(item.StartsAt)),
			Link: StaffLink(appointment.ID),
			Tag:  fmt.Sprintf("appointment-%d", appointment.ID),
		}, []models.AppointmentItem{item})
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &item, db.Values{"unconfirmed_notified_at": now}); err != nil {
			return err
		}
	}

	return nil
}
