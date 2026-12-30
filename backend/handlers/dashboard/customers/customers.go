// Package customers busca clientes registrados para agendarles una cita o
// venderles en el local desde el dashboard.
package customers

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
	"app/policies"
	"app/rules"
)

// Customer es lo que el personal necesita para agendar: sin datos
// personales de más.
type Customer struct {
	ID    models.ID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
	Phone string    `json:"phone"`
}

// Index son hasta 10 cuentas cuyo nombre, correo o teléfono contienen ?q=
// (mínimo 2 letras), por nombre.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.FindCustomers()); err != nil {
		return web.Fail(err)
	}
	var filters struct {
		Q string `json:"q"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	q := catalog.Squish(filters.Q)
	if len([]rune(q)) < 2 {
		return web.JSON([]Customer{})
	}

	pattern := "%" + escapeLike(string([]rune(q)[:min(len([]rune(q)), 60)])) + "%"
	phone := "%" + escapeLike(rules.NormalizePhone(q)) + "%"
	users, err := model.Query[models.User]().
		WhereGroup(func(group *model.Builder[models.User]) *model.Builder[models.User] {
			return group.WhereRaw("name ilike ?", pattern).
				OrWhereRaw("email ilike ?", pattern).
				OrWhereRaw("phone like ?", phone)
		}).
		OrderBy("name").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	out := []Customer{}
	for _, user := range users {
		out = append(out, Customer{ID: models.ID(user.ID), Name: user.Name, Email: user.Email, Phone: user.Phone})
	}

	return web.JSON(out)
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
