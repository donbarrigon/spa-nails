package push

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"app/models"
)

// webPush envía Web Push (RFC 8030) cifrado con aes128gcm (RFC 8291) y
// firmado con VAPID (RFC 8292), sin pasar por Firebase.
type webPush struct {
	// publicKey es la llave pública en base64url, sin comprimir (65 bytes).
	publicKey  string
	privateKey *ecdsa.PrivateKey
	// subject es el contacto que piden los servicios de push: mailto: o https:.
	subject string
}

func newWebPush(env *config.Env) *webPush {
	w := &webPush{
		publicKey: env.String("WEBPUSH_PUBLIC_KEY", ""),
		subject:   env.String("WEBPUSH_SUBJECT", "mailto:"+env.String("MAIL_FROM_ADDRESS", "hola@example.com")),
	}
	private := env.String("WEBPUSH_PRIVATE_KEY", "")
	if w.publicKey == "" || private == "" {
		return w
	}
	key, err := parseVAPIDKey(w.publicKey, private)
	if err == nil {
		w.privateKey = key
	}

	return w
}

// GenerateVAPIDKeys crea un par de llaves VAPID en base64url, para
// WEBPUSH_PUBLIC_KEY y WEBPUSH_PRIVATE_KEY.
func GenerateVAPIDKeys() (public, private string, err error) {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}

	return base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()), base64.RawURLEncoding.EncodeToString(key.Bytes()), nil
}

func parseVAPIDKey(public, private string) (*ecdsa.PrivateKey, error) {
	d, err := base64.RawURLEncoding.DecodeString(private)
	if err != nil {
		return nil, err
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), d)
	if err != nil {
		return nil, err
	}
	pub, err := base64.RawURLEncoding.DecodeString(public)
	if err != nil {
		return nil, err
	}
	if derived, err := key.PublicKey.Bytes(); err != nil || string(derived) != string(pub) {
		return nil, errors.New("push: WEBPUSH_PUBLIC_KEY does not match WEBPUSH_PRIVATE_KEY")
	}

	return key, nil
}

func (w *webPush) send(ctx context.Context, subscription models.PushSubscription, message Message) error {
	if w.privateKey == nil {
		return errNotConfigured
	}
	if subscription.P256dh == nil || subscription.Auth == nil {
		return errGone
	}
	payload, err := json.Marshal(message)
	if err != nil {
		return err
	}
	body, err := encrypt(payload, *subscription.P256dh, *subscription.Auth)
	if err != nil {
		return errGone
	}
	endpoint, err := url.Parse(subscription.Endpoint)
	if err != nil {
		return errGone
	}
	jwt, err := w.vapidToken(endpoint.Scheme + "://" + endpoint.Host)
	if err != nil {
		return err
	}

	response, err := httpclient.Headers(map[string]string{
		"Authorization":    "vapid t=" + jwt + ", k=" + w.publicKey,
		"Content-Encoding": "aes128gcm",
		"TTL":              "86400",
		"Urgency":          "high",
	}).Body(body, "application/octet-stream").Post(ctx, subscription.Endpoint)
	if err != nil {
		return err
	}
	if response.Successful() {
		return nil
	}
	if response.Status == http.StatusNotFound || response.Status == http.StatusGone {
		return errGone
	}

	return fmt.Errorf("push: web push answered %d: %s", response.Status, response.Text())
}

// vapidToken es el JWT ES256 que identifica al servidor ante el servicio de
// push de audience (el origen del endpoint).
func (w *webPush) vapidToken(audience string) (string, error) {
	signingInput, err := jwtSigningInput("ES256", map[string]any{
		"aud": audience,
		"exp": time.Now().Add(12 * time.Hour).Unix(),
		"sub": w.subject,
	})
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(signingInput))
	r, s, err := ecdsa.Sign(rand.Reader, w.privateKey, digest[:])
	if err != nil {
		return "", err
	}
	// JWS pide r y s de 32 bytes cada uno, no DER.
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])

	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// recordSize es el tamaño de registro que se anuncia; el aviso cabe en uno.
const recordSize = 4096

// encrypt cifra payload para la suscripción (RFC 8291): una llave efímera
// del servidor, el secreto compartido con la del navegador (p256dh) y el
// secreto auth derivan la llave y el nonce de AES-128-GCM.
func encrypt(payload []byte, p256dh, auth string) ([]byte, error) {
	uaPublicBytes, err := decodeBase64(p256dh)
	if err != nil {
		return nil, err
	}
	authSecret, err := decodeBase64(auth)
	if err != nil {
		return nil, err
	}
	uaPublic, err := ecdh.P256().NewPublicKey(uaPublicBytes)
	if err != nil {
		return nil, err
	}
	asPrivate, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	shared, err := asPrivate.ECDH(uaPublic)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	return seal(payload, salt, shared, authSecret, uaPublicBytes, asPrivate.PublicKey().Bytes())
}

func seal(payload, salt, shared, authSecret, uaPublic, asPublic []byte) ([]byte, error) {
	keyInfo := append(append([]byte("WebPush: info\x00"), uaPublic...), asPublic...)
	ikm, err := hkdf.Key(sha256.New, shared, authSecret, string(keyInfo), 32)
	if err != nil {
		return nil, err
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	// 0x02 marca el último (y único) registro.
	ciphertext := gcm.Seal(nil, nonce, append(payload, 0x02), nil)

	header := make([]byte, 0, 16+4+1+len(asPublic))
	header = append(header, salt...)
	header = binary.BigEndian.AppendUint32(header, recordSize)
	header = append(header, byte(len(asPublic)))
	header = append(header, asPublic...)

	return append(header, ciphertext...), nil
}

// decodeBase64 acepta base64url con o sin relleno, como lo dan los navegadores.
func decodeBase64(s string) ([]byte, error) {
	if b, err := base64.RawURLEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	if b, err := base64.URLEncoding.DecodeString(s); err == nil {
		return b, nil
	}

	return base64.StdEncoding.DecodeString(s)
}
