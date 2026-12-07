// Package balance es el saldo a favor del usuario con sus movimientos.
package balance

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
)

type Balance struct {
	Balance   int64                    `json:"balance"`
	Movements []models.BalanceMovement `json:"movements"`
}

// Show es el saldo y los últimos movimientos, el más nuevo primero.
func Show(r *web.Request) *web.Response {
	return Of(r, models.CurrentUser(r).ID)
}

// Of responde el saldo de userID.
func Of(r *web.Request, userID int64) *web.Response {
	balance, err := billing.Balance(r, userID)
	if err != nil {
		return web.Fail(err)
	}
	movements, err := model.Query[models.BalanceMovement]().WhereEq("user_id", userID).OrderByDesc("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if movements == nil {
		movements = []models.BalanceMovement{}
	}

	return web.JSON(Balance{Balance: balance, Movements: movements})
}
