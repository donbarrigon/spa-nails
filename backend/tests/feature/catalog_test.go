package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/catalog"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	admin    = "/api/admin/catalog"
	trashURL = "/api/admin/trash"
)

// asAdmin le da el rol admin, que puede todo.
func asAdmin(u *models.User) {
	u.Roles = db.NewJSON([]string{models.RoleAdmin})
	u.Permissions = db.NewJSON([]string{})
}

// withPermissions da un rol propio: sin rol, el usuario recibe customer y
// sus permisos.
func withPermissions(names ...string) func(*models.User) {
	return func(u *models.User) {
		u.Roles = db.NewJSON([]string{"staff"})
		u.Permissions = db.NewJSON(names)
	}
}

// draft es el body de un servicio válido.
func draft(name string, overrides map[string]any) map[string]any {
	body := map[string]any{
		"name": name, "short_description": "Manos impecables", "price": 45000, "duration_min": 60,
		"category": "manos", "background": "rose", "badge": nil, "featured": false, "active": true,
		"extras": []any{}, "sections": []any{
			map[string]any{"type": "process", "title": "Así lo hacemos", "steps": []string{"Limado", "Esmaltado"}},
		},
	}
	for k, v := range overrides {
		body[k] = v
	}

	return body
}

func TestManagersBuildAndPublishTheCatalog(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, asAdmin)
	acting := login(client, &user)

	extra := acting.PostJSON(admin+"/extras", map[string]any{
		"name": "Piedras", "description": "Swarovski", "category": "Decoración",
		"suggested_price": 5000, "suggested_duration_min": 10, "active": true,
	}).AssertCreated().JSON[struct {
		ID string `json:"id"`
	}]()

	pedicure := acting.PostJSON(admin+"/services", draft("Pedicure spa", nil)).AssertCreated().JSON[struct {
		ID string `json:"id"`
	}]()
	manicure := acting.PostJSON(admin+"/services", draft("Manicure  semipermanente", map[string]any{
		"extras": []any{map[string]any{"extra_id": extra.ID, "price": 6000, "duration_min": 15, "active": true}},
		"sections": []any{
			map[string]any{"type": "process", "title": "Así lo hacemos", "steps": []string{"Limado"}},
			map[string]any{"type": "extras", "title": "Agrégale"},
			map[string]any{"type": "recommended", "title": "También te puede gustar", "service_ids": []string{pedicure.ID}},
			map[string]any{"type": "aftercare", "text": "Evita el agua caliente.", "lasts_days": 21, "touch_up_days": nil},
			map[string]any{"type": "faq", "items": []any{map[string]string{"question": "¿Duele?", "answer": "No."}}},
		},
	})).
		AssertCreated().
		AssertJSONPath("draft.name", "Manicure semipermanente").
		AssertJSONPath("draft.category", "Manos").
		AssertJSONPath("position", 1).
		AssertJSONPath("published", nil).
		AssertJSONPath("has_unpublished_changes", true).
		JSON[struct {
		ID string `json:"id"`
	}]()

	// Sin publicar no se ve.
	client.GetJSON("/api/catalog/services").AssertOK().AssertJSONCount("", 0)
	client.GetJSON("/api/catalog/services/" + manicure.ID).AssertNotFound()

	acting.PostJSON(admin+"/services/"+manicure.ID+"/publication", nil).
		AssertOK().
		AssertJSONPath("has_unpublished_changes", false)
	acting.PostJSON(admin+"/services/"+pedicure.ID+"/publication", nil).AssertOK()

	acting.PutJSON(admin+"/service-order", map[string]any{"ids": []string{manicure.ID, pedicure.ID}}).AssertNoContent()
	client.GetJSON("/api/catalog/services").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONPath("0.name", "Manicure semipermanente").
		AssertJSONPath("0.has_extras", true)
	client.GetJSON("/api/catalog/services/"+manicure.ID).
		AssertOK().
		AssertJSONPath("extras.0.name", "Piedras").
		AssertJSONPath("extras.0.price", 6000).
		AssertJSONPath("recommended.0.id", pedicure.ID).
		AssertJSONPath("sections.3.lasts_days", 21).
		AssertJSONPath("sections.4.items.0.question", "¿Duele?")

	// Las páginas pintan lo mismo.
	client.Get("/services").AssertOK().AssertViewIs("catalog.index").AssertSee("Manicure semipermanente").AssertSee("$45.000")
	client.Get("/services?q=pedi").AssertOK().AssertSee("Pedicure spa").AssertDontSee("Manicure semipermanente")
	client.GetJSON("/api/catalog/services?q=piedras").AssertJSONCount("", 1).AssertJSONPath("0.name", "Manicure semipermanente")
	client.Get("/services/" + manicure.ID).
		AssertOK().
		AssertViewIs("catalog.show").
		AssertSee("Piedras").
		AssertSee("+$6.000").
		AssertSee("Dura hasta 21 días").
		AssertSee("¿Duele?")

	// Un cambio en el borrador no se ve hasta publicarlo.
	acting.PutJSON(admin+"/services/"+manicure.ID, draft("Manicure rusa", nil)).
		AssertOK().
		AssertJSONPath("has_unpublished_changes", true)
	client.GetJSON("/api/catalog/services/"+manicure.ID).AssertJSONPath("name", "Manicure semipermanente")
	acting.GetJSON(admin+"/services/"+manicure.ID+"/preview").AssertOK().AssertJSONPath("name", "Manicure rusa")

	acting.DeleteJSON(admin+"/services/"+pedicure.ID+"/publication").AssertOK().AssertJSONPath("published", nil)
	acting.DeleteJSON(admin + "/services/" + manicure.ID).AssertNoContent()
	client.GetJSON("/api/catalog/services").AssertJSONCount("", 0)

	client.AssertDatabaseHas("history", db.Values{"entity": "services", "action": "update", "description": "Service publish", "user_id": user.ID})
	client.AssertDatabaseHas("history", db.Values{"entity": "extras", "action": "create", "user_id": user.ID})
}

