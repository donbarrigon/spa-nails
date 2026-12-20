package models

import (
	"time"

	"go.laravel.com/db"
)

// InternalOrderStatus es en qué va un pedido interno.
type InternalOrderStatus string

const (
	OrderRequested InternalOrderStatus = "requested"
	OrderApproved  InternalOrderStatus = "approved"
	OrderRejected  InternalOrderStatus = "rejected"
	// OrderDelivered: ya salió de la tienda y entró al spa.
	OrderDelivered InternalOrderStatus = "delivered"
)

// InternalOrder es lo que el spa le pide a la tienda para gastarlo en los
// servicios. No es una venta: al entregarlo queda como gasto, al costo.
type InternalOrder struct {
	ID    int64                   `json:"id,string"`
	Lines db.JSON[[]InternalLine] `json:"lines" db:"lines"`
	Note  string                  `json:"note" db:",default"`
	// RequesterName es copia del nombre de quien lo pidió.
	RequestedBy   int64               `json:"requested_by,string"`
	RequesterName string              `json:"requester_name"`
	Status        InternalOrderStatus `json:"status"`
	// DecisionNote es lo que el encargado le dice a quien pidió.
	DecisionNote string     `json:"decision_note" db:",default"`
	DecidedBy    *int64     `json:"decided_by,string"`
	DecidedAt    *time.Time `json:"decided_at"`
	DeliveredBy  *int64     `json:"delivered_by,string"`
	DeliveredAt  *time.Time `json:"delivered_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Cost es el gasto del pedido: lo entregado menos lo devuelto, al costo que
// tenía al entregarlo.
func (o *InternalOrder) Cost() int64 {
	var total int64
	for _, line := range o.Lines.V {
		total += (line.Quantity - line.Returned) * line.UnitCost
	}

	return total
}

// InternalLine es un producto del pedido. Quantity es lo aprobado (0 = no se
// aprobó); UnitCost, el costo promedio al entregar.
type InternalLine struct {
	VariantID   ID     `json:"variant_id"`
	Description string `json:"description"`
	Requested   int64  `json:"requested"`
	Quantity    int64  `json:"quantity"`
	Returned    int64  `json:"returned"`
	UnitCost    int64  `json:"unit_cost"`
}

// Container es un envase que el spa empezó. Mientras está abierto sigue
// contando en las existencias del spa; al terminarlo sale una unidad.
type Container struct {
	ID          int64  `json:"id,string"`
	VariantID   int64  `json:"variant_id,string"`
	Description string `json:"description"`
	// UserID es quien lo usa; nil = lo usa todo el spa.
	UserID     *int64     `json:"user_id,string"`
	OpenedBy   int64      `json:"opened_by,string"`
	OpenedAt   time.Time  `json:"opened_at"`
	FinishedBy *int64     `json:"finished_by,string"`
	FinishedAt *time.Time `json:"finished_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
