package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

const account = "/api/users/auth"

func fresh(t *testing.T, client *laraveltest.Client, user *models.User) models.User {
	t.Helper()
	stored, err := model.Fresh(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	return stored
}

// login inicia sesión con la contraseña en un navegador nuevo. A diferencia
// de ActingAs, cada request lee el usuario de la base: sirve para los flujos
// de varios pasos.
func login(client *laraveltest.Client, user *models.User) *laraveltest.Client {
	browser := client.NewBrowser()
	browser.PostJSON(account+"/session", map[string]any{"user": user.Email, "password": "password"}).AssertOK()

	return browser
}

func TestUsersChangeTheirEmailAndCanUndoIt(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "ana@example.com" })
	acting := client.ActingAs(&user)

	acting.PostJSON(account+"/email-change", map[string]any{"email": "ana@example.com", "password": "password"}).
		AssertInvalid("email")
	acting.PostJSON(account+"/email-change", map[string]any{"email": "Nueva@Example.com", "password": "password"}).
		AssertOK().
		AssertJSONPath("email", "ana@example.com").
		AssertJSONPath("pending_email", "nueva@example.com")

	sent := emails.Sent[mails.ChangeEmail]()
	if len(sent) != 1 || !sent[0].Email.HasTo("nueva@example.com") {
		t.Fatalf("change email mails = %v", sent)
	}

	guest := client.NewBrowser()
	guest.PutJSON(account+"/email-change", map[string]any{"token": sent[0].Mailable.Token}).AssertNoContent()
	if stored := fresh(t, client, &user); stored.Email != "nueva@example.com" || stored.PendingEmail != nil {
		t.Fatalf("email = %s, pending = %v", stored.Email, stored.PendingEmail)
	}

	changed := emails.Sent[mails.EmailChanged]()
	if len(changed) != 1 || !changed[0].Email.HasTo("ana@example.com") {
		t.Fatalf("email changed mails = %v", changed)
	}
	guest.PostJSON(account+"/email-reversal", map[string]any{"token": changed[0].Mailable.Token}).AssertNoContent()
	guest.PostJSON(account+"/email-reversal", map[string]any{"token": changed[0].Mailable.Token}).AssertNotFound()

	stored := fresh(t, client, &user)
	if stored.Email != "ana@example.com" || stored.RememberToken == user.RememberToken {
		t.Fatalf("after the reversal email = %s", stored.Email)
	}
}

func TestACancelledEmailChangeCannotBeConfirmed(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	acting := login(client, &user)

	acting.PostJSON(account+"/email-change", map[string]any{"email": "nueva@example.com", "password": "password"}).AssertOK()
	token := emails.Sent[mails.ChangeEmail]()[0].Mailable.Token

	acting.DeleteJSON(account+"/email-change").AssertOK().AssertJSONPath("pending_email", nil)
	client.NewBrowser().PutJSON(account+"/email-change", map[string]any{"token": token}).AssertNotFound()
}

func TestEmailChangesNeedThePasswordAndAFreeEmail(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	taken := client.Create(factories.User)
	user := client.Create(factories.User)
	acting := client.ActingAs(&user)

	acting.PostJSON(account+"/email-change", map[string]any{"email": "nueva@example.com", "password": "wrong"}).AssertForbidden()
	acting.PostJSON(account+"/email-change", map[string]any{"email": taken.Email, "password": "password"}).AssertConflict()
}

func TestUsersChangeTheirPhoneWithAWhatsAppCode(t *testing.T) {
	client := tests.New(t)
	whatsapp, codes := whatsappCodes(client)
	user := client.Create(factories.User, func(u *models.User) { u.Phone = "+573001112233" })
	acting := login(client, &user)

	acting.PostJSON(account+"/phone-change", map[string]any{"phone": "+57 300 999 8877", "password": "password"}).
		AssertOK().
		AssertJSONPath("pending_phone", "+573009998877")

	acting.PutJSON(account+"/phone-change", map[string]any{"code": codes()[0]}).
		AssertOK().
		AssertJSONPath("phone", "+573009998877").
		AssertJSONPath("pending_phone", nil)

	// El aviso al teléfono anterior lleva el teléfono nuevo enmascarado y el
	// token para deshacerlo.
	whatsapp.AssertSentCount(2)
	notice := whatsapp.Sent()[1].Data()
	if notice["to"] != "573001112233" {
		t.Fatalf("notice sent to %v", notice["to"])
	}
	token := codes()[1]
	if token != "+57******8877" {
		t.Fatalf("masked phone = %s", token)
	}
}

