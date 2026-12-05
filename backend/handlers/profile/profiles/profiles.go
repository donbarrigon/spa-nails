// Package profiles muestra el perfil del usuario y cambia sus datos personales.
package profiles

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/rules"
	"app/ui"
)

// oldest es la fecha de nacimiento más antigua que se acepta.
var oldest, _ = date.Parse("1900-01-01")

type Personal struct {
	Nickname     string               `json:"nickname"`
	Name         string               `json:"name"`
	Birthdate    *date.Date           `json:"birthdate"`
	DocumentType *models.DocumentType `json:"document_type"`
	Document     string               `json:"document"`
	Address      string               `json:"address"`
	City         string               `json:"city"`
}

func (Personal) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.UpdateUser(models.CurrentUser(r)))
}

func (f *Personal) Rules() validation.Rules {
	// Sin puntos ni espacios: 1.020.304.050 → 1020304050.
	f.Document = strings.ToUpper(strings.NewReplacer(".", "", " ", "").Replace(f.Document))
	documentType := ""
	if f.DocumentType != nil {
		documentType = string(*f.DocumentType)
	}

	return validation.For(f,
		rule.Field(&f.Nickname, rule.Required, rules.Username{}, rule.Func(nicknameFree)),
		rule.Field(&f.Name, rule.Required, rule.Regex(`^[\p{L}\p{M} ]+$`), rule.Min(3), rule.Max(80)),
		rule.Field(&f.Birthdate, rule.AfterOrEqual(oldest), rule.TodayOrBefore),
		rule.Field(&f.DocumentType,
			rule.When(f.Document != "", rule.Required.Message("Elige el tipo de documento.")),
			rule.In(models.CC, models.CE, models.TI, models.PP, models.PPT, models.NIT)),
		rule.Field(&f.Document, rule.When(documentType != "", rule.Required, rules.Document{Type: documentType})),
		rule.Field(&f.Address, rule.Max(120)),
		rule.Field(&f.City, rule.Regex(`^[\p{L}\p{M} ]*$`), rule.Max(60)),
	)
}

// Show es la página del perfil: el resumen de la cuenta.
func Show(r *web.Request) *web.Response {
	return web.View("profile.show", ui.NewProfilePage(r, ui.TabOverview))
}

// Edit es la página de los datos personales.
func Edit(r *web.Request) *web.Response {
	return web.View("profile.edit", ui.NewProfilePage(r, ui.TabPersonal))
}

// Update guarda los datos personales; los opcionales vacíos se borran.
// Responde el usuario actualizado.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Personal]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	err = model.Update(r, user, db.Values{
		"nickname":      form.Nickname,
		"name":          str.Title(str.Squish(form.Name)),
		"birthdate":     form.Birthdate,
		"document_type": form.DocumentType,
		"document":      optional(form.Document),
		"address":       optional(str.Squish(form.Address)),
		"city":          optional(str.Title(str.Squish(form.City))),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

func nicknameFree(ctx context.Context, field validation.Field) error {
	taken, err := model.Query[models.User]().
		WhereRaw("lower(nickname) = lower(?)", field.String()).
		WhereNe("id", models.CurrentUser(ctx).ID).
		Exists(ctx)
	if err != nil || !taken {
		return err
	}

	return field.Fail("Este nombre de usuario ya está en uso.")
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
