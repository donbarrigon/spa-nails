package models

import (
	"time"

	"go.laravel.com/db"
)

// RequestKind es lo que pide el cliente fuera de plazo.
type RequestKind string

const (
	RequestCancel     RequestKind = "cancel"
	RequestReschedule RequestKind = "reschedule"
)

// RequestStatus es en qué va la solicitud.
type RequestStatus string

const (
	RequestPending  RequestStatus = "pending"
	RequestApproved RequestStatus = "approved"
	RequestRejected RequestStatus = "rejected"
)

// AppointmentRequest es una solicitud de cancelar o reprogramar fuera de
// plazo. Mientras está pendiente la cita sigue en pie con sus horarios; el
// horario preferido no se aparta hasta que el personal lo confirme.
type AppointmentRequest struct {
	ID                int64         `json:"id,string"`
	AppointmentID     int64         `json:"appointment_id,string"`
	Kind              RequestKind   `json:"kind"`
	ItemIDs           db.JSON[[]ID] `json:"item_ids" db:"item_ids"`
	Reason            string        `json:"reason" db:",default"`
	PreferredStartsAt *time.Time    `json:"preferred_starts_at"`
	Status            RequestStatus `json:"status" db:",default"`
	CreatedBy         *int64        `json:"created_by,string"`
	DecidedBy         *int64        `json:"decided_by,string"`
	DecidedAt         *time.Time    `json:"decided_at"`
	DecisionNote      string        `json:"decision_note" db:",default"`
	// Surcharge es el recargo por cancelar tarde, en pesos; 0 = sin recargo.
	Surcharge int64     `json:"surcharge" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
