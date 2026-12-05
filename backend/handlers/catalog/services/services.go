// Package services es el catálogo público: la lista con búsqueda y el detalle
// de un servicio. Responde la página, o JSON a la API.
package services

import (
	"go.laravel.com/web"

	"app/catalog"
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
	if r.ExpectsJSON() {
		cards := []catalog.Card{}
		for _, service := range services {
			cards = append(cards, catalog.CardOf(service.ID, service.Published.V))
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
		Cards:      catalog.PublishedCards(services),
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
	if r.ExpectsJSON() {
		return web.JSON(catalog.DetailOf(service.ID, content, extras, recommended))
	}

	return web.View("catalog.show", catalog.ServicePage{
		Page:     ui.NewPage(r, content.Name, ui.SectionServices),
		Detail:   catalog.NewDetail(service.ID, content, extras, recommended),
		BackHref: "/services",
	})
}
