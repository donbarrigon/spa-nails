package billing

import (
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

// Respond responde la cuenta id leída de nuevo.
func Respond(r *web.Request, id int64) *web.Response {
	view, err := One(r, id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view)
}
