// Package bannerimages cambia y quita la imagen del banner de un servicio: la
// cabecera del detalle y la imagen de la tarjeta. Cambia el borrador; el
// cliente la ve al publicar.
package bannerimages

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

// Update reemplaza la imagen del banner: JPG, PNG o WebP de hasta 5 MB.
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

	if err := catalog.ReplaceImage(r, &service, catalog.BannerImage, form.Image); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &service, "Service update banner image"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service)
}

// Destroy quita la imagen del banner: vuelve al color de la tarjeta.
// Responde el servicio.
func Destroy(r *web.Request) *web.Response {
	service, err := catalog.Services().FromRoute(r, "service")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateService(&service)); err != nil {
		return web.Fail(err)
	}

	if err := catalog.RemoveImage(r, &service, catalog.BannerImage); err != nil {
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, &service, "Service remove banner image"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(service)
}
