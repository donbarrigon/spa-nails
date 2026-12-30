package billing

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// FromRoute es la cuenta {account} con su cita, si quien pide pasa ability.
func FromRoute(r *web.Request, ability func(*models.Account, *models.Appointment) auth.Ability[models.User]) (models.Account, models.Appointment, error) {
	account, err := Accounts().FromRoute(r, "account")
	if err != nil {
		return account, models.Appointment{}, err
	}
	appointment, err := appointmentOf(r, account.AppointmentID)
	if err != nil {
		return account, appointment, err
	}

	return account, appointment, auth.Authorize(r, ability(&account, &appointment))
}

// Find es la cuenta id con su cita (vacía en una venta en el local).
func Find(ctx context.Context, id int64) (models.Account, models.Appointment, error) {
	account, err := Accounts().Find(ctx, id)
	if err != nil {
		return account, models.Appointment{}, err
	}
	appointment, err := appointmentOf(ctx, account.AppointmentID)

	return account, appointment, err
}

// Respond responde la cuenta id leída de nuevo.
func Respond(r *web.Request, id int64) *web.Response {
	view, err := One(r, id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view)
}
