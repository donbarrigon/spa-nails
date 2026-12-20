package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"

	"app/booking"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/notify"
	"app/promotions"
	"app/tests"
	"app/whatsapp"
)

const noticeSettings = "/api/users/profile/notifications"

func wantsNotices(appointments []models.Channel, promotions ...models.Channel) func(*models.User) {
	return func(u *models.User) {
		u.Notifications = db.NewJSON(models.Notifications{Appointments: appointments})
		for _, channel := range promotions {
			u.Notifications.V.Promotions = append(u.Notifications.V.Promotions,
				models.PromotionConsent{Channel: channel, GrantedAt: sunday})
		}
	}
}

func countNotices(t *testing.T, client *laraveltest.Client, userID int64, kind string) int {
	t.Helper()
	n, err := db.Table("notifications").WhereEq("user_id", userID).WhereEq("kind", kind).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func TestCustomersChooseWhereTheirNoticesGo(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(sunday)
	customer := client.Create(factories.User)
	asCustomer := login(client, &customer)

	asCustomer.PutJSON(noticeSettings, map[string]any{
		"appointments": []string{"email", "whatsapp"}, "promotions": []string{"push", "email"},
	}).AssertOK().
		AssertJSONPath("notifications.appointments.1", "whatsapp").
		AssertJSONPath("notifications.promotions.0.channel", "push").
		AssertJSONPath("notifications.promotions.1.channel", "email")

	// Quitar un canal conserva la fecha de los que siguen.
	client.TravelTo(sunday.Add(48 * time.Hour))
	asCustomer = login(client, &customer)
	asCustomer.PutJSON(noticeSettings, map[string]any{"appointments": []string{}, "promotions": []string{"email"}}).
		AssertOK().
		AssertJSONCount("notifications.promotions", 1)
	stored, err := model.Find[models.User](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if granted := stored.Notifications.V.Promotions[0].GrantedAt; !granted.Equal(sunday) {
		t.Fatalf("the email consent should keep its first date, got %v", granted)
	}

	asCustomer.PutJSON(noticeSettings, map[string]any{"appointments": []string{"sms"}}).AssertUnprocessable()

	// La página web marca lo elegido; WhatsApp sale porque hay plantillas.
	asCustomer.Get("/profile/preferences").AssertOK().
		AssertSee("Tus citas").
		AssertSee(`name="promotions" value="email" checked`).
		AssertSee(`name="appointments" value="whatsapp">`)

	unverified := client.Create(factories.User.State(factories.Unverified))
	login(client, &unverified).PutJSON(noticeSettings, map[string]any{"appointments": []string{"email"}}).
		AssertUnprocessable().
		AssertJSONPath("errors.appointments.0", "Verifica tu correo para recibir avisos por correo.")
}

func TestRemindersGoOnceByTheChannelsTheCustomerChose(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	client.TravelTo(sunday)
	catalog, staff := bookingSetup(t, client, "Ana")
	customer := client.Create(factories.User,
		wantsNotices([]models.Channel{models.ChannelEmail, models.ChannelWhatsApp}))
	booked := login(client, &customer).PostJSON("/api/appointments", map[string]any{
		"starts_at": at("09:00"), "items": []any{item("Laura", catalog.service)},
	}).AssertCreated().JSON[bookedJSON]()
	login(client, &staff[0]).PutJSON("/api/admin/appointment-items/"+booked.Items[0].ID+"/status",
		map[string]any{"status": "confirmed"}).AssertOK()

	// Confirmar ya avisó por correo y WhatsApp.
	sent.AssertSentTo(&customer, func(s notificationtest.Sent[notify.OutsideNotification]) bool {
		return s.Notification.Notice.Title == "Tu cita está confirmada" && s.Mail != nil
	})

	remind := func(clock string) {
		t.Helper()
		now, _ := time.ParseInLocation("2006-01-02 15:04", monday+" "+clock, booking.Location)
		client.TravelTo(now)
		if err := booking.SendReminders(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	remind("07:30") // falta más de una hora
	if n := countNotices(t, client, customer.ID, "appointment.reminder"); n != 0 {
		t.Fatalf("too early for a reminder, got %d", n)
	}
	remind("08:10")
	remind("08:20")
	if n := countNotices(t, client, customer.ID, "appointment.reminder"); n != 1 {
		t.Fatalf("want one reminder, got %d", n)
	}
	sent.AssertSentTo(&customer, func(s notificationtest.Sent[notify.OutsideNotification]) bool {
		text, ok := s.Message[whatsapp.Notice]()
		email, _ := s.Mailable[mails.Notice]()

		return s.Notification.Notice.Kind == "appointment.reminder" && ok &&
			strings.HasPrefix(text.Title, "Tu cita es a las 9:00") && email.Link == "/appointments/"+booked.ID
	})

	// El personal no recibe avisos por fuera de la app.
	sent.AssertNotSentTo[notify.OutsideNotification](&staff[0])
}

func TestUnconfirmedItemsWarnTheManagerOnce(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	customer, manager, booked, _ := changeSetup(t, client, 24)

	client.TravelTo(sunday.Add(time.Hour))
	if err := booking.NotifyUnconfirmed(client.Context()); err != nil {
		t.Fatal(err)
	}
	if n := countNotices(t, client, manager.ID, "appointment.unconfirmed"); n != 0 {
		t.Fatalf("still within the 2 h to confirm, got %d", n)
	}

	// Ana confirma su ítem; el de Bea vence sin confirmar.
	login(client, &manager).PutJSON("/api/admin/appointment-items/"+booked.Items[0].ID+"/status",
		map[string]any{"status": "confirmed"}).AssertOK()
	client.TravelTo(sunday.Add(3 * time.Hour))
	for range 2 {
		if err := booking.NotifyUnconfirmed(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if n := countNotices(t, client, manager.ID, "appointment.unconfirmed"); n != 1 {
		t.Fatalf("want one warning for Bea's item, got %d", n)
	}
	if n := countNotices(t, client, customer.ID, "appointment.unconfirmed"); n != 0 {
		t.Fatalf("the customer is not warned, got %d", n)
	}
}

func TestPublishingAPromotionSendsItOnceToWhoAccepted(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	client.TravelTo(sunday)
	catalog, _ := bookingSetup(t, client, "Ana")
	boss := client.Create(factories.User, asAdmin)
	asBoss := login(client, &boss)
	fan := client.Create(factories.User, wantsNotices(nil, models.ChannelPush, models.ChannelEmail))
	quiet := client.Create(factories.User)

	promotion := asBoss.PostJSON("/api/admin/promotions", map[string]any{
		"title": "Enero rosa", "description": "10% en manicure.", "service_ids": []string{catalog.service},
		"kind": "percent", "value": 10, "starts_at": sunday.Add(-time.Hour), "ends_at": sunday.Add(72 * time.Hour),
	}).AssertCreated().JSON[struct {
		ID string `json:"id"`
	}]()
	publication := "/api/admin/promotions/" + promotion.ID + "/publication"
	asBoss.PostJSON(publication, nil).AssertOK()
	asBoss.Delete(publication).AssertOK()
	asBoss.PostJSON(publication, nil).AssertOK()

	login(client, &fan).Get("/api/notifications").
		AssertJSONPath("notifications.0.title", "Enero rosa").
		AssertJSONPath("notifications.0.link", promotions.Link)
	if n := countNotices(t, client, fan.ID, "promotion.published"); n != 1 {
		t.Fatalf("publishing again must not resend, got %d", n)
	}
	if n := countNotices(t, client, quiet.ID, "promotion.published"); n != 0 {
		t.Fatalf("no consent, no promotion; got %d", n)
	}

	var unsubscribe string
	sent.AssertSentTo(&fan, func(s notificationtest.Sent[promotions.PromotionNotification]) bool {
		_, whatsApp := s.Message[whatsapp.Notice]()
		unsubscribe = s.Notification.Unsubscribe

		return s.Mail != nil && !whatsApp
	})
	sent.AssertSentTimes[promotions.PromotionNotification](1)

	// Darse de baja por el enlace del correo, sin sesión; uno alterado no sirve.
	client.Get(strings.Replace(unsubscribe, "/unsubscribe/", "/unsubscribe/9", 1)).AssertForbidden()
	client.Get(unsubscribe).AssertOK().AssertSee("Ya no te enviaremos promociones por correo")
	stored, err := model.Find[models.User](client.Context(), fan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.AcceptsPromotionsBy(models.ChannelEmail) || !stored.AcceptsPromotionsBy(models.ChannelPush) {
		t.Fatalf("only the email consent goes away, got %+v", stored.Notifications.V.Promotions)
	}
}
