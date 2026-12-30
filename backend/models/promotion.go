package models

import (
	"time"

	"go.laravel.com/db"
)

// Promotion es una promoción del catálogo: mientras está publicada y
// vigente, sus servicios llevan la insignia Promo y el precio tachado. No
// se combina con un código: en la cuenta se aplica el mejor.
type Promotion struct {
	ID          int64         `json:"id,string"`
	Title       string        `json:"title"`
	Description string        `json:"description" db:",default"`
	Image       *string       `json:"image"`
	ServiceIDs  db.JSON[[]ID] `json:"service_ids" db:"service_ids"`
	Kind        DiscountKind  `json:"kind"`
	Value       int64         `json:"value"`
	StartsAt    time.Time     `json:"starts_at"`
	EndsAt      time.Time     `json:"ends_at"`
	// PinnedUntil pone sus servicios primero en el catálogo hasta esa fecha.
	PinnedUntil *time.Time `json:"pinned_until"`
	PublishedAt *time.Time `json:"published_at"`
	// AnnouncedAt es cuándo se envió a quienes aceptaron promociones: solo
	// la primera vez que se publica.
	AnnouncedAt *time.Time `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ActiveAt dice si la promoción está publicada y vigente en now.
func (p *Promotion) ActiveAt(now time.Time) bool {
	return p.PublishedAt != nil && !now.Before(p.StartsAt) && now.Before(p.EndsAt)
}

// Applies dice si la promoción es para serviceID.
func (p *Promotion) Applies(serviceID int64) bool {
	for _, id := range p.ServiceIDs.V {
		if int64(id) == serviceID {
			return true
		}
	}

	return false
}

// Discount es cuánto le quita a un servicio de price pesos.
func (p *Promotion) Discount(price int64) int64 {
	return discount(p.Kind, p.Value, price)
}

// discount es lo que kind/value le quita a price, sin pasar de price.
func discount(kind DiscountKind, value, price int64) int64 {
	var off int64
	switch kind {
	case KindPercent:
		off = price * value / 100
	case KindAmount:
		off = value
	case KindPrice:
		off = price - value
	}

	return min(max(off, 0), price)
}

// Discount es cuánto le quita el código a price pesos.
func (c *DiscountCode) Discount(price int64) int64 {
	return discount(c.Kind, c.Value, price)
}

// Applies dice si el código sirve para serviceID.
func (c *DiscountCode) Applies(serviceID int64) bool {
	return c.ServiceScope.includes(c.ServiceIDs.V, serviceID)
}

// AppliesProduct dice si el código sirve para productID.
func (c *DiscountCode) AppliesProduct(productID int64) bool {
	return c.ProductScope.includes(c.ProductIDs.V, productID)
}

func (s CodeScope) includes(ids []ID, id int64) bool {
	switch s {
	case ScopeAll:
		return true
	case ScopeSome:
		for _, each := range ids {
			if int64(each) == id {
				return true
			}
		}
	}

	return false
}

// PromotionView marca que el usuario ya vio la promoción en el aviso al
// entrar.
type PromotionView struct {
	ID          int64     `json:"id,string"`
	UserID      int64     `json:"user_id,string"`
	PromotionID int64     `json:"promotion_id,string"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
