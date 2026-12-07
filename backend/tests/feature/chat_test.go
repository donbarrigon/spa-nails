package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notificationtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/notify"
	"app/tests"
)

type conversationJSON struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Unread   int    `json:"unread"`
	Customer *struct {
		Name  string `json:"name"`
		Phone string `json:"phone"`
	} `json:"customer"`
	Members []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Role string `json:"role"`
	} `json:"members"`
	LastMessage *messageJSON `json:"last_message"`
}

type messageJSON struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Body       string `json:"body"`
	Attachment *struct {
		URL  string `json:"url"`
		Name string `json:"name"`
	} `json:"attachment"`
	Sender *struct {
		Name string `json:"name"`
		Role string `json:"role"`
	} `json:"sender"`
}

func staffMember(name string, permissions ...string) func(*models.User) {
	return func(u *models.User) {
		u.Name = name
		u.Roles = db.NewJSON([]string{models.RoleManicurist})
		u.Permissions = db.NewJSON(append([]string{"conversations.viewAny"}, permissions...))
		u.Employee = new(db.NewJSON(models.Employee{Schedule: []models.DaySchedule{}}))
	}
}

func pushedTo(sent *notificationtest.Fake, user models.User, title string) bool {
	found := false
	for _, s := range sent.Sent[notify.PushNotification]() {
		if s.Notifiable == notify.Recipient(user.ID) && s.Notification.Message.Title == title {
			found = true
		}
	}
	return found
}

func TestCustomersTalkWithTheSpaAndAnyStaffAnswers(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	live := broadcasttest.New(client)
	customer := client.Create(factories.User, func(u *models.User) { u.Name = "Laura" })
	ana := client.Create(factories.User, staffMember("Ana"))
	sofia := client.Create(factories.User, staffMember("Sofía"))
	asCustomer := login(client, &customer)

	spa := asCustomer.PostJSON("/api/conversations", map[string]any{"kind": "customer"}).
		AssertCreated().
		AssertJSONPath("title", "MR Nails").
		JSON[conversationJSON]()
	// Abrirla otra vez responde la misma.
	asCustomer.PostJSON("/api/conversations", map[string]any{"kind": "customer"}).AssertJSONPath("id", spa.ID)

	asCustomer.PostJSON("/api/conversations/"+spa.ID+"/messages", map[string]any{"kind": "text", "body": "¿Tienen cupo mañana?"}).
		AssertCreated().
		AssertJSONPath("sender.name", "Laura").
		AssertJSONPath("sender.role", "Cliente")

	if !pushedTo(sent, ana, "Laura (cliente)") || !pushedTo(sent, sofia, "Laura (cliente)") {
		t.Error("the staff did not get a push for the customer's message")
	}
	if pushedTo(sent, customer, "Laura (cliente)") {
		t.Error("the customer got a push for their own message")
	}
	// Le llega en vivo al cliente y a cada persona del spa.
	if got := len(live.Named("message.created")); got != 3 {
		t.Errorf("message.created was broadcast %d times, want 3", got)
	}

	asAna := login(client, &ana)
	inbox := asAna.Get("/api/conversations").AssertOK().JSON[[]conversationJSON]()
	if len(inbox) != 1 || inbox[0].Title != "Laura" || inbox[0].Unread != 1 || inbox[0].Customer.Phone != customer.Phone {
		t.Fatalf("Ana's inbox = %+v", inbox)
	}
	asAna.PostJSON("/api/conversations/"+spa.ID+"/messages", map[string]any{"kind": "text", "body": "Sí, a las 3 p. m."}).
		AssertCreated()
	if !pushedTo(sent, customer, "MR Nails · Ana") {
		t.Error("the customer did not get the spa's answer as a push")
	}

	// Sofía ve todo el historial con Laura, también lo que respondió Ana.
	asSofia := login(client, &sofia)
	history := asSofia.Get("/api/conversations/" + spa.ID + "/messages").AssertOK().JSON[[]messageJSON]()
	if len(history) != 2 || history[1].Sender.Name != "Ana" || history[1].Sender.Role != "Manicurista" {
		t.Fatalf("Sofía sees %+v", history)
	}
	// Para Sofía solo cuenta como no leído lo que escribió la cliente.
	if got := asSofia.Get("/api/conversations").JSON[[]conversationJSON]()[0].Unread; got != 1 {
		t.Errorf("Sofía has %d unread, want 1", got)
	}

	mine := asCustomer.Get("/api/conversations").AssertOK().JSON[[]conversationJSON]()
	if len(mine) != 1 || mine[0].Unread != 1 || mine[0].LastMessage.Body != "Sí, a las 3 p. m." {
		t.Fatalf("the customer's list = %+v", mine)
	}
	asCustomer.PutJSON("/api/conversations/"+spa.ID+"/read", nil).AssertNoContent()
	if got := asCustomer.Get("/api/conversations").JSON[[]conversationJSON]()[0].Unread; got != 0 {
		t.Errorf("%d unread after reading", got)
	}
}

