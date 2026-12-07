package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notificationtest"

	"app/booking"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type bookedJSON struct {
	ID    string `json:"id"`
	Items []struct {
		ID string `json:"id"`
	} `json:"items"`
	Requests []struct {
		ID string `json:"id"`
	} `json:"requests"`
}

// changeSetup reserva para un cliente una cita de dos personas el lunes a
// las 9:00 (ítems en paralelo con Ana y Bea), con plazo para cambiarla de
// changeHours horas. Es domingo al mediodía: faltan 21 horas.
func changeSetup(t *testing.T, client *laraveltest.Client, changeHours int) (customer, manager models.User, booked bookedJSON, service string) {
	t.Helper()
	client.TravelTo(sunday)
	catalog, _ := bookingSetup(t, client, "Ana", "Bea")
	settings := booking.DefaultSettings
	settings.ChangeHours = changeHours
	settings.SurchargeKind, settings.SurchargeValue = booking.SurchargePercent, 20
	if _, err := booking.SaveSettings(client.Context(), settings); err != nil {
		t.Fatal(err)
	}
	customer = client.Create(factories.User)
	manager = client.Create(factories.User, withPermissions("appointments.update", "appointments.viewAny"))
	booked = login(client, &customer).PostJSON("/api/appointments", map[string]any{
		"starts_at": at("09:00"), "items": []any{item("Laura", catalog.service), item("Sofía", catalog.service)},
	}).AssertCreated().JSON[bookedJSON]()

	return customer, manager, booked, catalog.service
}

func TestCustomersCancelOnTimeAndTheSlotIsFreed(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	customer, manager, booked, service := changeSetup(t, client, 12)
	asCustomer := login(client, &customer)

	// Una persona: el otro ítem sigue en pie.
	asCustomer.PostJSON("/api/appointments/"+booked.ID+"/cancellation", map[string]any{"item_ids": []string{booked.Items[1].ID}}).
		AssertOK().
		AssertJSONPath("items.1.status", "cancelled").
		AssertJSONPath("items.0.status", "pending").
		AssertJSONPath("total", 40000)
	asCustomer.PostJSON("/api/appointments/"+booked.ID+"/cancellation", map[string]any{}).
		AssertOK().
		AssertJSONPath("status", "cancelled").
		AssertJSONPath("change_until", nil)

	login(client, &manager).Get("/api/notifications").AssertJSONPath("notifications.0.title", "Cita cancelada")
	free := asCustomer.PostJSON("/api/booking/availability", map[string]any{
		"date": monday, "items": []any{item("Laura", service)},
	}).JSON[day]()
	if got := starts(free); len(got) == 0 || got[0] != "09:00" {
		t.Fatalf("09:00 should be free again, got %v", got)
	}

	// Otro cliente no puede tocarla.
	stranger := client.Create(factories.User)
	login(client, &stranger).PostJSON("/api/appointments/"+booked.ID+"/cancellation", map[string]any{}).AssertForbidden()
}

func TestCustomersRescheduleOnTimeToAFreeSlot(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	customer, _, booked, _ := changeSetup(t, client, 12)
	asCustomer := login(client, &customer)
	path := "/api/appointments/" + booked.ID

	// Sus propios horarios cuentan como libres: 9:00 sigue en la lista.
	slots := asCustomer.PostJSON(path+"/reschedule-slots", map[string]any{"date": monday}).AssertOK().JSON[day]()
	if got := starts(slots); len(got) < 2 || got[0] != "09:00" {
		t.Fatalf("unexpected slots %v", got)
	}
	asCustomer.PostJSON(path+"/reschedule", map[string]any{}).AssertUnprocessable()
	asCustomer.PostJSON(path+"/reschedule", map[string]any{"starts_at": at("10:30")}).
		AssertOK().
		AssertJSONPath("starts_at", at("10:30")).
		AssertJSONPath("items.0.status", "pending").
		AssertJSONPath("items.1.starts_at", at("10:30"))
	asCustomer.PostJSON(path+"/reschedule", map[string]any{"starts_at": at("11:30")}).AssertConflict()
}

