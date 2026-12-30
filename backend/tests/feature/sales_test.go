package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

const sales = "/api/admin/accounts"

type saleJSON struct {
	ID    string `json:"id"`
	Lines []struct {
		ID string `json:"id"`
	} `json:"lines"`
	Payments []struct {
		ID string `json:"id"`
	} `json:"payments"`
}

func asSeller(name string) func(*models.User) {
	return staffMember(name, migrations.StaffSalePermissions...)
}

// saleSetup es un admin y un producto de venta (lima a precio) con stock
// unidades en la tienda, compradas a 3000.
func saleSetup(client *laraveltest.Client, stock, price int, overrides map[string]any) (boss *laraveltest.Client, variantID string) {
	boss, supplier, _ := purchaseSetup(client)
	body := product("Lima", variant("", "880100", price))
	for key, value := range overrides {
		body[key] = value
	}
	variantID = boss.PostJSON(products, body).AssertCreated().JSON[productJSON]().Variants[0].ID
	open := boss.PostJSON(purchases, map[string]any{"supplier_id": supplier, "invoice_number": "V1"}).AssertCreated().JSON[idJSON]().ID
	boss.PostJSON(purchases+"/"+open+"/lines", line(variantID, stock, 3000)).AssertCreated()
	boss.PostJSON(purchases+"/"+open+"/closure", nil).AssertOK()

	return boss, variantID
}

