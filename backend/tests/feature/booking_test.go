package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/booking"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// sunday es el domingo 3 de enero de 2027 al mediodía en Colombia: el lunes
// siguiente es monday.
var (
	sunday = time.Date(2027, 1, 3, 12, 0, 0, 0, booking.Location)
	monday = "2027-01-04"
)

func at(clock string) string {
	t, _ := time.ParseInLocation("2006-01-02 15:04", monday+" "+clock, booking.Location)
	return t.UTC().Format(time.RFC3339)
}

type ids struct {
	service, extra string
}

// bookingSetup publica un servicio de 60 min con un extra de 15 min, y
// crea manicuristas que trabajan los lunes de 9:00 a 12:00 y saben hacerlo.
func bookingSetup(t *testing.T, client *laraveltest.Client, manicurists ...string) (ids, []models.User) {
	t.Helper()
	ctx := client.Context()

	extra := models.Extra{Name: "Piedras", Category: "Decoración", SuggestedPrice: 5000, SuggestedDurationMin: 15, Active: true}
	if err := model.Create(ctx, &extra); err != nil {
		t.Fatal(err)
	}
	content := models.ServiceContent{
		Name: "Manicure", ShortDescription: "Manos", Price: 40000, DurationMin: 60, Category: "Manos", Active: true,
		Card:     models.Card{Background: models.BackgroundRose},
		Extras:   []models.ServiceExtra{{ExtraID: models.ID(extra.ID), Price: 6000, DurationMin: 15, Active: true}},
		Sections: []models.Section{},
	}
	published := db.NewJSON(content)
	service := models.Service{Draft: db.NewJSON(content), Published: &published, Position: 1}
	if err := model.Create(ctx, &service); err != nil {
		t.Fatal(err)
	}

	var employees []models.User
	for _, name := range manicurists {
		employee := db.NewJSON(models.Employee{
			Schedule: []models.DaySchedule{{Day: "monday", Ranges: []models.TimeRange{{Start: "09:00", End: "12:00"}}}},
			Skills:   models.Skills{ServiceIDs: []models.ID{models.ID(service.ID)}, ExtraIDs: []models.ID{models.ID(extra.ID)}},
		})
		employees = append(employees, client.Create(factories.User, func(u *models.User) {
			u.Name = name
			u.Roles = db.NewJSON([]string{models.RoleManicurist})
			u.Permissions = db.NewJSON([]string{})
			u.Employee = &employee
		}))
	}

	return ids{strconv.FormatInt(service.ID, 10), strconv.FormatInt(extra.ID, 10)}, employees
}

func item(person, service string, extras ...string) map[string]any {
	if extras == nil {
		extras = []string{}
	}
	return map[string]any{"person_name": person, "service_id": service, "extra_ids": extras}
}

type day struct {
	Closed bool `json:"closed"`
	Slots  []struct {
		StartsAt time.Time `json:"starts_at"`
		Items    []struct {
			EmployeeName string    `json:"employee_name"`
			StartsAt     time.Time `json:"starts_at"`
		} `json:"items"`
	} `json:"slots"`
}

func starts(d day) []string {
	var out []string
	for _, slot := range d.Slots {
		out = append(out, slot.StartsAt.In(booking.Location).Format("15:04"))
	}
	return out
}

