package booking

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/billing"
	"app/history"
	"app/models"
)

// View es una cita como la leen la app y la web: con sus ítems, el total,
// un estado para toda la cita y, si falta confirmar, hasta cuándo hay.
type View struct {
	models.Appointment
	Total  int64             `json:"total"`
	Status models.ItemStatus `json:"status"`
	// ConfirmBy es el plazo para confirmar; null si nada está pendiente.
	ConfirmBy *time.Time `json:"confirm_by"`
	// ChangeUntil es hasta cuándo el cliente cancela o reprograma solo la
	// cita completa; después envía una solicitud. null si ya no hay nada que
	// cambiar.
	ChangeUntil *time.Time    `json:"change_until"`
	Requests    []RequestView `json:"requests"`
	// AccountID es la cuenta de la cita, si ya se generó.
	AccountID *int64 `json:"account_id,string"`
	// PendingAccounts son las otras cuentas por pagar del titular: la
	// manicurista ve la advertencia.
	PendingAccounts int `json:"pending_accounts"`
}

// RequestView es una solicitud con el recargo que sugiere la configuración
// por cancelar tarde lo que pide.
type RequestView struct {
	models.AppointmentRequest
	SuggestedSurcharge int64 `json:"suggested_surcharge"`
}

func NewView(appointment models.Appointment, settings Settings) View {
	view := View{Appointment: appointment, Total: appointment.Total(), Status: Status(appointment.Items)}
	if appointment.Items == nil {
		view.Items = []models.AppointmentItem{}
	}
	if slices.ContainsFunc(appointment.Items, func(i models.AppointmentItem) bool { return i.Status == models.StatusPending }) {
		view.ConfirmBy = new(settings.ConfirmBy(appointment.CreatedAt))
	}
	if items, err := Scope(&appointment, nil); err == nil {
		view.ChangeUntil = new(settings.ChangeDeadline(earliest(items)))
	}
	view.Requests = []RequestView{}
	for _, request := range appointment.Requests {
		var total int64
		for _, item := range appointment.Items {
			if slices.Contains(request.ItemIDs.V, models.ID(item.ID)) {
				total += item.Price()
			}
		}
		suggested := int64(0)
		if request.Kind == models.RequestCancel {
			suggested = settings.SuggestedSurcharge(total)
		}
		view.Requests = append(view.Requests, RequestView{AppointmentRequest: request, SuggestedSurcharge: suggested})
	}

	return view
}

// Views arma las vistas de varias citas con una sola lectura de la
// configuración.
func Views(ctx context.Context, appointments []models.Appointment) ([]View, error) {
	settings, err := LoadSettings(ctx)
	if err != nil {
		return nil, err
	}
	views := []View{}
	if len(appointments) == 0 {
		return views, nil
	}
	ids, users := []int64{}, []int64{}
	for _, appointment := range appointments {
		ids = append(ids, appointment.ID)
		if appointment.UserID != nil {
			users = append(users, *appointment.UserID)
		}
	}
	accounts, err := model.Query[models.Account]().WhereIn("appointment_id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	accountOf := map[int64]int64{}
	for _, account := range accounts {
		accountOf[*account.AppointmentID] = account.ID
	}
	var pending []models.Account
	if len(users) > 0 {
		pending, err = model.Query[models.Account]().WhereIn("user_id", users).WhereEq("status", models.AccountPending).Get(ctx)
		if err != nil {
			return nil, err
		}
	}
	for _, appointment := range appointments {
		view := NewView(appointment, settings)
		if id, ok := accountOf[appointment.ID]; ok {
			view.AccountID = &id
		}
		for _, account := range pending {
			if appointment.UserID != nil && account.UserID != nil && *account.UserID == *appointment.UserID &&
				(account.AppointmentID == nil || *account.AppointmentID != appointment.ID) && account.Due() > 0 {
				view.PendingAccounts++
			}
		}
		views = append(views, view)
	}

	return views, nil
}

// Status resume los ítems: lo que falta por hacer pesa más que lo hecho, y
// lo hecho más que lo que se cayó.
func Status(items []models.AppointmentItem) models.ItemStatus {
	for _, status := range []models.ItemStatus{
		models.StatusPending, models.StatusInProgress, models.StatusConfirmed, models.StatusCompleted,
		models.StatusNoShow, models.StatusRejected, models.StatusCancelled,
	} {
		if slices.ContainsFunc(items, func(i models.AppointmentItem) bool { return i.Status == status }) {
			return status
		}
	}

	return models.StatusCancelled
}

// Appointments son las citas con sus ítems en orden.
func Appointments() *model.Builder[models.Appointment] {
	return model.Query[models.Appointment]().
		WithQuery("items", func(q *model.Builder[models.AppointmentItem]) *model.Builder[models.AppointmentItem] {
			return q.OrderBy("position")
		}).
		WithQuery("requests", func(q *model.Builder[models.AppointmentRequest]) *model.Builder[models.AppointmentRequest] {
			return q.OrderByDesc("id")
		})
}

// Refresh recalcula el inicio y el fin de la cita con sus ítems en pie y
// registra el cambio en el historial.
func Refresh(ctx context.Context, appointment *models.Appointment, description string) error {
	var starts, ends time.Time
	for _, item := range appointment.Items {
		if !item.Status.IsActive() && item.Status != models.StatusRejected {
			continue
		}
		if starts.IsZero() || item.StartsAt.Before(starts) {
			starts = item.StartsAt
		}
		if item.EndsAt.After(ends) {
			ends = item.EndsAt
		}
	}
	if !starts.IsZero() {
		appointment.StartsAt, appointment.EndsAt = starts, ends
	}
	appointment.UpdatedAt = date.Now(ctx)
	if err := model.Save(ctx, appointment); err != nil {
		return err
	}
	if err := billing.SyncAppointment(ctx, appointment); err != nil {
		return err
	}

	return history.Record(ctx, models.ActionUpdate, appointment, description)
}

// StatusLabel es el estado para mostrar.
func StatusLabel(status models.ItemStatus) string {
	switch status {
	case models.StatusPending:
		return "Pendiente de confirmar"
	case models.StatusConfirmed:
		return "Confirmada"
	case models.StatusRejected:
		return "Rechazada"
	case models.StatusInProgress:
		return "En atención"
	case models.StatusCompleted:
		return "Completada"
	case models.StatusCancelled:
		return "Cancelada"
	case models.StatusNoShow:
		return "No asistió"
	}

	return string(status)
}
