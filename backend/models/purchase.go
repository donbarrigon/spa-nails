package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Supplier es a quien se le compran los productos.
type Supplier struct {
	ID        int64     `json:"id,string"`
	Name      string    `json:"name"`
	TaxID     string    `json:"tax_id" db:",default"`
	Phone     string    `json:"phone" db:",default"`
	Email     string    `json:"email" db:",default"`
	Note      string    `json:"note" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PurchaseOrder es lo que se le pide a un proveedor. Puede llegar en varias
// compras. ClosedAt es cuando se dejó de esperar lo que falta.
type PurchaseOrder struct {
	ID           int64                `json:"id,string"`
	SupplierID   int64                `json:"supplier_id,string"`
	SupplierName string               `json:"supplier_name"`
	Lines        db.JSON[[]OrderLine] `json:"lines" db:"lines"`
	Note         string               `json:"note" db:",default"`
	ClosedAt     *time.Time           `json:"closed_at"`
	CreatedBy    *int64               `json:"created_by,string"`
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
}

// OrderLine es un producto pedido. Description es copia de su nombre.
type OrderLine struct {
	VariantID   ID     `json:"variant_id"`
	Description string `json:"description"`
	Quantity    int64  `json:"quantity"`
}

// PurchaseStatus es en qué va el ingreso de una compra.
type PurchaseStatus string

const (
	PurchaseOpen   PurchaseStatus = "open"
	PurchaseClosed PurchaseStatus = "closed"
)

// Purchase es el ingreso de una factura de compra. Abierta, HolderID es
// quien la está ingresando (una a la vez); al cerrarla entran las
// existencias y solo el admin la reabre.
type Purchase struct {
	ID              int64  `json:"id,string"`
	SupplierID      int64  `json:"supplier_id,string"`
	SupplierName    string `json:"supplier_name"`
	PurchaseOrderID *int64 `json:"purchase_order_id,string"`
	InvoiceNumber   string `json:"invoice_number"`
	// InvoiceDate y InvoiceTotal son los de la factura; el total es para
	// compararlo con la suma de las líneas.
	InvoiceDate  *date.Date               `json:"invoice_date"`
	InvoiceTotal *int64                   `json:"invoice_total"`
	File         *db.JSON[FileAttachment] `json:"file"`
	Note         string                   `json:"note" db:",default"`
	Status       PurchaseStatus           `json:"status"`
	HolderID     int64                    `json:"holder_id,string"`
	// ReceivedAt es la primera vez que se cerró: cuándo entraron las
	// existencias. Nil = nunca se ha cerrado.
	ReceivedAt *time.Time `json:"received_at"`
	CreatedBy  *int64     `json:"created_by,string"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Lines []PurchaseLine `json:"lines,omitzero" model:"has_many"`
}

// PurchaseLine es un producto de la factura. Applied* es lo que ya entró al
// inventario: al cerrar una compra reabierta solo se ajusta la diferencia.
type PurchaseLine struct {
	ID              int64     `json:"id,string"`
	PurchaseID      int64     `json:"purchase_id,string"`
	VariantID       int64     `json:"variant_id,string"`
	Description     string    `json:"description"`
	Quantity        int64     `json:"quantity"`
	UnitCost        int64     `json:"unit_cost"`
	AppliedQuantity int64     `json:"applied_quantity"`
	AppliedCost     int64     `json:"applied_cost"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// StockLocation es dónde está el producto: Store se puede vender, Spa está
// en uso.
type StockLocation string

const (
	StockStore StockLocation = "store"
	StockSpa   StockLocation = "spa"
)

// StockKind es por qué cambiaron las existencias.
type StockKind string

const (
	// StockPurchase es lo que entra (o se corrige) al cerrar una compra.
	StockPurchase StockKind = "purchase"
	// StockCount es el ajuste a lo que se contó.
	StockCount  StockKind = "count"
	StockDamage StockKind = "damage"
	StockLoss   StockKind = "loss"
	// StockInternalOrder pasa de la tienda al spa; StockInternalReturn vuelve
	// sin abrir.
	StockInternalOrder  StockKind = "internal_order"
	StockInternalReturn StockKind = "internal_return"
	// StockFinished es un envase que el spa terminó.
	StockFinished StockKind = "finished"
	// StockSale sale de la tienda al vender en el local; StockSaleReturn
	// vuelve al quitarlo de la cuenta o anularla.
	StockSale       StockKind = "sale"
	StockSaleReturn StockKind = "sale_return"
)

// StockMovement es un cambio de las existencias de una variante: positivo
// entra, negativo sale. Balance es lo que quedó.
type StockMovement struct {
	ID              int64         `json:"id,string"`
	VariantID       int64         `json:"variant_id,string"`
	Location        StockLocation `json:"location"`
	Kind            StockKind     `json:"kind"`
	Quantity        int64         `json:"quantity"`
	Balance         int64         `json:"balance"`
	UnitCost        int64         `json:"unit_cost"`
	PurchaseID      *int64        `json:"purchase_id,string"`
	InternalOrderID *int64        `json:"internal_order_id,string"`
	ContainerID     *int64        `json:"container_id,string"`
	AccountID       *int64        `json:"account_id,string"`
	Reason          string        `json:"reason" db:",default"`
	CreatedBy       *int64        `json:"created_by,string"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}
