// Package promotionimages cambia y quita la imagen de una promoción.
package promotionimages

import (
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/history"
	"app/models"
	"app/policies"
	"app/promotions"
)

type Upload struct {
	Image *web.Upload `json:"image"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Mimes(catalog.ImageTypes...), rule.Max(catalog.MaxImageKB)))
}

// Update reemplaza la imagen: JPG, PNG o WebP de hasta 5 MB.
func Update(r *web.Request) *web.Response {
	promotion, err := model.FromRoute[models.Promotion](r, "promotion")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdatePromotion(&promotion)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	path, err := form.Image.Store(r, storage.Use("public"), "promotions")
	if err != nil {
		return web.Fail(err)
	}

	return set(r, &promotion, &path)
}

// Destroy quita la imagen.
func Destroy(r *web.Request) *web.Response {
	promotion, err := model.FromRoute[models.Promotion](r, "promotion")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdatePromotion(&promotion)); err != nil {
		return web.Fail(err)
	}

	return set(r, &promotion, nil)
}

func set(r *web.Request, promotion *models.Promotion, path *string) *web.Response {
	old := promotion.Image
	if err := model.Update(r, promotion, db.Values{"image": path}); err != nil {
		if path != nil {
			_ = storage.Use("public").Delete(r, *path)
		}
		return web.Fail(err)
	}
	if err := history.Record(r, models.ActionUpdate, promotion, "Promotion image"); err != nil {
		return web.Fail(err)
	}
	if old != nil {
		if err := storage.Use("public").Delete(r, *old); err != nil {
			slog.WarnContext(r, "promotion image: delete old", "path", *old, "error", err)
		}
	}

	return web.JSON(promotions.Views([]models.Promotion{*promotion}, date.Now(r))[0])
}
