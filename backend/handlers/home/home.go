// Package home es la página de inicio, con o sin sesión: las promociones
// vigentes y, la primera vez que el usuario entra después de publicarse una,
// el aviso con las que no ha visto.
package home

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/billing"
	"app/booking"
	"app/models"
	"app/promotions"
	"app/ui"
)

type Page struct {
	ui.Page
	Promotions []Promotion
	// Popup son las promociones vigentes que el usuario no había visto; al
	// mostrarlas quedan vistas.
	Popup []Promotion
}

type Promotion struct {
	Title       string
	Description string
	ImageURL    string
	Offer       string
	Until       string
}

func Show(r *web.Request) *web.Response {
	page := Page{Page: ui.NewPage(r, "Inicio", ui.SectionHome)}
	active, err := promotions.LoadActive(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, view := range promotions.Views(active.List, date.Now(r)) {
		page.Promotions = append(page.Promotions, promotionOf(view))
	}
	if user := models.CurrentUser(r); user != nil {
		unseen, err := promotions.Unseen(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		var ids []int64
		for _, view := range promotions.Views(unseen, date.Now(r)) {
			page.Popup = append(page.Popup, promotionOf(view))
			ids = append(ids, view.ID)
		}
		if err := promotions.MarkSeen(r, user.ID, ids...); err != nil {
			return web.Fail(err)
		}
	}

	return web.View("home", page)
}

func promotionOf(view promotions.View) Promotion {
	return Promotion{
		Title:       view.Title,
		Description: view.Description,
		ImageURL:    view.ImageURL,
		Offer:       billing.Describe(view.Kind, view.Value),
		Until:       booking.LongDay(view.EndsAt.Add(-1)),
	}
}
