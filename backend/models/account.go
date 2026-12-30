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

// Account es la cuenta (no factura) de una cita, una por cita, o de una venta
// en el local sin cita (AppointmentID nil, la abre CreatedBy). Guarda copia de
// cada línea; cambiar el catálogo no la toca. Sin UserID es de un cliente no
// registrado: el personal registra el pago.
type Account struct {
	ID            int64         `json:"id,string"`
	AppointmentID *int64        `json:"appointment_id,string"`
	UserID        *int64        `json:"user_id,string"`
	CustomerName  string        `json:"customer_name"`
	ShowNames     bool          `json:"show_names"`
	Status        AccountStatus `json:"status"`
	Total         int64         `json:"total"`
	// Tax es el IVA incluido en Total.
	Tax int64 `json:"tax"`
	// Paid es lo pagado aprobado; Credited, lo que de eso pasó al saldo a
	// favor porque la cuenta bajó o se anuló.
	Paid            int64      `json:"paid"`
	Credited        int64      `json:"credited"`
	DiscountCodeID  *int64     `json:"discount_code_id,string"`
	VoidReason      string     `json:"void_reason" db:",default"`
	VoidedBy        *int64     `json:"voided_by,string"`
	VoidedAt        *time.Time `json:"voided_at"`
	ReadyNotifiedAt *time.Time `json:"-"`
	CreatedBy       *int64     `json:"created_by,string"`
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
	// LineProduct es un producto vendido: salió del inventario de la tienda.
	LineProduct LineKind = "product"
)

// AccountLine es una línea de la cuenta. UnitPrice es negativo en los
// descuentos. Auto son las que salen de los ítems de la cita (servicio,
// extras y su descuento) y se rehacen cuando la cita cambia.
type AccountLine struct {
	ID          int64    `json:"id,string"`
	AccountID   int64    `json:"account_id,string"`
	Kind        LineKind `json:"kind"`
	Description string   `json:"description"`
	UnitPrice   int64    `json:"unit_price"`
	Quantity    int      `json:"quantity"`
	Auto        bool     `json:"auto"`
	ItemID      *int64   `json:"item_id,string"`
	SourceID    *int64   `json:"source_id,string"`
	// VariantID es el producto vendido; UnitCost, su costo promedio al venderlo.
	VariantID *int64 `json:"variant_id,string"`
	UnitCost  int64  `json:"-" db:",default"`
	// StockOut es cuánto de Quantity ya salió de la tienda: sale al quedar
	// pagada la cuenta.
	StockOut int `json:"stock_out" db:",default"`
	// ReturnStatus: al anular la cuenta, lo que salió queda por revisar
	// hasta que el encargado diga si volvió a la tienda.
	ReturnStatus *ReturnStatus `json:"return_status"`
	// TaxRate es el porcentaje de IVA congelado al crear la línea y TaxAmount,
	// el IVA incluido en ella.
	TaxRate    int       `json:"tax_rate" db:",default"`
	TaxAmount  int64     `json:"tax_amount" db:",default"`
	PersonName string    `json:"person_name" db:",default"`
	Reason     string    `json:"reason" db:",default"`
	CreatedBy  *int64    `json:"created_by,string"`
	Position   int       `json:"position"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ReturnStatus es si lo vendido en una cuenta anulada volvió a la tienda.
type ReturnStatus string

const (
	ReturnPending  ReturnStatus = "pending"
	ReturnReturned ReturnStatus = "returned"
	ReturnKept     ReturnStatus = "kept"
)

// Amount es el precio por la cantidad.
func (l *AccountLine) Amount() int64 { return l.UnitPrice * int64(l.Quantity) }

// IncludedTax es el IVA incluido en amount con rate por ciento, redondeado.
func IncludedTax(amount int64, rate int) int64 {
	if rate <= 0 {
		return 0
	}
	tax, base := amount*int64(rate), int64(100+rate)
	if tax < 0 {
		return -((-tax + base/2) / base)
	}

	return (tax + base/2) / base
}

// TaxRates son las tarifas de IVA que se pueden poner a un producto o
// servicio.
var TaxRates = []int{0, 5, 19}

// PaymentMethod es cómo se pagó (o cómo piensa pagar el cliente).
type PaymentMethod string

const (
	PayCash    PaymentMethod = "cash"
	PayOnline  PaymentMethod = "online"
	PayBalance PaymentMethod = "balance"
	// PayTransfer y PayCard se cobran en el local con la imagen del pago.
	PayTransfer PaymentMethod = "transfer"
	PayCard     PaymentMethod = "card"
)

// NeedsReceipt dice si el pago lleva imagen obligatoria.
func (m PaymentMethod) NeedsReceipt() bool { return m == PayTransfer || m == PayCard }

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
	// Receipt es la imagen del pago en el disco privado: solo la ven el
	// titular y el personal que ve la cuenta.
	Receipt    *db.JSON[FileAttachment] `json:"receipt"`
	RecordedBy *int64                   `json:"recorded_by,string"`
	CreatedAt  time.Time                `json:"created_at"`
	UpdatedAt  time.Time                `json:"updated_at"`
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

// CodeScope es a qué servicios o productos aplica un código: a todos, a los
// de la lista o a ninguno.
type CodeScope string

const (
	ScopeAll  CodeScope = "all"
	ScopeSome CodeScope = "some"
	ScopeNone CodeScope = "none"
)

// DiscountCode es un código de descuento. Uses cuenta los usos; cada uso
// queda en DiscountCodeUse. Aplica a los servicios y productos que digan sus
// alcances (ServiceIDs y ProductIDs solo cuentan con ScopeSome).
type DiscountCode struct {
	ID             int64         `json:"id,string"`
	Code           string        `json:"code"`
	Kind           DiscountKind  `json:"kind"`
	Value          int64         `json:"value"`
	ServiceScope   CodeScope     `json:"service_scope" db:",default"`
	ServiceIDs     db.JSON[[]ID] `json:"service_ids" db:"service_ids"`
	ProductScope   CodeScope     `json:"product_scope" db:",default"`
	ProductIDs     db.JSON[[]ID] `json:"product_ids" db:"product_ids"`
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
