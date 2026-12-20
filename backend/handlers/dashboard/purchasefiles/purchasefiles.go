// Package purchasefiles es la foto o el PDF de la factura de una compra. Va
// al disco privado: solo la ve quien puede ver la compra.
package purchasefiles

import (
	"log/slog"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/dashboard/purchases"
	"app/models"
	"app/policies"
	"app/purchasing"
)

type Upload struct {
	File *web.Upload `json:"file"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Mimes("jpg", "png", "webp", "pdf"), rule.Max(10*1024)))
}

// Show responde el archivo.
func Show(r *web.Request) *web.Response {
	purchase, err := model.FromRoute[models.Purchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewPurchase(&purchase)); err != nil {
		return web.Fail(err)
	}
	if purchase.File == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.Use("local"), purchase.File.V.Path)
}

// Update reemplaza el archivo: JPG, PNG, WebP o PDF de hasta 10 MB.
func Update(r *web.Request) *web.Response {
	purchase, err := model.FromRoute[models.Purchase](r, "purchase")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.EditPurchase(&purchase)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}
	disk, old := storage.Use("local"), purchase.File
	path, err := form.File.Store(r, disk, "purchases")
	if err != nil {
		return web.Fail(err)
	}
	unused := path
	purchase, err = purchasing.SetHeader(r, purchase.ID, db.Values{"file": db.NewJSON(models.FileAttachment{
		Path: path, Name: "factura." + form.File.Extension(), Mime: form.File.ContentType(), Size: form.File.Size,
	})})
	if err == nil {
		unused = ""
		if old != nil {
			unused = old.V.Path
		}
	}
	if unused != "" {
		if err := disk.Delete(r, unused); err != nil {
			slog.WarnContext(r, "purchase file: delete", "path", unused, "error", err)
		}
	}

	return purchases.Respond(r, purchase, err, web.JSON)
}
