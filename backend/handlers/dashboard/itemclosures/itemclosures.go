// Package itemclosures cierra un servicio que está en atención: quien lo
// atiende puede cambiar el servicio realizado, agregar o quitar extras y
// agregar cargos o descuentos con motivo obligatorio. Se guarda lo pedido
// frente a lo cobrado, y la cuenta de la cita se genera o se pone al día.
package itemclosures

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/booking"
	"app/catalog"
	"app/models"
	"app/policies"
)

type Adjustment struct {
	// Kind es charge (cargo) o discount (descuento).
	Kind        string `json:"kind"`
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
	Reason      string `json:"reason"`
}

func (f *Adjustment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("charge", "discount")),
		rule.Field(&f.Description, rule.Required, rule.Max(160)),
		rule.Field(&f.Amount, rule.Required, rule.Min(1), rule.Max(100_000_000)),
		rule.Field(&f.Reason, rule.Required, rule.Max(300)),
	)
}

type Closure struct {
	// ServiceID y ExtraIDs son lo realizado; iguales a lo pedido si no cambió.
	ServiceID   models.ID    `json:"service_id"`
	ExtraIDs    []models.ID  `json:"extra_ids"`
	Adjustments []Adjustment `json:"adjustments"`
}

func (f *Closure) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ServiceID, rule.Required),
		rule.Field(&f.ExtraIDs, rule.Max(20), rule.Each(rule.Distinct)),
		rule.Field(&f.Adjustments, rule.Max(10)),
	)
}

// Update cierra el ítem y responde la cita. 409 si no está en atención.
func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.AppointmentItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateItemStatus(&item)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Closure]()
	if err != nil {
		return web.Fail(err)
	}
	if item.Status != models.StatusInProgress {
		return web.Fail(web.Errorf(http.StatusConflict, "Solo se cierra un servicio que está en atención."))
	}

	values := db.Values{"status": models.StatusCompleted, "status_reason": nil}
	if changed(item, &form) {
		lines, invalid, err := booking.Lines(r, []booking.Item{{
			PersonName: item.PersonName, ServiceID: form.ServiceID, ExtraIDs: form.ExtraIDs,
		}})
		if err != nil {
			return web.Fail(err)
		}
		if len(invalid) > 0 {
			return web.InvalidErrors(renamed(invalid))
		}
		line := lines[0]
		if item.Requested == nil {
			values["requested"] = db.NewJSON(models.RequestedService{
				ServiceID: models.ID(item.ServiceID), ServiceName: item.ServiceName, ServicePrice: item.ServicePrice,
				Extras: item.Extras.V,
			})
		}
		values["service_id"], values["service_name"], values["service_price"] = line.ServiceID, line.ServiceName, line.ServicePrice
		values["extras"] = db.NewJSON(line.Extras)
		if line.ServiceID != item.ServiceID {
			values["promotion_id"], values["promotion_name"], values["promotion_discount"] =
				line.PromotionID, line.PromotionName, line.PromotionDiscount
		}
	}

	var appointment models.Appointment
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &item, values); err != nil {
			return err
		}
		appointment, err = booking.Appointments().Find(ctx, item.AppointmentID)
		if err != nil {
			return err
		}
		if err := booking.Refresh(ctx, &appointment, "Appointment item closed"); err != nil {
			return err
		}
		account, err := billing.Ensure(ctx, &appointment)
		if err != nil {
			return err
		}
		for _, adjustment := range form.Adjustments {
			line := billing.Line{
				Kind: models.LineManual, Description: catalog.Squish(adjustment.Description), Amount: adjustment.Amount,
				Reason: catalog.Squish(adjustment.Reason), Item: &item,
			}
			if adjustment.Kind == "discount" {
				line.Kind, line.Amount = models.LineDiscount, -adjustment.Amount
			}
			if err := billing.AddLine(ctx, &account, line); err != nil {
				return err
			}
		}
		if err := billing.NotifyReady(ctx, &account, &appointment); err != nil {
			return err
		}
		for _, updated := range appointment.Items {
			if updated.ID == item.ID {
				return booking.NotifyItemStatus(ctx, &appointment, updated)
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	views, err := booking.Views(r, []models.Appointment{appointment})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views[0])
}

// changed dice si lo realizado no es lo pedido.
func changed(item models.AppointmentItem, form *Closure) bool {
	if int64(form.ServiceID) != item.ServiceID || len(form.ExtraIDs) != len(item.Extras.V) {
		return true
	}
	for _, extra := range item.Extras.V {
		if !slices.Contains(form.ExtraIDs, extra.ExtraID) {
			return true
		}
	}

	return false
}

// renamed pasa los errores de items.0.service_id a service_id.
func renamed(invalid validation.Errors) validation.Errors {
	var out validation.Errors
	for _, field := range invalid {
		for _, message := range field.Messages {
			out.Add(fieldName(field.Field), message)
		}
	}

	return out
}

func fieldName(field string) string {
	var name string
	if _, err := fmt.Sscanf(field, "items.0.%s", &name); err == nil {
		return name
	}

	return field
}
