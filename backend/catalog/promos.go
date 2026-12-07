package catalog

import (
	"strconv"

	"app/promotions"
)

// WithPromo pone en la tarjeta el precio de la promoción vigente del
// servicio, si tiene: la insignia Promo y el precio tachado salen solos.
func (c Card) WithPromo(active promotions.Active) Card {
	id, _ := strconv.ParseInt(c.ID, 10, 64)
	if promotion, discount, ok := active.Best(id, c.Price); ok {
		c.PromoPrice = new(c.Price - discount)
		c.PromoTitle = promotion.Title
	}

	return c
}

// WithPromo pone la promoción en el detalle y en sus recomendados.
func (d Detail) WithPromo(active promotions.Active) Detail {
	d.Card = d.Card.WithPromo(active)
	for i := range d.Recommended {
		d.Recommended[i] = d.Recommended[i].WithPromo(active)
	}

	return d
}

// WithPromo es lo mismo para la tarjeta de la web: Price pasa a ser el de
// la promoción y OldPrice el tachado.
func (c CardView) WithPromo(active promotions.Active, price int64) CardView {
	id, _ := strconv.ParseInt(c.ID, 10, 64)
	if promotion, discount, ok := active.Best(id, price); ok {
		c.OldPrice, c.Price = c.Price, Money(price-discount)
		c.Badge, c.PromoTitle = "Promo", promotion.Title
	}

	return c
}

// WithPromo pone la promoción en el detalle de la web y en sus tarjetas de
// recomendados.
func (d DetailView) WithPromo(active promotions.Active, prices map[string]int64) DetailView {
	d.Card = d.Card.WithPromo(active, prices[d.Card.ID])
	for i := range d.Sections {
		for j := range d.Sections[i].Cards {
			card := d.Sections[i].Cards[j]
			d.Sections[i].Cards[j] = card.WithPromo(active, prices[card.ID])
		}
	}

	return d
}
