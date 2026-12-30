// Package bookingsettings es la configuración de la agenda en el dashboard:
// plazo para confirmar, intervalos, anticipación y días que se abren.
package bookingsettings

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/history"
	"app/models"
	"app/policies"
	"app/rules"
)

type Settings struct {
	ConfirmationMinutes int    `json:"confirmation_minutes"`
	SlotMinutes         int    `json:"slot_minutes"`
	MinNoticeMinutes    int    `json:"min_notice_minutes"`
	DaysAhead           int    `json:"days_ahead"`
	ContactPhone        string `json:"contact_phone"`
	ContactWhatsApp     string `json:"contact_whatsapp"`
	ChangeHours         int    `json:"change_hours"`
	ToleranceMinutes    int    `json:"tolerance_minutes"`
	SurchargeKind       string `json:"surcharge_kind"`
	SurchargeValue      int64  `json:"surcharge_value"`
	ReminderMinutes     int    `json:"reminder_minutes"`
	TaxEnabled          bool   `json:"tax_enabled"`
}

func (f *Settings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ConfirmationMinutes, rule.Between(5, 7*24*60)),
		rule.Field(&f.SlotMinutes, rule.In(5, 10, 15, 20, 30, 60).Message("Elige 5, 10, 15, 20, 30 o 60 minutos.")),
		rule.Field(&f.MinNoticeMinutes, rule.Between(0, 7*24*60)),
		rule.Field(&f.DaysAhead, rule.Between(1, 365)),
		rule.Field(&f.ContactPhone, rule.When(f.ContactPhone != "", rules.Phone{})),
		rule.Field(&f.ContactWhatsApp, rule.When(f.ContactWhatsApp != "", rules.Phone{})),
		rule.Field(&f.ChangeHours, rule.Between(0, 14*24)),
		rule.Field(&f.ToleranceMinutes, rule.Between(0, 180)),
		rule.Field(&f.SurchargeKind, rule.Required, rule.In(booking.SurchargeAmount, booking.SurchargePercent)),
		rule.Field(&f.SurchargeValue, rule.Min(0), rule.When(f.SurchargeKind == booking.SurchargePercent, rule.Max(100))),
		rule.Field(&f.ReminderMinutes, rule.Between(0, 24*60)),
	)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewSettings()); err != nil {
		return web.Fail(err)
	}
	settings, err := booking.LoadSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(settings)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.UpdateSettings()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Settings]()
	if err != nil {
		return web.Fail(err)
	}

	form.ContactPhone = rules.NormalizePhone(form.ContactPhone)
	form.ContactWhatsApp = rules.NormalizePhone(form.ContactWhatsApp)
	settings := booking.Settings(form)
	stored, err := booking.SaveSettings(r, settings)
	if err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &stored, "Booking settings update"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(settings)
}
