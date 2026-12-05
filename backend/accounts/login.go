package accounts

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
)

// InvalidCredentials es el mismo mensaje para un usuario que no existe, una
// cuenta borrada o una contraseña incorrecta: no dice cuál de los tres falló.
const InvalidCredentials = "El correo, el teléfono o la contraseña no son correctos."

// FirstFactor dice cómo pasó el usuario el primer paso del login.
const (
	ByPassword = "password"
	ByWhatsApp = "whatsapp"
	ByGoogle   = "google"
)

// Contraseñas incorrectas permitidas por cuenta y por IP cada 15 minutos. La
// de IP es más alta: varios clientes comparten IP (el wifi del spa).
var (
	passwordPerAccount = rate.Per(5, 15*time.Minute)
	passwordPerIP      = rate.Per(30, 15*time.Minute)
)

// LoginChallenge es la respuesta 202 cuando falta el segundo paso.
type LoginChallenge struct {
	Challenge string                 `json:"challenge"`
	Method    models.TwoFactorMethod `json:"method"`
	ExpiresIn int                    `json:"expires_in"`
}

// StartSession termina el primer paso del login (contraseña o WhatsApp):
//   - Sin segundo paso, inicia sesión y responde 200 con el usuario.
//   - Con segundo paso, usa method (o el preferido del usuario), envía el
//     código y responde 202 con un LoginChallenge. La sesión se crea al
//     responder el challenge (handlers/auth/challenges).
//
// Si el primer paso fue un código por WhatsApp, el segundo no puede ir por
// WhatsApp: serían dos códigos al mismo teléfono. Pasa al correo si está
// verificado.
func StartSession(r *web.Request, user *models.User, remember bool, method *models.TwoFactorMethod, firstFactor string) *web.Response {
	if user.TwoFactor == nil {
		if err := auth.Login(r, user, remember); err != nil {
			return web.Fail(err)
		}
		return web.JSON(user)
	}

	chosen := *user.TwoFactor
	if method != nil {
		chosen = *method
	}
	if firstFactor == ByWhatsApp && chosen == models.TwoFactorWhatsApp {
		chosen = models.TwoFactorEmail
	}
	if !user.CanUseTwoFactor(chosen) {
		return web.Abortf(http.StatusUnprocessableEntity, "El método de verificación elegido no está disponible en esta cuenta.")
	}

	data := models.TokenData{Remember: remember, Method: chosen, FirstFactor: firstFactor}
	challenge, err := models.IssueLink(r, user.ID, models.TokenLoginChallenge, data, SecondFactorTTL)
	if err != nil {
		return web.Fail(err)
	}
	if err := SendSecondFactor(r, user, chosen); err != nil {
		return web.Fail(err)
	}

	return web.JSON(LoginChallenge{
		Challenge: challenge,
		Method:    chosen,
		ExpiresIn: int(SecondFactorTTL.Seconds()),
	}).WithStatus(http.StatusAccepted)
}

// CheckLogin busca la cuenta de login (correo o teléfono ya normalizado) y
// comprueba la contraseña, con el límite de intentos por cuenta y por IP.
// Para una cuenta que no existe tarda lo mismo y cuenta el intento igual, así
// no revela si existe. Falla con 401 y InvalidCredentials.
func CheckLogin(r *web.Request, login, password string) (*models.User, error) {
	user, err := models.FindActiveUser(r, login)
	found := err == nil
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	account := login
	if found {
		account = strconv.FormatInt(user.ID, 10)
	}
	keys := passwordKeys(r, account)
	if err := checkLimits(r, keys); err != nil {
		return nil, err
	}

	if !found {
		hash.Check(password, dummyHash(r))
		return nil, failAttempt(r, keys, http.StatusUnauthorized, InvalidCredentials)
	}
	if !hash.Check(password, user.Password) {
		return nil, failAttempt(r, keys, http.StatusUnauthorized, InvalidCredentials)
	}
	if err := rate.Clear(r, keys[0]); err != nil {
		return nil, err
	}

	if hash.NeedsRehash(r, user.Password) {
		hashed, err := hash.Make(r, password)
		if err != nil {
			return nil, err
		}
		if err := (auth.ModelUsers[models.User]{}).UpdatePassword(r, &user, hashed); err != nil {
			return nil, err
		}
	}

	return &user, nil
}

// CheckPassword comprueba la contraseña del usuario con sesión antes de una
// acción sensible, con el mismo límite de intentos que el login. Falla con 403.
func CheckPassword(r *web.Request, user *models.User, password string) error {
	keys := passwordKeys(r, strconv.FormatInt(user.ID, 10))
	if err := checkLimits(r, keys); err != nil {
		return err
	}
	if !hash.Check(password, user.Password) {
		return failAttempt(r, keys, http.StatusForbidden, "La contraseña no es correcta.")
	}

	return rate.Clear(r, keys[0])
}

// ClearPasswordAttempts reinicia el límite de la cuenta, ej. tras recuperar
// la contraseña.
func ClearPasswordAttempts(ctx context.Context, user *models.User) error {
	return rate.Clear(ctx, "password:account:"+strconv.FormatInt(user.ID, 10))
}

// passwordKeys da la clave de la cuenta (primero) y la de la IP.
func passwordKeys(r *web.Request, account string) [2]string {
	return [2]string{"password:account:" + account, "password:ip:" + r.IP()}
}

func checkLimits(r *web.Request, keys [2]string) error {
	if _, err := rate.Check(r, keys[0], passwordPerAccount); err != nil {
		return err
	}
	_, err := rate.Check(r, keys[1], passwordPerIP)

	return err
}

func failAttempt(r *web.Request, keys [2]string, status int, message string) error {
	if err := rate.Hit(r, keys[0], passwordPerAccount); err != nil {
		return err
	}
	if err := rate.Hit(r, keys[1], passwordPerIP); err != nil {
		return err
	}

	return web.Errorf(status, "%s", message)
}

var (
	dummyOnce sync.Once
	dummy     string
)

// dummyHash es un hash que no es de nadie, para comprobar contra él cuando la
// cuenta no existe y tardar lo mismo que con una que sí.
func dummyHash(ctx context.Context) string {
	dummyOnce.Do(func() {
		dummy, _ = hash.Make(ctx, "dummy-password-for-constant-time")
	})

	return dummy
}

// ResetPassword guarda la contraseña nueva de una recuperación. verifiedColumn
// (email_verified_at o phone_verified_at) es el canal que la probó: queda
// verificado. Cambiar el hash cierra todas las sesiones del usuario.
func ResetPassword(r *web.Request, user *models.User, password, verifiedColumn string) error {
	hashed, err := hash.Make(r, password)
	if err != nil {
		return err
	}

	values := db.Values{"password": hashed}
	verified := user.EmailVerifiedAt
	if verifiedColumn == "phone_verified_at" {
		verified = user.PhoneVerifiedAt
	}
	if verified == nil {
		values[verifiedColumn] = date.Now(r)
	}
	if err := model.Update(r, user, values); err != nil {
		return err
	}
	if err := ClearPasswordAttempts(r, user); err != nil {
		return err
	}

	changed := *user
	r.Background(func(ctx context.Context) error {
		return SendPasswordChanged(ctx, &changed)
	})

	return nil
}
