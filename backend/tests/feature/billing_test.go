package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type accountJSON struct {
	ID     string `json:"id"`
	Total  int64  `json:"total"`
	Due    int64  `json:"due"`
	Status string `json:"status"`
	Lines  []struct {
		ID          string `json:"id"`
		Description string `json:"description"`
		UnitPrice   int64  `json:"unit_price"`
	} `json:"lines"`
}

func (a accountJSON) descriptions() []string {
	var out []string
	for _, line := range a.Lines {
		out = append(out, fmt.Sprintf("%s %d", line.Description, line.UnitPrice))
	}
	return out
}

// advance pasa un ítem por confirmada y en atención, como lo haría la
// manicurista.
func advance(t *testing.T, as *laraveltest.Client, itemID string) {
	t.Helper()
	for _, status := range []string{"confirmed", "in_progress"} {
		as.PutJSON("/api/admin/appointment-items/"+itemID+"/status", map[string]any{"status": status}).AssertOK()
	}
}

// wompiEvent es un evento transaction.updated firmado con el secreto de
// eventos de las pruebas.
func wompiEvent(reference string, cents int64, status string) map[string]any {
	timestamp := int64(1_800_000_000)
	id := "1234-" + reference
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s%s%d%d%s", id, status, cents, timestamp, "test_events_spa")))
	return map[string]any{
		"event": "transaction.updated",
		"data": map[string]any{"transaction": map[string]any{
			"id": id, "amount_in_cents": cents, "reference": reference, "currency": "COP", "status": status,
		}},
		"environment": "test",
		"signature": map[string]any{
			"properties": []string{"transaction.id", "transaction.status", "transaction.amount_in_cents"},
			"checksum":   strings.ToUpper(hex.EncodeToString(sum[:])),
		},
		"timestamp": timestamp,
	}
}

func TestClosingTheServicesGeneratesTheAccountAndCashPaysIt(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	customer, _, booked, _ := changeSetup(t, client, 12)
	extra, err := model.Query[models.Extra]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	boss := client.Create(factories.User, asAdmin)
	asBoss := login(client, &boss)
	advance(t, asBoss, booked.Items[0].ID)
	advance(t, asBoss, booked.Items[1].ID)

	// Laura pidió solo el manicure; se hizo con piedras y un diseño.
	service := asBoss.GetJSON("/api/admin/appointments/" + booked.ID).JSON[struct {
		Items []struct {
			ServiceID string `json:"service_id"`
		} `json:"items"`
	}]().Items[0].ServiceID
	asBoss.PutJSON("/api/admin/appointment-items/"+booked.Items[0].ID+"/closure", map[string]any{
		"service_id": service, "extra_ids": []string{fmt.Sprint(extra.ID)},
		"adjustments": []any{map[string]any{"kind": "charge", "description": "Diseño", "amount": 3000, "reason": "Lo pidió en el momento"}},
	}).AssertOK().
		AssertJSONPath("items.0.status", "completed").
		AssertJSONPath("items.0.requested.service_name", "Manicure").
		AssertJSONPath("items.0.extras.0.name", "Piedras")
	if pushedTo(sent, customer, "Tu cuenta: $89.000") {
		t.Fatal("the account is not ready while Sofía is still being served")
	}
	asBoss.PutJSON("/api/admin/appointment-items/"+booked.Items[1].ID+"/status", map[string]any{"status": "completed"}).
		AssertOK()
	if !pushedTo(sent, customer, "Tu cuenta: $89.000") {
		t.Fatal("the customer should hear that the account is ready")
	}

	asCustomer := login(client, &customer)
	accounts := asCustomer.GetJSON("/api/accounts").AssertOK().AssertJSONCount("", 1).JSON[[]accountJSON]()
	account := accounts[0]
	if account.Total != 89000 || account.Due != 89000 || account.Status != "pending" {
		t.Fatalf("account = %+v", account)
	}
	if got := account.descriptions(); len(got) != 4 || got[0] != "Manicure 40000" || got[1] != "Piedras 6000" {
		t.Fatalf("lines = %v", got)
	}
	asCustomer.Get("/accounts").AssertOK().AssertSee("$89.000").AssertSee("Pendiente")
	asCustomer.Get("/accounts/" + account.ID).AssertOK().AssertSee("Laura").AssertSee("Lo pidió en el momento").
		AssertSee("pidió Manicure")
	stranger := client.Create(factories.User)
	login(client, &stranger).GetJSON("/api/accounts/" + account.ID).AssertForbidden()

	asBoss = login(client, &boss)
	asBoss.PostJSON("/api/admin/accounts/"+account.ID+"/payments", map[string]any{"method": "cash", "amount": 90000}).
		AssertUnprocessable()
	asBoss.PostJSON("/api/admin/accounts/"+account.ID+"/payments", map[string]any{"method": "cash", "amount": 50000}).
		AssertOK().AssertJSONPath("due", 39000).AssertJSONPath("status", "pending")
	asBoss.PostJSON("/api/admin/accounts/"+account.ID+"/payments", map[string]any{"method": "cash"}).
		AssertOK().AssertJSONPath("due", 0).AssertJSONPath("status", "paid")
	asBoss.GetJSON("/api/admin/accounts?status=paid").AssertOK().AssertJSONCount("", 1)
}