func TestCustomersSeeTheSlotsThatFitAndBookOne(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(sunday)
	catalog, staff := bookingSetup(t, client, "Ana")
	customer := client.Create(factories.User)
	acting := login(client, &customer)

	query := map[string]any{"date": monday, "items": []any{item("Laura", catalog.service, catalog.extra)}}
	free := client.PostJSON("/api/booking/availability", query).AssertOK().JSON[day]()
	// 75 min entre 9:00 y 12:00, cada 15 min: la última empieza a las 10:45.
	if got := starts(free); len(got) != 8 || got[0] != "09:00" || got[7] != "10:45" {
		t.Fatalf("slots = %v", got)
	}

	booked := acting.PostJSON("/api/appointments", map[string]any{
		"starts_at": at("09:30"), "notes": "Uñas cortas", "items": []any{item("Laura", catalog.service, catalog.extra)},
	}).
		AssertCreated().
		AssertJSONPath("status", "pending").
		AssertJSONPath("total", 46000).
		AssertJSONPath("customer_name", customer.Name).
		AssertJSONPath("items.0.employee_name", "Ana").
		AssertJSONPath("items.0.service_duration_min", 60).
		AssertJSONPath("items.0.extras.0.name", "Piedras").
		JSON[struct {
		ID string `json:"id"`
	}]()

	// Pendiente ocupa el horario: de 9:30 a 10:45. Solo queda de 10:45 a 12:00.
	free = client.PostJSON("/api/booking/availability", query).AssertOK().JSON[day]()
	if got := starts(free); len(got) != 1 || got[0] != "10:45" {
		t.Fatalf("slots after booking = %v", got)
	}
	acting.PostJSON("/api/appointments", map[string]any{
		"starts_at": at("09:30"), "items": []any{item("Laura", catalog.service)},
	}).AssertConflict()

	acting.GetJSON("/api/appointments").AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.id", booked.ID)
	acting.Get("/appointments").AssertOK().AssertViewIs("appointments.index").AssertSee("Manicure").AssertSee("$46.000")
	acting.Get("/appointments/" + booked.ID).AssertOK().AssertSee("Uñas cortas").AssertSee("Pendiente de confirmar")
	acting.Get("/appointments/create?service=" + catalog.service).AssertOK().AssertViewIs("appointments.create")

	other := client.Create(factories.User)
	login(client, &other).GetJSON("/api/appointments/" + booked.ID).AssertForbidden()
	client.AssertDatabaseHas("history", db.Values{"entity": "appointments", "action": "create", "user_id": customer.ID})
	_ = staff
}

func TestAGroupIsPlacedInParallelOrBackToBack(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(sunday)
	catalog, _ := bookingSetup(t, client, "Ana", "Bea")

	two := map[string]any{"date": monday, "items": []any{item("Laura", catalog.service), item("Sofía", catalog.service)}}
	free := client.PostJSON("/api/booking/availability", two).AssertOK().JSON[day]()
	first := free.Slots[0]
	if first.Items[0].EmployeeName == first.Items[1].EmployeeName || !first.Items[1].StartsAt.Equal(first.StartsAt) {
		t.Fatalf("two manicurists should work in parallel: %+v", first)
	}

	// La misma persona con dos servicios los recibe seguidos.
	same := map[string]any{"date": monday, "items": []any{item("Laura", catalog.service), item("laura ", catalog.service)}}
	free = client.PostJSON("/api/booking/availability", same).AssertOK().JSON[day]()
	slot := free.Slots[0]
	if !slot.Items[1].StartsAt.Equal(slot.StartsAt.Add(time.Hour)) {
		t.Fatalf("one person should be back to back: %+v", slot)
	}
}

