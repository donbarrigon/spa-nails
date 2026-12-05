package feature_test

import (
	"encoding/base32"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/totp"
)

func TestTOTPMatchesTheRFC6238Vectors(t *testing.T) {
	secret := []byte("12345678901234567890")
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 2000000000: "279037"} {
		if got := totp.CodeAt(secret, time.Unix(at, 0)); got != want {
			t.Errorf("code at %d = %s, want %s", at, got, want)
		}
	}
}

func TestUsersSetUpAnAuthenticatorAppAndSignInWithIt(t *testing.T) {
	client := tests.New(t).Freeze()
	user := client.Create(factories.User)
	acting := login(client, &user)

	setup := acting.PostJSON(account+"/totp", map[string]any{"password": "password"}).AssertOK().JSON[totp.Setup]()
	if _, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(setup.Secret); err != nil || setup.QR == "" {
		t.Fatalf("setup = %+v", setup)
	}
	// Sin confirmar no se puede elegir.
	acting.PutJSON(account+"/two-factor", map[string]any{"method": "totp", "password": "password"}).AssertUnprocessable()

	stored := fresh(t, client, &user)
	code, err := totp.Code(client.Context(), &stored)
	if err != nil {
		t.Fatal(err)
	}
	acting.PutJSON(account+"/totp", map[string]any{"code": wrongCode(code)}).AssertNotFound()
	acting.PutJSON(account+"/totp", map[string]any{"code": code}).AssertOK()
	acting.PutJSON(account+"/two-factor", map[string]any{"method": "totp", "password": "password"}).
		AssertOK().
		AssertJSONPath("two_factor", "totp")
	// Un secreto nuevo dejaría sin servir a la app que se usa para entrar.
	acting.PostJSON(account+"/totp", map[string]any{"password": "password"}).AssertConflict()

	browser := client.NewBrowser()
	challenge := browser.PostJSON(account+"/session", map[string]any{"user": user.Email, "password": "password"}).
		AssertAccepted().
		AssertJSONPath("method", "totp").
		JSON[struct {
		Challenge string `json:"challenge"`
	}]().Challenge

	// El código que ya se usó para confirmar no sirve otra vez.
	browser.PostJSON(account+"/two-factor-challenge", map[string]any{"challenge": challenge, "code": code}).AssertNotFound()

	client.Travel(30 * time.Second)
	code, _ = totp.Code(client.Context(), &stored)
	browser.PostJSON(account+"/two-factor-challenge", map[string]any{"challenge": challenge, "code": code}).
		AssertOK().
		AssertAuthenticatedAs(&user)
}

func TestTOTPLoginAllowsFewAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	if _, err := totp.Generate(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	err := model.Update(client.Context(), &user, db.Values{"totp_confirmed_at": time.Now(), "two_factor": models.TwoFactorTOTP})
	if err != nil {
		t.Fatal(err)
	}
	code, _ := totp.Code(client.Context(), &user)

	browser := client.NewBrowser()
	challenge := browser.PostJSON(account+"/session", map[string]any{"user": user.Email, "password": "password"}).
		AssertAccepted().
		JSON[struct {
		Challenge string `json:"challenge"`
	}]().Challenge
	for range models.MaxCodeAttempts {
		browser.PostJSON(account+"/two-factor-challenge", map[string]any{"challenge": challenge, "code": wrongCode(code)}).
			AssertNotFound()
	}
	browser.PostJSON(account+"/two-factor-challenge", map[string]any{"challenge": challenge, "code": code}).
		AssertTooManyRequests()
}
