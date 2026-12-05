package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/policies"
	"app/tests"
)

// whatsappCodes falsea la API de WhatsApp y devuelve los códigos enviados.
func whatsappCodes(client *laraveltest.Client) (*httpclienttest.Fake, func() []string) {
	fake := httpclienttest.New(client).
		Respond("graph.facebook.com/*", httpclienttest.JSON(map[string]any{"messages": []any{}})).
		PreventStrayRequests()

	return fake, func() []string {
		var codes []string
		for _, req := range fake.Sent() {
			body, err := req.JSON[struct {
				Template struct {
					Components []struct {
						Parameters []struct {
							Text string `json:"text"`
						} `json:"parameters"`
					} `json:"components"`
				} `json:"template"`
			}]()
			if err != nil {
				panic(err)
			}
			codes = append(codes, body.Template.Components[0].Parameters[0].Text)
		}
		return codes
	}
}

func TestRegisterGivesTheCustomerRoleWithItsPermissionsFromTheRolesTable(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	whatsapp, codes := whatsappCodes(client)

	_, err := model.Query[models.Role]().WhereEq("name", models.RoleCustomer).
		Update(client.Context(), db.Values{"permissions": db.NewJSON([]string{"appointments.book"})})
	if err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/api/users/auth/registration", map[string]any{
		"nickname": "laura.g",
		"name":     "Laura  Gómez",
		"email":    "Laura@Example.com",
		"phone":    "+57 300 123 4567",
		"password": "secreto123",
	}).
		AssertCreated().
		AssertJSONPath("email", "laura@example.com").
		AssertJSONPath("phone", "+573001234567").
		AssertJSONPath("roles", []any{"customer"}).
		AssertJSONPath("permissions", []any{"appointments.book"}).
		AssertJSONMissingPath("password").
		AssertAuthenticated()

	user, err := model.Query[models.User]().WhereEq("email", "laura@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != "Laura Gómez" || !user.HasRole(models.RoleCustomer) || !user.HasPermission("appointments.book") {
		t.Errorf("user = %+v", user)
	}

	emails.AssertSent(func(m mails.VerifyEmail, email *mail.Email) bool {
		return email.HasTo("laura@example.com")
	})
	whatsapp.AssertSentCount(1)
	if got := codes(); len(got) != 1 || len(got[0]) != 6 {
		t.Errorf("codes = %v", got)
	}
}

func TestRegisterRejectsATakenPhoneWrittenDifferently(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Phone = "+573001234567" })

	client.PostJSON("/api/users/auth/registration", map[string]any{
		"nickname": "otra",
		"name":     "Otra Persona",
		"email":    "otra@example.com",
		"phone":    "0057 300-123-4567",
		"password": "secreto123",
	}).AssertInvalid("phone")
}

func TestUsersLogInWithTheirEmailOrPhone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/users/auth/session", map[string]any{"user": user.Email, "password": "password"}).
		AssertOK().
		AssertJSONPath("nickname", user.Nickname).
		AssertAuthenticatedAs(&user)

	client.NewBrowser().PostJSON("/api/users/auth/session", map[string]any{"user": user.Phone, "password": "password"}).
		AssertOK().
		AssertAuthenticatedAs(&user)
}

func TestAWrongPasswordDoesNotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/users/auth/session", map[string]any{"user": user.Email, "password": "wrong-password"}).
		AssertUnauthorized().
		AssertGuest()
}

func TestTwoFactorByEmailNeedsTheCodeToLogIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User, func(u *models.User) { u.TwoFactor = new(models.TwoFactorEmail) })

	challenge := client.PostJSON("/api/users/auth/session", map[string]any{"user": user.Email, "password": "password"}).
		AssertAccepted().
		AssertJSONPath("method", "email").
		AssertGuest().
		JSON[struct {
		Challenge string `json:"challenge"`
	}]().Challenge

	sent := emails.Sent[mails.SecondFactor]()
	if len(sent) != 1 {
		t.Fatalf("sent %d second factor emails", len(sent))
	}
	code := sent[0].Mailable.Code

	client.PostJSON("/api/users/auth/two-factor-challenge", map[string]any{"challenge": challenge, "code": wrongCode(code)}).
		AssertNotFound().
		AssertGuest()

	client.PostJSON("/api/users/auth/two-factor-challenge", map[string]any{"challenge": challenge, "code": code}).
		AssertOK().
		AssertAuthenticatedAs(&user)
}

func TestUsersLogInWithACodeSentByWhatsApp(t *testing.T) {
	client := tests.New(t)
	whatsapp, codes := whatsappCodes(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.PostJSON("/api/users/auth/whatsapp-code", map[string]any{"phone": "+57 " + user.Phone[3:]}).
		AssertAccepted().
		AssertJSONPath("method", "whatsapp")

	whatsapp.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://graph.facebook.com/v23.0/123456/messages" &&
			req.HasHeader("Authorization", "Bearer test-token") &&
			req.Data()["to"] == user.Phone[1:]
	})

	client.PostJSON("/api/users/auth/whatsapp-session", map[string]any{"phone": user.Phone, "code": codes()[0]}).
		AssertOK().
		AssertAuthenticatedAs(&user)

	stored, err := model.Fresh(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if stored.PhoneVerifiedAt == nil {
		t.Error("the code did not verify the phone")
	}
}

func TestWhatsAppLoginDoesNotRevealUnknownPhones(t *testing.T) {
	client := tests.New(t)
	whatsapp, _ := whatsappCodes(client)

	client.PostJSON("/api/users/auth/whatsapp-code", map[string]any{"phone": "+573009999999"}).
		AssertAccepted().
		AssertJSONPath("method", "whatsapp")

	whatsapp.AssertNothingSent()
}