func TestCustomersOnlySeeTheirOwnConversation(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	laura := client.Create(factories.User)
	pedro := client.Create(factories.User)
	spa := login(client, &laura).PostJSON("/api/conversations", map[string]any{"kind": "customer"}).JSON[conversationJSON]()

	asPedro := login(client, &pedro)
	asPedro.Get("/api/conversations/" + spa.ID + "/messages").AssertForbidden()
	asPedro.PostJSON("/api/conversations/"+spa.ID+"/messages", map[string]any{"kind": "text", "body": "hola"}).AssertForbidden()
	asPedro.PostJSON("/api/conversations", map[string]any{"kind": "group", "title": "Amigas"}).AssertForbidden()
	asPedro.PostJSON("/api/conversations", map[string]any{"kind": "direct", "user_id": laura.ID}).AssertForbidden()
}

func TestPhotosAndFilesAreOnlyForTheConversation(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	notificationtest.New(client)
	customer := client.Create(factories.User)
	other := client.Create(factories.User)
	ana := client.Create(factories.User, staffMember("Ana"))
	asCustomer := login(client, &customer).WithHeader("Accept", "application/json")
	spa := asCustomer.PostJSON("/api/conversations", map[string]any{"kind": "customer"}).JSON[conversationJSON]()

	photo := asCustomer.Upload("/api/conversations/"+spa.ID+"/messages", url.Values{"kind": {"image"}, "body": {"Así las quiero"}},
		webtest.FakeImage("file", "uñas.png", 64, 64)).
		AssertCreated().
		JSON[messageJSON]()
	if photo.Attachment == nil || photo.Attachment.Name != "uñas.png" || photo.Body != "Así las quiero" {
		t.Fatalf("photo = %+v", photo)
	}

	login(client, &ana).Get(photo.Attachment.URL).AssertOK()
	login(client, &other).Get(photo.Attachment.URL).AssertForbidden()

	asCustomer.Upload("/api/conversations/"+spa.ID+"/messages", url.Values{"kind": {"image"}},
		webtest.FakeFile("file", "virus.exe", 10)).AssertInvalid("file")
	asCustomer.PostJSON("/api/conversations/"+spa.ID+"/messages", map[string]any{"kind": "audio"}).AssertInvalid("file")
	asCustomer.PostJSON("/api/conversations/"+spa.ID+"/messages", map[string]any{"kind": "text", "body": ""}).AssertInvalid("body")
}

func TestStaffWithThePermissionMakeGroupsWithCustomers(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	manager := client.Create(factories.User, staffMember("Marta", "conversations.create"))
	ana := client.Create(factories.User, staffMember("Ana"))
	sofia := client.Create(factories.User, staffMember("Sofía"))
	customer := client.Create(factories.User, func(u *models.User) { u.Name = "Laura" })

	login(client, &ana).PostJSON("/api/conversations", map[string]any{"kind": "group", "title": "Turno tarde"}).AssertForbidden()

	asManager := login(client, &manager)
	asManager.PostJSON("/api/conversations", map[string]any{"kind": "group", "title": " "}).AssertInvalid("title")
	group := asManager.PostJSON("/api/conversations", map[string]any{
		"kind": "group", "title": "Novia de Laura", "member_ids": []any{ana.ID, customer.ID},
	}).
		AssertCreated().
		AssertJSONPath("title", "Novia de Laura").
		AssertJSONPath("can_manage", true).
		JSON[conversationJSON]()
	if len(group.Members) != 3 {
		t.Fatalf("members = %+v", group.Members)
	}

	asCustomer := login(client, &customer)
	asCustomer.PostJSON("/api/conversations/"+group.ID+"/messages", map[string]any{"kind": "text", "body": "¡Gracias!"}).
		AssertCreated()
	if !pushedTo(sent, ana, "Laura · Novia de Laura") || !pushedTo(sent, manager, "Laura · Novia de Laura") {
		t.Error("the group members did not get a push")
	}
	if pushedTo(sent, sofia, "Laura · Novia de Laura") {
		t.Error("Sofía is not in the group and got a push")
	}

	asSofia := login(client, &sofia)
	asSofia.Get("/api/conversations/" + group.ID).AssertForbidden()
	asManager.PostJSON("/api/conversations/"+group.ID+"/members", map[string]any{"user_ids": []any{sofia.ID}}).AssertOK()
	asSofia.Get("/api/conversations/" + group.ID + "/messages").AssertOK()

	// Ana no administra el grupo: no saca a nadie, pero sí puede salirse.
	asAna := login(client, &ana)
	asAna.Delete("/api/conversations/" + group.ID + "/members/" + strconv.FormatInt(sofia.ID, 10)).AssertForbidden()
	asAna.Delete("/api/conversations/" + group.ID + "/members/" + strconv.FormatInt(ana.ID, 10)).AssertNoContent()
	asAna.Get("/api/conversations/" + group.ID).AssertForbidden()

	messages := asManager.Get("/api/conversations/" + group.ID + "/messages").JSON[[]messageJSON]()
	last := messages[len(messages)-1]
	if last.Kind != "system" || last.Body != "Ana salió del grupo" {
		t.Errorf("last message = %+v", last)
	}
}