func TestOnlinePaymentsAreConfirmedOnlyByTheSignedEvent(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	customer, _, booked, _ := changeSetup(t, client, 12)
	asCustomer := login(client, &customer)

	account := asCustomer.PostJSON("/api/appointments/"+booked.ID+"/account", nil).AssertOK().
		AssertJSONPath("total", 80000).AssertJSONPath("online_enabled", true).JSON[accountJSON]()
	checkout := asCustomer.PostJSON("/api/accounts/"+account.ID+"/checkout", nil).AssertOK().JSON[struct {
		URL string `json:"url"`
	}]()
	for _, want := range []string{"https://checkout.wompi.co/p/?", "public-key=pub_test_spa", "amount-in-cents=8000000", "signature%3Aintegrity="} {
		if !strings.Contains(checkout.URL, want) {
			t.Fatalf("checkout url %s should contain %s", checkout.URL, want)
		}
	}
	payment, err := model.Query[models.AccountPayment]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	reference := *payment.Reference

	// Sin la firma de Wompi no pasa nada; con ella, la cuenta queda pagada.
	forged := wompiEvent(reference, 8000000, "APPROVED")
	forged["signature"].(map[string]any)["checksum"] = "abc"
	client.PostJSON("/api/webhooks/wompi", forged).AssertStatus(401)
	asCustomer.GetJSON("/api/accounts/"+account.ID).AssertJSONPath("status", "pending")
	client.PostJSON("/api/webhooks/wompi", wompiEvent(reference, 8000000, "APPROVED")).AssertOK()
	client.PostJSON("/api/webhooks/wompi", wompiEvent(reference, 8000000, "APPROVED")).AssertOK()
	client.PostJSON("/api/webhooks/wompi", wompiEvent("C999-other", 100, "APPROVED")).AssertOK()
	login(client, &customer).GetJSON("/api/accounts/"+account.ID).
		AssertJSONPath("status", "paid").AssertJSONPath("due", 0).AssertJSONCount("payments", 1)
	if !pushedTo(sent, customer, "Recibimos tu pago de $80.000") {
		t.Fatal("the customer should hear about the payment")
	}

	// Al cancelar la cita pagada, lo pagado queda como saldo a favor.
	asCustomer = login(client, &customer)
	asCustomer.PostJSON("/api/appointments/"+booked.ID+"/cancellation", map[string]any{}).AssertOK()
	asCustomer.GetJSON("/api/accounts/"+account.ID).AssertJSONPath("total", 0).AssertJSONPath("credited", 80000)
	asCustomer.GetJSON("/api/balance").AssertOK().AssertJSONPath("balance", 80000)

	// El encargado devuelve una parte por fuera de la app.
	boss := client.Create(factories.User, asAdmin)
	login(client, &boss).PostJSON(fmt.Sprintf("/api/admin/customers/%d/refunds", customer.ID), map[string]any{
		"amount": 30000, "note": "Nequi",
	}).AssertOK().AssertJSONPath("balance", 50000)
	login(client, &boss).PostJSON(fmt.Sprintf("/api/admin/customers/%d/refunds", customer.ID), map[string]any{
		"amount": 60000, "note": "Nequi",
	}).AssertUnprocessable()
}

