// Package banners cambia y quita la imagen de fondo del perfil.
package banners

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/profile/images"
	"app/models"
	"app/policies"
)

type Upload struct {
	Banner *web.Upload `json:"banner"`
}

func (Upload) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Banner, rule.Required, rule.Mimes(images.Types...), rule.Max(5*1024)))
}

// Update reemplaza la imagen de fondo del perfil: JPG, PNG o WebP de hasta 5 MB. Responde
// el usuario actualizado.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := images.Replace(r, user, "banner", form.Banner); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

// Destroy quita la imagen de fondo del perfil. Responde el usuario actualizado.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := auth.Authorize(r, policies.UpdateUser(user)); err != nil {
		return web.Fail(err)
	}
	if err := images.Remove(r, user, "banner"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
