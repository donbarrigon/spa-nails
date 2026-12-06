package catalog

import (
	"context"
	"log/slog"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// ImageTypes son los tipos de imagen que se aceptan: JPG, PNG o WebP.
var ImageTypes = []string{"jpg", "png", "webp"}

// MaxImageKB es el tamaño máximo de una imagen del catálogo.
const MaxImageKB = 5 * 1024

// ImageSlot es dónde va una imagen de la tarjeta.
type ImageSlot int

const (
	// BannerImage es la cabecera del detalle y la imagen de la tarjeta.
	BannerImage ImageSlot = iota
	// PageImage es el fondo de la página del detalle.
	PageImage
)

func (s ImageSlot) of(card *models.Card) **string {
	if s == PageImage {
		return &card.PageImage
	}

	return &card.Image
}

// ReplaceImage guarda file en services/ y lo pone en el borrador. Como el
// resto del borrador, el cliente lo ve al publicar.
func ReplaceImage(r *web.Request, service *models.Service, slot ImageSlot, file *web.Upload) error {
	path, err := file.Store(r, storage.Use("public"), "services")
	if err != nil {
		return err
	}
	if err := setImage(r, service, slot, &path); err != nil {
		_ = storage.Use("public").Delete(r, path)
		return err
	}

	return nil
}

// RemoveImage quita la imagen del borrador: el banner vuelve al color de la
// tarjeta y la página al fondo elegido.
func RemoveImage(r *web.Request, service *models.Service, slot ImageSlot) error {
	return setImage(r, service, slot, nil)
}

func setImage(ctx context.Context, service *models.Service, slot ImageSlot, path *string) error {
	draft := service.Draft.V
	old := *slot.of(&draft.Card)
	*slot.of(&draft.Card) = path
	if err := model.Update(ctx, service, db.Values{"draft": db.NewJSON(draft)}); err != nil {
		return err
	}
	if old != nil {
		DeleteUnusedImages(ctx, service, *old)
	}

	return nil
}

// DeleteUnusedImages borra de paths las imágenes que ni el borrador ni lo
// publicado usan ya: lo publicado sigue mostrando la suya hasta que se
// publique el cambio. Si falla solo queda en el log.
func DeleteUnusedImages(ctx context.Context, service *models.Service, paths ...string) {
	used := service.Draft.V.Card.Images()
	if service.Published != nil {
		used = append(used, service.Published.V.Card.Images()...)
	}
	for _, path := range paths {
		if slices.Contains(used, path) {
			continue
		}
		if err := storage.Use("public").Delete(ctx, path); err != nil {
			slog.WarnContext(ctx, "catalog: could not delete an image", "path", path, "error", err)
		}
	}
}
