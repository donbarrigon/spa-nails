package billing

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// View es una cuenta como la leen la app y la web: con lo que falta, la
// cita de origen, el código usado y si se puede pagar en línea.
type View struct {
	models.Account
	Due int64 `json:"due"`
	// AppointmentStartsAt es cuándo fue (o es) la cita.
	AppointmentStartsAt time.Time `json:"appointment_starts_at"`
	// PaymentMethod es cómo dijo el cliente que pagaría.
	PaymentMethod *models.PaymentMethod `json:"payment_method"`
	DiscountCode  *string               `json:"discount_code"`
	OnlineEnabled bool                  `json:"online_enabled"`
	// Requested son los ítems que al cerrar se cobraron distinto de lo que
	// se pidió: lo pedido frente a lo cobrado.
	Requested []RequestedView `json:"requested"`
}

// RequestedView es un ítem cuyo servicio o extras cambiaron al cerrar.
type RequestedView struct {
	ItemID     models.ID               `json:"item_id"`
	PersonName string                  `json:"person_name"`
	Requested  models.RequestedService `json:"requested"`
	Charged    models.RequestedService `json:"charged"`
}

// Views arma las vistas de accounts (con sus líneas y pagos ya cargados).
func Views(ctx context.Context, accounts []models.Account) ([]View, error) {
	views := []View{}
	if len(accounts) == 0 {
		return views, nil
	}
	appointmentIDs, codeIDs := []int64{}, []int64{}
	for _, account := range accounts {
		appointmentIDs = append(appointmentIDs, account.AppointmentID)
		if account.DiscountCodeID != nil {
			codeIDs = append(codeIDs, *account.DiscountCodeID)
		}
	}
	appointments, err := model.Query[models.Appointment]().WhereIn("id", appointmentIDs).
		WithQuery("items", func(q *model.Builder[models.AppointmentItem]) *model.Builder[models.AppointmentItem] {
			return q.OrderBy("position")
		}).Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.Appointment{}
	for _, appointment := range appointments {
		byID[appointment.ID] = appointment
	}
	codes := map[int64]string{}
	if len(codeIDs) > 0 {
		found, err := model.Query[models.DiscountCode]().WhereIn("id", codeIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, code := range found {
			codes[code.ID] = code.Code
		}
	}
	online := services.From(ctx).Wompi.Enabled()

	for _, account := range accounts {
		appointment := byID[account.AppointmentID]
		view := View{
			Account: account, Due: account.Due(), AppointmentStartsAt: appointment.StartsAt,
			PaymentMethod: appointment.PaymentMethod, OnlineEnabled: online && account.UserID != nil,
			Requested: []RequestedView{},
		}
		if view.Lines == nil {
			view.Lines = []models.AccountLine{}
		}
		if view.Payments == nil {
			view.Payments = []models.AccountPayment{}
		}
		if account.DiscountCodeID != nil {
			view.DiscountCode = new(codes[*account.DiscountCodeID])
		}
		for _, item := range appointment.Items {
			if item.Requested == nil {
				continue
			}
			view.Requested = append(view.Requested, RequestedView{
				ItemID: models.ID(item.ID), PersonName: item.PersonName, Requested: item.Requested.V,
				Charged: models.RequestedService{
					ServiceID: models.ID(item.ServiceID), ServiceName: item.ServiceName, ServicePrice: item.ServicePrice,
					Extras: item.Extras.V,
				},
			})
		}
		views = append(views, view)
	}

	return views, nil
}

// One es la vista de una sola cuenta, leída de nuevo.
func One(ctx context.Context, id int64) (View, error) {
	account, err := Accounts().Find(ctx, id)
	if err != nil {
		return View{}, err
	}
	views, err := Views(ctx, []models.Account{account})
	if err != nil {
		return View{}, err
	}

	return views[0], nil
}
