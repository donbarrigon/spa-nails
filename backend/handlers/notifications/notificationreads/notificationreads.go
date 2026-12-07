// Package notificationreads marca avisos como leídos: uno (al tocarlo) o
// todos.
package notificationreads

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

// Update marca leído el aviso {notification} del usuario.
func Update(r *web.Request) *web.Response {
	return markRead(r, db.Table("notifications").WhereEq("id", r.PathValue("notification")))
}

// UpdateAll marca leídos todos los avisos del usuario.
func UpdateAll(r *web.Request) *web.Response {
	return markRead(r, db.Table("notifications"))
}

func markRead(r *web.Request, query *db.Query) *web.Response {
	_, err := query.WhereEq("user_id", models.CurrentUser(r).ID).WhereNull("read_at").
		Update(r, db.Values{"read_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
