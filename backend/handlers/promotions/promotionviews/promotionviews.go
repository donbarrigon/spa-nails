// Package promotionviews marca que el usuario ya vio una promoción en el
// aviso al entrar.
package promotionviews

import (
	"go.laravel.com/web"

	"app/models"
	"app/promotions"
)

// Store responde 204.
func Store(r *web.Request) *web.Response {
	promotion, err := promotions.Published().FromRoute(r, "promotion")
	if err != nil {
		return web.Fail(err)
	}
	if err := promotions.MarkSeen(r, models.CurrentUser(r).ID, promotion.ID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
