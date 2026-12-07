// Package chat es la mensajería: el cliente habla con el spa (una
// conversación por cliente que atiende todo el personal con el permiso), el
// personal se escribe directo, y quien tiene el permiso arma grupos internos
// o con clientes.
//
// Cada mensaje llega en vivo a las pantallas abiertas (message.created en
// users.{id}) y como push a quien no lo escribió.
package chat

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/history"
	"app/models"
	"app/notify"
	"app/policies"
	"app/push"
	"app/ui"
)

// Link es la pantalla de una conversación, la que abre su aviso.
func Link(conversationID int64) string {
	return fmt.Sprintf("/messages/%d", conversationID)
}

// IsMember dice si userID está en la conversación.
func IsMember(ctx context.Context, conversationID, userID int64) (bool, error) {
	return model.Query[models.ConversationMember]().
		WhereEq("conversation_id", conversationID).WhereEq("user_id", userID).Exists(ctx)
}

// CustomerConversation es la conversación del cliente con el spa; la crea
// la primera vez.
func CustomerConversation(ctx context.Context, customer *models.User) (models.Conversation, error) {
	conversation, created, err := model.FirstOrCreate[models.Conversation](ctx,
		db.Values{"customer_id": customer.ID},
		db.Values{"kind": models.ConversationCustomer, "created_by": customer.ID},
	)
	if err != nil {
		return conversation, err
	}
	if created {
		if err := join(ctx, conversation.ID, customer.ID); err != nil {
			return conversation, err
		}
		if err := history.Record(ctx, models.ActionCreate, &conversation, "Conversation create"); err != nil {
			return conversation, err
		}
	}

	return conversation, nil
}

// Direct es la conversación directa entre dos del personal; la crea la
// primera vez.
func Direct(ctx context.Context, from, to int64) (models.Conversation, error) {
	existing, err := db.Table("conversation_members as a").
		Join("conversation_members as b", "b.conversation_id", "=", "a.conversation_id").
		Join("conversations as c", "c.id", "=", "a.conversation_id").
		WhereEq("c.kind", models.ConversationDirect).
		WhereEq("a.user_id", from).
		WhereEq("b.user_id", to).
		Limit(1).
		Pluck[int64](ctx, "a.conversation_id")
	if err != nil {
		return models.Conversation{}, err
	}
	if len(existing) > 0 {
		return model.Find[models.Conversation](ctx, existing[0])
	}

	conversation := models.Conversation{Kind: models.ConversationDirect, CreatedBy: &from}
	if err := model.Create(ctx, &conversation); err != nil {
		return conversation, err
	}
	for _, id := range []int64{from, to} {
		if err := join(ctx, conversation.ID, id); err != nil {
			return conversation, err
		}
	}

	return conversation, history.Record(ctx, models.ActionCreate, &conversation, "Conversation create")
}

// CreateGroup crea un grupo con title, su creador y members.
func CreateGroup(ctx context.Context, creator *models.User, title string, members []int64) (models.Conversation, error) {
	conversation := models.Conversation{Kind: models.ConversationGroup, Title: &title, CreatedBy: &creator.ID}
	if err := model.Create(ctx, &conversation); err != nil {
		return conversation, err
	}
	for _, id := range append([]int64{creator.ID}, members...) {
		if err := join(ctx, conversation.ID, id); err != nil {
			return conversation, err
		}
	}
	if err := history.Record(ctx, models.ActionCreate, &conversation, "Conversation create group"); err != nil {
		return conversation, err
	}
	_, err := System(ctx, &conversation, creator.Name+" creó el grupo")

	return conversation, err
}

// join agrega a userID si no estaba.
func join(ctx context.Context, conversationID, userID int64) error {
	_, _, err := model.FirstOrCreate[models.ConversationMember](ctx,
		db.Values{"conversation_id": conversationID, "user_id": userID}, db.Values{})

	return err
}

