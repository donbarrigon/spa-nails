package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

const (
	internalOrders = "/api/admin/internal-orders"
	containers     = "/api/admin/containers"
)

func ordered(variantID string, quantity int) map[string]any {
	return map[string]any{"variant_id": variantID, "quantity": quantity}
}

// supplySetup es un admin y un producto de uso interno con store unidades
// en la tienda, compradas a 5000.
func supplySetup(client *laraveltest.Client, store int, overrides map[string]any) (boss *laraveltest.Client, variantID string) {
	boss, supplier, _ := purchaseSetup(client)
	body := product("Acetona", variant("", "770900", 0))
	body["for_sale"], body["internal_use"] = false, true
	for key, value := range overrides {
		body[key] = value
	}
	variantID = boss.PostJSON(products, body).AssertCreated().JSON[productJSON]().Variants[0].ID
	open := boss.PostJSON(purchases, map[string]any{"supplier_id": supplier, "invoice_number": "S1"}).AssertCreated().JSON[idJSON]().ID
	boss.PostJSON(purchases+"/"+open+"/lines", line(variantID, store, 5000)).AssertCreated()
	boss.PostJSON(purchases+"/"+open+"/closure", nil).AssertOK()

	return boss, variantID
}

func asStaff(name string) func(*models.User) {
	return staffMember(name, migrations.StaffSupplyPermissions...)
}

func TestInternalOrdersMoveStockFromTheStoreToTheSpaAtCost(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	boss, acetone := supplySetup(client, 10, nil)
	ana, bea := client.Create(factories.User, asStaff("Ana")), client.Create(factories.User, asStaff("Bea"))
	manager := client.Create(factories.User, withPermissions(migrations.ManagerSupplyPermissions...))
	acting, managing := login(client, &ana), login(client, &manager)

	// El personal ve qué hay, sin costos.
	acting.GetJSON("/api/admin/supplies").AssertOK().
		AssertJSONCount("products", 1).AssertJSONPath("products.0.variants.0.stock_store", 10).
		AssertJSONPath("products.0.variants.0.average_cost", 0).AssertJSONCount("staff", 2)

	acting.PostJSON(internalOrders, map[string]any{"lines": []any{ordered(acetone, 1), ordered(acetone, 2)}}).AssertUnprocessable()
	acting.PostJSON(internalOrders, map[string]any{"lines": []any{}}).AssertUnprocessable()
	order := acting.PostJSON(internalOrders, map[string]any{"note": "Para el sábado", "lines": []any{ordered(acetone, 12)}}).
		AssertCreated().AssertJSONPath("status", "requested").AssertJSONPath("cost", nil).
		AssertJSONPath("lines.0.unit_cost", nil).JSON[idJSON]().ID
	base := internalOrders + "/" + order
	if !pushedTo(sent, manager, "Nuevo pedido interno") || pushedTo(sent, ana, "Nuevo pedido interno") {
		t.Fatal("only the managers should hear about the request")
	}

	// Cada quien ve los suyos; quien pide no aprueba.
	asBea := login(client, &bea)
	asBea.GetJSON(internalOrders).AssertOK().AssertJSONCount("", 0)
	asBea.Delete(base).AssertForbidden()
	acting.PutJSON(base+"/decision", map[string]any{"approve": true, "lines": []any{ordered(acetone, 12)}}).AssertForbidden()
	acting.PostJSON(base+"/delivery", nil).AssertForbidden()

	managing.PostJSON(base+"/delivery", nil).AssertConflict()
	managing.PutJSON(base+"/decision", map[string]any{"approve": false}).AssertInvalid("note")
	managing.PutJSON(base+"/decision", map[string]any{"approve": true, "lines": []any{ordered(acetone, 0)}}).AssertInvalid("lines")
	managing.PutJSON(base+"/decision", map[string]any{"approve": true, "lines": []any{ordered(acetone, 12)}}).AssertOK()
	// No alcanza: nada se mueve.
	managing.PostJSON(base+"/delivery", nil).AssertConflict()
	client.AssertDatabaseHas("product_variants", db.Values{"id": acetone, "stock_store": 10, "stock_spa": 0})

	managing.PutJSON(base+"/decision", map[string]any{"approve": true, "lines": []any{ordered(acetone, 4)}}).
		AssertOK().AssertJSONPath("status", "approved").AssertJSONPath("lines.0.requested", 12).AssertJSONPath("lines.0.quantity", 4)
	if !pushedTo(sent, ana, "Aprobaron tu pedido") {
		t.Fatal("the requester should hear about the decision")
	}
	managing.PostJSON(base+"/delivery", nil).AssertOK().AssertJSONPath("status", "delivered").AssertJSONPath("cost", 20000)
	client.AssertDatabaseHas("product_variants", db.Values{"id": acetone, "stock_store": 6, "stock_spa": 4, "average_cost": 5000})
	client.AssertDatabaseHas("stock_movements", db.Values{"variant_id": acetone, "kind": "internal_order", "location": "spa", "quantity": 4, "internal_order_id": order})

	// Entregado ya no cambia.
	managing.PostJSON(base+"/delivery", nil).AssertConflict()
	managing.PutJSON(base+"/decision", map[string]any{"approve": false, "note": "No"}).AssertConflict()
	acting.Delete(base).AssertConflict()

	// Solo vuelve lo que no se abrió.
	acting.PostJSON(containers, map[string]any{"variant_id": acetone}).AssertCreated()
	managing.PostJSON(base+"/returns", ordered(acetone, 4)).AssertConflict()
	managing.PostJSON(base+"/returns", ordered(acetone, 1)).AssertOK().
		AssertJSONPath("lines.0.returned", 1).AssertJSONPath("cost", 15000)
	client.AssertDatabaseHas("product_variants", db.Values{"id": acetone, "stock_store": 7, "stock_spa": 3})
	boss.PostJSON("/api/admin/product-variants/"+acetone+"/movements", map[string]any{
		"location": "spa", "kind": "count", "quantity": 50, "reason": "Conteo",
	}).AssertCreated()
	managing.PostJSON(base+"/returns", ordered(acetone, 4)).AssertConflict()
}