func TestTheDraftIsValidatedSectionBySection(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, withPermissions("services.viewAny", "services.view", "services.create", "services.update", "extras.viewAny"))
	acting := login(client, &user)

	acting.PostJSON(admin+"/services", draft("Manicure", map[string]any{
		"price": -1,
		"sections": []any{
			map[string]any{"type": "process", "title": "", "steps": []string{}},
			map[string]any{"type": "extras", "title": "Agrégale"},
			map[string]any{"type": "aftercare", "text": "Ok", "lasts_days": 400},
			map[string]any{"type": "recommended", "title": "Mira", "service_ids": []string{"999"}},
		},
	})).AssertInvalid("price")

	acting.PostJSON(admin+"/services", draft("Manicure", map[string]any{
		"sections": []any{
			map[string]any{"type": "process", "title": "", "steps": []string{}},
			map[string]any{"type": "extras", "title": "Agrégale"},
			map[string]any{"type": "aftercare", "text": "Ok", "lasts_days": 400},
			map[string]any{"type": "recommended", "title": "Mira", "service_ids": []string{"999"}},
		},
	})).AssertInvalid("sections.0.title", "sections.0.steps", "extras", "sections.2.lasts_days", "sections")

	acting.PostJSON(admin+"/services", draft("Manicure", map[string]any{
		"sections": []any{map[string]any{"type": "video"}},
	})).AssertUnprocessable()
}

func TestTheDashboardFollowsThePolicies(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	editor := client.Create(factories.User, withPermissions("services.viewAny", "services.view", "services.create", "services.update"))

	client.GetJSON(admin + "/services").AssertUnauthorized()
	login(client, &customer).GetJSON(admin + "/services").AssertForbidden()

	acting := login(client, &editor)
	acting.GetJSON(admin + "/templates").AssertOK()
	id := acting.PostJSON(admin+"/services", draft("Manicure", nil)).AssertCreated().JSON[struct {
		ID string `json:"id"`
	}]().ID
	acting.GetJSON(admin+"/services").AssertOK().AssertJSONPath("0.draft.name", "Manicure")
	acting.GetJSON(admin + "/services/" + id + "/preview").AssertOK()
	acting.PostJSON(admin+"/services/"+id+"/publication", nil).AssertForbidden()
	acting.DeleteJSON(admin + "/services/" + id).AssertForbidden()
	acting.GetJSON(admin + "/extras").AssertForbidden()
	acting.GetJSON(trashURL).AssertForbidden()
}

