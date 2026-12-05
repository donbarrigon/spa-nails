// Package restorations recupera un registro de la papelera: vuelve a su
// tabla con su id y sus datos de antes.
package restorations

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/trash"
)

// Store recupera el registro. Responde 204.
func Store(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.Trash](r, "trash")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.RestoreTrash(&item)); err != nil {
		return web.Fail(err)
	}
	if err := trash.Restore(r, &item, "Trash restore"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
