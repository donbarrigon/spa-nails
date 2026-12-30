// Package booking es la agenda: la configuración, qué horarios encajan para
// lo que pide el cliente (Agenda.Slots) y la reserva de una cita (Book).
//
// La disponibilidad es el horario semanal de cada empleado menos sus
// bloqueos, los cierres del local y las citas que ya tiene, entre quienes
// saben hacer lo pedido. El personal puede saltarse horario, cierres y
// bloqueos (Agenda.Bypass), nunca las citas existentes.
package booking

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Location es la hora del local: Colombia, UTC−5 sin horario de verano.
var Location = time.FixedZone("COT", -5*60*60)

const settingsKey = "booking"

// Settings es la configuración de la agenda que edita el admin.
type Settings struct {
	// ConfirmationMinutes es el plazo para confirmar una cita pedida por el
	// cliente; vencido, el encargado la ve marcada.
	ConfirmationMinutes int `json:"confirmation_minutes"`
	// SlotMinutes es cada cuánto empieza un horario: 15 → 9:00, 9:15...
	SlotMinutes int `json:"slot_minutes"`
	// MinNoticeMinutes es la anticipación mínima con que reserva el cliente.
	MinNoticeMinutes int `json:"min_notice_minutes"`
	// DaysAhead es hasta cuántos días adelante reserva el cliente.
	DaysAhead int `json:"days_ahead"`
	// ContactPhone y ContactWhatsApp son los números del spa para los
	// botones de llamar y escribir por WhatsApp; vacíos = sin botón.
	ContactPhone    string `json:"contact_phone"`
	ContactWhatsApp string `json:"contact_whatsapp"`
	// ChangeHours es la anticipación con que el cliente cancela o reprograma
	// solo; con menos, envía una solicitud.
	ChangeHours int `json:"change_hours"`
	// ToleranceMinutes es cuánto se espera a que llegue la persona antes de
	// avisar al encargado.
	ToleranceMinutes int `json:"tolerance_minutes"`
	// SurchargeKind ("amount" o "percent") y SurchargeValue son el recargo
	// sugerido por cancelar tarde: pesos o porcentaje de lo cancelado.
	SurchargeKind  string `json:"surcharge_kind"`
	SurchargeValue int64  `json:"surcharge_value"`
	// ReminderMinutes es cuánto antes de la cita se le recuerda al titular;
	// 0 = sin recordatorio.
	ReminderMinutes int `json:"reminder_minutes"`
	// TaxEnabled cobra el IVA de cada producto y servicio (su tarifa). Las
	// líneas que ya estaban en una cuenta conservan el suyo. Lo lee el
	// paquete billing.
	TaxEnabled bool `json:"tax_enabled"`
}

// Recargo sugerido: monto fijo o porcentaje de lo cancelado.
const (
	SurchargeAmount  = "amount"
	SurchargePercent = "percent"
)

// DefaultSettings es la configuración mientras el admin no guarde otra.
var DefaultSettings = Settings{
	ConfirmationMinutes: 120, SlotMinutes: 15, MinNoticeMinutes: 60, DaysAhead: 60,
	ChangeHours: 24, ToleranceMinutes: 15, SurchargeKind: SurchargePercent, SurchargeValue: 0,
	ReminderMinutes: 60,
}

// LoadSettings es la configuración guardada, o la de por defecto.
func LoadSettings(ctx context.Context) (Settings, error) {
	settings := DefaultSettings
	stored, err := model.Query[models.Setting]().WhereEq("key", settingsKey).First(ctx)
	if db.IsNotFound(err) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}

	return settings, json.Unmarshal(stored.Value.V, &settings)
}

// SaveSettings guarda la configuración y devuelve la fila, para el historial.
func SaveSettings(ctx context.Context, settings Settings) (models.Setting, error) {
	value, err := json.Marshal(settings)
	if err != nil {
		return models.Setting{}, err
	}
	stored, _, err := model.FirstOrCreate[models.Setting](ctx,
		db.Values{"key": settingsKey},
		db.Values{"value": db.NewJSON(json.RawMessage(value))},
	)
	if err != nil {
		return stored, err
	}
	stored.Value = db.NewJSON(json.RawMessage(value))

	return stored, model.Save(ctx, &stored)
}

// ConfirmBy es hasta cuándo hay para confirmar una cita creada en createdAt.
func (s Settings) ConfirmBy(createdAt time.Time) time.Time {
	return createdAt.Add(time.Duration(s.ConfirmationMinutes) * time.Minute)
}

// ChangeDeadline es hasta cuándo el cliente cambia solo un ítem que empieza
// en startsAt.
func (s Settings) ChangeDeadline(startsAt time.Time) time.Time {
	return startsAt.Add(-time.Duration(s.ChangeHours) * time.Hour)
}

// SuggestedSurcharge es el recargo sugerido por cancelar tarde lo que vale
// total.
func (s Settings) SuggestedSurcharge(total int64) int64 {
	if s.SurchargeKind == SurchargePercent {
		return total * s.SurchargeValue / 100
	}

	return s.SurchargeValue
}
