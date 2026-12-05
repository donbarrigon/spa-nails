package models

import "time"

// Extra es un adicional del catálogo (figuritas, arte a mano, piedras...). El
// precio y la duración reales los pone cada servicio (ServiceExtra); los de
// aquí solo precargan el formulario.
type Extra struct {
	ID                   int64     `json:"id,string"`
	Name                 string    `json:"name"`
	Description          string    `json:"description"`
	Category             string    `json:"category"`
	SuggestedPrice       int64     `json:"suggested_price"`
	SuggestedDurationMin int       `json:"suggested_duration_min"`
	Active               bool      `json:"active"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}