func TestLateChangesBecomeRequestsTheStaffDecides(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	customer, manager, booked, _ := changeSetup(t, client, 24)
	asCustomer := login(client, &customer)
	path := "/api/appointments/" + booked.ID

	asCustomer.PostJSON(path+"/cancellation", map[string]any{}).AssertUnprocessable()
	request := asCustomer.PostJSON(path+"/cancellation", map[string]any{"reason": "Me salió un viaje"}).
		AssertOK().
		AssertJSONPath("items.0.status", "pending").
		AssertJSONPath("requests.0.kind", "cancel").
		AssertJSONPath("requests.0.status", "pending").
		AssertJSONPath("requests.0.suggested_surcharge", 16000).
		JSON[bookedJSON]().Requests[0].ID
	asCustomer.PostJSON(path+"/cancellation", map[string]any{"reason": "Otra vez"}).AssertConflict()

	asManager := login(client, &manager)
	asManager.Get("/api/notifications").AssertJSONPath("notifications.0.title", "Piden cancelar una cita")
	asCustomer.PutJSON("/api/admin/appointment-requests/"+request, map[string]any{"status": "approved"}).AssertForbidden()
	asManager.PutJSON("/api/admin/appointment-requests/"+request, map[string]any{"status": "approved", "surcharge": 16000}).
		AssertOK().
		AssertJSONPath("status", "cancelled").
		AssertJSONPath("requests.0.status", "approved").
		AssertJSONPath("requests.0.surcharge", 16000)
	asManager.PutJSON("/api/admin/appointment-requests/"+request, map[string]any{"status": "rejected"}).AssertConflict()
	asCustomer.Get("/api/notifications").
		AssertJSONPath("notifications.0.title", "Cancelamos tu cita").
		AssertJSONPath("notifications.0.body", "Recargo por cancelación: $16.000.")
}

func TestLateReschedulesAreMovedByTheStaff(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	customer, manager, booked, _ := changeSetup(t, client, 24)
	path := "/api/appointments/" + booked.ID

	request := login(client, &customer).PostJSON(path+"/reschedule", map[string]any{
		"item_ids": []string{booked.Items[0].ID}, "starts_at": at("11:00"), "reason": "Salgo tarde del trabajo",
	}).AssertOK().
		AssertJSONPath("starts_at", at("09:00")).
		AssertJSONPath("requests.0.kind", "reschedule").
		JSON[bookedJSON]().Requests[0].ID

	login(client, &manager).PutJSON("/api/admin/appointment-requests/"+request, map[string]any{"status": "approved"}).
		AssertOK().
		AssertJSONPath("items.0.starts_at", at("11:00")).
		AssertJSONPath("items.0.status", "confirmed").
		AssertJSONPath("items.1.starts_at", at("09:00"))
	login(client, &customer).Get("/api/notifications").AssertJSONPath("notifications.0.title", "Reprogramamos tu cita")
}

func TestManagersCancelAndHearAboutLateArrivals(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	customer, manager, booked, _ := changeSetup(t, client, 24)
	asManager := login(client, &manager)

	for _, it := range booked.Items {
		asManager.PutJSON("/api/admin/appointment-items/"+it.ID+"/status", map[string]any{"status": "confirmed"}).AssertOK()
	}
	asManager.PostJSON("/api/admin/appointments/"+booked.ID+"/cancellation", map[string]any{
		"item_ids": []string{booked.Items[1].ID}, "reason": "Bea se enfermó",
	}).AssertOK().AssertJSONPath("items.1.status", "cancelled")
	login(client, &customer).Get("/api/notifications").AssertJSONPath("notifications.0.title", "Cancelamos tu cita")
	login(client, &customer).PostJSON("/api/admin/appointments/"+booked.ID+"/cancellation", map[string]any{}).AssertForbidden()

	// Pasa la tolerancia (15 min) y nadie la marcó en atención: un solo aviso.
	monday920, _ := time.ParseInLocation("2006-01-02 15:04", monday+" 09:20", booking.Location)
	client.TravelTo(monday920)
	asManager = login(client, &manager)
	for range 2 {
		if err := booking.NotifyLateArrivals(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	asManager.Get("/api/notifications").AssertJSONPath("notifications.0.title", "No ha llegado")
	late, err := db.Table("notifications").WhereEq("user_id", manager.ID).WhereEq("kind", "appointment.late").Count(client.Context())
	if err != nil || late != 1 {
		t.Fatalf("want 1 late notice for the manager, got %d (%v)", late, err)
	}
}

func TestTheWebPageOffersChangesWithinTheWindowOrAsARequest(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	customer, _, booked, _ := changeSetup(t, client, 12)
	asCustomer := login(client, &customer)

	asCustomer.Get("/appointments/" + booked.ID).
		AssertOK().
		AssertSee(`data-in-window`).
		AssertSee("Puedes cancelar o reprogramar hasta el domingo 3 de enero, 9:00 p. m.").
		AssertSee("Toda la cita").
		AssertSee("Manicure de Sofía")

	asCustomer.PostJSON("/api/appointments/"+booked.ID+"/cancellation", map[string]any{
		"item_ids": []string{booked.Items[0].ID},
	}).AssertOK()
	// Queda un solo servicio: ya no pregunta a qué aplica.
	asCustomer.Get("/appointments/" + booked.ID).AssertOK().AssertSee("Cancelar cita").AssertDontSee("Toda la cita")
}