func TestClosuresAndTimeOffsHideSlotsButNotForStaff(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(sunday)
	catalog, staff := bookingSetup(t, client, "Ana")
	manager := client.Create(factories.User, withPermissions(
		"closures.create", "time_offs.create", "appointments.create", "appointments.viewAny", "appointments.view",
	))
	acting := login(client, &manager)
	query := map[string]any{"date": monday, "items": []any{item("Laura", catalog.service)}}

	acting.PostJSON("/api/admin/staff/"+strconv.FormatInt(staff[0].ID, 10)+"/time-offs", map[string]any{
		"starts_at": at("09:00"), "ends_at": at("10:00"), "reason": "Cita médica",
	}).AssertCreated().AssertJSONCount("conflicts", 0)
	free := client.PostJSON("/api/booking/availability", query).AssertOK().JSON[day]()
	if got := starts(free); len(got) != 5 || got[0] != "10:00" || got[4] != "11:00" {
		t.Fatalf("slots with time off = %v", got)
	}

	acting.PostJSON("/api/admin/closures", map[string]any{"date": monday, "name": "Reyes"}).AssertCreated()
	acting.PostJSON("/api/admin/closures", map[string]any{"date": monday, "name": "Otra"}).AssertInvalid("date")
	client.PostJSON("/api/booking/availability", query).
		AssertOK().
		AssertJSONPath("closed", true).
		AssertJSONPath("closure", "Reyes").
		AssertJSONCount("slots", 0)

	// El personal agenda igual: en el cierre, sobre el bloqueo, para alguien
	// sin cuenta. Entra confirmada.
	acting.PostJSON("/api/admin/availability", query).AssertOK().AssertJSONPath("slots.0.starts_at", at("06:00"))
	acting.PostJSON("/api/admin/appointments", map[string]any{
		"customer_name": "Marta Gómez", "customer_phone": "300 123 4567", "starts_at": at("09:00"),
		"items": []any{item("Marta", catalog.service)},
	}).AssertInvalid("customer_phone")
	acting.PostJSON("/api/admin/appointments", map[string]any{
		"customer_name": "Marta Gómez", "customer_phone": "+57 300 123 4567", "starts_at": at("09:00"),
		"items": []any{item("Marta", catalog.service)},
	}).
		AssertCreated().
		AssertJSONPath("status", "confirmed").
		AssertJSONPath("source", "staff").
		AssertJSONPath("user_id", nil).
		AssertJSONPath("customer_phone", "+573001234567")

	// Pero no encima de otra cita de la misma manicurista.
	acting.PostJSON("/api/admin/appointments", map[string]any{
		"customer_name": "Otra", "customer_phone": "+573001234568", "starts_at": at("09:30"),
		"items": []any{item("Otra", catalog.service)},
	}).AssertConflict()
	acting.GetJSON("/api/admin/appointments?date="+monday).AssertOK().AssertJSONCount("", 1)
}

func TestManicuristsConfirmTheirItemsAndManagersReassign(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(sunday)
	catalog, staff := bookingSetup(t, client, "Ana", "Bea")
	customer := client.Create(factories.User)
	appointment := login(client, &customer).PostJSON("/api/appointments", map[string]any{
		"starts_at": at("09:00"),
		"items":     []any{item("Laura", catalog.service), item("Sofía", catalog.service)},
	}).AssertCreated().JSON[struct {
		ID    string `json:"id"`
		Items []struct {
			ID           string `json:"id"`
			EmployeeID   string `json:"employee_id"`
			EmployeeName string `json:"employee_name"`
		} `json:"items"`
	}]()

	ana, bea := staff[0], staff[1]
	if appointment.Items[0].EmployeeID != strconv.FormatInt(ana.ID, 10) {
		ana, bea = bea, ana
	}
	asAna, asBea := login(client, &ana), login(client, &bea)
	status := func(i int) string { return "/api/admin/appointment-items/" + appointment.Items[i].ID + "/status" }

	// Cada una ve su agenda y solo maneja lo suyo.
	asAna.GetJSON("/api/admin/appointments?date="+monday).AssertOK().AssertJSONCount("", 1)
	asBea.PutJSON(status(0), map[string]any{"status": "confirmed"}).AssertForbidden()
	asAna.PutJSON(status(0), map[string]any{"status": "completed"}).AssertConflict()
	asAna.PutJSON(status(0), map[string]any{"status": "confirmed"}).
		AssertOK().
		AssertJSONPath("items.0.status", "confirmed").
		AssertJSONPath("status", "pending")
	asBea.PutJSON(status(1), map[string]any{"status": "rejected", "reason": "Me enfermé"}).
		AssertOK().
		AssertJSONPath("items.1.status", "rejected").
		AssertJSONPath("items.1.status_reason", "Me enfermé").
		AssertJSONPath("status", "confirmed")

	// El encargado reasigna el rechazado a Ana, después de su primer ítem.
	manager := client.Create(factories.User, withPermissions("appointments.update", "appointments.viewAny"))
	assignment := "/api/admin/appointment-items/" + appointment.Items[1].ID + "/assignment"
	asManager := login(client, &manager)
	asManager.PutJSON(assignment, map[string]any{"employee_id": strconv.FormatInt(ana.ID, 10)}).AssertConflict()
	asManager.PutJSON(assignment, map[string]any{"employee_id": strconv.FormatInt(ana.ID, 10), "starts_at": at("10:00")}).
		AssertOK().
		AssertJSONPath("items.1.status", "confirmed").
		AssertJSONPath("items.1.employee_name", ana.Name).
		AssertJSONPath("items.1.status_reason", nil).
		AssertJSONPath("ends_at", at("11:00"))

	asAna.PutJSON(status(0), map[string]any{"status": "in_progress"}).AssertOK()
	asAna.PutJSON(status(0), map[string]any{"status": "completed"}).AssertOK().AssertJSONPath("items.0.status", "completed")
	client.AssertDatabaseHas("history", db.Values{"entity": "appointments", "description": "Appointment item reassign", "user_id": manager.ID})
}

