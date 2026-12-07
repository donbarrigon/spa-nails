// Package inboxpages son las páginas web de los mensajes y la campana. El
// contenido lo dibuja el JS (../web) con la API de /api/conversations y
// /api/notifications, y se actualiza en vivo.
package inboxpages

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/models"
	"app/ui"
)

// MessagesPage es la lista de conversaciones o, con ConversationID, una
// conversación.
type MessagesPage struct {
	ui.Page
	UserID         int64
	ConversationID int64
}

// Index es /messages: la conversación con el spa y los grupos.
func Index(r *web.Request) *web.Response {
	return web.View("messages.index", MessagesPage{
		Page:   ui.NewPage(r, "Mensajes", ui.SectionMessages),
		UserID: models.CurrentUser(r).ID,
	})
}

// Show es /messages/{conversation}. Si no es del usuario, la API lo dice al
// cargar los mensajes.
func Show(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("conversation"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	return web.View("messages.show", MessagesPage{
		Page:           ui.NewPage(r, "Mensajes", ui.SectionMessages),
		UserID:         models.CurrentUser(r).ID,
		ConversationID: id,
	})
}

// Notifications es /notifications: la campana.
func Notifications(r *web.Request) *web.Response {
	return web.View("notifications.index", ui.NewPage(r, "Avisos", ui.SectionNotifications))
}

// StaffAppointment es el enlace de los avisos del personal
// (/agenda/appointments/{id}): la agenda solo está en la app, así que en la
// web se ve la campana.
func StaffAppointment(r *web.Request) *web.Response {
	return web.Redirect("/notifications")
}
