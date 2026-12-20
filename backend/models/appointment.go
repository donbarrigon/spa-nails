package models

import (
	"time"

	"go.laravel.com/db"
)

// AppointmentSource dice quién creó la cita: el cliente la pide y espera la
// confirmación; la del personal entra confirmada.
type AppointmentSource string

const (
	SourceCustomer AppointmentSource = "customer"
	SourceStaff    AppointmentSource = "staff"
)

// Appointment es una cita: un titular y sus ítems. El titular reserva y
// paga; puede reservar solo para otras personas. Sin UserID es un cliente no
// registrado que agendó el personal: solo nombre y teléfono, sin avisos.
type Appointment struct {
	ID     int64  `json:"id,string"`
	UserID *int64 `json:"user_id,string"`
	// CustomerName y CustomerPhone son los del titular al reservar.
	CustomerName  string            `json:"customer_name"`
	CustomerPhone *string           `json:"customer_phone"`
	Source        AppointmentSource `json:"source"`
	CreatedBy     *int64            `json:"created_by,string"`
	Notes         string            `json:"notes" db:",default"`
	// PaymentMethod es cómo piensa pagar: cash, online o nil (no dijo).
	PaymentMethod *PaymentMethod `json:"payment_method"`
	// StartsAt y EndsAt van del primer ítem al último.
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	// RemindedAt es cuándo se mandó el recordatorio al titular.
	RemindedAt *time.Time `json:"-"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Items []AppointmentItem `json:"items,omitzero" model:"has_many"`
	// Requests van en booking.View, con el recargo sugerido.
	Requests []AppointmentRequest `json:"-" model:"has_many"`
}

// Total es la suma de los ítems que siguen en pie, con el descuento de su
// promoción, en pesos.
func (a *Appointment) Total() int64 {
	var total int64
	for _, item := range a.Items {
		if item.Status.IsActive() {
			total += item.Price() - item.PromotionDiscount
		}
	}

	return total
}

// ItemStatus es el estado de un ítem de la cita.
type ItemStatus string

const (
	// StatusPending espera que la manicurista confirme; ya ocupa el horario.
	StatusPending    ItemStatus = "pending"
	StatusConfirmed  ItemStatus = "confirmed"
	StatusRejected   ItemStatus = "rejected"
	StatusInProgress ItemStatus = "in_progress"
	StatusCompleted  ItemStatus = "completed"
	StatusCancelled  ItemStatus = "cancelled"
	StatusNoShow     ItemStatus = "no_show"
)

var ItemStatuses = []ItemStatus{
	StatusPending, StatusConfirmed, StatusRejected, StatusInProgress, StatusCompleted, StatusCancelled, StatusNoShow,
}

// BusyStatuses son los que ocupan a la manicurista.
var BusyStatuses = []ItemStatus{StatusPending, StatusConfirmed, StatusInProgress, StatusCompleted}

// IsActive dice si el ítem sigue en pie (ocupa el horario y se cobra).
func (s ItemStatus) IsActive() bool {
	for _, busy := range BusyStatuses {
		if s == busy {
			return true
		}
	}

	return false
}

// AppointmentItem es lo que se le hace a una persona de la cita: un servicio
// con sus extras, por una manicurista, a una hora. Nombre, precio y duración
// son copias del catálogo al reservar: cambiar el catálogo no los toca.
type AppointmentItem struct {
	ID            int64 `json:"id,string"`
	AppointmentID int64 `json:"appointment_id,string"`
	Position      int   `json:"position"`
	// PersonName es solo el nombre de quien recibe el servicio.
	PersonName         string               `json:"person_name"`
	ServiceID          int64                `json:"service_id,string"`
	ServiceName        string               `json:"service_name"`
	ServicePrice       int64                `json:"service_price"`
	ServiceDurationMin int                  `json:"service_duration_min"`
	Extras             db.JSON[[]ItemExtra] `json:"extras"`
	EmployeeID         int64                `json:"employee_id,string"`
	EmployeeName       string               `json:"employee_name"`
	StartsAt           time.Time            `json:"starts_at"`
	EndsAt             time.Time            `json:"ends_at"`
	Status             ItemStatus           `json:"status"`
	// StatusReason es el motivo del rechazo.
	StatusReason *string `json:"status_reason"`
	// Requested es lo que se pidió, si al cerrar el servicio se cobró otro
	// servicio u otros extras.
	Requested *db.JSON[RequestedService] `json:"requested"`
	// PromotionID, PromotionName y PromotionDiscount son la promoción del
	// servicio al reservar (o al cerrar, si cambió el servicio), congelada.
	PromotionID       *int64 `json:"promotion_id,string"`
	PromotionName     string `json:"promotion_name" db:",default"`
	PromotionDiscount int64  `json:"promotion_discount" db:",default"`
	// LateNotifiedAt es cuándo se avisó que la persona no llegó.
	LateNotifiedAt *time.Time `json:"-"`
	// UnconfirmedNotifiedAt es cuándo se avisó que venció sin confirmar.
	UnconfirmedNotifiedAt *time.Time `json:"-"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// ItemExtra es la copia de un extra marcado, con el precio y la duración del
// servicio.
type ItemExtra struct {
	ExtraID     ID     `json:"extra_id"`
	Name        string `json:"name"`
	Price       int64  `json:"price"`
	DurationMin int    `json:"duration_min"`
}

// Price es el servicio más sus extras.
func (i *AppointmentItem) Price() int64 {
	total := i.ServicePrice
	for _, extra := range i.Extras.V {
		total += extra.Price
	}

	return total
}

// RequestedService es la copia de lo pedido: el servicio con sus extras.
type RequestedService struct {
	ServiceID    ID          `json:"service_id"`
	ServiceName  string      `json:"service_name"`
	ServicePrice int64       `json:"service_price"`
	Extras       []ItemExtra `json:"extras"`
}
