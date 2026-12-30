// Package accounts son las cuentas en el dashboard: todas para quien tiene
// accounts.viewAny; para el resto del personal, las de las citas que
// atiende y las ventas que abrió. Store abre una venta en el local.
package accounts

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
)

type Filters struct {
	// Status es pending, paid o void; vacío = todas.
	Status string `json:"status"`
	// Q busca en el nombre del titular.
	Q string `json:"q"`
	// UserID son las de un cliente (ej. para ver sus pendientes).
	UserID *models.ID `json:"user_id"`
	// Sales: solo las ventas en el local (sin cita).
	Sales bool `json:"sales"`
}

// Index son hasta 100 cuentas, las más nuevas primero.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewStaffAccounts()); err != nil {
		return web.Fail(err)
	}
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	query := billing.Accounts().OrderByDesc("id").Limit(100)
	switch models.AccountStatus(filters.Status) {
	case models.AccountPending, models.AccountPaid, models.AccountVoid:
		query = query.WhereEq("status", filters.Status)
	}
	if q := catalog.Squish(filters.Q); q != "" {
		query = query.WhereRaw("customer_name ilike ?", "%"+q+"%")
	}
	if filters.UserID != nil {
		query = query.WhereEq("user_id", int64(*filters.UserID))
	}
	if filters.Sales {
		query = query.WhereNull("appointment_id")
	}
	seesAll, err := auth.Can(r, policies.ViewAnyAccount())
	if err != nil {
		return web.Fail(err)
	}
	if !seesAll {
		me := models.CurrentUser(r).ID
		query = query.WhereGroup(func(q *model.Builder[models.Account]) *model.Builder[models.Account] {
			return q.WhereIn("appointment_id", db.Table("appointment_items").Select("appointment_id").
				WhereEq("employee_id", me)).OrWhereEq("created_by", me)
		})
	}
	all, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := billing.Views(r, all)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views)
}

type Sale struct {
	// UserID es el cliente registrado; sin él, CustomerName (opcional).
	UserID       *models.ID `json:"user_id"`
	CustomerName string     `json:"customer_name"`
}

func (f *Sale) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CustomerName, rule.Max(120)))
}

// Store abre una venta en el local, sin cita. Responde 201 con la cuenta.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateAccount()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Sale]()
	if err != nil {
		return web.Fail(err)
	}
	var userID *int64
	if form.UserID != nil {
		userID = new(int64(*form.UserID))
	}
	var account models.Account
	err = db.Transaction(r, func(ctx context.Context) error {
		account, err = billing.Open(ctx, catalog.Squish(form.CustomerName), userID)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	view, err := billing.One(r, account.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(view)
}

func Show(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.ViewAccount)
	if err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}

type Options struct {
	ShowNames bool `json:"show_names"`
}

func (f *Options) Rules() validation.Rules { return validation.For(f, rule.Field(&f.ShowNames)) }

// Update cambia si la cuenta agrupa las líneas por persona.
func Update(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.RecordAccountPayment)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Options]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &account, db.Values{"show_names": form.ShowNames}); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &account, "Account show names"); err != nil {
		return web.Fail(err)
	}

	return billing.Respond(r, account.ID)
}
