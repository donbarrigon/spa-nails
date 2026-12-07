// Package contacts busca a quién escribirle: el personal (para directos y
// grupos) y, para quien arma grupos o atiende clientes, también clientes.
package contacts

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/chat"
	"app/models"
	"app/policies"
	"app/rules"
)

// Index son hasta 20 personas cuyo nombre, correo o teléfono contienen ?q=;
// sin ?q=, todo el personal. Primero el personal, después por nombre.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := auth.Authorize(r, policies.CreateDirect()); err != nil {
		return web.Fail(err)
	}
	var filters struct {
		Q string `json:"q"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	q := catalog.Squish(filters.Q)
	withCustomers := policies.CreateGroup()(user) == nil || policies.ViewAnyCustomerConversation()(user) == nil

	query := model.Query[models.User]().WhereNe("id", user.ID)
	if len([]rune(q)) >= 2 {
		pattern := "%" + escapeLike(q) + "%"
		phone := "%" + escapeLike(rules.NormalizePhone(q)) + "%"
		query = query.WhereGroup(func(group *model.Builder[models.User]) *model.Builder[models.User] {
			return group.WhereRaw("name ilike ?", pattern).OrWhereRaw("email ilike ?", pattern).OrWhereRaw("phone like ?", phone)
		})
	}
	if !withCustomers || len([]rune(q)) < 2 {
		query = query.WhereRaw("(employee is not null or jsonb_exists(roles, ?) or jsonb_exists(roles, ?))",
			models.RoleAdmin, models.RoleManager)
	}
	users, err := query.OrderByRaw("(employee is null), name").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	out := []chat.Participant{}
	for i := range users {
		out = append(out, chat.NewParticipant(&users[i], true))
	}

	return web.JSON(out)
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
