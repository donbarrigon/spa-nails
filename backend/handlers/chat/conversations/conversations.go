// Package conversations son los chats del usuario: la lista, abrir uno y
// crear uno nuevo (el del cliente con el spa, un directo o un grupo).
package conversations

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/chat"
	"app/history"
	"app/models"
	"app/policies"
)

// Index son las conversaciones del usuario, la más reciente primero, con el
// último mensaje y cuántos no ha leído.
func Index(r *web.Request) *web.Response {
	views, err := chat.ForUser(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views)
}

// NewConversation abre una conversación:
//
//   - kind "customer" sin customer_id: el cliente abre la suya con el spa.
//   - kind "customer" con customer_id: el personal abre la de ese cliente.
//   - kind "direct" con user_id: un directo con otro del personal.
//   - kind "group" con title y member_ids: un grupo nuevo.
//
// Las de cliente y los directos no se repiten: responde la que ya había.
type NewConversation struct {
	Kind       models.ConversationKind `json:"kind"`
	CustomerID models.ID               `json:"customer_id"`
	UserID     models.ID               `json:"user_id"`
	Title      string                  `json:"title"`
	MemberIDs  []models.ID             `json:"member_ids"`
}

func (f *NewConversation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.ConversationCustomer, models.ConversationDirect, models.ConversationGroup)),
		rule.Field(&f.Title, rule.Max(80)),
		rule.Field(&f.MemberIDs, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewConversation]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Kind == models.ConversationGroup && strings.TrimSpace(form.Title) == "" {
		return web.Invalid("title", "Ponle un nombre al grupo.")
	}
	user := models.CurrentUser(r)

	var conversation models.Conversation
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		conversation, err = open(r, ctx, user, &form)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	view, err := chat.View(r, user, conversation)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(view)
}

func open(r *web.Request, ctx context.Context, user *models.User, form *NewConversation) (models.Conversation, error) {
	switch form.Kind {
	case models.ConversationCustomer:
		if form.CustomerID == 0 || int64(form.CustomerID) == user.ID {
			return chat.CustomerConversation(ctx, user)
		}
		if err := auth.Authorize(r, policies.StartCustomerConversation()); err != nil {
			return models.Conversation{}, err
		}
		customer, err := model.Find[models.User](ctx, int64(form.CustomerID))
		if err != nil {
			return models.Conversation{}, err
		}

		return chat.CustomerConversation(ctx, &customer)

	case models.ConversationDirect:
		if err := auth.Authorize(r, policies.CreateDirect()); err != nil {
			return models.Conversation{}, err
		}
		other, err := model.Find[models.User](ctx, int64(form.UserID))
		if err != nil {
			return models.Conversation{}, err
		}
		if other.ID == user.ID || !chat.IsStaff(&other) {
			return models.Conversation{}, web.Errorf(http.StatusUnprocessableEntity, "Los mensajes directos son entre dos personas del spa.")
		}

		return chat.Direct(ctx, user.ID, other.ID)
	}

	if err := auth.Authorize(r, policies.CreateGroup()); err != nil {
		return models.Conversation{}, err
	}
	title := strings.TrimSpace(form.Title)
	members := []int64{}
	for _, id := range form.MemberIDs {
		if int64(id) != user.ID {
			members = append(members, int64(id))
		}
	}

	return chat.CreateGroup(ctx, user, title, members)
}

// Show es la conversación con sus miembros.
func Show(r *web.Request) *web.Response {
	conversation, err := chat.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	view, err := chat.View(r, models.CurrentUser(r), conversation)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view)
}

type Rename struct {
	Title string `json:"title"`
}

func (f *Rename) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Max(80)))
}

// Update le cambia el nombre a un grupo.
func Update(r *web.Request) *web.Response {
	conversation, err := chat.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateGroup(&conversation)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Rename]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	title := strings.TrimSpace(form.Title)
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &conversation, db.Values{"title": title}); err != nil {
			return err
		}
		if _, err := chat.System(ctx, &conversation, user.Name+" le cambió el nombre a «"+title+"»"); err != nil {
			return err
		}

		return history.Record(ctx, models.ActionUpdate, &conversation, "Conversation rename")
	})
	if err != nil {
		return web.Fail(err)
	}
	view, err := chat.View(r, user, conversation)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view)
}