// AddMembers agrega userIDs al grupo y lo deja dicho en el chat.
func AddMembers(ctx context.Context, conversation *models.Conversation, by *models.User, userIDs []int64) error {
	users, err := people(ctx, userIDs)
	if err != nil {
		return err
	}
	for _, id := range userIDs {
		user, ok := users[id]
		if !ok {
			continue
		}
		member, err := IsMember(ctx, conversation.ID, id)
		if err != nil {
			return err
		}
		if member {
			continue
		}
		if err := join(ctx, conversation.ID, id); err != nil {
			return err
		}
		if _, err := System(ctx, conversation, by.Name+" agregó a "+user.Name); err != nil {
			return err
		}
	}

	return history.Record(ctx, models.ActionUpdate, conversation, "Conversation add members")
}

// RemoveMember saca a user del grupo; by puede ser el mismo user (salir).
func RemoveMember(ctx context.Context, conversation *models.Conversation, by, user *models.User) error {
	_, err := db.Table("conversation_members").
		WhereEq("conversation_id", conversation.ID).WhereEq("user_id", user.ID).Delete(ctx)
	if err != nil {
		return err
	}
	text := by.Name + " sacó a " + user.Name
	if by.ID == user.ID {
		text = user.Name + " salió del grupo"
	}
	if _, err := System(ctx, conversation, text); err != nil {
		return err
	}

	return history.Record(ctx, models.ActionUpdate, conversation, "Conversation remove member")
}

// Send guarda el mensaje de sender, lo marca como leído para él y avisa a los
// demás. Responde el mensaje como lo ve sender.
func Send(ctx context.Context, conversation *models.Conversation, sender *models.User, message models.Message) (MessageView, error) {
	message.ConversationID = conversation.ID
	message.UserID = &sender.ID
	if err := model.Create(ctx, &message); err != nil {
		return MessageView{}, err
	}
	if err := history.Record(ctx, models.ActionCreate, &message, "Message send"); err != nil {
		return MessageView{}, err
	}
	if err := touch(ctx, conversation, message.CreatedAt); err != nil {
		return MessageView{}, err
	}
	if err := join(ctx, conversation.ID, sender.ID); err != nil {
		return MessageView{}, err
	}
	if err := MarkRead(ctx, conversation.ID, sender.ID, message.CreatedAt); err != nil {
		return MessageView{}, err
	}

	recipients, err := Recipients(ctx, conversation)
	if err != nil {
		return MessageView{}, err
	}
	users, err := people(ctx, append(slices.Clone(recipients), sender.ID))
	if err != nil {
		return MessageView{}, err
	}
	others := slices.DeleteFunc(slices.Clone(recipients), func(id int64) bool { return id == sender.ID })
	for _, id := range append(others, sender.ID) {
		viewer, ok := users[id]
		if !ok {
			continue
		}
		view := newMessageView(message, users, IsStaff(viewer))
		if err := notify.Live(ctx, id, "message.created", view); err != nil {
			return MessageView{}, err
		}
	}
	if err := pushMessage(ctx, conversation, sender, message, others, users); err != nil {
		return MessageView{}, err
	}

	return newMessageView(message, users, IsStaff(sender)), nil
}

// System escribe un mensaje del sistema (sin autor, sin push).
func System(ctx context.Context, conversation *models.Conversation, text string) (models.Message, error) {
	message := models.Message{ConversationID: conversation.ID, Kind: models.MessageSystem, Body: text}
	if err := model.Create(ctx, &message); err != nil {
		return message, err
	}

	return message, touch(ctx, conversation, message.CreatedAt)
}

func touch(ctx context.Context, conversation *models.Conversation, at time.Time) error {
	return model.Update(ctx, conversation, db.Values{"last_message_at": at})
}

// MarkRead deja leído hasta at lo de la conversación para userID.
func MarkRead(ctx context.Context, conversationID, userID int64, at time.Time) error {
	if err := join(ctx, conversationID, userID); err != nil {
		return err
	}
	_, err := db.Table("conversation_members").
		WhereEq("conversation_id", conversationID).WhereEq("user_id", userID).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("last_read_at").OrWhere("last_read_at", "<", at)
		}).
		Update(ctx, db.Values{"last_read_at": at, "updated_at": date.Now(ctx)})

	return err
}

