// Package staffavailability son los horarios como los ve el personal al
// agendar: sin mirar horario, cierres ni bloqueos, solo las otras citas.
package staffavailability

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/booking"
	"app/policies"
)

// Store responde los horarios del día (booking.Day) de 6:00 a 22:00.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateAppointment()); err != nil {
		return web.Fail(err)
	}

	return booking.Availability(r, true)
}
