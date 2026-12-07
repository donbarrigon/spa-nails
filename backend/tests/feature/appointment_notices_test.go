package feature_test

import (
	"testing"

	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/tests"
)

func TestBookingAndConfirmingNotifyBothSides(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	client.TravelTo(sunday)
	catalog, staff := bookingSetup(t, client, "Ana")
	customer := client.Create(factories.User)

	booked := login(client, &customer).PostJSON("/api/appointments", map[string]any{
		"starts_at": at("09:00"), "items": []any{item("Laura", catalog.service)},
	}).AssertCreated().JSON[struct {
		ID    string `json:"id"`
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}]()

	asAna := login(client, &staff[0])
	asAna.Get("/api/notifications").
		AssertJSONPath("notifications.0.title", "Nueva cita por confirmar").
		AssertJSONPath("notifications.0.link", "/agenda/appointments/"+booked.ID)

	asAna.PutJSON("/api/admin/appointment-items/"+booked.Items[0].ID+"/status", map[string]any{"status": "confirmed"}).
		AssertOK()
	login(client, &customer).Get("/api/notifications").
		AssertJSONPath("unread", 1).
		AssertJSONPath("notifications.0.title", "Tu cita está confirmada").
		AssertJSONPath("notifications.0.link", "/appointments/"+booked.ID)
}