func TestInternalOrdersAreOnlyForInternalProductsAndCanBeCancelled(t *testing.T) {
	client := tests.New(t)
	boss, acetone := supplySetup(client, 5, nil)
	forSale := boss.PostJSON(products, product("Lima", variant("", "", 2000))).AssertCreated().JSON[productJSON]().Variants[0].ID
	ana, customer := client.Create(factories.User, asStaff("Ana")), client.Create(factories.User)
	acting := login(client, &ana)

	acting.PostJSON(internalOrders, map[string]any{"lines": []any{ordered(forSale, 1)}}).AssertUnprocessable()
	order := acting.PostJSON(internalOrders, map[string]any{"lines": []any{ordered(acetone, 1)}}).AssertCreated().JSON[idJSON]().ID
	boss.PutJSON(internalOrders+"/"+order+"/decision", map[string]any{"approve": false, "note": "Todavía hay"}).
		AssertOK().AssertJSONPath("status", "rejected").AssertJSONPath("lines.0.quantity", 0)
	boss.PostJSON(internalOrders+"/"+order+"/delivery", nil).AssertConflict()

	acting.Delete(internalOrders + "/" + order).AssertNoContent()
	item := boss.GetJSON("/api/admin/trash?entity=internal_orders").AssertJSONPath("0.name", "Pedido de Ana").JSON[[]idJSON]()[0].ID
	boss.PostJSON("/api/admin/trash/"+item+"/restoration", nil).AssertSuccessful()
	client.AssertDatabaseHas("internal_orders", db.Values{"id": order, "status": "rejected"})

	stranger := login(client, &customer)
	for _, path := range []string{internalOrders, containers, "/api/admin/supplies"} {
		stranger.GetJSON(path).AssertForbidden()
	}
}

func TestContainersCountTheServicesTheyLasted(t *testing.T) {
	client := tests.New(t)
	_, _, booked, service := changeSetup(t, client, 12)
	boss, acetone := supplySetup(client, 5, map[string]any{"expected_services": 3, "service_ids": []string{service}})
	boss.PostJSON("/api/admin/product-variants/"+acetone+"/movements", map[string]any{
		"location": "spa", "kind": "count", "quantity": 3, "reason": "Conteo",
	}).AssertCreated()
	employee := boss.GetJSON("/api/admin/appointments/" + booked.ID).JSON[struct {
		Items []struct {
			EmployeeID string `json:"employee_id"`
		} `json:"items"`
	}]().Items[0].EmployeeID
	ana := client.Create(factories.User, asStaff("Carla"))
	acting := login(client, &ana)
	open := func(userID any) string {
		return acting.PostJSON(containers, map[string]any{"variant_id": acetone, "user_id": userID}).AssertCreated().JSON[idJSON]().ID
	}

	shared, personal, mistake := open(nil), open(employee), open(nil)
	acting.PostJSON(containers, map[string]any{"variant_id": acetone}).AssertConflict()
	acting.PostJSON(containers, map[string]any{"variant_id": acetone, "user_id": "999999"}).AssertInvalid("user_id")
	acting.Delete(containers + "/" + mistake).AssertNoContent()
	client.AssertDatabaseHas("product_variants", db.Values{"id": acetone, "stock_spa": 3})

	// Dos servicios el lunes, uno de cada manicurista.
	client.TravelTo(sunday.Add(21 * time.Hour))
	admin := client.Create(factories.User, asAdmin)
	boss = login(client, &admin)
	for _, item := range booked.Items {
		advance(t, boss, item.ID)
		boss.PutJSON("/api/admin/appointment-items/"+item.ID+"/status", map[string]any{"status": "completed"}).AssertOK()
	}
	client.TravelTo(sunday.Add(24 * time.Hour))
	acting, boss = login(client, &ana), login(client, &admin)

	// Dos de tres es menos del 70 %: solo el encargado lo ve marcado.
	acting.PostJSON(containers+"/"+shared+"/completion", nil).AssertOK().
		AssertJSONPath("services", 2).AssertJSONPath("expected_services", 3).AssertJSONPath("low_yield", false)
	acting.PostJSON(containers+"/"+shared+"/completion", nil).AssertConflict()
	acting.Delete(containers + "/" + shared).AssertConflict()
	client.AssertDatabaseHas("product_variants", db.Values{"id": acetone, "stock_spa": 2})
	client.AssertDatabaseHas("stock_movements", db.Values{"variant_id": acetone, "kind": "finished", "quantity": -1, "container_id": shared})
	boss.GetJSON(containers).AssertOK().AssertJSONCount("", 2).
		AssertJSONPath("0.id", personal).AssertJSONPath("0.services", 1).AssertJSONPath("0.low_yield", false).
		AssertJSONPath("1.id", shared).AssertJSONPath("1.low_yield", true)
}
