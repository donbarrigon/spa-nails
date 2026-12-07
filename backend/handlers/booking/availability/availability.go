// Package availability son los horarios que encajan con lo que el cliente
// quiere reservar: POST con el día y los ítems. No pide sesión.
package availability

import (
	"go.laravel.com/web"

	"app/booking"
)

// Store responde los horarios del día (booking.Day).
func Store(r *web.Request) *web.Response {
	return booking.Availability(r, false)
}
