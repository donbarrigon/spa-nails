// Package readmarkers marca como leída una conversación hasta ahora.
package readmarkers

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/chat"
	"app/models"
	"app/notify"
)

// Update deja todo leído y se lo avisa a las otras pantallas del usuario,
// para que bajen el contador.
func Update(r *web.Request) *web.Response {
	conversation, err := chat.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if err := chat.MarkRead(r, conversation.ID, user.ID, date.Now(r)); err != nil {
		return web.Fail(err)
	}
	payload := map[string]any{"conversation_id": models.ID(conversation.ID)}
	if err := notify.Live(r, user.ID, "conversation.read", payload); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
