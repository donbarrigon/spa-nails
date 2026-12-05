// Package google verifica el ID token que la app obtiene con Google Sign-In.
//
// No se llama a Google por cada login: se valida la firma (RS256) con sus
// llaves públicas, que se guardan en memoria lo que diga su Cache-Control. Si
// llega un kid desconocido (Google rotó las llaves) se vuelven a pedir, como
// mucho una vez por minRefresh: así un token falso no hace que el servidor
// bombardee a Google.
package google

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/web"
)

const (
	minRefresh    = time.Minute
	defaultMaxAge = time.Hour
	maxMaxAge     = 24 * time.Hour
	// clockSkew es la holgura para exp, por diferencias de reloj con Google.
	clockSkew = time.Minute
)

var issuers = []string{"accounts.google.com", "https://accounts.google.com"}

// ErrRejected es la respuesta para cualquier token que no se acepta. El
// motivo solo va al log.
var ErrRejected = web.Errorf(http.StatusUnauthorized, "No se pudo iniciar sesión con Google, inténtalo de nuevo.")

// Identity es quién es el usuario según Google.
type Identity struct {
	// Sub es el ID de la cuenta de Google: no cambia nunca (el correo sí).
	Sub string
	// Email va en minúsculas y Google lo verificó.
	Email string
	Name  string
}

// Key es una llave pública RSA del JWKS de Google.
type Key struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type Verifier struct {
	// ClientIDs son los client IDs de OAuth aceptados como aud: el de Web y,
	// si la app no usa serverClientId, los de Android e iOS.
	ClientIDs []string
	JWKSURL   string

	mu        sync.Mutex
	keys      []Key
	fetchedAt time.Time
	expiresAt time.Time
}

// New lee GOOGLE_CLIENT_IDS (separados por comas) y GOOGLE_JWKS_URL.
func New(env *config.Env) *Verifier {
	var ids []string
	for id := range strings.SplitSeq(env.String("GOOGLE_CLIENT_IDS", ""), ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}

	return &Verifier{
		ClientIDs: ids,
		JWKSURL:   env.String("GOOGLE_JWKS_URL", "https://www.googleapis.com/oauth2/v3/certs"),
	}
}

// Verify comprueba el ID token y devuelve la identidad. Cualquier fallo del
// token responde 401 con ErrRejected.
func (v *Verifier) Verify(ctx context.Context, token string) (Identity, error) {
	if len(v.ClientIDs) == 0 {
		return Identity{}, errors.New("google: set GOOGLE_CLIENT_IDS")
	}

	keys, err := v.signingKeys(ctx, false)
	if err != nil {
		return Identity{}, err
	}
	identity, err := VerifyWithKeys(token, keys, v.ClientIDs, date.Now(ctx))
	if errors.Is(err, errUnknownKey) {
		if keys, err = v.signingKeys(ctx, true); err != nil {
			return Identity{}, err
		}
		identity, err = VerifyWithKeys(token, keys, v.ClientIDs, date.Now(ctx))
	}
	if err != nil {
		slog.InfoContext(ctx, "google: rejected ID token", "reason", err)
		return Identity{}, ErrRejected
	}

	return identity, nil
}

var errUnknownKey = errors.New("unknown key")

// VerifyWithKeys es la verificación sin red: firma con keys, emisor,
// audiencia en clientIDs, vencimiento contra now y correo verificado.
func VerifyWithKeys(token string, keys []Key, clientIDs []string, now time.Time) (Identity, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Identity{}, errors.New("malformed token")
	}

	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := decodePart(parts[0], &header); err != nil {
		return Identity{}, errors.New("malformed header")
	}
	if header.Alg != "RS256" {
		return Identity{}, errors.New("unsupported alg")
	}
	at := slices.IndexFunc(keys, func(k Key) bool { return k.Kid == header.Kid && k.Kty == "RSA" })
	if at < 0 {
		return Identity{}, errUnknownKey
	}
	key, err := publicKey(keys[at])
	if err != nil {
		return Identity{}, err
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Identity{}, errors.New("malformed signature")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
		return Identity{}, errors.New("bad signature")
	}

	// Desde aquí el contenido es de Google.
	var claims struct {
		Iss           string          `json:"iss"`
		Aud           json.RawMessage `json:"aud"`
		Exp           int64           `json:"exp"`
		Sub           string          `json:"sub"`
		Email         string          `json:"email"`
		EmailVerified any             `json:"email_verified"`
		Name          string          `json:"name"`
	}
	if err := decodePart(parts[1], &claims); err != nil {
		return Identity{}, errors.New("malformed payload")
	}
	if !slices.Contains(issuers, claims.Iss) {
		return Identity{}, errors.New("wrong issuer")
	}
	if !audienceIn(claims.Aud, clientIDs) {
		return Identity{}, errors.New("wrong audience")
	}
	if time.Unix(claims.Exp, 0).Add(clockSkew).Before(now) {
		return Identity{}, errors.New("expired")
	}
	if claims.Sub == "" || claims.Email == "" {
		return Identity{}, errors.New("missing sub or email")
	}
	// Google lo manda como bool; en tokens viejos venía como texto.
	if claims.EmailVerified != true && claims.EmailVerified != "true" {
		return Identity{}, errors.New("email not verified")
	}

	return Identity{
		Sub:   claims.Sub,
		Email: strings.ToLower(strings.TrimSpace(claims.Email)),
		Name:  strings.TrimSpace(claims.Name),
	}, nil
}

func audienceIn(raw json.RawMessage, clientIDs []string) bool {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return slices.Contains(clientIDs, one)
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		return slices.ContainsFunc(many, func(aud string) bool { return slices.Contains(clientIDs, aud) })
	}

	return false
}

func decodePart(part string, into any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}

	return json.Unmarshal(raw, into)
}

func publicKey(k Key) (*rsa.PublicKey, error) {
	n, errN := base64.RawURLEncoding.DecodeString(k.N)
	e, errE := base64.RawURLEncoding.DecodeString(k.E)
	if errN != nil || errE != nil || len(e) == 0 || len(e) > 4 {
		return nil, errors.New("malformed key")
	}

	return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}, nil
}

// signingKeys da las llaves en caché, o las pide si vencieron o si force (kid
// desconocido) y no se pidieron hace menos de minRefresh.
func (v *Verifier) signingKeys(ctx context.Context, force bool) ([]Key, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	now := date.Now(ctx)
	if v.keys != nil && (now.Before(v.expiresAt) && !force || now.Sub(v.fetchedAt) < minRefresh) {
		return v.keys, nil
	}

	res, err := httpclient.AcceptJSON().EnsureSuccessful().Get(ctx, v.JWKSURL)
	if err != nil {
		return nil, fmt.Errorf("google: fetch keys: %w", err)
	}
	jwks, err := res.JSON[struct {
		Keys []Key `json:"keys"`
	}]()
	if err != nil {
		return nil, fmt.Errorf("google: fetch keys: %w", err)
	}

	v.keys, v.fetchedAt = jwks.Keys, now
	v.expiresAt = now.Add(min(maxAge(res.Header.Get("Cache-Control")), maxMaxAge))

	return v.keys, nil
}

// maxAge lee "public, max-age=19832, must-revalidate" → 19832 s.
func maxAge(cacheControl string) time.Duration {
	for directive := range strings.SplitSeq(cacheControl, ",") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(directive), "max-age="); ok {
			if seconds, err := strconv.Atoi(value); err == nil {
				return time.Duration(seconds) * time.Second
			}
		}
	}

	return defaultMaxAge
}
