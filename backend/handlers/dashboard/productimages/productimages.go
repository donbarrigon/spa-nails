// Package productimages es la galería de un producto: agregar fotos,
// ordenarlas, decir de qué variante son y quitarlas.
package productimages

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"go.laravel.com/auth"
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
	"app/store"
)

type Upload struct {
	Image *web.Upload `json:"image"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Mimes(catalog.ImageTypes...), rule.Max(catalog.MaxImageKB)))
}

// Gallery es la galería completa en su nuevo orden.
type Gallery struct {
	Images []models.ProductImage `json:"images"`
}

// Store agrega una foto al final: JPG, PNG o WebP de hasta 5 MB.
func Store(r *web.Request) *web.Response {
	product, err := authorized(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	path, err := form.Image.Store(r, storage.Use("public"), "products")
	if err != nil {
		return web.Fail(err)
	}
	product, err = change(r, product.ID, "Product image add", func(current *models.Product) ([]models.ProductImage, error) {
		if len(current.Images.V) >= store.MaxImages {
			return nil, &web.InputError{Fields: validation.Errors{{
				Field: "image", Messages: []string{fmt.Sprintf("Caben hasta %d fotos por producto.", store.MaxImages)},
			}}}
		}

		return append(current.Images.V, models.ProductImage{Path: path}), nil
	})
	if err != nil {
		remove(r, path)
		return web.Fail(err)
	}

	return web.Created(store.NewView(product))
}

// Update deja la galería como viene: en ese orden, y borra las fotos que
// falten. Solo acepta fotos y variantes del producto.
func Update(r *web.Request) *web.Response {
	product, err := authorized(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Gallery]()
	if err != nil {
		return web.Fail(err)
	}
	var removed []string
	product, err = change(r, product.ID, "Product images update", func(current *models.Product) ([]models.ProductImage, error) {
		images := []models.ProductImage{}
		for _, image := range form.Images {
			if !has(current.Images.V, image.Path) || has(images, image.Path) || !ownVariant(current, image.VariantID) {
				return nil, web.Errorf(422, "Las fotos cambiaron: vuelve a abrir el producto.")
			}
			images = append(images, image)
		}
		for _, old := range current.Images.V {
			if !has(images, old.Path) {
				removed = append(removed, old.Path)
			}
		}

		return images, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	for _, path := range removed {
		remove(r, path)
	}

	return web.JSON(store.NewView(product))
}

func authorized(r *web.Request) (models.Product, error) {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return product, err
	}

	return product, auth.Authorize(r, policies.UpdateProduct(&product))
}

// change cambia la galería con el producto bloqueado: varias fotos se suben
// a la vez y ninguna pisa a otra.
func change(ctx context.Context, id int64, description string, edit func(*models.Product) ([]models.ProductImage, error)) (models.Product, error) {
	var product models.Product
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if product, err = store.Lock(ctx, id); err != nil {
			return err
		}
		images, err := edit(&product)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &product, db.Values{"images": db.NewJSON(images)}); err != nil {
			return err
		}

		return history.Record(ctx, models.ActionUpdate, &product, description)
	})

	return product, err
}

func has(images []models.ProductImage, path string) bool {
	return slices.ContainsFunc(images, func(image models.ProductImage) bool { return image.Path == path })
}

func ownVariant(product *models.Product, id *models.ID) bool {
	return id == nil || slices.ContainsFunc(product.Variants, func(v models.ProductVariant) bool { return v.ID == int64(*id) })
}

func remove(ctx context.Context, path string) {
	if err := storage.Use("public").Delete(ctx, path); err != nil {
		slog.WarnContext(ctx, "product images: delete", "path", path, "error", err)
	}
}
