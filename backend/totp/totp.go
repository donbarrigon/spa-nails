// Package totp es el segundo paso con una app de autenticación (Google
// Authenticator, Authy...): un código de 6 dígitos que cambia cada 30
// segundos, calculado con el secreto del usuario y la hora (RFC 6238). El
// servidor no guarda códigos, solo el secreto y el último intervalo aceptado.
//
// El secreto se guarda cifrado con la APP_KEY: a diferencia de una contraseña
// no se puede hashear, porque hace falta para calcular el código.
package totp

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"rsc.io/qr"

	"app/models"
)

// Issuer es el nombre que muestra la app junto a la cuenta.
const Issuer = "MR Nails"

const (
	period = 30
	digits = 6
	// skew son los intervalos aceptados antes y después del actual, por
	// diferencias de reloj con el teléfono.
	skew = 1
)

var (
	encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

	errInvalidCode = web.Errorf(http.StatusNotFound, "El código no es válido o ya venció.")
	errNotSetUp    = web.Errorf(http.StatusUnprocessableEntity, "La app de autenticación no está configurada.")
)

// Setup es lo que la persona necesita para agregar la cuenta a su app.
type Setup struct {
	// Secret es el secreto en base32, para escribirlo a mano.
	Secret string `json:"secret"`
	// URL es otpauth://totp/..., lo mismo que tiene el QR.
	URL string `json:"url"`
	// QR es un PNG en base64.
	QR string `json:"qr"`
}

// Generate guarda en el usuario un secreto nuevo, sin confirmar: no sirve
// para iniciar sesión hasta que Verify acepte un primer código.
func Generate(ctx context.Context, user *models.User) (Setup, error) {
	raw := make([]byte, 20)
	rand.Read(raw)
	secret := encoding.EncodeToString(raw)

	sealed, err := crypt.EncryptString(ctx, seal(user, secret))
	if err != nil {
		return Setup{}, err
	}
	err = model.Update(ctx, user, db.Values{"totp_secret": sealed, "totp_confirmed_at": nil, "totp_last_step": nil})
	if err != nil {
		return Setup{}, err
	}

	link := URL(user, secret)
	code, err := qr.Encode(link, qr.M)
	if err != nil {
		return Setup{}, err
	}

	return Setup{Secret: secret, URL: link, QR: base64.StdEncoding.EncodeToString(code.PNG())}, nil
}

// URL es el otpauth:// que lee la app al escanear el QR.
func URL(user *models.User, secret string) string {
	query := url.Values{
		"secret":    {secret},
		"issuer":    {Issuer},
		"algorithm": {"SHA1"},
		"digits":    {strconv.Itoa(digits)},
		"period":    {strconv.Itoa(period)},
	}
	label := url.PathEscape(Issuer + ":" + user.Email)

	return "otpauth://totp/" + label + "?" + query.Encode()
}

// Verify valida un código y lo gasta: el intervalo aceptado se guarda en
// totp_last_step con un UPDATE que exige que sea mayor que el último, así un
// código no se usa dos veces ni con requests en paralelo.
func Verify(ctx context.Context, user *models.User, code string) error {
	secret, err := Secret(ctx, user)
	if err != nil {
		return err
	}

	now := date.Now(ctx).Unix() / period
	for step := now - skew; step <= now+skew; step++ {
		if subtle.ConstantTimeCompare([]byte(codeAt(secret, step)), []byte(code)) != 1 {
			continue
		}

		spent, err := model.Query[models.User]().
			WhereEq("id", user.ID).
			WhereRaw("(totp_last_step is null or totp_last_step < ?)", step).
			Update(ctx, db.Values{"totp_last_step": step})
		if err != nil {
			return err
		}
		if spent == 0 {
			return errInvalidCode
		}
		user.TOTPLastStep = &step

		return nil
	}

	return errInvalidCode
}

// Secret descifra el secreto del usuario (base32).
func Secret(ctx context.Context, user *models.User) ([]byte, error) {
	if user.TOTPSecret == nil {
		return nil, errNotSetUp
	}
	plain, err := crypt.DecryptString(ctx, *user.TOTPSecret)
	if err != nil {
		return nil, err
	}

	// El secreto lleva el id del usuario: copiado a otra cuenta no sirve.
	secret, ok := strings.CutPrefix(plain, strconv.FormatInt(user.ID, 10)+":")
	if !ok {
		return nil, errors.New("totp: the secret belongs to another user")
	}

	return encoding.DecodeString(secret)
}

// Code es el código vigente, el mismo que muestra la app (para las pruebas).
func Code(ctx context.Context, user *models.User) (string, error) {
	secret, err := Secret(ctx, user)
	if err != nil {
		return "", err
	}

	return codeAt(secret, date.Now(ctx).Unix()/period), nil
}

func seal(user *models.User, secret string) string {
	return strconv.FormatInt(user.ID, 10) + ":" + secret
}

// codeAt es el código del intervalo step (RFC 4226 con HMAC-SHA1).
func codeAt(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	binary.Write(mac, binary.BigEndian, uint64(step))
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff

	return fmt.Sprintf("%0*d", digits, value%1_000_000)
}

// CodeAt es codeAt para un instante, para probar el algoritmo con los
// vectores del RFC.
func CodeAt(secret []byte, at time.Time) string {
	return codeAt(secret, at.Unix()/period)
}