func TestSalesAtTheStoreMoveStockAndTransfersNeedAReceipt(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	boss, file := saleSetup(client, 5, 8000, nil)
	internal := boss.PostJSON(products, map[string]any{
		"name": "Acetona", "category": "Insumos", "for_sale": false, "internal_use": true,
		"variants": []any{variant("", "", 0)},
	}).AssertCreated().JSON[productJSON]().Variants[0].ID
	ana, bea, customer := client.Create(factories.User, asSeller("Ana")), client.Create(factories.User, asSeller("Bea")),
		client.Create(factories.User)
	acting := login(client, &ana)

	// El personal ve lo que se vende, sin costos.
	acting.GetJSON("/api/admin/sale-products").AssertOK().AssertJSONCount("", 2).
		AssertJSONPath("1.variants.0.stock_store", 5).AssertJSONPath("1.variants.0.average_cost", 0)

	sale := acting.PostJSON(sales, map[string]any{}).AssertCreated().
		AssertJSONPath("customer_name", "Cliente de mostrador").AssertJSONPath("appointment_id", nil).
		AssertJSONPath("appointment_starts_at", nil).JSON[saleJSON]()
	base := sales + "/" + sale.ID

	acting.PostJSON(base+"/products", map[string]any{"variant_id": internal}).AssertConflict()
	acting.PostJSON(base+"/products", map[string]any{"variant_id": file, "quantity": 2}).AssertOK().
		AssertJSONPath("total", 16000).AssertJSONPath("lines.0.kind", "product").AssertJSONPath("lines.0.description", "Lima")
	saved := acting.PostJSON(base+"/products", map[string]any{"variant_id": file}).AssertOK().
		AssertJSONCount("lines", 1).AssertJSONPath("lines.0.quantity", 3).AssertJSONPath("total", 24000).JSON[saleJSON]()
	// No aparta: solo pide que haya en la tienda.
	acting.PostJSON(base+"/products", map[string]any{"variant_id": file, "quantity": 3}).AssertConflict()
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 5})
	client.AssertDatabaseMissing("stock_movements", db.Values{"variant_id": file, "kind": "sale"})

	line := "/api/admin/account-lines/" + saved.Lines[0].ID
	acting.PutJSON(line, map[string]any{"quantity": 2}).AssertOK().AssertJSONPath("total", 16000)

	// Gana quien paga primero: el jefe vende 4 y cobra.
	rival := boss.PostJSON(sales, map[string]any{}).AssertCreated().JSON[saleJSON]()
	boss.PostJSON(sales+"/"+rival.ID+"/products", map[string]any{"variant_id": file, "quantity": 4}).AssertOK()
	boss.PostJSON(sales+"/"+rival.ID+"/payments", map[string]any{"method": "cash"}).AssertOK().AssertJSONPath("status", "paid")
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 1})
	client.AssertDatabaseHas("stock_movements", db.Values{"variant_id": file, "kind": "sale", "quantity": -4, "unit_cost": 3000, "account_id": rival.ID})

	// Transferencia y tarjeta, solo con la imagen del pago.
	acting.PostJSON(base+"/payments", map[string]any{"method": "transfer", "amount": 3000}).AssertInvalid("receipt")
	paid := acting.WithHeader("Accept", "application/json").Upload(base+"/payments",
		map[string][]string{"method": {"transfer"}, "amount": {"3000"}}, webtest.FakeImage("receipt", "pago.png", 64, 64)).
		AssertOK().AssertJSONPath("due", 13000).AssertJSONPath("payments.0.method", "transfer").JSON[saleJSON]()
	// Ya no quedan 2: no se cobra hasta cambiar la cantidad.
	acting.PostJSON(base+"/payments", map[string]any{"method": "cash"}).AssertConflict()
	acting.PutJSON(line, map[string]any{"quantity": 1}).AssertOK().AssertJSONPath("total", 8000)
	acting.PostJSON(base+"/payments", map[string]any{"method": "cash"}).AssertOK().AssertJSONPath("status", "paid").
		AssertJSONPath("lines.0.stock_out", 1).AssertJSONPath("missing_stock", false)
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 0})
	client.AssertDatabaseHas("stock_movements", db.Values{"variant_id": file, "kind": "sale", "quantity": -1, "account_id": sale.ID})
	receipt := base + "/payments/" + paid.Payments[0].ID + "/receipt"
	acting.Get(receipt).AssertOK()
	acting.Get(base + "/payments/" + paid.Payments[0].ID + "x/receipt").AssertNotFound()

	// Cada quien ve y cobra sus ventas.
	acting.GetJSON(sales+"?sales=1").AssertOK().AssertJSONCount("", 1)
	other := login(client, &bea)
	other.GetJSON(sales).AssertOK().AssertJSONCount("", 0)
	other.GetJSON(base).AssertForbidden()
	other.Get(receipt).AssertForbidden()
	other.PostJSON(base+"/products", map[string]any{"variant_id": file}).AssertForbidden()
	other.PutJSON(line, map[string]any{"quantity": 2}).AssertForbidden()
	stranger := login(client, &customer)
	stranger.PostJSON(sales, map[string]any{}).AssertForbidden()
	stranger.GetJSON("/api/admin/sale-products").AssertForbidden()

	// Anulada, lo vendido queda por revisar: el encargado dice si volvió.
	boss.PostJSON(base+"/void", map[string]any{"reason": "Se equivocó de producto"}).AssertOK().
		AssertJSONPath("status", "void").AssertJSONPath("pending_returns", 1).AssertJSONPath("lines.0.return_status", "pending")
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 0})
	acting.PostJSON(base+"/products", map[string]any{"variant_id": file}).AssertConflict()
	acting.PutJSON(line+"/return", map[string]any{"returned": true}).AssertForbidden()
	boss.PutJSON(line+"/return", map[string]any{"returned": true}).AssertOK().
		AssertJSONPath("pending_returns", 0).AssertJSONPath("lines.0.return_status", "returned")
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 1})
	client.AssertDatabaseHas("stock_movements", db.Values{"variant_id": file, "kind": "sale_return", "quantity": 1, "account_id": sale.ID})
	boss.PutJSON(line+"/return", map[string]any{"returned": true}).AssertConflict()

	// Si no volvió, la tienda no cambia.
	gone := boss.PostJSON(sales+"/"+rival.ID+"/void", map[string]any{"reason": "Devolución"}).AssertOK().JSON[saleJSON]()
	boss.PutJSON("/api/admin/account-lines/"+gone.Lines[0].ID+"/return", map[string]any{"returned": false}).AssertOK().
		AssertJSONPath("lines.0.return_status", "kept")
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 1})

	// Sin pagar, anular no deja nada por revisar.
	unpaid := boss.PostJSON(sales, map[string]any{}).AssertCreated().JSON[saleJSON]()
	boss.PostJSON(sales+"/"+unpaid.ID+"/products", map[string]any{"variant_id": file}).AssertOK()
	boss.PostJSON(sales+"/"+unpaid.ID+"/void", map[string]any{"reason": "No lo quiso"}).AssertOK().
		AssertJSONPath("pending_returns", 0).AssertJSONPath("lines.0.return_status", nil)
}

