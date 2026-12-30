package models

import (
	"time"

	"go.laravel.com/db"
)

// Product es un producto de la tienda. El precio y el código de barras van
// en sus variantes (tono, tamaño): siempre tiene al menos una.
type Product struct {
	ID          int64  `json:"id,string"`
	Name        string `json:"name"`
	Brand       string `json:"brand" db:",default"`
	Category    string `json:"category"`
	Description string `json:"description" db:",default"`
	// ForSale: se vende en la tienda. InternalUse: lo gasta el spa. Puede ser
	// ambos; sin ForSale no se publica.
	ForSale     bool `json:"for_sale"`
	InternalUse bool `json:"internal_use"`
	// ExpectedServices es cuántos servicios debería rendir un envase; 0 = no
	// se sabe. ServiceIDs son los servicios que lo gastan; vacío = todos.
	ExpectedServices int           `json:"expected_services" db:",default"`
	ServiceIDs       db.JSON[[]ID] `json:"service_ids" db:"service_ids"`
	// TaxRate es el porcentaje de IVA (TaxRates); solo se cobra con el IVA
	// encendido en la configuración.
	TaxRate     int                     `json:"tax_rate" db:",default"`
	Images      db.JSON[[]ProductImage] `json:"images" db:"images"`
	PublishedAt *time.Time              `json:"published_at"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`

	Variants []ProductVariant `json:"variants,omitzero" model:"has_many"`
}

// ProductImage es una foto de la galería; la primera es la principal. Con
// VariantID es la foto de esa variante.
type ProductImage struct {
	Path      string `json:"path"`
	VariantID *ID    `json:"variant_id"`
}

// ProductVariant es una presentación del producto: lo que se escanea, se
// cuenta y se vende. Name va vacío si el producto tiene una sola.
type ProductVariant struct {
	ID        int64   `json:"id,string"`
	ProductID int64   `json:"product_id,string"`
	Name      string  `json:"name" db:",default"`
	Barcode   *string `json:"barcode"`
	Price     int64   `json:"price"`
	Position  int     `json:"position"`
	// StockStore es lo que hay para vender y StockSpa lo que el spa tiene en
	// uso: solo cambian con un movimiento (paquete inventory). Con Min* o
	// menos, sale como por acabarse.
	StockStore int64 `json:"stock_store" db:",default"`
	StockSpa   int64 `json:"stock_spa" db:",default"`
	MinStore   int64 `json:"min_store" db:",default"`
	MinSpa     int64 `json:"min_spa" db:",default"`
	// AverageCost es el costo promedio de lo que hay; LastCost, el de la
	// última compra.
	AverageCost int64     `json:"average_cost" db:",default"`
	LastCost    int64     `json:"last_cost" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
