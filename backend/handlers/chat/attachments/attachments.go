// Package attachments descarga el archivo de un mensaje, solo a quien puede
// leer la conversación.
package attachments

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/chat"
	"app/models"
	"app/policies"
)

// Show responde el archivo para verlo en la app (fotos, notas de voz); con
// ?download=1 lo descarga con su nombre.
func Show(r *web.Request) *web.Response {
	message, err := model.FromRoute[models.Message](r, "message")
	if err != nil {
		return web.Fail(err)
	}
	conversation, err := model.Find[models.Conversation](r, message.ConversationID)
	if err != nil {
		return web.Fail(err)
	}
	member, err := chat.IsMember(r, conversation.ID, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewConversation(&conversation, member)); err != nil {
		return web.Fail(err)
	}
	if message.Attachment == nil {
		return web.Abort(http.StatusNotFound)
	}

	attachment := message.Attachment.V
	if r.URL.Query().Get("download") != "" {
		return web.DiskDownload(storage.Use("local"), attachment.Path, attachment.Name)
	}

	return web.DiskFile(storage.Use("local"), attachment.Path)
}