func TestStaffWriteEachOtherDirectly(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	ana := client.Create(factories.User, staffMember("Ana"))
	sofia := client.Create(factories.User, staffMember("Sofía"))
	customer := client.Create(factories.User)

	asAna := login(client, &ana)
	direct := asAna.PostJSON("/api/conversations", map[string]any{"kind": "direct", "user_id": sofia.ID}).
		AssertCreated().
		AssertJSONPath("title", "Sofía").
		JSON[conversationJSON]()
	login(client, &sofia).PostJSON("/api/conversations", map[string]any{"kind": "direct", "user_id": ana.ID}).
		AssertJSONPath("id", direct.ID).
		AssertJSONPath("title", "Ana")
	asAna.PostJSON("/api/conversations", map[string]any{"kind": "direct", "user_id": customer.ID}).
		AssertStatus(http.StatusUnprocessableEntity)

	contacts := asAna.Get("/api/contacts").AssertOK().JSON[[]struct {
		Name string `json:"name"`
	}]()
	if len(contacts) != 1 || contacts[0].Name != "Sofía" {
		t.Errorf("contacts without a search = %+v", contacts)
	}
}

func TestDevicesRegisterForPushAndTheBellListsNotices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	acting := login(client, &user)

	acting.PostJSON("/api/push-subscription", map[string]any{"kind": "webpush", "endpoint": "https://push.example.com/1"}).
		AssertInvalid("keys.p256dh")
	acting.PostJSON("/api/push-subscription", map[string]any{
		"kind": "webpush", "endpoint": "https://push.example.com/1", "keys": map[string]any{"p256dh": "abc", "auth": "def"},
	}).AssertCreated()
	acting.PostJSON("/api/push-subscription", map[string]any{"kind": "fcm", "endpoint": "token-1", "platform": "android"}).
		AssertCreated()
	client.AssertDatabaseCount("push_subscriptions", 2)
	acting.DeleteJSON("/api/push-subscription", map[string]any{"endpoint": "token-1"}).AssertNoContent()
	client.AssertDatabaseCount("push_subscriptions", 1)

	if err := notify.Users(client.Context(), notify.Notice{Kind: "test", Title: "Cita confirmada", Link: "/appointments/1"}, user.ID); err != nil {
		t.Fatal(err)
	}
	acting.Get("/api/notifications").AssertOK().
		AssertJSONPath("unread", 1).
		AssertJSONPath("notifications.0.title", "Cita confirmada").
		AssertJSONPath("notifications.0.link", "/appointments/1")
	acting.PutJSON("/api/notifications/read", nil).AssertNoContent()
	acting.Get("/api/notifications").AssertJSONPath("unread", 0)
}

func TestWebPagesForMessagesAndNotifications(t *testing.T) {
	client := tests.New(t)
	notificationtest.New(client)
	ana := client.Create(factories.User)

	client.Get("/messages").AssertRedirect("/login")

	asAna := login(client, &ana)
	asAna.Get("/messages").AssertOK().AssertSee(`id="conversations"`).AssertSee("Escríbele al spa")
	asAna.Get("/messages/7").AssertOK().AssertSee(`data-conversation="7"`).AssertSee("Escribe un mensaje")
	asAna.Get("/messages/nada").AssertNotFound()
	asAna.Get("/notifications").AssertOK().AssertSee("Activar avisos")
	asAna.Get("/agenda/appointments/3").AssertRedirect("/notifications")
}