func TestOnlinePaymentsCheckTheStockAndMarkWhatIsMissing(t *testing.T) {
	client := tests.New(t)
	boss, file := saleSetup(client, 2, 8000, nil)
	customer := client.Create(factories.User)
	sale := boss.PostJSON(sales, map[string]any{"user_id": fmt.Sprint(customer.ID)}).AssertCreated().JSON[saleJSON]()
	base := sales + "/" + sale.ID
	boss.PostJSON(base+"/products", map[string]any{"variant_id": file, "quantity": 2}).AssertOK()
	asCustomer := login(client, &customer)
	checkout := "/api/accounts/" + sale.ID + "/checkout"

	// Antes de abrir el pago en línea se mira la tienda.
	rival := boss.PostJSON(sales, map[string]any{}).AssertCreated().JSON[saleJSON]()
	boss.PostJSON(sales+"/"+rival.ID+"/products", map[string]any{"variant_id": file}).AssertOK()
	boss.PostJSON(sales+"/"+rival.ID+"/payments", map[string]any{"method": "cash"}).AssertOK()
	asCustomer.PostJSON(checkout, nil).AssertConflict()

	// Llegó una más mientras pagaba, pero se vendió antes de que Wompi avisara.
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 1})
	if _, err := db.Exec(client.Context(), "update product_variants set stock_store = 2 where id = ?", file); err != nil {
		t.Fatal(err)
	}
	asCustomer.PostJSON(checkout, nil).AssertOK()
	if _, err := db.Exec(client.Context(), "update product_variants set stock_store = 1 where id = ?", file); err != nil {
		t.Fatal(err)
	}
	payment, err := model.Query[models.AccountPayment]().WhereEq("method", models.PayOnline).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/api/webhooks/wompi", wompiEvent(*payment.Reference, 1600000, "APPROVED")).AssertOK()
	boss.GetJSON(base).AssertOK().AssertJSONPath("status", "paid").AssertJSONPath("missing_stock", true).
		AssertJSONPath("lines.0.stock_out", 1)
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 0})

	// Cuando llega, el encargado lo saca de la tienda.
	login(client, &customer).PostJSON(base+"/stock", nil).AssertForbidden()
	if _, err := db.Exec(client.Context(), "update product_variants set stock_store = 3 where id = ?", file); err != nil {
		t.Fatal(err)
	}
	boss.PostJSON(base+"/stock", nil).AssertOK().AssertJSONPath("missing_stock", false).AssertJSONPath("lines.0.stock_out", 2)
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 2})
}

func TestRegisteredCustomersSeeTheirSaleAndItsReceipt(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, file := saleSetup(client, 3, 8000, nil)
	ana, customer, stranger := client.Create(factories.User, asSeller("Ana")), client.Create(factories.User),
		client.Create(factories.User)
	acting := login(client, &ana)

	sale := acting.PostJSON(sales, map[string]any{"user_id": fmt.Sprint(customer.ID)}).AssertCreated().
		AssertJSONPath("customer_name", customer.Name).JSON[saleJSON]()
	base := sales + "/" + sale.ID
	acting.PostJSON(base+"/products", map[string]any{"variant_id": file}).AssertOK()
	paid := acting.WithHeader("Accept", "application/json").Upload(base+"/payments",
		map[string][]string{"method": {"card"}}, webtest.FakeImage("receipt", "datafono.png", 64, 64)).
		AssertOK().AssertJSONPath("status", "paid").JSON[saleJSON]()

	asCustomer := login(client, &customer)
	asCustomer.GetJSON("/api/accounts").AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.total", 8000)
	receipt := "/accounts/" + sale.ID + "/payments/" + paid.Payments[0].ID + "/receipt"
	asCustomer.Get("/accounts/" + sale.ID).AssertOK().AssertSee("Compra en el local").AssertSee("Tarjeta").AssertSee(receipt)
	asCustomer.Get(receipt).AssertOK()
	asCustomer.GetJSON("/api" + receipt).AssertOK()
	login(client, &stranger).Get(receipt).AssertForbidden()
}

