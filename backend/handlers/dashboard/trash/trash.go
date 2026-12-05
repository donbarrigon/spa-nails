// Package trash es la papelera en el dashboard: lo que se mandó ahí con un
// soft delete, para recuperarlo (handlers/dashboard/restorations) o borrarlo
// del todo, que solo puede el rol admin.
package trash

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/trash"
)

// Item es un registro de la papelera con su nombre para mostrar.
type Item struct {
	models.Trash
	Name string `json:"name"`
	// CanForceDelete dice si el usuario lo puede borrar del todo.
	CanForceDelete bool `json:"can_force_delete"`
}

// Index es lo que el usuario puede recuperar, lo más reciente primero.
// ?entity=services filtra por tabla.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAnyTrash()); err != nil {
		return web.Fail(err)
	}
	var filters struct {
		Entity string `json:"entity"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Trash]().OrderByDesc("deleted_at")
	if slices.Contains(trash.Entities, filters.Entity) {
		query = query.WhereEq("entity", filters.Entity)
	}
	all, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	items := []Item{}
	for _, entry := range all {
		item, visible, err := newItem(r, entry)
		if err != nil {
			return web.Fail(err)
		}
		if visible {
			items = append(items, item)
		}
	}

	return web.JSON(items)
}

// Destroy borra el registro del todo. Responde 204.
func Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.Trash](r, "trash")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ForceDeleteTrash(&item)); err != nil {
		return web.Fail(err)
	}
	if err := trash.ForceDelete(r, &item, "Trash force delete"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func newItem(r *web.Request, entry models.Trash) (Item, bool, error) {
	visible, err := auth.Can(r, policies.ViewTrash(&entry))
	if err != nil || !visible {
		return Item{}, false, err
	}
	canForceDelete, err := auth.Can(r, policies.ForceDeleteTrash(&entry))

	return Item{Trash: entry, Name: trash.Name(&entry), CanForceDelete: canForceDelete}, true, err
}