func TestManagersSetUpTheStaff(t *testing.T) {
	client := tests.New(t)
	catalog, _ := bookingSetup(t, client)
	admin := client.Create(factories.User, asAdmin)
	acting := login(client, &admin)
	nail := client.Create(factories.User, func(u *models.User) { u.Email = "nail@example.com" })
	id := strconv.FormatInt(nail.ID, 10)

	acting.PostJSON("/api/admin/staff", map[string]any{"user": "nadie@example.com"}).AssertInvalid("user")
	acting.PostJSON("/api/admin/staff", map[string]any{"user": "Nail@Example.com"}).
		AssertCreated().
		AssertJSONPath("roles", []any{"customer", "manicurist"}).
		AssertJSONPath("employee.schedule", []any{})
	acting.PostJSON("/api/admin/staff", map[string]any{"user": "nail@example.com"}).AssertInvalid("user")

	acting.PutJSON("/api/admin/staff/"+id, map[string]any{
		"schedule": []any{map[string]any{"day": "monday", "ranges": []any{
			map[string]string{"start": "09:00", "end": "12:00"},
			map[string]string{"start": "11:00", "end": "13:00"},
		}}},
	}).AssertInvalid("schedule.0.ranges.1.start")
	acting.PutJSON("/api/admin/staff/"+id, map[string]any{
		"schedule": []any{
			map[string]any{"day": "tuesday", "ranges": []any{map[string]string{"start": "14:00", "end": "18:00"}}},
			map[string]any{"day": "monday", "ranges": []any{
				map[string]string{"start": "14:00", "end": "18:00"},
				map[string]string{"start": "08:00", "end": "12:00"},
			}},
		},
		"skills": map[string]any{"service_ids": []string{catalog.service}, "extra_ids": []string{}, "home_service": true},
	}).
		AssertOK().
		AssertJSONPath("employee.schedule.0.day", "monday").
		AssertJSONPath("employee.schedule.0.ranges.0.start", "08:00").
		AssertJSONPath("employee.skills.service_ids", []any{catalog.service}).
		AssertJSONPath("employee.skills.home_service", true)

	acting.GetJSON("/api/admin/staff").AssertOK().AssertJSONCount("", 1)
	client.GetJSON("/api/booking/manicurists").AssertOK().AssertJSONPath("0.name", nail.Name)

	acting.DeleteJSON("/api/admin/staff/" + id).AssertNoContent()
	acting.GetJSON("/api/admin/staff").AssertJSONCount("", 0)

	customer := client.Create(factories.User)
	login(client, &customer).GetJSON("/api/admin/staff").AssertForbidden()
}
