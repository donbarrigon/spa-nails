// Package messages son los mensajes de una conversación: leerlos por
// páginas y mandar uno (texto, foto, archivo o nota de voz).
package messages

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/chat"
	"app/models"
)

// Index es una página de mensajes, del más viejo al más nuevo: los más
// recientes, o los anteriores a ?before={id} al subir en el chat.
func Index(r *web.Request) *web.Response {
	conversation, err := chat.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	var query struct {
		Before string `json:"before"`
	}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	before, _ := strconv.ParseInt(query.Before, 10, 64)
	messages, err := chat.Messages(r, models.CurrentUser(r), conversation.ID, before)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(messages)
}

// maxFileKB es el tamaño máximo de un archivo del chat: 15 MB.
const maxFileKB = 15 * 1024

var (
	imageTypes = []string{"jpg", "png", "webp", "gif", "heic"}
	// audioTypes incluye webm y mp4: así llegan las notas de voz del
	// navegador (MediaRecorder) y de iOS.
	audioTypes = []string{"audio/*", "webm", "mp4", "m4a", "ogg"}
	fileTypes  = append(append([]string{
		"pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "odt", "ods", "txt", "csv", "zip", "video/*",
	}, imageTypes...), audioTypes...)
)

// NewMessage es un mensaje. Kind dice qué es: con text va solo Body; con
// image, file o audio va File y Body es un pie opcional. DurationMS es lo
// que dura una nota de voz.
type NewMessage struct {
	Kind       models.MessageKind `json:"kind"`
	Body       string             `json:"body"`
	File       *web.Upload        `json:"file"`
	DurationMS int                `json:"duration_ms"`
}

func (f *NewMessage) Rules() validation.Rules {
	file := []validation.Rule{rule.Max(maxFileKB)}
	switch f.Kind {
	case models.MessageImage:
		file = append(file, rule.Required, rule.Mimes(imageTypes...))
	case models.MessageAudio:
		file = append(file, rule.Required, rule.Mimes(audioTypes...))
	case models.MessageFile:
		file = append(file, rule.Required, rule.Mimes(fileTypes...))
	}
	body := []validation.Rule{rule.Max(4000)}
	if f.Kind == models.MessageText {
		body = append(body, rule.Required)
	}

	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.MessageText, models.MessageImage, models.MessageFile, models.MessageAudio)),
		rule.Field(&f.Body, body...),
		rule.Field(&f.File, file...),
		rule.Field(&f.DurationMS, rule.Min(0), rule.Max(30*60*1000)),
	)
}

// Store manda el mensaje y lo responde como lo ve quien lo mandó. A los
// demás les llega en vivo y como push.
func Store(r *web.Request) *web.Response {
	conversation, err := chat.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewMessage]()
	if err != nil {
		return web.Fail(err)
	}

	message := models.Message{Kind: form.Kind, Body: strings.TrimSpace(form.Body)}
	disk := storage.Use("local")
	if form.Kind != models.MessageText && form.File != nil {
		path, err := form.File.Store(r, disk, "chat/"+strconv.FormatInt(conversation.ID, 10))
		if err != nil {
			return web.Fail(err)
		}
		attachment := models.FileAttachment{
			Path: path,
			Name: displayName(form.File.Name, form.File.Extension()),
			Mime: form.File.ContentType(),
			Size: form.File.Size,
		}
		if form.Kind == models.MessageAudio {
			attachment.DurationMS = form.DurationMS
		}
		message.Attachment = new(db.NewJSON(attachment))
	}

	var view chat.MessageView
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		view, err = chat.Send(ctx, &conversation, models.CurrentUser(r), message)

		return err
	})
	if err != nil {
		if message.Attachment != nil {
			if err := disk.Delete(r, message.Attachment.V.Path); err != nil {
				slog.WarnContext(r, "chat: could not delete the file of a failed message", "error", err)
			}
		}

		return web.Fail(err)
	}

	return web.Created(view)
}

// displayName es el nombre del archivo para mostrar: el que traía, corto, o
// uno genérico con la extensión real.
func displayName(name, extension string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == '/' || r == '\\' {
			return -1
		}
		return r
	}, name))
	if name == "" {
		name = "archivo"
		if extension != "" {
			name += "." + extension
		}
	}
	for utf8.RuneCountInString(name) > 120 {
		name = string([]rune(name)[1:])
	}

	return name
}
