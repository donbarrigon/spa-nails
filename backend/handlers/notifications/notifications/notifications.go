// Package notifications es la campana: los últimos avisos del usuario.
package notifications

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/chat"
	"app/models"
)

// Inbox son los últimos 50 avisos, cuántos no ha leído y cuántas
// conversaciones tienen mensajes sin leer (el contador del chat).
type Inbox struct {
	Notifications  []models.Notification `json:"notifications"`
	Unread         int                   `json:"unread"`
	UnreadMessages int                   `json:"unread_messages"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	rows, err := model.Query[models.Notification]().WhereEq("user_id", user.ID).OrderByDesc("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	unread, err := model.Query[models.Notification]().WhereEq("user_id", user.ID).WhereNull("read_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	messages, err := chat.UnreadTotal(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []models.Notification{}
	}

	return web.JSON(Inbox{Notifications: rows, Unread: int(unread), UnreadMessages: messages})
}