func TestAWhatsAppCodeAllowsFiveAttempts(t *testing.T) {
	client := tests.New(t)
	_, codes := whatsappCodes(client)
	user := client.Create(factories.User)

	client.PostJSON("/api/users/auth/whatsapp-code", map[string]any{"phone": user.Phone}).AssertAccepted()
	wrong := wrongCode(codes()[0])

	for range models.MaxCodeAttempts - 1 {
		client.PostJSON("/api/users/auth/whatsapp-session", map[string]any{"phone": user.Phone, "code": wrong}).
			AssertNotFound()
	}
	client.PostJSON("/api/users/auth/whatsapp-session", map[string]any{"phone": user.Phone, "code": wrong}).
		AssertTooManyRequests()
	client.PostJSON("/api/users/auth/whatsapp-session", map[string]any{"phone": user.Phone, "code": codes()[0]}).
		AssertNotFound().
		AssertGuest()
}

func TestWhatsAppLoginWithTwoFactorAsksForTheEmailCode(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	_, codes := whatsappCodes(client)
	user := client.Create(factories.User, func(u *models.User) { u.TwoFactor = new(models.TwoFactorWhatsApp) })

	client.PostJSON("/api/users/auth/whatsapp-code", map[string]any{"phone": user.Phone}).AssertAccepted()
	client.PostJSON("/api/users/auth/whatsapp-session", map[string]any{"phone": user.Phone, "code": codes()[0]}).
		AssertAccepted().
		AssertJSONPath("method", "email").
		AssertGuest()

	emails.AssertSentTimes[mails.SecondFactor](1)
}

func TestMeNeedsASession(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.GetJSON("/api/users/auth/session").AssertUnauthorized()
	client.ActingAs(&user).GetJSON("/api/users/auth/session").AssertOK().AssertJSONPath("email", user.Email)
}

func TestRegisterAvailability(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/users/auth/availability", map[string]any{"nickname": "libre"}).AssertNoContent()
	client.PostJSON("/api/users/auth/availability", map[string]any{"email": user.Email}).AssertConflict()
	client.PostJSON("/api/users/auth/availability", map[string]any{"nickname": user.Nickname, "email": user.Email}).
		AssertUnprocessable()
}

func TestForgottenPasswordsAreResetWithAWhatsAppCode(t *testing.T) {
	client := tests.New(t)
	_, codes := whatsappCodes(client)
	user := client.Create(factories.User)

	client.PostJSON("/api/users/auth/password-reset", map[string]any{"user": user.Phone}).
		AssertAccepted().
		AssertJSONPath("method", "whatsapp")

	client.PutJSON("/api/users/auth/phone-password-reset", map[string]any{
		"phone":    user.Phone,
		"code":     codes()[0],
		"password": "nueva-clave",
	}).AssertNoContent()

	client.NewBrowser().PostJSON("/api/users/auth/session", map[string]any{"user": user.Email, "password": "nueva-clave"}).
		AssertOK()
}

func TestTwoFactorNeedsAVerifiedChannelAndThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.PhoneVerifiedAt = nil })
	acting := client.ActingAs(&user)

	acting.PutJSON("/api/users/auth/two-factor", map[string]any{"method": "email", "password": "wrong"}).AssertForbidden()
	acting.PutJSON("/api/users/auth/two-factor", map[string]any{"method": "whatsapp", "password": "password"}).
		AssertUnprocessable()
	acting.PutJSON("/api/users/auth/two-factor", map[string]any{"method": "email", "password": "password"}).
		AssertOK().
		AssertJSONPath("two_factor", "email")
}

func TestPolicies(t *testing.T) {
	owner := &models.User{ID: 1, Permissions: db.NewJSON([]string{"services.update"})}
	wildcard := &models.User{ID: 2, Permissions: db.NewJSON([]string{models.AllPermissions})}
	admin := &models.User{ID: 3, Roles: db.NewJSON([]string{models.RoleAdmin})}
	service := &models.Service{}

	if policies.UpdateUser(owner)(owner) != nil || policies.UpdateUser(owner)(admin) == nil {
		t.Error("only the owner may update the account")
	}
	if policies.UpdateService(service)(owner) != nil || policies.PublishService(service)(owner) == nil {
		t.Error("the policies do not follow the user's permissions")
	}
	if policies.PublishService(service)(wildcard) != nil {
		t.Error("* does not give every permission")
	}
	if policies.PublishService(service)(admin) != nil || policies.RestoreUser()(admin) != nil {
		t.Error("the admin role may not do everything")
	}
	if policies.ForceDeleteService()(wildcard) == nil || policies.ForceDeleteService()(admin) != nil {
		t.Error("only the admin role may force delete")
	}
}

// wrongCode da un código de 6 dígitos distinto de code.
func wrongCode(code string) string {
	for _, candidate := range []string{"000000", "111111"} {
		if candidate != code {
			return candidate
		}
	}
	return ""
}

func TestTheUsersSeederCreatesACustomerAndAnAdmin(t *testing.T) {
	client := tests.New(t).Seed("users")

	client.AssertDatabaseHas("users", db.Values{"email": "test@example.com"})

	admin, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !admin.HasRole(models.RoleAdmin) || !admin.HasPermission("catalog.publish") {
		t.Errorf("admin = %v %v", admin.Roles.V, admin.Permissions.V)
	}
}
