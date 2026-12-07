package catalog

import (
	"strconv"

	"app/models"
)

// Card es una tarjeta del catálogo en la API.
type Card struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	ShortDescription string `json:"short_description"`
	// Price es el precio del servicio, sin extras.
	Price       int64       `json:"price"`
	DurationMin int         `json:"duration_min"`
	Category    string      `json:"category"`
	Card        models.Card `json:"card"`
	// HasExtras avisa que puede tener costo adicional.
	HasExtras bool `json:"has_extras"`
	// PromoPrice es el precio con la promoción vigente (Price va tachado);
	// null sin promoción.
	PromoPrice *int64 `json:"promo_price"`
	PromoTitle string `json:"promo_title,omitempty"`
}

// Detail es el detalle de un servicio en la API. Las secciones van tal cual; las de
// extras y recomendados se pintan con Extras y Recommended.
type Detail struct {
	Card
	Sections    []models.Section `json:"sections"`
	Extras      []ExtraOption    `json:"extras"`
	Recommended []Card           `json:"recommended"`
}

type ExtraOption struct {
	ExtraID     models.ID `json:"extra_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	DurationMin int       `json:"duration_min"`
}

func CardOf(id int64, content models.ServiceContent) Card {
	card := Card{
		ID:               strconv.FormatInt(id, 10),
		Name:             content.Name,
		ShortDescription: content.ShortDescription,
		Price:            content.Price,
		DurationMin:      content.DurationMin,
		Category:         content.Category,
		Card:             content.Card,
	}
	for _, extra := range content.Extras {
		card.HasExtras = card.HasExtras || extra.Active
	}

	return card
}

// DetailOf solo lleva los extras activos del servicio que siguen activos en
// el catálogo, con el precio y la duración de este servicio.
func DetailOf(id int64, content models.ServiceContent, extras []models.Extra, recommended []models.Service) Detail {
	detail := Detail{Card: CardOf(id, content), Sections: content.Sections, Extras: []ExtraOption{}, Recommended: []Card{}}
	for _, offered := range content.Extras {
		for _, extra := range extras {
			if offered.Active && extra.ID == int64(offered.ExtraID) {
				detail.Extras = append(detail.Extras, ExtraOption{
					ExtraID:     offered.ExtraID,
					Name:        extra.Name,
					Description: extra.Description,
					Price:       offered.Price,
					DurationMin: offered.DurationMin,
				})
			}
		}
	}
	detail.HasExtras = len(detail.Extras) > 0
	for _, service := range recommended {
		detail.Recommended = append(detail.Recommended, CardOf(service.ID, service.Published.V))
	}
	if detail.Sections == nil {
		detail.Sections = []models.Section{}
	}

	return detail
}
