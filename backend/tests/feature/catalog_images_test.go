package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// cardImages son las rutas de las imágenes del borrador en la respuesta.
type cardImages struct {
	ID    string `json:"id"`
	Draft struct {
		Card struct {
			Image     *string `json:"image"`
			PageImage *string `json:"page_image"`
		} `json:"card"`
	} `json:"draft"`
}

func TestServiceImagesChangeTheDraftUntilPublished(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User, asAdmin)
	acting := login(client, &user).WithHeader("Accept", "application/json")
	put := url.Values{"_method": {"PUT"}}

	service := acting.PostJSON(admin+"/services", draft("Garras", map[string]any{"page_background": "lilac"})).
		AssertCreated().
		AssertJSONPath("draft.card.page_background", "lilac").
		JSON[cardImages]()
	base := admin + "/services/" + service.ID

	first := acting.Upload(base+"/banner-image", put, webtest.FakeImage("image", "garras.png", 64, 64)).
		AssertOK().
		JSON[cardImages]()
	page := acting.Upload(base+"/page-image", put, webtest.FakeImage("image", "fondo.png", 64, 64)).
		AssertOK().
		JSON[cardImages]()
	banner := *first.Draft.Card.Image
	background := *page.Draft.Card.PageImage
	client.Disk("public").AssertExists(banner)
	client.Disk("public").AssertExists(background)

	// Guardar el borrador conserva las imágenes, que se suben aparte.
	acting.PutJSON(base, draft("Garras", map[string]any{"page_background": nil})).
		AssertOK().
		AssertJSONPath("draft.card.image", banner).
		AssertJSONPath("draft.card.page_image", background).
		AssertJSONPath("draft.card.page_background", nil)

	acting.PostJSON(base+"/publication", nil).AssertOK()
	client.GetJSON("/api/catalog/services/"+service.ID).
		AssertOK().
		AssertJSONPath("card.image", banner).
		AssertJSONPath("card.page_image", background)
	client.Get("/services/" + service.ID).
		AssertOK().
		AssertSee("service-hero--image").
		AssertSee("service-page--image").
		AssertSee("/storage/" + background)

	// La imagen nueva va al borrador; lo publicado conserva la vieja hasta
	// publicar, y entonces la vieja se borra.
	second := acting.Upload(base+"/banner-image", put, webtest.FakeImage("image", "otra.png", 64, 64)).
		AssertOK().
		JSON[cardImages]()
	client.Disk("public").AssertExists(banner)
	client.GetJSON("/api/catalog/services/"+service.ID).AssertJSONPath("card.image", banner)
	acting.PostJSON(base+"/publication", nil).AssertOK()
	client.Disk("public").AssertMissing(banner)
	client.Disk("public").AssertExists(*second.Draft.Card.Image)

	// Quitarla del borrador no la borra mientras siga publicada.
	acting.DeleteJSON(base+"/page-image").AssertOK().AssertJSONPath("draft.card.page_image", nil)
	client.Disk("public").AssertExists(background)
	acting.DeleteJSON(base + "/publication").AssertOK()
	client.Disk("public").AssertMissing(background)

	client.AssertDatabaseHas("history", db.Values{"entity": "services", "description": "Service update banner image", "user_id": user.ID})
}

func TestServiceImagesFollowThePolicies(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	manager := client.Create(factories.User, asAdmin)
	service := login(client, &manager).PostJSON(admin+"/services", draft("Garras", nil)).AssertCreated().JSON[cardImages]()

	viewer := client.Create(factories.User, withPermissions("services.viewAny", "services.view"))
	login(client, &viewer).WithHeader("Accept", "application/json").
		Upload(admin+"/services/"+service.ID+"/banner-image", url.Values{"_method": {"PUT"}},
			webtest.FakeImage("image", "garras.png", 64, 64)).
		AssertForbidden()
}

func TestTheCatalogSeederPublishesTheSampleCatalog(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public")).Seed("catalog").Seed("catalog")

	cards := client.GetJSON("/api/catalog/services").
		AssertOK().
		AssertJSONCount("", 6).
		AssertJSONPath("0.name", "Uñas arrojadizas de Wolverine").
		JSON[[]struct {
		ID   string `json:"id"`
		Card struct {
			Image *string `json:"image"`
		} `json:"card"`
	}]()
	for _, card := range cards {
		if card.Card.Image == nil {
			t.Fatalf("service %s has no banner", card.ID)
		}
		client.Disk("public").AssertExists(*card.Card.Image)
	}

	client.GetJSON("/api/catalog/services/"+cards[0].ID).
		AssertOK().
		AssertJSONPath("extras.0.name", "Desgarro").
		AssertJSONCount("recommended", 2)
	client.GetJSON("/api/catalog/services?q=robo+de+vida").AssertOK().AssertJSONPath("0.name", "Uñas arrojadizas de Wolverine")
	client.Get("/services/" + cards[0].ID).
		AssertOK().
		AssertSee("service-page--image").
		AssertSee(`class="recommended-chip service-card--lilac" href="/services/`).
		AssertSee("Shurikens de francotirador")
}

func TestTheOwnerSeederCreatesTheOwnerAdmin(t *testing.T) {
	client := tests.New(t).Seed("owner")

	owner, err := model.Query[models.User]().WhereEq("nickname", "donbarrigon").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !owner.IsAdmin() || owner.Preferences.V["theme"] != "dark" || owner.City == nil || *owner.City != "Apartadó" {
		t.Errorf("owner = %v %v %v", owner.Roles.V, owner.Preferences.V, owner.City)
	}
}
