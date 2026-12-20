package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const purchases = "/api/admin/purchases"

type idJSON struct {
	ID string `json:"id"`
}

type purchaseJSON struct {
	ID    string   `json:"id"`
	Lines []idJSON `json:"lines"`
}

// asBuyer tiene los permisos del encargado para comprar, sin ser admin.
func asBuyer(u *models.User) {
	withPermissions("products.viewAny", "purchases.viewAny", "purchases.create", "purchases.update", "stock_movements.create",
		"stock_movements.viewAny", "suppliers.create", "purchase_orders.create", "purchase_orders.viewAny")(u)
}

func line(variantID string, quantity, cost int) map[string]any {
	return map[string]any{"variant_id": variantID, "quantity": quantity, "unit_cost": cost}
}

// purchaseSetup es un admin, un proveedor y un producto con dos variantes.
func purchaseSetup(client *laraveltest.Client) (boss *laraveltest.Client, supplier string, saved productJSON) {
	admin := client.Create(factories.User, asAdmin)
	boss = login(client, &admin)
	supplier = boss.PostJSON("/api/admin/suppliers", map[string]any{"name": "Distribuidora Bella"}).AssertCreated().JSON[idJSON]().ID
	saved = boss.PostJSON(products, product("Esmalte", variant("Rojo", "770100", 9000), variant("Azul", "770200", 9000))).
		AssertCreated().JSON[productJSON]()

	return boss, supplier, saved
}

func TestClosingAPurchaseMovesTheStockOnce(t *testing.T) {
	client := tests.New(t)
	boss, supplier, saved := purchaseSetup(client)
	red, blue := saved.Variants[0].ID, saved.Variants[1].ID
	buyer := client.Create(factories.User, asBuyer)
	acting := login(client, &buyer)

	order := boss.PostJSON("/api/admin/purchase-orders", map[string]any{
		"supplier_id": supplier, "lines": []any{map[string]any{"variant_id": red, "quantity": 12}},
	}).AssertCreated().AssertJSONPath("lines.0.description", "Masglo Esmalte · Rojo").JSON[idJSON]().ID

	open := acting.PostJSON(purchases, map[string]any{
		"supplier_id": supplier, "purchase_order_id": order, "invoice_number": "fe 100", "invoice_total": 50000,
	}).AssertCreated().AssertJSONPath("invoice_number", "FE100").JSON[purchaseJSON]()
	base := purchases + "/" + open.ID

	// Uno abierto a la vez.
	acting.PostJSON(purchases, map[string]any{"supplier_id": supplier, "invoice_number": "FE101"}).AssertConflict()
	acting.PostJSON(base+"/closure", nil).AssertUnprocessable()

	// El mismo producto otra vez suma a su línea, y nada entra hasta cerrar.
	acting.PostJSON(base+"/lines", line(red, 4, 5000)).AssertCreated()
	acting.PostJSON(base+"/lines", line(red, 6, 5000)).AssertCreated().
		AssertJSONCount("lines", 1).AssertJSONPath("lines.0.quantity", 10).AssertJSONPath("total", 50000)
	client.AssertDatabaseHas("product_variants", db.Values{"id": red, "stock_store": 0})

	acting.PostJSON(base+"/closure", nil).AssertOK().AssertJSONPath("status", "closed")
	client.AssertDatabaseHas("product_variants", db.Values{"id": red, "stock_store": 10, "average_cost": 5000, "last_cost": 5000})
	acting.GetJSON("/api/admin/purchase-orders").AssertJSONPath("0.lines.0.received", 10).AssertJSONPath("0.complete", false)
	acting.PostJSON(base+"/lines", line(blue, 1, 1)).AssertConflict()
	acting.PostJSON(base+"/closure", nil).AssertConflict()
	acting.Delete(base).AssertConflict()

	// La misma factura no entra dos veces.
	acting.PostJSON(purchases, map[string]any{"supplier_id": supplier, "invoice_number": "FE 100"}).AssertInvalid("invoice_number")

	// Otra más cara promedia el costo.
	second := acting.PostJSON(purchases, map[string]any{"supplier_id": supplier, "invoice_number": "FE102"}).AssertCreated().JSON[purchaseJSON]()
	acting.PostJSON(purchases+"/"+second.ID+"/lines", line(red, 10, 8000)).AssertCreated().AssertJSONPath("lines.0.last_cost", 5000)
	acting.PostJSON(purchases+"/"+second.ID+"/closure", nil).AssertOK()
	client.AssertDatabaseHas("product_variants", db.Values{"id": red, "stock_store": 20, "average_cost": 6500, "last_cost": 8000})

	// Solo el admin reabre; al cerrar se ajusta la diferencia, y la factura
	// vieja no cambia el último costo.
	acting.DeleteJSON(base + "/closure").AssertForbidden()
	reopened := boss.DeleteJSON(base + "/closure").AssertOK().JSON[purchaseJSON]()
	client.AssertDatabaseHas("product_variants", db.Values{"id": red, "stock_store": 20})
	boss.PutJSON("/api/admin/purchase-lines/"+reopened.Lines[0].ID, map[string]any{"quantity": 8, "unit_cost": 5000}).AssertOK()
	boss.PostJSON(base+"/closure", nil).AssertOK()
	client.AssertDatabaseHas("product_variants", db.Values{"id": red, "stock_store": 18, "average_cost": 6667, "last_cost": 8000})
	client.AssertDatabaseHas("stock_movements", db.Values{"variant_id": red, "kind": "purchase", "quantity": -2, "balance": 18})

	// Lo que ya salió no se puede quitar de la compra.
	acting.PostJSON("/api/admin/product-variants/"+red+"/movements", map[string]any{
		"location": "store", "kind": "count", "quantity": 3, "reason": "Conteo",
	}).AssertCreated().AssertJSONPath("stock_store", 3)
	boss.DeleteJSON(base + "/closure").AssertOK()
	boss.DeleteJSON("/api/admin/purchase-lines/"+reopened.Lines[0].ID).AssertOK().AssertJSONPath("lines.0.quantity", 0)
	boss.PostJSON(base+"/lines", line(blue, 1, 4000)).AssertCreated()
	boss.PostJSON(base+"/closure", nil).AssertConflict()
	client.AssertDatabaseHas("product_variants", db.Values{"id": blue, "stock_store": 0})
	client.AssertDatabaseHas("purchases", db.Values{"id": open.ID, "status": "open"})
}

