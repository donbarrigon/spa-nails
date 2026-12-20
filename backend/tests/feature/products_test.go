package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

const products = "/api/admin/products"

type productJSON struct {
	ID       string `json:"id"`
	Variants []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"variants"`
	Images []struct {
		Path      string  `json:"path"`
		VariantID *string `json:"variant_id"`
	} `json:"images"`
}

// product es el body de un producto válido con variants.
func product(name string, variants ...map[string]any) map[string]any {
	return map[string]any{
		"name": name, "brand": "Masglo", "category": "Esmaltes", "description": "Larga duración",
		"for_sale": true, "internal_use": false, "variants": variants,
	}
}

func variant(name, barcode string, price int) map[string]any {
	return map[string]any{"name": name, "barcode": barcode, "price": price}
}

func TestProductsKeepTheirVariantsAndBarcodesUnique(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, asAdmin)
	acting := login(client, &boss)

	saved := acting.PostJSON(products, product("Esmalte", variant("Rojo", "770 100", 9000), variant("Azul", "770200", 9500))).
		AssertCreated().
		AssertJSONPath("published_at", nil).
		AssertJSONPath("variants.0.barcode", "770100").
		JSON[productJSON]()
	base := products + "/" + saved.ID

	// La marca y la categoría se escriben como las que ya existen.
	other := product("Removedor", variant("", "770100", 5000))
	other["brand"], other["category"] = "MASGLO", "esmaltes"
	acting.PostJSON(products, other).
		AssertUnprocessable().
		AssertSee("Este código ya es de «Esmalte».")
	other["variants"] = []any{variant("", "", 5000)}
	acting.PostJSON(products, other).AssertCreated().
		AssertJSONPath("brand", "Masglo").AssertJSONPath("category", "Esmaltes").
		AssertJSONPath("variants.0.barcode", nil)

	// Intercambiar los códigos funciona.
	red, blue := variant("Rojo", "770200", 9000), variant("Azul", "770100", 9500)
	red["id"], blue["id"] = saved.Variants[0].ID, saved.Variants[1].ID
	acting.PutJSON(base, product("Esmalte", red, blue)).AssertOK().
		AssertJSONPath("variants.0.id", saved.Variants[0].ID).
		AssertJSONPath("variants.0.barcode", "770200")

	acting.PutJSON(base, product("Esmalte", variant("Rojo", "", 1), variant("rojo", "", 1))).AssertUnprocessable()
	acting.PutJSON(base, product("Esmalte", variant("", "", 1), variant("Rojo", "", 1))).AssertUnprocessable()
	acting.PutJSON(base, product("Esmalte")).AssertUnprocessable()
	neither := product("Esmalte", red)
	neither["for_sale"] = false
	acting.PutJSON(base, neither).AssertUnprocessable()

	// La variante que falta va a la papelera y se recupera.
	acting.PutJSON(base, product("Esmalte", red)).AssertOK().AssertJSONCount("variants", 1)
	client.AssertDatabaseHas("trash", db.Values{"entity": "product_variants", "entity_id": saved.Variants[1].ID})
	items := acting.GetJSON("/api/admin/trash").AssertOK().AssertJSONPath("0.name", "Azul").JSON[[]struct {
		ID string `json:"id"`
	}]()

	// Con el producto en la papelera, su variante no vuelve y su código sigue apartado.
	acting.Delete(base).AssertNoContent()
	acting.PostJSON("/api/admin/trash/"+items[0].ID+"/restoration", nil).AssertConflict()
	acting.PostJSON(products, product("Copia", variant("", "770200", 1))).AssertUnprocessable()
	client.AssertDatabaseHas("history", db.Values{"entity": "products", "description": "Product delete"})

	items = acting.GetJSON("/api/admin/trash?entity=products").AssertJSONCount("", 1).JSON[[]struct {
		ID string `json:"id"`
	}]()
	acting.PostJSON("/api/admin/trash/"+items[0].ID+"/restoration", nil).AssertNoContent()
	acting.GetJSON(products).AssertOK().AssertJSONCount("", 2).AssertJSONPath("0.variants.0.name", "Rojo")

	// Borrado del todo, el código queda libre.
	acting.Delete(base).AssertNoContent()
	items = acting.GetJSON("/api/admin/trash?entity=products").JSON[[]struct {
		ID string `json:"id"`
	}]()
	acting.Delete("/api/admin/trash/" + items[0].ID).AssertNoContent()
	acting.PostJSON(products, product("Copia", variant("", "770200", 1))).AssertCreated()
}

func TestProductsArePublishedWithPriceAndOnlyIfForSale(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, asAdmin)
	acting := login(client, &boss)

	saved := acting.PostJSON(products, product("Lima", variant("", "", 0))).AssertCreated().JSON[productJSON]()
	base := products + "/" + saved.ID
	acting.PostJSON(base+"/publication", nil).AssertUnprocessable()

	priced := variant("", "", 3000)
	priced["id"] = saved.Variants[0].ID
	acting.PutJSON(base, product("Lima", priced)).AssertOK()
	acting.PostJSON(base+"/publication", nil).AssertOK()

	free := variant("", "", 0)
	free["id"] = saved.Variants[0].ID
	acting.PutJSON(base, product("Lima", free)).AssertUnprocessable()

	internal := product("Lima", priced)
	internal["for_sale"], internal["internal_use"] = false, true
	acting.PutJSON(base, internal).AssertOK().AssertJSONPath("published_at", nil)
	acting.PostJSON(base+"/publication", nil).AssertUnprocessable()
}

func TestProductGalleryIsOrderedAndCleanedUp(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	boss := client.Create(factories.User, asAdmin)
	acting := login(client, &boss).WithHeader("Accept", "application/json")

	saved := acting.PostJSON(products, product("Esmalte", variant("Rojo", "", 1), variant("Azul", "", 1))).JSON[productJSON]()
	base := products + "/" + saved.ID
	acting.Upload(base+"/images", url.Values{}, webtest.FakeImage("image", "a.png", 64, 64)).AssertCreated()
	full := acting.Upload(base+"/images", url.Values{}, webtest.FakeImage("image", "b.png", 64, 64)).
		AssertCreated().AssertJSONCount("images", 2).JSON[productJSON]()
	first, second := full.Images[0].Path, full.Images[1].Path

	acting.PutJSON(base+"/images", map[string]any{"images": []any{map[string]any{"path": "otra.png"}}}).AssertUnprocessable()
	acting.PutJSON(base+"/images", map[string]any{"images": []any{
		map[string]any{"path": second, "variant_id": saved.Variants[1].ID},
	}}).AssertOK().
		AssertJSONCount("images", 1).
		AssertJSONPath("images.0.url", "/storage/"+second).
		AssertJSONPath("images.0.variant_id", saved.Variants[1].ID)
	client.Disk("public").AssertMissing(first)
	client.Disk("public").AssertExists(second)

	// Al quitar la variante, su foto se queda en la galería.
	red := variant("Rojo", "", 1)
	red["id"] = saved.Variants[0].ID
	acting.PutJSON(base, product("Esmalte", red)).AssertOK().AssertJSONPath("images.0.variant_id", nil)
}

func TestProductsFollowThePolicies(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User, withPermissions("products.viewAny"))
	acting := login(client, &viewer)
	acting.GetJSON(products).AssertOK().AssertJSONCount("", 0)
	acting.PostJSON(products, product("Lima", variant("", "", 0))).AssertForbidden()

	customer := client.Create(factories.User)
	login(client, &customer).GetJSON(products).AssertForbidden()
}
