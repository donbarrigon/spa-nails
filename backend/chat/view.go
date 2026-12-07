package chat

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// Participant es el mini perfil de alguien en el chat: lo que se ve junto a
// sus mensajes y en la lista de miembros.
type Participant struct {
	ID     models.ID `json:"id"`
	Name   string    `json:"name"`
	Avatar string    `json:"avatar"`
	// Role es "Cliente", "Manicurista", "Encargado" o "Administrador".
	Role    string `json:"role"`
	IsStaff bool   `json:"is_staff"`
	// Phone solo lo ve el personal, para llamar o escribir por WhatsApp.
	Phone string `json:"phone,omitzero"`
}

// NewParticipant arma el mini perfil de user. withPhone es para el personal.
func NewParticipant(user *models.User, withPhone bool) Participant {
	p := Participant{
		ID:      models.ID(user.ID),
		Name:    user.Name,
		Avatar:  models.PublicURL(user.Avatar),
		Role:    RoleLabel(user),
		IsStaff: IsStaff(user),
	}
	if withPhone {
		p.Phone = user.Phone
	}

	return p
}

// RoleLabel es el rol que se muestra en el chat.
func RoleLabel(user *models.User) string {
	switch {
	case user.IsAdmin():
		return "Administrador"
	case user.HasRole(models.RoleManager):
		return "Encargado"
	case user.Employee != nil || user.HasRole(models.RoleManicurist):
		return "Manicurista"
	}

	return "Cliente"
}

// IsStaff dice si el usuario es del spa: empleado, encargado o admin.
func IsStaff(user *models.User) bool {
	return user.Employee != nil || user.IsAdmin() || user.HasRole(models.RoleManager) ||
		user.HasRole(models.RoleManicurist)
}

// Attachment es el archivo de un mensaje como lo leen los clientes: se
// descarga de URL, que revisa el permiso.
type Attachment struct {
	URL        string `json:"url"`
	Name       string `json:"name"`
	Mime       string `json:"mime"`
	Size       int64  `json:"size"`
	DurationMS int    `json:"duration_ms,omitzero"`
}

// MessageView es un mensaje con el mini perfil de quien lo escribió.
type MessageView struct {
	ID             models.ID          `json:"id"`
	ConversationID models.ID          `json:"conversation_id"`
	Kind           models.MessageKind `json:"kind"`
	Body           string             `json:"body"`
	Attachment     *Attachment        `json:"attachment"`
	// Sender es nil en los mensajes del sistema.
	Sender    *Participant `json:"sender"`
	CreatedAt time.Time    `json:"created_at"`
}

// ConversationView es una conversación para la lista y el encabezado del
// chat, desde los ojos de quien la pide.
type ConversationView struct {
	ID   models.ID               `json:"id"`
	Kind models.ConversationKind `json:"kind"`
	// Title es lo que se muestra: el nombre del grupo, del cliente (para el
	// personal), del spa (para el cliente) o del otro en un directo.
	Title  string `json:"title"`
	Avatar string `json:"avatar"`
	// Customer es el cliente de una conversación customer.
	Customer      *Participant  `json:"customer"`
	Members       []Participant `json:"members"`
	LastMessage   *MessageView  `json:"last_message"`
	LastMessageAt *time.Time    `json:"last_message_at"`
	Unread        int           `json:"unread"`
	CreatedBy     *models.ID    `json:"created_by"`
	// CanManage dice si quien la pide puede cambiar el título y los miembros.
	CanManage bool `json:"can_manage"`
}

// people carga los usuarios de ids, por ID. Los que ya no existen (cuenta
// cerrada) no están.
func people(ctx context.Context, ids []int64) (map[int64]*models.User, error) {
	out := map[int64]*models.User{}
	if len(ids) == 0 {
		return out, nil
	}
	users, err := model.Query[models.User]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	for i := range users {
		out[users[i].ID] = &users[i]
	}

	return out, nil
}

// AttachmentURL es de donde se descarga el archivo del mensaje id.
func AttachmentURL(id int64) string {
	return "/api/messages/" + strconv.FormatInt(id, 10) + "/attachment"
}

func newMessageView(message models.Message, users map[int64]*models.User, viewerIsStaff bool) MessageView {
	view := MessageView{
		ID:             models.ID(message.ID),
		ConversationID: models.ID(message.ConversationID),
		Kind:           message.Kind,
		Body:           message.Body,
		CreatedAt:      message.CreatedAt,
	}
	if message.Attachment != nil {
		a := message.Attachment.V
		view.Attachment = &Attachment{
			URL: AttachmentURL(message.ID), Name: a.Name, Mime: a.Mime, Size: a.Size, DurationMS: a.DurationMS,
		}
	}
	if message.UserID != nil {
		if user, ok := users[*message.UserID]; ok {
			view.Sender = new(NewParticipant(user, viewerIsStaff))
		} else {
			view.Sender = &Participant{ID: models.ID(*message.UserID), Name: "Cuenta cerrada", Role: "Cliente"}
		}
	}

	return view
}