// Recipients son quienes leen la conversación: en la de un cliente, el
// cliente y todo el personal que atiende mensajes; en grupos y directos,
// los miembros.
func Recipients(ctx context.Context, conversation *models.Conversation) ([]int64, error) {
	ids, err := db.Table("conversation_members").WhereEq("conversation_id", conversation.ID).Pluck[int64](ctx, "user_id")
	if err != nil {
		return nil, err
	}
	if conversation.Kind != models.ConversationCustomer {
		return ids, nil
	}
	staff, err := Staff(ctx)
	if err != nil {
		return nil, err
	}
	ids = append(ids, staff...)
	if conversation.CustomerID != nil {
		ids = append(ids, *conversation.CustomerID)
	}
	slices.Sort(ids)

	return slices.Compact(ids), nil
}

// Staff son quienes atienden los mensajes de los clientes.
func Staff(ctx context.Context) ([]int64, error) {
	return db.Table("users").
		WhereRaw("jsonb_exists(permissions, ?) or jsonb_exists(permissions, ?) or jsonb_exists(roles, ?)",
			"conversations.viewAny", models.AllPermissions, models.RoleAdmin).
		Pluck[int64](ctx, "id")
}

// pushMessage avisa del mensaje a los demás: el título dice quién y dónde,
// el cuerpo es el texto o qué mandó.
func pushMessage(ctx context.Context, conversation *models.Conversation, sender *models.User, message models.Message, to []int64, users map[int64]*models.User) error {
	body := Preview(message)
	var staff, customers []int64
	for _, id := range to {
		if user, ok := users[id]; ok && IsStaff(user) {
			staff = append(staff, id)
		} else {
			customers = append(customers, id)
		}
	}

	title := sender.Name
	switch {
	case conversation.Kind == models.ConversationGroup && conversation.Title != nil:
		title = sender.Name + " · " + *conversation.Title
	case conversation.Kind == models.ConversationCustomer && !IsStaff(sender):
		title = sender.Name + " (cliente)"
	}
	// El cliente habla con el spa: ve el nombre del spa y quién le escribe.
	customerTitle := title
	if conversation.Kind == models.ConversationCustomer && IsStaff(sender) {
		customerTitle = ui.AppName + " · " + sender.Name
	}

	tag := fmt.Sprintf("conversation-%d", conversation.ID)
	link := Link(conversation.ID)
	if err := notify.Push(ctx, push.Message{Title: title, Body: body, Link: link, Tag: tag}, staff...); err != nil {
		return err
	}

	return notify.Push(ctx, push.Message{Title: customerTitle, Body: body, Link: link, Tag: tag}, customers...)
}

// Preview es el mensaje en una línea: el texto, o qué es si es un archivo.
func Preview(message models.Message) string {
	text := message.Body
	if len([]rune(text)) > 140 {
		text = string([]rune(text)[:140]) + "…"
	}
	if message.Attachment == nil {
		return text
	}
	label := map[models.MessageKind]string{
		models.MessageImage: "📷 Foto",
		models.MessageAudio: "🎤 Nota de voz",
		models.MessageFile:  "📎 " + message.Attachment.V.Name,
	}[message.Kind]
	if text == "" {
		return label
	}

	return label + ": " + text
}

// FromRoute carga la conversación {conversation} de la ruta y revisa que el
// usuario de la sesión pueda leerla y escribir en ella.
func FromRoute(r *web.Request) (models.Conversation, error) {
	conversation, err := model.FromRoute[models.Conversation](r, "conversation")
	if err != nil {
		return conversation, err
	}
	member, err := IsMember(r, conversation.ID, models.CurrentUser(r).ID)
	if err != nil {
		return conversation, err
	}

	return conversation, auth.Authorize(r, policies.ViewConversation(&conversation, member))
}