func TestOnlyWhoHoldsThePurchaseEditsIt(t *testing.T) {
	client := tests.New(t)
	boss, supplier, saved := purchaseSetup(client)
	first, second := client.Create(factories.User, asBuyer), client.Create(factories.User, asBuyer)
	holder, other := login(client, &first), login(client, &second)
	red := saved.Variants[0].ID

	open := holder.PostJSON(purchases, map[string]any{"supplier_id": supplier, "invoice_number": "A1"}).AssertCreated().JSON[purchaseJSON]()
	base := purchases + "/" + open.ID
	other.PostJSON(base+"/lines", line(red, 1, 100)).AssertForbidden()
	boss.PostJSON(base+"/lines", line(red, 1, 100)).AssertForbidden()

	// Con otro abierto no lo puede tomar; sin él, sí.
	mine := other.PostJSON(purchases, map[string]any{"supplier_id": supplier, "invoice_number": "A2"}).AssertCreated().JSON[purchaseJSON]()
	other.PostJSON(base+"/holder", nil).AssertConflict()
	other.Delete(purchases + "/" + mine.ID).AssertNoContent()
	other.PostJSON(base+"/holder", nil).AssertOK().AssertJSONPath("holder_name", second.Name)
	holder.PostJSON(base+"/lines", line(red, 1, 100)).AssertForbidden()
	boss.GetJSON("/api/admin/trash?entity=purchases").AssertJSONPath("0.name", "Distribuidora Bella A2")

	// Sin ver todas, solo se ven las propias.
	plain := client.Create(factories.User, withPermissions("purchases.create"))
	login(client, &plain).GetJSON(purchases).AssertOK().AssertJSONCount("", 0)
	customer := client.Create(factories.User)
	login(client, &customer).GetJSON(purchases).AssertForbidden()
}

func TestTheInvoiceFileIsPrivate(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, supplier, _ := purchaseSetup(client)
	buyer, customer := client.Create(factories.User, asBuyer), client.Create(factories.User)
	acting := login(client, &buyer).WithHeader("Accept", "application/json")

	open := acting.PostJSON(purchases, map[string]any{"supplier_id": supplier, "invoice_number": "A1"}).AssertCreated().JSON[purchaseJSON]()
	file := purchases + "/" + open.ID + "/file"
	acting.Get(file).AssertNotFound()
	acting.Upload(file, map[string][]string{"_method": {"PUT"}}, webtest.FakeImage("file", "factura.png", 64, 64)).
		AssertOK().AssertJSONPath("file_url", file)
	acting.Get(file).AssertOK()
	login(client, &customer).GetJSON(file).AssertForbidden()
}

func TestStockAdjustmentsAndProductsWithStock(t *testing.T) {
	client := tests.New(t)
	boss, _, saved := purchaseSetup(client)
	movements := "/api/admin/product-variants/" + saved.Variants[0].ID + "/movements"
	move := func(kind string, quantity int) *webtest.Response {
		return boss.PostJSON(movements, map[string]any{"location": "spa", "kind": kind, "quantity": quantity, "reason": "Prueba"})
	}

	move("count", 5).AssertCreated().AssertJSONPath("stock_spa", 5).AssertJSONPath("stock_store", 0)
	move("damage", 2).AssertCreated().AssertJSONPath("stock_spa", 3)
	move("loss", 4).AssertConflict()
	move("damage", 0).AssertUnprocessable()
	move("purchase", 4).AssertUnprocessable()
	boss.GetJSON(movements).AssertOK().AssertJSONCount("", 2).AssertJSONPath("0.quantity", -2).AssertJSONPath("0.balance", 3)
	boss.PutJSON("/api/admin/product-variants/"+saved.Variants[0].ID+"/minimums", map[string]any{"store": 2, "spa": 3}).
		AssertOK().AssertJSONPath("min_spa", 3)

	// Con existencias no va a la papelera, ni el producto ni la variante.
	boss.Delete(products + "/" + saved.ID).AssertConflict()
	blue := variant("Azul", "", 1)
	blue["id"] = saved.Variants[1].ID
	boss.PutJSON(products+"/"+saved.ID, product("Esmalte", blue)).AssertConflict()
	move("count", 0).AssertCreated()
	boss.PutJSON(products+"/"+saved.ID, product("Esmalte", blue)).AssertOK()
}
