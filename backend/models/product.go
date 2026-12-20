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
	ForSale     bool                    `json:"for_sale"`
	InternalUse bool                    `json:"internal_use"`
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
	ID        int64     `json:"id,string"`
	ProductID int64     `json:"product_id,string"`
	Name      string    `json:"name" db:",default"`
	Barcode   *string   `json:"barcode"`
	Price     int64     `json:"price"`
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
