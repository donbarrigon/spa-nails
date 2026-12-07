package chat

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/policies"
	"app/ui"
)

// pageSize es cuántos mensajes trae cada página del chat.
const pageSize = 40

// ForUser son las conversaciones de viewer, la más reciente primero: las
// suyas y, si atiende mensajes, las de todos los clientes que han escrito.
func ForUser(ctx context.Context, viewer *models.User) ([]ConversationView, error) {
	memberOf, err := db.Table("conversation_members").WhereEq("user_id", viewer.ID).Pluck[int64](ctx, "conversation_id")
	if err != nil {
		return nil, err
	}
	query := model.Query[models.Conversation]().WhereGroup(func(q *model.Builder[models.Conversation]) *model.Builder[models.Conversation] {
		q = q.WhereIn("id", append(memberOf, 0))
		if policies.ViewAnyCustomerConversation()(viewer) == nil {
			q = q.OrWhereGroup(func(q *model.Builder[models.Conversation]) *model.Builder[models.Conversation] {
				return q.WhereEq("kind", models.ConversationCustomer).WhereNotNull("last_message_at")
			})
		}

		return q
	})
	conversations, err := query.OrderByRaw("last_message_at desc nulls last, id desc").Limit(200).Get(ctx)
	if err != nil {
		return nil, err
	}

	return Views(ctx, viewer, conversations)
}

// View es una conversación desde los ojos de viewer.
func View(ctx context.Context, viewer *models.User, conversation models.Conversation) (ConversationView, error) {
	views, err := Views(ctx, viewer, []models.Conversation{conversation})
	if err != nil {
		return ConversationView{}, err
	}

	return views[0], nil
}

// Views arma las vistas con pocas consultas: los miembros, el último mensaje
// y los no leídos de todas a la vez.
func Views(ctx context.Context, viewer *models.User, conversations []models.Conversation) ([]ConversationView, error) {
	views := []ConversationView{}
	if len(conversations) == 0 {
		return views, nil
	}
	ids := make([]int64, len(conversations))
	for i, c := range conversations {
		ids[i] = c.ID
	}

	members, err := model.Query[models.ConversationMember]().WhereIn("conversation_id", ids).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	last, err := db.Select[models.Message](ctx,
		`select distinct on (conversation_id) * from messages where conversation_id = any(?) order by conversation_id, id desc`, ids)
	if err != nil {
		return nil, err
	}
	unread, err := unreadCounts(ctx, viewer.ID, ids)
	if err != nil {
		return nil, err
	}

	userIDs := []int64{}
	for _, m := range members {
		userIDs = append(userIDs, m.UserID)
	}
	for _, c := range conversations {
		if c.CustomerID != nil {
			userIDs = append(userIDs, *c.CustomerID)
		}
	}
	for _, m := range last {
		if m.UserID != nil {
			userIDs = append(userIDs, *m.UserID)
		}
	}
	users, err := people(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	staffViewer := IsStaff(viewer)

	for _, c := range conversations {
		view := ConversationView{
			ID:            models.ID(c.ID),
			Kind:          c.Kind,
			LastMessageAt: c.LastMessageAt,
			Unread:        unread[c.ID],
			Members:       []Participant{},
			CanManage:     c.Kind == models.ConversationGroup && policies.UpdateGroup(&c)(viewer) == nil,
		}
		if c.CreatedBy != nil {
			view.CreatedBy = new(models.ID(*c.CreatedBy))
		}
		for _, m := range members {
			if m.ConversationID != c.ID {
				continue
			}
			user, ok := users[m.UserID]
			if !ok {
				continue
			}
			// En la de un cliente, los miembros del personal son quienes le
			// han escrito: no se listan, el cliente habla con "el spa".
			if c.Kind == models.ConversationCustomer && IsStaff(user) {
				continue
			}
			view.Members = append(view.Members, NewParticipant(user, staffViewer))
		}
		if i := slices.IndexFunc(last, func(m models.Message) bool { return m.ConversationID == c.ID }); i >= 0 {
			view.LastMessage = new(newMessageView(last[i], users, staffViewer))
		}

		switch c.Kind {
		case models.ConversationCustomer:
			if c.CustomerID != nil {
				if customer, ok := users[*c.CustomerID]; ok {
					view.Customer = new(NewParticipant(customer, staffViewer))
				}
			}
			if c.CustomerID != nil && *c.CustomerID == viewer.ID {
				view.Title = ui.AppName
			} else if view.Customer != nil {
				view.Title, view.Avatar = view.Customer.Name, view.Customer.Avatar
			} else {
				view.Title = "Cuenta cerrada"
			}
		case models.ConversationGroup:
			if c.Title != nil {
				view.Title = *c.Title
			}
		case models.ConversationDirect:
			view.Title = "Conversación"
			for _, m := range view.Members {
				if int64(m.ID) != viewer.ID {
					view.Title, view.Avatar = m.Name, m.Avatar
				}
			}
		}
		views = append(views, view)
	}

	return views, nil
}

// unreadCounts son los mensajes que viewer no ha leído por conversación. En
// las de clientes, el personal solo cuenta lo que escribió el cliente: las
// respuestas de sus compañeros ya son del spa.
func unreadCounts(ctx context.Context, viewerID int64, ids []int64) (map[int64]int, error) {
	type row struct {
		ConversationID int64
		Count          int
	}
	rows, err := db.Select[row](ctx, `
		select m.conversation_id, count(*) as count
		from messages m
		join conversations c on c.id = m.conversation_id
		left join conversation_members cm on cm.conversation_id = m.conversation_id and cm.user_id = ?
		where m.conversation_id = any(?)
			and m.kind <> 'system'
			and m.user_id is distinct from ?
			and (cm.last_read_at is null or m.created_at > cm.last_read_at)
			and (c.kind <> 'customer' or c.customer_id = ? or m.user_id = c.customer_id)
		group by m.conversation_id`, viewerID, ids, viewerID, viewerID)
	if err != nil {
		return nil, err
	}
	out := map[int64]int{}
	for _, r := range rows {
		out[r.ConversationID] = r.Count
	}

	return out, nil
}

// Messages es una página de la conversación, del más viejo al más nuevo:
// los últimos pageSize antes del mensaje beforeID (0 = los más nuevos).
func Messages(ctx context.Context, viewer *models.User, conversationID, beforeID int64) ([]MessageView, error) {
	query := model.Query[models.Message]().WhereEq("conversation_id", conversationID)
	if beforeID > 0 {
		query = query.WhereLt("id", beforeID)
	}
	messages, err := query.OrderByDesc("id").Limit(pageSize).Get(ctx)
	if err != nil {
		return nil, err
	}
	slices.Reverse(messages)

	ids := []int64{}
	for _, m := range messages {
		if m.UserID != nil {
			ids = append(ids, *m.UserID)
		}
	}
	users, err := people(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := []MessageView{}
	for _, m := range messages {
		out = append(out, newMessageView(m, users, IsStaff(viewer)))
	}

	return out, nil
}

// UnreadTotal es cuántas conversaciones tienen algo sin leer, para el
// contador del menú.
func UnreadTotal(ctx context.Context, viewer *models.User) (int, error) {
	views, err := ForUser(ctx, viewer)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, v := range views {
		if v.Unread > 0 {
			total++
		}
	}

	return total, nil
}
