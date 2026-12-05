package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
)

// Trash es un registro en la papelera (ver el paquete trash). Data tiene
// todas sus columnas, también las que la API no muestra, para devolverlo a
// su tabla tal cual.
type Trash struct {
	ID        int64                    `json:"id,string"`
	Entity    string                   `json:"entity"`
	EntityID  int64                    `json:"entity_id,string"`
	Data      db.JSON[json.RawMessage] `json:"-"`
	DeletedBy *int64                   `json:"deleted_by,string"`
	DeletedAt time.Time                `json:"deleted_at"`
}

func (Trash) TableName() string { return "trash" }