func TestCodesAndPromotionsDoNotCombineAndTheBestApplies(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	client.TravelTo(sunday)
	catalog, _ := bookingSetup(t, client, "Ana")
	boss := client.Create(factories.User, asAdmin)
	asBoss := login(client, &boss)

	promotion := asBoss.PostJSON("/api/admin/promotions", map[string]any{
		"title": "Enero rosa", "service_ids": []string{catalog.service}, "kind": "percent", "value": 10,
		"starts_at": sunday.Add(-time.Hour), "ends_at": sunday.Add(72 * time.Hour), "pinned_until": sunday.Add(24 * time.Hour),
	}).AssertCreated().AssertJSONPath("active", false).JSON[struct {
		ID string `json:"id"`
	}]()
	client.GetJSON("/api/catalog/services").AssertJSONPath("0.promo_price", nil)
	asBoss.PostJSON("/api/admin/promotions/"+promotion.ID+"/publication", nil).AssertOK().AssertJSONPath("active", true)
	client.GetJSON("/api/catalog/services").AssertJSONPath("0.promo_price", 36000).AssertJSONPath("0.promo_title", "Enero rosa")
	client.Get("/services").AssertOK().AssertSee("<s class=\"service-card__old-price text-variant\">$40.000</s>").AssertSee("$36.000")

	customer := client.Create(factories.User)
	asCustomer := login(client, &customer)
	asCustomer.GetJSON("/api/promotions?unseen=1").AssertJSONCount("", 1)
	asCustomer.Get("/").AssertOK().AssertSee("Nueva promoción").AssertSee("10 % de descuento")
	asCustomer.GetJSON("/api/promotions?unseen=1").AssertJSONCount("", 0)
	asCustomer.GetJSON("/api/promotions").AssertJSONCount("", 1)

	booked := asCustomer.PostJSON("/api/appointments", map[string]any{
		"starts_at": at("09:00"), "items": []any{item("Laura", catalog.service)}, "payment_method": "online",
	}).AssertCreated().AssertJSONPath("total", 36000).AssertJSONPath("items.0.promotion_discount", 4000).
		AssertJSONPath("payment_method", "online").JSON[bookedJSON]()
	account := asCustomer.PostJSON("/api/appointments/"+booked.ID+"/account", nil).AssertOK().
		AssertJSONPath("total", 36000).AssertJSONPath("lines.1.description", "Promoción: Enero rosa").JSON[accountJSON]()

	for _, code := range []map[string]any{
		{"code": "poco5", "kind": "percent", "value": 5, "reason": "other", "max_uses_per_user": 1},
		{"code": "CUMPLE 20", "kind": "percent", "value": 20, "reason": "birthday", "max_uses": 1},
	} {
		asBoss = login(client, &boss)
		asBoss.PostJSON("/api/admin/discount-codes", code).AssertCreated()
	}
	asBoss.PostJSON("/api/admin/discount-codes", map[string]any{"code": "Poco5", "kind": "percent", "value": 5, "reason": "other"}).
		AssertUnprocessable()

	asCustomer = login(client, &customer)
	asCustomer.PostJSON("/api/accounts/"+account.ID+"/discount-code", map[string]any{"code": "POCO5"}).
		AssertUnprocessable().AssertJSONPath("errors.code.0", "La promoción de tu cita ya descuenta $4.000, más que el código; no se combinan.")
	asCustomer.PostJSON("/api/accounts/"+account.ID+"/discount-code", map[string]any{"code": "nope"}).AssertUnprocessable()
	asCustomer.PostJSON("/api/accounts/"+account.ID+"/discount-code", map[string]any{"code": "cumple20"}).AssertOK().
		AssertJSONPath("total", 32000).AssertJSONPath("discount_code", "CUMPLE20").
		AssertJSONPath("lines.1.description", "Código CUMPLE20")
	used, _ := model.Query[models.DiscountCode]().WhereEq("code", "CUMPLE20").First(client.Context())
	if used.Uses != 1 {
		t.Fatalf("uses = %d", used.Uses)
	}
	asCustomer.Delete("/api/accounts/"+account.ID+"/discount-code").AssertOK().AssertJSONPath("total", 36000)
	used, _ = model.Query[models.DiscountCode]().WhereEq("code", "CUMPLE20").First(client.Context())
	if used.Uses != 0 {
		t.Fatalf("uses after removing = %d", used.Uses)
	}

	// La promoción a la papelera: lo reservado conserva su descuento.
	asBoss = login(client, &boss)
	asBoss.Delete("/api/admin/promotions/" + promotion.ID).AssertNoContent()
	client.GetJSON("/api/catalog/services").AssertJSONPath("0.promo_price", nil)
	login(client, &customer).GetJSON("/api/appointments/"+booked.ID).AssertJSONPath("total", 36000)
}

