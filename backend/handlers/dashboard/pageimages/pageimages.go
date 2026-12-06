// Package pageimages cambia y quita la imagen de fondo de la página del detalle
// de un servicio. Cambia el borrador; el cliente la ve al publicar.
package pageimages

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
)

type Upload struct {
	Image *web.Upload `json:"image"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Mimes(catalog.ImageTypes...), rule.Max(catalog.MaxImageKB)))
}

// Update reemplaza la imagen de fondo de la página: JPG, PNG o WebP de hasta 5 MB.
// Responde el servicio.
func Update(r *web.Request) *web.Response {
	service, err := catalog.Services().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateService(&service)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}

	if err := catalog.ReplaceImage(r, &service, catalog.PageImage, form.Image); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &service, "Service update page image"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service)
}

// Destroy quita la imagen de fondo: queda el color elegido o el fondo normal.
// Responde el servicio.
func Destroy(r *web.Request) *web.Response {
	service, err := catalog.Services().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateService(&service)); err != nil {
		return web.Fail(err)
	}

	if err := catalog.RemoveImage(r, &service, catalog.PageImage); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &service, "Service remove page image"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service)
}
