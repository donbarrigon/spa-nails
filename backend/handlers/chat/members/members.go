// Package members agrega y saca miembros de un grupo.
package members

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/chat"
	"app/models"
	"app/policies"
)

type NewMembers struct {
	UserIDs []models.ID `json:"user_ids"`
}

func (f *NewMembers) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserIDs, rule.Required, rule.Max(100)))
}

// Store agrega a user_ids al grupo. Responde el grupo.
func Store(r *web.Request) *web.Response {
	conversation, err := chat.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateGroup(&conversation)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewMembers]()
	if err != nil {
		return web.Fail(err)
	}
	ids := []int64{}
	for _, id := range form.UserIDs {
		ids = append(ids, int64(id))
	}
	user := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		return chat.AddMembers(ctx, &conversation, user, ids)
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

// Destroy saca a {member} (un ID de usuario) del grupo. Cualquiera puede
// salirse; sacar a otro lo hace quien administra el grupo.
func Destroy(r *web.Request) *web.Response {
	conversation, err := chat.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	id, err := strconv.ParseInt(r.PathValue("member"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if conversation.Kind != models.ConversationGroup {
		return web.Fail(web.Errorf(http.StatusConflict, "Solo se puede salir de un grupo."))
	}
	if id != user.ID {
		if err := auth.Authorize(r, policies.UpdateGroup(&conversation)); err != nil {
			return web.Fail(err)
		}
	}
	member, err := model.Find[models.User](r, id)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		return chat.RemoveMember(ctx, &conversation, user, &member)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
