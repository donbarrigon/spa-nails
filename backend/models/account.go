package models

import (
	"time"

	"go.laravel.com/db"
)

// AccountStatus es en qué va la cuenta.
type AccountStatus string

const (
	AccountPending AccountStatus = "pending"
	AccountPaid    AccountStatus = "paid"
	AccountVoid    AccountStatus = "void"
)

// Account es la cuenta de una cita (no factura): una por cita, a nombre del
// titular. Guarda copia de cada línea; cambiar el catálogo no la toca.
// Sin UserID es de un cliente no registrado: el personal registra el pago.
type Account struct {
	ID            int64         `json:"id,string"`
	AppointmentID int64         `json:"appointment_id,string"`
	UserID        *int64        `json:"user_id,string"`
	CustomerName  string        `json:"customer_name"`
	ShowNames     bool          `json:"show_names"`
	Status        AccountStatus `json:"status"`
	Total         int64         `json:"total"`
	// Paid es lo pagado aprobado; Credited, lo que de eso pasó al saldo a
	// favor porque la cuenta bajó o se anuló.
	Paid            int64      `json:"paid"`
	Credited        int64      `json:"credited"`
	DiscountCodeID  *int64     `json:"discount_code_id,string"`
	VoidReason      string     `json:"void_reason" db:",default"`
	VoidedBy        *int64     `json:"voided_by,string"`
	VoidedAt        *time.Time `json:"voided_at"`
	ReadyNotifiedAt *time.Time `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Lines    []AccountLine    `json:"lines,omitzero" model:"has_many"`
	Payments []AccountPayment `json:"payments,omitzero" model:"has_many"`
}

// Due es lo que falta por pagar.
func (a *Account) Due() int64 {
	return max(a.Total-(a.Paid-a.Credited), 0)
}

// LineKind es de dónde sale una línea de la cuenta.
type LineKind string

const (
	LineService   LineKind = "service"
	LineExtra     LineKind = "extra"
	LineHome      LineKind = "home"
	LineSurcharge LineKind = "surcharge"
	LineManual    LineKind = "manual"
	LineDiscount  LineKind = "discount"
)

// AccountLine es una línea de la cuenta. UnitPrice es negativo en los
// descuentos. Auto son las que salen de los ítems de la cita (servicio,
// extras y su descuento) y se rehacen cuando la cita cambia.
type AccountLine struct {
	ID          int64     `json:"id,string"`
	AccountID   int64     `json:"account_id,string"`
	Kind        LineKind  `json:"kind"`
	Description string    `json:"description"`
	UnitPrice   int64     `json:"unit_price"`
	Quantity    int       `json:"quantity"`
	Auto        bool      `json:"auto"`
	ItemID      *int64    `json:"item_id,string"`
	SourceID    *int64    `json:"source_id,string"`
	PersonName  string    `json:"person_name" db:",default"`
	Reason      string    `json:"reason" db:",default"`
	CreatedBy   *int64    `json:"created_by,string"`
	Position    int       `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Amount es el precio por la cantidad.
func (l *AccountLine) Amount() int64 { return l.UnitPrice * int64(l.Quantity) }

// PaymentMethod es cómo se pagó (o cómo piensa pagar el cliente).
type PaymentMethod string

const (
	PayCash    PaymentMethod = "cash"
	PayOnline  PaymentMethod = "online"
	PayBalance PaymentMethod = "balance"
)

// PaymentStatus: los pagos en línea quedan pending hasta que Wompi avisa.
type PaymentStatus string

const (
	PaymentPending  PaymentStatus = "pending"
	PaymentApproved PaymentStatus = "approved"
	PaymentDeclined PaymentStatus = "declined"
)

// AccountPayment es un pago de la cuenta; una cuenta admite varios.
type AccountPayment struct {
	ID            int64         `json:"id,string"`
	AccountID     int64         `json:"account_id,string"`
	Method        PaymentMethod `json:"method"`
	Amount        int64         `json:"amount"`
	Status        PaymentStatus `json:"status"`
	Reference     *string       `json:"reference"`
	TransactionID *string       `json:"-"`
	RecordedBy    *int64        `json:"recorded_by,string"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

// BalanceKind: el saldo a favor entra por una cuenta que bajó o se anuló y
// sale como pago de otra cuenta o como devolución fuera de la app.
type BalanceKind string

const (
	BalanceCredit  BalanceKind = "credit"
	BalancePayment BalanceKind = "payment"
	BalanceRefund  BalanceKind = "refund"
)

// BalanceMovement es un movimiento del saldo a favor; el saldo es su suma.
type BalanceMovement struct {
	ID        int64       `json:"id,string"`
	UserID    int64       `json:"user_id,string"`
	Amount    int64       `json:"amount"`
	Kind      BalanceKind `json:"kind"`
	AccountID *int64      `json:"account_id,string"`
	Note      string      `json:"note" db:",default"`
	CreatedBy *int64      `json:"created_by,string"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// DiscountKind es cómo descuenta un código o una promoción. KindPrice (solo
// promociones) deja el servicio en un precio especial.
type DiscountKind string

const (
	KindPercent DiscountKind = "percent"
	KindAmount  DiscountKind = "amount"
	KindPrice   DiscountKind = "price"
)

// CodeReason es por qué se dio un código.
type CodeReason string

const (
	ReasonBirthday          CodeReason = "birthday"
	ReasonCompensation      CodeReason = "compensation"
	ReasonReferral          CodeReason = "referral"
	ReasonLocalCancellation CodeReason = "local_cancellation"
	ReasonOther             CodeReason = "other"
)

var CodeReasons = []CodeReason{ReasonBirthday, ReasonCompensation, ReasonReferral, ReasonLocalCancellation, ReasonOther}

// DiscountCode es un código de descuento. Uses cuenta los usos; cada uso
// queda en DiscountCodeUse. Sin ServiceIDs aplica a todo el catálogo.
type DiscountCode struct {
	ID             int64         `json:"id,string"`
	Code           string        `json:"code"`
	Kind           DiscountKind  `json:"kind"`
	Value          int64         `json:"value"`
	ServiceIDs     db.JSON[[]ID] `json:"service_ids" db:"service_ids"`
	StartsAt       *time.Time    `json:"starts_at"`
	EndsAt         *time.Time    `json:"ends_at"`
	MaxUses        *int          `json:"max_uses"`
	MaxUsesPerUser *int          `json:"max_uses_per_user"`
	UserID         *int64        `json:"user_id,string"`
	Reason         CodeReason    `json:"reason"`
	Note           string        `json:"note" db:",default"`
	Uses           int           `json:"uses"`
	CreatedBy      *int64        `json:"created_by,string"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// DiscountCodeUse es un uso del código en una cuenta.
type DiscountCodeUse struct {
	ID             int64     `json:"id,string"`
	DiscountCodeID int64     `json:"discount_code_id,string"`
	UserID         *int64    `json:"user_id,string"`
	AccountID      int64     `json:"account_id,string"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