func TestManagersGiveACodeWhenTheyCancelAndCanVoidAnAccount(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	customer, _, booked, _ := changeSetup(t, client, 12)
	boss := client.Create(factories.User, asAdmin)
	asBoss := login(client, &boss)

	account := asBoss.PostJSON("/api/admin/appointments/"+booked.ID+"/account", nil).AssertOK().JSON[accountJSON]()
	asBoss.PostJSON("/api/admin/accounts/"+account.ID+"/lines", map[string]any{
		"kind": "discount", "description": "Cortesía", "amount": 5000,
	}).AssertUnprocessable()
	asBoss.PostJSON("/api/admin/accounts/"+account.ID+"/lines", map[string]any{
		"kind": "discount", "description": "Cortesía", "amount": 5000, "reason": "Esperó 20 minutos",
	}).AssertOK().AssertJSONPath("total", 75000)

	asBoss.PostJSON("/api/admin/appointments/"+booked.ID+"/cancellation", map[string]any{
		"reason": "La manicurista se enfermó", "gift": map[string]any{"kind": "percent", "value": 15, "days": 60},
	}).AssertOK()
	code, err := model.Query[models.DiscountCode]().First(client.Context())
	if err != nil || code.UserID == nil || *code.UserID != customer.ID || code.Reason != models.ReasonLocalCancellation {
		t.Fatalf("code = %+v, %v", code, err)
	}
	notices, _ := db.Table("notifications").WhereEq("user_id", customer.ID).WhereEq("title", "Cancelamos tu cita").
		WhereRaw("body like ?", "%"+code.Code+"%").Count(client.Context())
	if notices != 1 {
		t.Fatal("the cancellation notice should carry the code")
	}

	// Solo queda la cortesía (negativa): la cuenta queda en $0; anularla.
	asBoss.PostJSON("/api/admin/accounts/"+account.ID+"/void", map[string]any{"reason": "Cancelada por el local"}).
		AssertOK().AssertJSONPath("status", "void")
	asBoss.PostJSON("/api/admin/accounts/"+account.ID+"/payments", map[string]any{"method": "cash", "amount": 100}).
		AssertConflict()

	// Sin accounts.update, la manicurista no agrega conceptos.
	manicurist := client.Create(factories.User, withPermissions())
	login(client, &manicurist).PostJSON("/api/admin/accounts/"+account.ID+"/lines", map[string]any{
		"kind": "charge", "description": "x", "amount": 1, "reason": "x",
	}).AssertForbidden()
}
