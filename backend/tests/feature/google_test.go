package feature_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const googleClientID = "web-client.apps.googleusercontent.com"

// googleTokens hace que las llaves de Google sean una llave de prueba y
// devuelve una función que firma ID tokens con ella. Responde también a
// WhatsApp: hay un solo fake de HTTP por aplicación.
func googleTokens(t *testing.T, client *laraveltest.Client) func(claims map[string]any) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	httpclienttest.New(client).
		Respond("graph.facebook.com/*", httpclienttest.JSON(map[string]any{"messages": []any{}})).
		Respond("www.googleapis.com/oauth2/v3/certs", httpclienttest.JSON(map[string]any{
			"keys": []map[string]string{{
				"kid": "test-key", "kty": "RSA", "alg": "RS256",
				"n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes()),
			}},
		}))

	return func(claims map[string]any) string {
		full := map[string]any{
			"iss": "https://accounts.google.com", "aud": googleClientID,
			"exp": time.Now().Add(time.Hour).Unix(), "email_verified": true,
		}
		for k, v := range claims {
			full[k] = v
		}
		header, _ := json.Marshal(map[string]string{"alg": "RS256", "kid": "test-key", "typ": "JWT"})
		payload, _ := json.Marshal(full)
		signed := b64(header) + "." + b64(payload)
		digest := sha256.Sum256([]byte(signed))
		signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
		if err != nil {
			t.Fatal(err)
		}
		return signed + "." + b64(signature)
	}
}

func TestGoogleSignUpThenSignIn(t *testing.T) {
	client := tests.New(t)
	token := googleTokens(t, client)
	idToken := token(map[string]any{"sub": "google-123", "email": "Ana@Gmail.com", "name": "Ana"})

	client.NewBrowser().PostJSON(account+"/google-session", map[string]any{"id_token": idToken}).AssertNotFound()

	client.NewBrowser().PostJSON(account+"/google-registration", map[string]any{
		"id_token": idToken, "nickname": "ana.g", "name": "Ana García", "phone": "+573001112233", "password": "secreta123",
	}).
		AssertCreated().
		AssertJSONPath("email", "ana@gmail.com").
		AssertJSONPath("google_linked", true).
		AssertAuthenticated()

	browser := client.NewBrowser()
	browser.PostJSON(account+"/google-session", map[string]any{"id_token": idToken}).
		AssertOK().
		AssertJSONPath("nickname", "ana.g")
	browser.GetJSON(account + "/session").AssertOK()
}

func TestGoogleDoesNotTakeOverAnAccountWithTheSameEmail(t *testing.T) {
	client := tests.New(t)
	token := googleTokens(t, client)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "ana@gmail.com" })
	idToken := token(map[string]any{"sub": "google-123", "email": "ana@gmail.com"})

	client.NewBrowser().PostJSON(account+"/google-session", map[string]any{"id_token": idToken}).AssertConflict()

	// Desde el perfil, con la contraseña, sí se vincula.
	acting := login(client, &user)
	acting.PostJSON(account+"/google-account", map[string]any{"id_token": idToken, "password": "wrong"}).AssertForbidden()
	acting.PostJSON(account+"/google-account", map[string]any{"id_token": idToken, "password": "password"}).
		AssertOK().
		AssertJSONPath("google_linked", true)
	client.NewBrowser().PostJSON(account+"/google-session", map[string]any{"id_token": idToken}).AssertOK()

	acting.DeleteJSON(account+"/google-account", map[string]any{"password": "password"}).
		AssertOK().
		AssertJSONPath("google_linked", false)
}

func TestGoogleRejectsForgedOrForeignTokens(t *testing.T) {
	client := tests.New(t)
	token := googleTokens(t, client)

	for _, claims := range map[string]map[string]any{
		"another app":  {"sub": "1", "email": "a@gmail.com", "aud": "other-app"},
		"expired":      {"sub": "1", "email": "a@gmail.com", "exp": time.Now().Add(-time.Hour).Unix()},
		"wrong issuer": {"sub": "1", "email": "a@gmail.com", "iss": "https://evil.example"},
		"unverified":   {"sub": "1", "email": "a@gmail.com", "email_verified": false},
		"missing sub":  {"email": "a@gmail.com"},
	} {
		client.NewBrowser().PostJSON(account+"/google-session", map[string]any{"id_token": token(claims)}).
			AssertUnauthorized()
	}

	forged := token(map[string]any{"sub": "1", "email": "a@gmail.com"})
	forged = forged[:len(forged)-4] + "AAAA"
	client.NewBrowser().PostJSON(account+"/google-session", map[string]any{"id_token": forged}).AssertUnauthorized()
}