func TestDevicesListTheUsersSessions(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
	user := client.Create(factories.User)

	phone := login(client, &user)
	laptop := login(client, &user)

	devices := laptop.GetJSON(account+"/devices").AssertOK().AssertJSONCount("", 2).JSON[[]struct {
		ID        string `json:"id"`
		UserAgent string `json:"user_agent"`
		Current   bool   `json:"current"`
	}]()
	var other string
	for _, d := range devices {
		if !d.Current {
			other = d.ID
		}
	}

	laptop.DeleteJSON(account + "/devices/" + other).AssertNoContent()
	phone.GetJSON(account + "/session").AssertUnauthorized()
	laptop.GetJSON(account + "/session").AssertOK()

	laptop.DeleteJSON(account + "/devices").AssertNoContent()
	laptop.GetJSON(account + "/session").AssertUnauthorized()
}

func TestUsersDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := login(client, &user)

	browser.DeleteJSON(account+"/account", map[string]any{"password": "wrong"}).AssertForbidden()
	browser.DeleteJSON(account+"/account", map[string]any{"password": "password"}).AssertNoContent().AssertGuest()

	client.AssertModelMissing(&user)
	client.AssertDatabaseHas("trash", db.Values{"entity": "users", "entity_id": user.ID, "deleted_by": user.ID})
	client.AssertDatabaseHas("history", db.Values{"entity": "users", "entity_id": user.ID, "action": "delete", "user_id": user.ID})
	client.NewBrowser().PostJSON(account+"/session", map[string]any{"user": user.Email, "password": "password"}).
		AssertUnauthorized()
}

func TestUsersUpdateTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	acting := login(client, &user)

	acting.PutJSON("/api/users/profile", map[string]any{
		"nickname": user.Nickname, "name": "ana  maría", "birthdate": "1990-05-17",
		"document_type": "CC", "document": "1.020.304.050", "city": "bogotá",
	}).
		AssertOK().
		AssertJSONPath("name", "Ana María").
		AssertJSONPath("document", "1020304050").
		AssertJSONPath("city", "Bogotá").
		AssertJSONPath("birthdate", "1990-05-17")

	acting.PutJSON("/api/users/profile", map[string]any{
		"nickname": user.Nickname, "name": "An", "document": "123",
	}).AssertInvalid("document_type", "name")

	acting.PutJSON("/api/users/profile/preferences", map[string]any{"theme": "dark"}).
		AssertOK().
		AssertJSONPath("preferences.theme", "dark")
	acting.Get("/profile").AssertSee(`data-theme="dark"`)
}

func TestUsersUploadAndRemoveTheirAvatar(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	acting := login(client, &user)

	acting.WithHeader("Accept", "application/json").
		Upload("/api/users/profile/avatar", url.Values{"_method": {"PUT"}}, webtest.FakeImage("avatar", "yo.png", 64, 64)).
		AssertOK()
	path := fresh(t, client, &user).Avatar
	client.Disk("public").AssertExists(path)

	acting.DeleteJSON("/api/users/profile/avatar").AssertOK().AssertJSONPath("avatar", "")
	client.Disk("public").AssertMissing(path)
}

func TestTheAppPassesCSRFWithTheXSRFCookie(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	app := client.NewBrowser().WithHeader("Sec-Fetch-Site", "")
	login := map[string]any{"user": user.Email, "password": "password"}

	app.PostJSON(account+"/session", login).AssertStatus(419)

	res := app.GetJSON("/api/csrf-cookie").AssertNoContent()
	var xsrf string
	for _, c := range (&http.Response{Header: res.Header}).Cookies() {
		if c.Name == "XSRF-TOKEN" {
			xsrf = c.Value
		}
	}
	if xsrf == "" {
		t.Fatal("no XSRF-TOKEN cookie")
	}
	token, _ := url.QueryUnescape(xsrf)
	app.WithHeader("X-XSRF-TOKEN", token).PostJSON(account+"/session", login).AssertOK().AssertAuthenticatedAs(&user)
}
