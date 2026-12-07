// Package rescheduleslots son los horarios de un día a los que el cliente
// puede mover su cita: sus propios horarios cuentan como libres.
package rescheduleslots

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/policies"
)

type Query struct {
	Date    date.Date   `json:"date"`
	ItemIDs []models.ID `json:"item_ids"`
}

func (f *Query) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.ItemIDs, rule.Max(booking.MaxItems), rule.Each(rule.Distinct)),
	)
}

// Store responde los horarios del día (booking.Day).
func Store(r *web.Request) *web.Response {
	appointment, err := booking.Appointments().FromRoute(r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ChangeAppointment(&appointment)); err != nil {
		return web.Fail(err)
	}
	query, err := r.Validate[Query]()
	if err != nil {
		return web.Fail(err)
	}
	items, err := booking.Scope(&appointment, query.ItemIDs)
	if err != nil {
		return web.Fail(err)
	}
	day, err := booking.RescheduleDay(r, items, query.Date)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(day)
}
