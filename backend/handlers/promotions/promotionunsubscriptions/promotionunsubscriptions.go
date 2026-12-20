// Package promotionunsubscriptions es el enlace firmado del correo de una
// promoción: quien lo abre deja de recibir promociones por correo, sin
// iniciar sesión.
package promotionunsubscriptions

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/promotions"
	"app/ui"
)

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if db.IsNotFound(err) {
		return web.Abortf(http.StatusGone, "Esta cuenta ya no existe.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := promotions.Unsubscribe(r, &user, models.ChannelEmail); err != nil {
		return web.Fail(err)
	}

	return web.View("promotions.unsubscribed", ui.NewPage(r, "Listo", ui.SectionNone))
}
