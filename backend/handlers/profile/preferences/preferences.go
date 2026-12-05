// Package preferences cambia las preferencias de la app del usuario. Por
// ahora, el tema.
package preferences

import (
	"maps"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/ui"
)

type Preferences struct {
	Theme string `json:"theme"`
}

func (Preferences) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Preferences) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Theme, rule.Required, rule.In("light", "dark")))
}

// Edit es la página de las preferencias.
func Edit(r *web.Request) *web.Response {
	return web.View("profile.preferences", ui.NewProfilePage(r, ui.TabPreferences))
}

// Update cambia las preferencias que llegan y conserva las demás. Responde el
// usuario actualizado.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Preferences]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	preferences := maps.Clone(user.Preferences.V)
	if preferences == nil {
		preferences = map[string]any{}
	}
	preferences["theme"] = form.Theme

	if err := model.Update(r, user, db.Values{"preferences": db.NewJSON(preferences)}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
