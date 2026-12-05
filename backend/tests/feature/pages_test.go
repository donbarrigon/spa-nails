package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHomeGreetsGuestsAndUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Ana María Pérez" })

	client.Get("/").AssertOK().AssertViewIs("home").AssertSee("Inicia sesión para ver tus datos")
	client.ActingAs(&user).Get("/").AssertOK().AssertSee("Hola, Ana").AssertSee(user.Email)
}

func TestLoginAndRegisterAreForGuests(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/login").AssertOK().AssertViewIs("auth.login").AssertSee(`id="login-form"`)
	client.Get("/register").AssertOK().AssertViewIs("auth.register")
	client.ActingAs(&user).Get("/login").AssertRedirect("/")
}

func TestAccountLinkPagesRenderWithoutASession(t *testing.T) {
	client := tests.New(t)

	for path, view := range map[string]string{
		"/forgot-password":            "auth.forgot-password",
		"/reset-password?token=x":     "auth.reset-password",
		"/verify-email?token=x":       "auth.verify-email",
		"/confirm-email-change?token": "auth.token-link",
		"/revert-email?token=x":       "auth.token-link",
		"/revert-phone?token=x":       "auth.token-link",
	} {
		client.Get(path).AssertOK().AssertViewIs(view)
	}
	client.Get("/revert-phone").AssertSee(`data-endpoint="/api/users/auth/phone-reversal"`)
}

func TestProfilePagesNeedASession(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.DocumentType = new(models.CC); u.Document = new("1020304050") })

	client.Get("/profile").AssertRedirect("/login")

	acting := client.ActingAs(&user)
	acting.Get("/profile").AssertOK().AssertViewIs("profile.show").AssertSee("CC 1020304050")
	acting.Get("/profile/account").AssertOK().AssertViewIs("profile.account")
	acting.Get("/profile/personal").AssertOK().AssertViewIs("profile.edit").AssertSee(`<option value="CC" selected>`)
	acting.Get("/profile/preferences").AssertOK().AssertViewIs("profile.preferences")
}
