// Package promotions son las promociones vigentes para el cliente: las del
// inicio y, con ?unseen=1, las que todavía no vio (el aviso al entrar).
package promotions

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
	"app/promotions"
)

type Filters struct {
	Unseen bool `json:"unseen"`
}

func Index(r *web.Request) *web.Response {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	if filters.Unseen {
		user := models.CurrentUser(r)
		if user == nil {
			return web.JSON([]promotions.View{})
		}
		unseen, err := promotions.Unseen(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(promotions.Views(unseen, now))
	}
	active, err := promotions.LoadActive(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(promotions.Views(active.List, now))
}
