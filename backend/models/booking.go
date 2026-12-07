package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Roles del personal que crea el seeder roles.
const (
	// RoleManicurist lo recibe quien se agrega al personal: ve y atiende sus
	// propias citas.
	RoleManicurist = "manicurist"
	// RoleManager es el encargado: agenda, reasigna y configura.
	RoleManager = "manager"
)

// Closure es un día en que el local no abre (festivo o fecha especial). El
// cliente no puede reservar ese día; el personal sí.
type Closure struct {
	ID        int64     `json:"id,string"`
	Date      date.Date `json:"date"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TimeOff es un bloqueo de un empleado (fuera de servicio): no se le asignan
// citas entre StartsAt y EndsAt. Las que ya tenía no se tocan.
type TimeOff struct {
	ID        int64     `json:"id,string"`
	UserID    int64     `json:"user_id,string"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Setting es una configuración que edita el admin, por clave (ver el paquete
// booking).
type Setting struct {
	ID        int64                    `json:"id,string"`
	Key       string                   `json:"key"`
	Value     db.JSON[json.RawMessage] `json:"value"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`
}