func TestDeletedRecordsGoToTheTrash(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.User, withPermissions("services.create", "services.delete", "services.restore", "extras.create", "extras.delete"))
	adminUser := client.Create(factories.User, asAdmin)
	acting := login(client, &manager)

	first := acting.PostJSON(admin+"/services", draft("Uno", nil)).JSON[struct {
		ID string `json:"id"`
	}]().ID
	second := acting.PostJSON(admin+"/services", draft("Dos", nil)).JSON[struct {
		ID string `json:"id"`
	}]().ID
	extra := acting.PostJSON(admin+"/extras", map[string]any{"name": "Piedras", "category": "Decoración", "active": true}).
		JSON[struct {
		ID string `json:"id"`
	}]().ID

	acting.DeleteJSON(admin + "/services/" + first).AssertNoContent()
	acting.DeleteJSON(admin + "/services/" + second).AssertNoContent()
	acting.DeleteJSON(admin + "/extras/" + extra).AssertNoContent()
	client.AssertDatabaseCount("services", 0)
	client.AssertDatabaseHas("history", db.Values{"entity": "services", "action": "delete", "user_id": manager.ID})

	// Solo ve lo que puede recuperar: los servicios, no el extra.
	items := acting.GetJSON(trashURL).
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONPath("0.name", "Dos").
		AssertJSONPath("0.can_force_delete", false).
		JSON[[]struct {
		ID string `json:"id"`
	}]()

	acting.PostJSON(trashURL+"/"+items[0].ID+"/restoration", nil).AssertNoContent()
	client.AssertDatabaseHas("services", db.Values{"id": second})
	client.AssertDatabaseHas("history", db.Values{"entity": "services", "action": "restore", "entity_id": second})

	// Borrar del todo: solo el admin, y solo lo que está en la papelera.
	acting.DeleteJSON(trashURL + "/" + items[1].ID).AssertForbidden()
	login(client, &adminUser).DeleteJSON(trashURL + "/" + items[1].ID).AssertNoContent()
	client.AssertDatabaseCount("trash", 1)
	client.AssertDatabaseHas("history", db.Values{"entity": "services", "action": "force_delete", "user_id": adminUser.ID})
	login(client, &adminUser).GetJSON(trashURL).AssertJSONCount("", 1).AssertJSONPath("0.entity", "extras")
}

func TestClosedAccountsCanBeRestoredByAdmins(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	adminUser := client.Create(factories.User, asAdmin)
	login(client, &user).DeleteJSON("/api/users/auth/account", map[string]any{"password": "password"}).AssertNoContent()

	browser := login(client, &adminUser)
	item := browser.GetJSON(trashURL+"?entity=users").AssertJSONCount("", 1).AssertJSONPath("0.name", user.Name).
		JSON[[]struct {
		ID string `json:"id"`
	}]()[0]
	browser.PostJSON(trashURL+"/"+item.ID+"/restoration", nil).AssertNoContent()

	client.AssertModelExists(&user)
	client.NewBrowser().PostJSON("/api/users/auth/session", map[string]any{"user": user.Email, "password": "password"}).
		AssertOK()
}

func TestTheServiceOrderMustListEveryServiceOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, withPermissions("services.viewAny", "services.view", "services.create", "services.update", "extras.viewAny"))
	acting := login(client, &user)
	first := acting.PostJSON(admin+"/services", draft("Uno", nil)).JSON[struct {
		ID string `json:"id"`
	}]().ID
	acting.PostJSON(admin+"/services", draft("Dos", nil)).AssertCreated()

	acting.PutJSON(admin+"/service-order", map[string]any{"ids": []string{first}}).AssertUnprocessable()
	acting.PutJSON(admin+"/service-order", map[string]any{"ids": []string{first, first}}).AssertInvalid("ids.1")
}

func TestFreeTextIsLimitedMarkdown(t *testing.T) {
	got := string(catalog.Markdown("Hola **mundo** y *tú*\n<script>x</script>\n\n- uno\n- dos"))
	want := "<p>Hola <strong>mundo</strong> y <em>tú</em><br>&lt;script&gt;x&lt;/script&gt;</p><ul><li>uno</li><li>dos</li></ul>"
	if got != want {
		t.Errorf("Markdown() = %q, want %q", got, want)
	}
}
