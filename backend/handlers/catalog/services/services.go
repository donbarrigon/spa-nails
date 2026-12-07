// Package services es el catálogo público: la lista con búsqueda y el detalle
// de un servicio. Responde la página, o JSON a la API.
package services

import (
	"strconv"

	"go.laravel.com/web"

	"app/catalog"
	"app/models"
	"app/promotions"
	"app/ui"
)

// Filters son la barra de búsqueda y el chip de categoría.
type Filters struct {
	Q        string `json:"q"`
	Category string `json:"category"`
}

type IndexPage struct {
	ui.Page
	Cards      []catalog.CardView
	Categories []string
	Filters
}

// Index son los servicios publicados y activos, en el orden del catálogo.
// La búsqueda es un formulario GET: la página funciona sin JS.
func Index(r *web.Request) *web.Response {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	services, err := catalog.Search(filters.Q, filters.Category).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	active, err := promotions.LoadActive(r)
	if err != nil {
		return web.Fail(err)
	}
	active.Sort(services)
	if r.ExpectsJSON() {
		cards := []catalog.Card{}
		for _, service := range services {
			cards = append(cards, catalog.CardOf(service.ID, service.Published.V).WithPromo(active))
		}
		return web.JSON(cards)
	}

	// Las categorías salen de todo lo publicado, no solo de lo filtrado.
	categories, err := catalog.Categories(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("catalog.index", IndexPage{
		Page:       ui.NewPage(r, "Servicios", ui.SectionServices),
		Cards:      promoCards(services, active),
		Categories: categories,
		Filters:    filters,
	})
}

// Show es el detalle de un servicio publicado, con sus extras y
// recomendados.
func Show(r *web.Request) *web.Response {
	service, err := catalog.Published().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}

	content := service.Published.V
	extras, recommended, err := catalog.Related(r, content)
	if err != nil {
		return web.Fail(err)
	}
	active, err := promotions.LoadActive(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(catalog.DetailOf(service.ID, content, extras, recommended).WithPromo(active))
	}
	prices := map[string]int64{strconv.FormatInt(service.ID, 10): content.Price}
	for _, other := range recommended {
		prices[strconv.FormatInt(other.ID, 10)] = other.Published.V.Price
	}

	return web.View("catalog.show", catalog.ServicePage{
		Page:     ui.NewPage(r, content.Name, ui.SectionServices),
		Detail:   catalog.NewDetail(service.ID, content, extras, recommended).WithPromo(active, prices),
		BackHref: "/services",
	})
}

// promoCards son las tarjetas de lo publicado con su promoción vigente.
func promoCards(services []models.Service, active promotions.Active) []catalog.CardView {
	var cards []catalog.CardView
	for _, service := range services {
		if service.Published != nil {
			content := service.Published.V
			cards = append(cards, catalog.NewCard(service.ID, content).WithPromo(active, content.Price))
		}
	}

	return cards
}