func TestTheTaxIsOffButEachLineFreezesItsRate(t *testing.T) {
	client := tests.New(t)
	boss, file := saleSetup(client, 5, 11900, map[string]any{"tax_rate": 19})
	boss.PostJSON(products, map[string]any{
		"name": "Lima", "category": "Limas", "for_sale": true, "tax_rate": 16, "variants": []any{variant("", "", 1000)},
	}).AssertInvalid("tax_rate")

	sale := boss.PostJSON(sales, map[string]any{"customer_name": "Marta"}).AssertCreated().JSON[saleJSON]()
	base := sales + "/" + sale.ID
	boss.PostJSON(base+"/products", map[string]any{"variant_id": file}).AssertOK().
		AssertJSONPath("tax", 0).AssertJSONPath("lines.0.tax_rate", 0)

	settings := boss.GetJSON("/api/admin/booking-settings").AssertOK().JSON[map[string]any]()
	settings["tax_enabled"] = true
	boss.PutJSON("/api/admin/booking-settings", settings).AssertOK().AssertJSONPath("tax_enabled", true)
	// Solo lo nuevo lleva IVA: lo que ya estaba conserva su tarifa.
	boss.PostJSON(base+"/products", map[string]any{"variant_id": file, "quantity": 2}).AssertOK().
		AssertJSONPath("lines.0.tax_rate", 0).AssertJSONPath("lines.1.tax_rate", 19).
		AssertJSONPath("lines.1.tax_amount", 3800).AssertJSONPath("tax", 3800).AssertJSONPath("total", 35700)

	settings["tax_enabled"] = false
	boss.PutJSON("/api/admin/booking-settings", settings).AssertOK()
	boss.PostJSON(base+"/products", map[string]any{"variant_id": file}).AssertOK().
		AssertJSONPath("lines.0.quantity", 2).AssertJSONPath("lines.1.quantity", 2).AssertJSONPath("tax", 3800)
}

func TestCodesChooseServicesAndProductsApart(t *testing.T) {
	client := tests.New(t)
	boss, file := saleSetup(client, 5, 8000, nil)
	lima, err := model.Query[models.ProductVariant]().WhereEq("id", file).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	polish := boss.PostJSON(products, product("Esmalte", variant("Rojo", "", 5000))).AssertCreated().JSON[productJSON]().Variants[0].ID
	if _, err := db.Exec(client.Context(), "update product_variants set stock_store = 5 where id = ?", polish); err != nil {
		t.Fatal(err)
	}
	codes := "/api/admin/discount-codes"

	boss.PostJSON(codes, map[string]any{
		"code": "NADA", "kind": "percent", "value": 10, "reason": "other", "service_scope": "none", "product_scope": "none",
	}).AssertInvalid("product_scope")
	boss.PostJSON(codes, map[string]any{
		"code": "NADA", "kind": "percent", "value": 10, "reason": "other", "product_scope": "some",
	}).AssertInvalid("product_ids")
	// Una app vieja manda solo service_ids: el código sigue siendo de servicios.
	boss.PostJSON(codes, map[string]any{"code": "VIEJO", "kind": "percent", "value": 10, "reason": "other"}).AssertCreated().
		AssertJSONPath("service_scope", "all").AssertJSONPath("product_scope", "none")
	boss.PostJSON(codes, map[string]any{
		"code": "LIMAS", "kind": "percent", "value": 50, "reason": "other", "service_scope": "none",
		"product_scope": "some", "product_ids": []string{fmt.Sprint(lima.ProductID)},
	}).AssertCreated().AssertJSONPath("product_ids.0", fmt.Sprint(lima.ProductID)).AssertJSONPath("service_ids", []any{})

	sale := boss.PostJSON(sales, map[string]any{}).AssertCreated().JSON[saleJSON]()
	base := sales + "/" + sale.ID
	boss.PostJSON(base+"/products", map[string]any{"variant_id": file}).AssertOK()
	boss.PostJSON(base+"/products", map[string]any{"variant_id": polish}).AssertOK().AssertJSONPath("total", 13000)
	boss.PostJSON(base+"/discount-code", map[string]any{"code": "viejo"}).AssertInvalid("code")
	boss.PostJSON(base+"/discount-code", map[string]any{"code": "limas"}).AssertOK().
		AssertJSONPath("total", 9000).AssertJSONPath("discount_code", "LIMAS")
	// Cambiar lo vendido rehace el descuento.
	boss.PostJSON(base+"/products", map[string]any{"variant_id": file}).AssertOK().AssertJSONPath("total", 13000)
	boss.PostJSON(base+"/payments", map[string]any{"method": "cash"}).AssertOK().AssertJSONPath("status", "paid")
	client.AssertDatabaseHas("product_variants", db.Values{"id": file, "stock_store": 3})
}
