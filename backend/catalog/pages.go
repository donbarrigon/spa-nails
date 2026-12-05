package catalog

import "app/ui"

// ServicePage es la página del detalle de un servicio publicado.
type ServicePage struct {
	ui.Page
	Detail DetailView
	// BackHref es el enlace del botón de volver.
	BackHref string
}
