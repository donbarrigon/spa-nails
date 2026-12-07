// Package accounts son las cuentas del cliente ("Mis cuentas"): la lista y
// el detalle. Responde la página, o JSON a la API.
package accounts

import (
	"go.laravel.com/web"

	"app/billing"
	"app/models"
	"app/policies"
)

// Index son las cuentas del usuario, las por pagar primero y después de la
// más nueva a la más vieja, con su saldo a favor.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	all, err := billing.Accounts().WhereEq("user_id", user.ID).
		OrderByRaw("case when status = 'pending' then 0 else 1 end").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := billing.Views(r, all)
	if err != nil {
		return web.Fail(err)
	}
	balance, err := billing.Balance(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(views)
	}

	return web.View("accounts.index", NewIndexPage(r, views, balance))
}

// Show es una cuenta del usuario (o de una cita que atiende, para el
// personal).
func Show(r *web.Request) *web.Response {
	account, _, err := billing.FromRoute(r, policies.ViewAccount)
	if err != nil {
		return web.Fail(err)
	}
	view, err := billing.One(r, account.ID)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(view)
	}
	balance := int64(0)
	if account.UserID != nil && *account.UserID == models.CurrentUser(r).ID {
		if balance, err = billing.Balance(r, *account.UserID); err != nil {
			return web.Fail(err)
		}
	}

	return web.View("accounts.show", NewShowPage(r, view, balance, r.URL.Query().Get("payment") == "return"))
}
